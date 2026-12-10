-- bootstrap.lua
-- Called during worker initialization with the golapis table
local golapis = ...

-- Complete coroutine module with wrap function
-- (wrap can't be implemented in C/Go since it returns a closure)
do
  local co_create = coroutine.create
  local co_resume = coroutine.resume

  local function pack(...)
    return { n = select("#", ...), ... }
  end

  function coroutine.wrap(func)
    local co = co_create(func)
    return function(...)
      local results = pack(co_resume(co, ...))
      if not results[1] then
        error(results[2], 2)
      end
      return unpack(results, 2, results.n)
    end
  end
end

-- ngx.worker: exiting() comes from Go; ids are filled in by SetWorkerInfo
do
  local worker = golapis.worker
  function worker.id() return golapis._worker_id end
  function worker.count() return golapis._worker_count end
  function worker.pid() return golapis._worker_pid end
end

do
  local req = golapis.req
  local set = req._set_header
  req._set_header = nil

  function req.set_header(name, value)
    if name == nil then
      error("bad 'name' argument: string expected, got nil", 2)
    end
    if type(name) ~= "string" then name = tostring(name) end
    if type(value) == "table" then
      for i = 1, #value do
        if type(value[i]) ~= "string" then value[i] = tostring(value[i]) end
      end
    elseif value ~= nil and type(value) ~= "string" then
      value = tostring(value)
    end
    set(name, value)
  end

  function req.clear_header(name)
    if type(name) ~= "string" then name = tostring(name) end
    set(name)
  end
end

-- ngx.timer.every: like nginx, the next run is scheduled when a run starts,
-- not when it finishes, so a slow callback does not push later runs back.
do
  local timer = golapis.timer
  local at = timer.at

  function timer.every(delay, callback, ...)
    local seconds = tonumber(delay)
    if not seconds then
      error("bad argument #1 to 'every' (number expected, got " .. type(delay) .. ")", 2)
    end
    if seconds >= 0 and seconds < 0.001 then
      error("delay cannot be zero", 2)
    end
    if type(callback) ~= "function" or debug.getinfo(callback, "S").what == "C" then
      error("bad argument #2 to 'every' (Lua function expected)", 2)
    end
    local nargs, args = select("#", ...), { ... }
    local function tick(premature)
      if not premature then
        local ok, err = at(seconds, tick)
        if not ok and err ~= "process exiting" then
          golapis.log(golapis.CRIT, "failed to create the next timer of delay ", seconds, "s: ", err)
        end
      end
      return callback(premature, unpack(args, 1, nargs))
    end
    return at(seconds, tick)
  end
end

-- Libraries written for OpenResty load the semaphore via require
package.preload["ngx.semaphore"] = function()
  return golapis.semaphore
end

-- ngx.re: match/find/gmatch/sub/gsub over the Go regex primitives. The
-- primitives return byte offsets; everything nginx-shaped (capture tables,
-- ctx.pos, nth, iterators, replacement templates) is built here.
do
  local re = golapis.re
  local exec, exec_all = re._exec, re._exec_all
  local sub, find, byte = string.sub, string.find, string.byte
  local type, tostring, pairs, ipairs, error = type, tostring, pairs, ipairs, error
  local tconcat = table.concat

  -- A usage error (bad argument, unknown flag) comes back as (nil, msg,
  -- true); raise it at the caller of the ngx.re function: level 3 from
  -- here (this helper, the ngx.re function, its caller), one more for
  -- sub/gsub which go through sub_helper. The frames in between must not
  -- be tail calls, which would drop them and shift the level.
  local function usage_error(msg, level)
    error(msg, level or 3)
  end

  -- Fill res with the captures of the match at offs[base+1 ..]: [0] is the
  -- whole match, unset groups are false, named groups are also keyed by name
  local function collect(subj, offs, base, ngroups, names, res)
    res = res or {}
    for i = 0, ngroups do
      local s = offs[base + 2 * i + 1]
      if s >= 0 then
        res[i] = sub(subj, s + 1, offs[base + 2 * i + 2])
      else
        res[i] = false
      end
    end
    if names then
      for i, name in pairs(names) do
        res[name] = res[i]
      end
    end
    return res
  end

  local function start_pos(ctx)
    if not ctx then return 0 end
    local pos = ctx.pos
    if not pos or pos <= 0 then return 0 end
    return pos - 1
  end

  -- Like lua-resty-core, the subject goes through tostring(): numbers
  -- match as their text and so does anything else
  function re.match(subj, regex, opts, ctx, res)
    subj = tostring(subj)
    local offs, ngroups, names = exec(subj, regex, opts, start_pos(ctx), "match")
    if not offs then
      if offs == nil then
        if names == true then usage_error(ngroups) end
        return nil, ngroups -- compile error
      end
      return nil
    end
    if ctx then ctx.pos = offs[2] + 1 end
    return collect(subj, offs, 0, ngroups, names, res)
  end

  function re.find(subj, regex, opts, ctx, nth)
    subj = tostring(subj)
    local offs, ngroups, names = exec(subj, regex, opts, start_pos(ctx), "find")
    if not offs then
      if offs == nil then
        if names == true then usage_error(ngroups) end
        return nil, nil, ngroups
      end
      return nil
    end
    if not nth or nth < 0 then nth = 0 end
    if nth > ngroups then return nil, nil, "nth out of bound" end
    if ctx then ctx.pos = offs[2] + 1 end
    local from = offs[2 * nth + 1]
    if from < 0 then return nil, nil end
    return from + 1, offs[2 * nth + 2]
  end

  -- Where to resume after an empty match ending at byte offset pos: one byte
  -- on, or one character on in UTF-8 mode, so the next search never starts
  -- inside a character. nginx steps a byte there too and PCRE rejects it.
  -- A malformed sequence counts as one byte, as it does in _exec_all.
  local function after_empty(subj, pos, opts)
    if type(opts) == "string" and find(opts, "[uU]") then
      local lead = byte(subj, pos + 1) or 0
      local width = lead >= 0xF5 and 1 or lead >= 0xF0 and 4 or lead >= 0xE0 and 3 or lead >= 0xC2 and 2 or 1
      -- the second byte's range rules out overlong forms, surrogates and
      -- code points past U+10FFFF
      local lo = lead == 0xE0 and 0xA0 or lead == 0xF0 and 0x90 or 0x80
      local hi = lead == 0xED and 0x9F or lead == 0xF4 and 0x8F or 0xBF
      for i = 2, width do
        local cont = byte(subj, pos + i)
        if not cont or cont < lo or cont > hi then return pos + 1 end
        lo, hi = 0x80, 0xBF
      end
      return pos + width
    end
    return pos + 1
  end

  -- The iterator searches lazily from the end of the previous match, so a
  -- loop that breaks early only pays for what it consumed
  function re.gmatch(subj, regex, opts)
    subj = tostring(subj)
    -- compile errors surface here rather than on the first iteration
    local offs, ngroups, names = exec(subj, regex, opts, 0, "gmatch")
    if offs == nil then
      if names == true then usage_error(ngroups) end
      return nil, ngroups
    end
    local pos, len, done = 0, #subj, offs == false
    return function()
      if done then return nil end
      if pos > 0 then
        offs = exec(subj, regex, opts, pos, "gmatch")
        if not offs then
          done = true
          return nil
        end
      end
      local s, e = offs[1], offs[2]
      pos = e
      if e == s then
        pos = after_empty(subj, e, opts)
        if pos > len then done = true end
      end
      return collect(subj, offs, 0, ngroups, names)
    end
  end

  -- Replacement templates: $0 $1 ${1} $name ${name} and $$ for a literal $.
  -- Compiled to a list of parts: a string is literal text, a number a group
  -- index, a table a named group {name}.
  local template_cache, template_cache_n = {}, 0

  local function template_ref(name)
    if find(name, "^%d+$") then return tonumber(name) end
    return { name }
  end

  local function compile_template(tpl)
    local parts = template_cache[tpl]
    if parts then return parts end
    parts = {}
    local i, len, lit = 1, #tpl, {}
    local function flush()
      if #lit > 0 then
        parts[#parts + 1] = tconcat(lit)
        lit = {}
      end
    end
    while i <= len do
      local s = find(tpl, "$", i, true)
      if not s then
        lit[#lit + 1] = sub(tpl, i)
        break
      end
      lit[#lit + 1] = sub(tpl, i, s - 1)
      local c = sub(tpl, s + 1, s + 1)
      if c == "$" then
        lit[#lit + 1] = "$"
        i = s + 2
      elseif c == "{" then
        local close = find(tpl, "}", s + 2, true)
        local name = close and sub(tpl, s + 2, close - 1)
        if not name or not find(name, "^[%w_]+$") then
          return nil, 'invalid capturing variable name found in "' .. tpl .. '"'
        end
        flush()
        parts[#parts + 1] = template_ref(name)
        i = close + 1
      else
        local name = tpl:match("^%d+", s + 1) or tpl:match("^[%a_][%w_]*", s + 1)
        if not name then
          return nil, 'invalid capturing variable name found in "' .. tpl .. '"'
        end
        flush()
        parts[#parts + 1] = template_ref(name)
        i = s + 1 + #name
      end
    end
    flush()
    if template_cache_n >= 256 then
      template_cache, template_cache_n = {}, 0
    end
    template_cache[tpl] = parts
    template_cache_n = template_cache_n + 1
    return parts
  end

  -- Every reference in the template must name a group of this regex
  local function check_template(parts, ngroups, names)
    local byname
    for _, p in ipairs(parts) do
      if type(p) == "number" then
        if p > ngroups then
          return "the capture $" .. p .. " is out of range (" .. ngroups .. " capturing groups)"
        end
      elseif type(p) == "table" then
        if not byname then
          byname = {}
          if names then
            for _, name in pairs(names) do byname[name] = true end
          end
        end
        if not byname[p[1]] then
          return 'unknown named capture "' .. p[1] .. '" in the replacement template'
        end
      end
    end
    return nil
  end

  local function expand(parts, caps)
    local out = {}
    for i = 1, #parts do
      local p = parts[i]
      local t = type(p)
      if t == "number" then
        out[i] = caps[p] or ""
      elseif t == "table" then
        out[i] = caps[p[1]] or ""
      else
        out[i] = p
      end
    end
    return tconcat(out)
  end

  local function sub_helper(subj, regex, replace, opts, global)
    subj = tostring(subj)
    local fname = global and "gsub" or "sub"
    local offs, n, ngroups, names
    if global then
      offs, n, ngroups, names = exec_all(subj, regex, opts, fname)
      if not offs then
        if ngroups == true then usage_error(n, 4) end
        return nil, nil, n
      end
    else
      offs, ngroups, names = exec(subj, regex, opts, 0, fname)
      if offs == nil then
        if names == true then usage_error(ngroups, 4) end
        return nil, nil, ngroups
      end
      n = offs and 1 or 0
    end

    -- The template is checked even when nothing matches, like nginx
    local is_func = type(replace) == "function"
    local parts
    if not is_func then
      local err
      parts, err = compile_template(tostring(replace))
      if not parts then return nil, nil, err end
      err = check_template(parts, ngroups, names)
      if err then return nil, nil, err end
    end
    if n == 0 then return subj, 0 end

    local stride = 2 * (ngroups + 1)
    local out, last = {}, 0
    for m = 0, n - 1 do
      local base = m * stride
      local s, e = offs[base + 1], offs[base + 2]
      out[#out + 1] = sub(subj, last + 1, s)
      local caps = collect(subj, offs, base, ngroups, names)
      if is_func then
        -- tostring like lua-resty-core: a nil return becomes "nil"
        out[#out + 1] = tostring(replace(caps))
      else
        out[#out + 1] = expand(parts, caps)
      end
      last = e
    end
    out[#out + 1] = sub(subj, last + 1)
    return tconcat(out), n
  end

  function re.sub(subj, regex, replace, opts)
    local s, n, err = sub_helper(subj, regex, replace, opts, false)
    if err then return nil, nil, err end
    return s, n
  end

  function re.gsub(subj, regex, replace, opts)
    local s, n, err = sub_helper(subj, regex, replace, opts, true)
    if err then return nil, nil, err end
    return s, n
  end

  -- The split of lua-resty-core's ngx.re module: a separator with a capture
  -- group puts the capture into the result, empty matches split between
  -- characters, and trailing empty fields are dropped unless max is given.
  local function split_next(subj, regex, opts, ctx)
    local offs, ngroups, names = exec(subj, regex, opts, ctx.pos > 0 and ctx.pos or 0, "split")
    if not offs then
      if offs == nil then
        if names == true then usage_error(ngroups, 4) end
        return nil, nil, nil, ngroups
      end
      return nil
    end
    local from, to = offs[1], offs[2]
    ctx.pos = from == to and after_empty(subj, to, opts) or to
    if ngroups > 0 and offs[3] >= 0 then
      return from + 1, to + 1, sub(subj, offs[3] + 1, offs[4])
    end
    return from + 1, to + 1
  end

  local function split(subj, regex, opts, ctx, max, res)
    subj = tostring(subj)
    if not ctx then
      ctx = { pos = 1 }
    elseif not ctx.pos then
      ctx.pos = 1
    end
    max = max or 0
    if not res then
      res = {}
    elseif type(res) ~= "table" then
      error("res is not a table", 2)
    end

    local len = #subj
    if ctx.pos > len then
      res[1] = nil
      return res
    end

    local sub_idx, res_idx, count = ctx.pos, 0, 1
    local last_empty_match
    ctx.pos = sub_idx - 1 -- the primitives count from 0

    while max <= 0 or count < max do
      local from, to, capture, err = split_next(subj, regex, opts, ctx)
      if err then return nil, err end
      if not from then break end

      if last_empty_match then sub_idx = last_empty_match end
      if from == to then last_empty_match = from end

      if from > sub_idx or not last_empty_match then
        count = count + 1
        res_idx = res_idx + 1
        res[res_idx] = sub(subj, sub_idx, from - 1)
        if capture then
          res_idx = res_idx + 1
          res[res_idx] = capture
        end
        sub_idx = to
        if sub_idx > len then break end
      end
    end

    if max <= 0 and sub_idx > len then
      for i = res_idx, 1, -1 do
        if res[i] ~= "" then
          res_idx = i
          break
        end
        res[i] = nil
      end
    else
      res_idx = res_idx + 1
      res[res_idx] = sub(subj, sub_idx)
    end

    res[res_idx + 1] = nil
    return res
  end

  -- OpenResty's ngx.re module is separate from the ngx.re table and holds
  -- only split and opt; the fallback keeps require("ngx.re").match working
  -- for code written against earlier golapis versions.
  package.preload["ngx.re"] = function()
    return setmetatable({
      split = split,
      opt = function(option)
        if option ~= "jit_stack_size" then
          error("unrecognized option name", 2)
        end
      end,
    }, { __index = re })
  end
end

do
  local type, tostring, pairs, error = type, tostring, pairs, error
  local escape_uri = golapis.escape_uri

  local sql_escapes = {
    ["\0"] = "\\0", ["\b"] = "\\b", ["\n"] = "\\n", ["\r"] = "\\r", ["\t"] = "\\t",
    ["\26"] = "\\Z", ["\\"] = "\\\\", ["'"] = "\\'", ['"'] = '\\"',
  }

  function golapis.quote_sql_str(str)
    if type(str) ~= "string" and type(str) ~= "number" then
      error("bad argument #1 to 'quote_sql_str' (string expected, got " .. type(str) .. ")", 2)
    end
    return "'" .. tostring(str):gsub("[%z\b\n\r\t\26\\'\"]", sql_escapes) .. "'"
  end

  local function arg_value(out, key, value)
    local t = type(value)
    if t == "string" or t == "number" then
      out[#out + 1] = key .. "=" .. escape_uri(tostring(value))
    elseif t == "boolean" then
      if value then out[#out + 1] = key end
    else
      error("attempt to use " .. t .. " as query arg value", 3)
    end
  end

  function golapis.encode_args(args)
    if type(args) ~= "table" then
      error("bad argument #1 to 'encode_args' (table expected, got " .. type(args) .. ")", 2)
    end
    local out = {}
    for key, value in pairs(args) do
      if type(key) ~= "string" then
        error("attempt to use a non-string key in the user-specified query args", 2)
      end
      key = escape_uri(key)
      if type(value) == "table" then
        for _, item in pairs(value) do
          if type(item) == "table" then
            error("attempt to use table as query arg value", 2)
          end
          arg_value(out, key, item)
        end
      else
        arg_value(out, key, value)
      end
    end
    return table.concat(out, "&")
  end
end

-- Load HTTP module wrapper (provides LuaSocket-style interface)
do
  local http_mod = assert(loadstring(golapis._http_src, "@http.lua"))()
  golapis.http.request = http_mod.request
  golapis._http_src = nil  -- Clean up after loading
end
