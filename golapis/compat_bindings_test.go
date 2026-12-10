package golapis

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func runCompat(t *testing.T, code string) string {
	t.Helper()
	out, err := runLuaAndCapture(t, code)
	if err != nil {
		t.Fatalf("Lua error: %v", err)
	}
	return out
}

func TestQuoteSQLStr(t *testing.T) {
	out := runCompat(t, `
		golapis.say(golapis.quote_sql_str("it's \"x\"\n\r\t\b\26\0\\ é"))
		golapis.say(golapis.quote_sql_str(""))
		golapis.say(golapis.quote_sql_str(5))
		golapis.say(pcall(golapis.quote_sql_str, {}))
	`)
	expectOut(t, out, `'it\'s \"x\"\n\r\t\b\Z\0\\ é'
''
'5'
falsebad argument #1 to 'quote_sql_str' (string expected, got table)
`)
}

func TestEncodeArgs(t *testing.T) {
	// Pairs come out in table order, so sort them before comparing
	out := runCompat(t, `
		local function sorted(s)
			local parts = {}
			for p in s:gmatch("[^&]+") do parts[#parts + 1] = p end
			table.sort(parts)
			return table.concat(parts, "&")
		end
		golapis.say(sorted(golapis.encode_args({
			a = "b c/é", ["k y"] = 1.5, d = true, e = false,
			f = {1, "x&y=z", true, false}, g = "", h = {},
		})))
		golapis.say(golapis.encode_args({}))
		golapis.say(pcall(golapis.encode_args, {a = print}))
		golapis.say(pcall(golapis.encode_args, {a = {{}}}))
		golapis.say(pcall(golapis.encode_args, {"x"}))
		golapis.say(pcall(golapis.encode_args, "a=b"))
	`)
	expectOut(t, out, `a=b%20c%2F%C3%A9&d&f&f=1&f=x%26y%3Dz&g=&k%20y=1.5

falseattempt to use function as query arg value
falseattempt to use table as query arg value
falseattempt to use a non-string key in the user-specified query args
falsebad argument #1 to 'encode_args' (table expected, got string)
`)
}

func TestDecodeArgs(t *testing.T) {
	out := runCompat(t, `
		local function show(...)
			local t, err = golapis.decode_args(...)
			local keys = {}
			for k, v in pairs(t) do
				if type(v) == "table" then v = table.concat(v, ",") end
				keys[#keys + 1] = k .. "=" .. tostring(v)
			end
			table.sort(keys)
			golapis.say(table.concat(keys, ";"), " ", tostring(err))
		end
		show("a=1&b&a=2&c=%20x+y")
		show("a=1&b=2&c=3", 2)
		show("a=1&b=2", 0)
		show("")
		show("=x&&y=")
		golapis.say(pcall(golapis.decode_args))
		golapis.say(pcall(golapis.decode_args, {}))
		golapis.say(pcall(golapis.decode_args, "a=1", "many"))
	`)
	want := []string{
		"a=1,2;b=true;c= x y nil",
		"a=1;b=2 truncated",
		"a=1;b=2 nil",
		" nil",
		"y= nil",
		"falseexpecting 1 or 2 arguments but seen 0",
		"falsebad argument #1 to '?' (string expected, got table)",
		"falsebad argument #2 to '?' (number expected, got string)",
		"",
	}
	expectOut(t, out, strings.Join(want, "\n"))
}

func TestHTTPAndCookieTime(t *testing.T) {
	out := runCompat(t, `
		golapis.say(golapis.http_time(1290079655))
		golapis.say(golapis.http_time(0))
		golapis.say(golapis.cookie_time(1290079655))
		-- 2039: past the point where nginx switches to a four-digit year
		golapis.say(golapis.cookie_time(2200000000))
		golapis.say(golapis.parse_http_time("Thu, 18 Nov 2010 11:27:35 GMT"))
		golapis.say(golapis.parse_http_time("Thursday, 18-Nov-10 11:27:35 GMT"))
		golapis.say(golapis.parse_http_time("Thu Nov 18 11:27:35 2010"))
		golapis.say(golapis.parse_http_time("not a date"))
		golapis.say(golapis.parse_http_time(golapis.http_time(1700000000)))
		golapis.say((pcall(golapis.http_time, "soon")))
		golapis.say((pcall(golapis.http_time, 0/0)))
		golapis.say((pcall(golapis.cookie_time, 1e30)))
		golapis.say(golapis.parse_http_time(golapis.cookie_time(1700000000)))
		golapis.say((pcall(golapis.cookie_time)))
		golapis.say((pcall(golapis.parse_http_time, {})))
	`)
	expectOut(t, out, `Thu, 18 Nov 2010 11:27:35 GMT
Thu, 01 Jan 1970 00:00:00 GMT
Thu, 18-Nov-10 11:27:35 GMT
Sun, 18-Sep-2039 23:06:40 GMT
1290079655
1290079655
1290079655
nil
1700000000
false
false
false
1700000000
false
false
`)
}

func TestLocaltimeAndUTCTime(t *testing.T) {
	before := time.Now().Truncate(time.Second)
	out := runCompat(t, `
		golapis.say(golapis.utctime())
		golapis.say(golapis.localtime())
	`)
	after := time.Now()

	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 2 {
		t.Fatalf("output = %q", out)
	}
	utc, err := time.Parse(sqlTimeFormat, lines[0])
	if err != nil {
		t.Fatal(err)
	}
	if utc.Before(before) || utc.After(after) {
		t.Errorf("utctime %v outside [%v, %v]", utc, before, after)
	}
	// Formatted from the UTC instant, since a local wall-clock time is
	// ambiguous when DST ends; the two calls may straddle a second
	local, next := utc.Local().Format(sqlTimeFormat), utc.Local().Add(time.Second).Format(sqlTimeFormat)
	if lines[1] != local && lines[1] != next {
		t.Errorf("localtime = %q, want %q", lines[1], local)
	}
}

func TestParseHTTPTime(t *testing.T) {
	// Expected values are what OpenResty 1.31.9.1 returns
	const nov18 = 1290079655
	cases := []struct {
		in   string
		want int64
		ok   bool
	}{
		{"Thu, 18 Nov 2010 11:27:35 GMT", nov18, true},
		{"Thu, 18-Nov-10 11:27:35 GMT", nov18, true},
		{"Thursday, 18-Nov-10 11:27:35 GMT", nov18, true},
		{"Thu Nov 18 11:27:35 2010", nov18, true},
		{"Thu, 18 Nov 2010 11:27:35", nov18, true},
		{"Thu, 18 Nov 2010 11:27:35 +0100", nov18, true},
		{"Thu, 18 Nov 2010 11:27:35 GMT trailing", nov18, true},
		{"xx, 18 Nov 2010 11:27:35 GMT", nov18, true},
		{"Thu,18 Nov 2010 11:27:35 GMT", nov18, true},
		{"Thursday, 18-Nov-69 11:27:35 GMT", 3151999655, true},
		{"Thursday, 18-Nov-70 11:27:35 GMT", 27775655, true},
		{"Thu, 29 Feb 2012 11:27:35 GMT", 1330514855, true},
		{"Thu, 18 Nov 1960 11:27:35 GMT", -287757145, true},
		{"Thu Nov  8 11:27:35 2010", 1289215655, true},
		{"Sun, 18-Sep-2039 23:06:40 GMT", 0, false},
		{"Thu, 18 nov 2010 11:27:35 GMT", 0, false},
		{"18 Nov 2010 11:27:35 GMT", 0, false},
		{"Thu, 18 Nov 2010 11:27 GMT", 0, false},
		{"Thu, 18 Nov 2010 25:27:35 GMT", 0, false},
		{"Thu, 18 Nov 2010 11:27:60 GMT", 0, false},
		{"Thu, 31 Feb 2010 11:27:35 GMT", 0, false},
		{"Thu, 29 Feb 2011 11:27:35 GMT", 0, false},
		{"Thu, 18 Nov 10 11:27:35 GMT", 0, false},
		{"Thu, 1 Nov 2010 11:27:35 GMT", 0, false},
		{"nope", 0, false},
		{"", 0, false},
	}
	for _, c := range cases {
		got, ok := parseHTTPTime([]byte(c.in))
		if ok != c.ok || got != c.want {
			t.Errorf("parseHTTPTime(%q) = %d, %v; want %d, %v", c.in, got, ok, c.want, c.ok)
		}
	}
}

func TestReSplit(t *testing.T) {
	// Expected values are what OpenResty 1.31.9.1 prints for the same calls
	out := runRe(t, `
		local split = require("ngx.re").split
		local function show(...)
			local res, err = split(...)
			if not res then return say("error:", err) end
			for i, v in ipairs(res) do res[i] = "[" .. v .. "]" end
			say(#res .. ":" .. table.concat(res))
		end
		show("a,b,c,d", ",")
		show("a,b,c,d", ",", nil, nil, 2)
		show("a,b,c,d", ",", nil, nil, 1)
		show("a,b,c,d", ",", nil, nil, 10)
		show("a,b,c,d", "(,)")
		show("abcd", "")
		show("abcd", "", nil, nil, 2)
		show("a,b,,", ",")
		show("a,b,,", ",", nil, nil, 5)
		show(",a,b", ",")
		show(",,", ",")
		show("", ",")
		show("abc", "x")
		show("a1b2c", [[\d]], "jo", {pos = 3})
		show("a b  c", [[\s*]])
		show("a, b ,c", [[\s*,\s*]])
		show("aXbxc", "x", "i")
		show("héllo wörld", " ", "u")
		show("a,b", ",", nil, {pos = 10})
		show(12345, "3")
		show("a,b,c", ",", nil, {}, 0, {"old1", "old2", "old3", "old4", "old5"})
		show("abc", "b*")
		show("1,2;3", "[,;]", nil, nil, -1)
		show("ab", "(")
		say(pcall(split, "a,b", ",", nil, nil, nil, "res"))
		say(pcall(split, "a,b", ",", "?"))
	`)
	expectOut(t, out, `4:[a][b][c][d]
2:[a][b,c,d]
1:[a,b,c,d]
4:[a][b][c][d]
7:[a][,][b][,][c][,][d]
4:[a][b][c][d]
2:[a][bcd]
2:[a][b]
4:[a][b][][]
3:[][a][b]
0:
0:
1:[abc]
2:[b][c]
5:[a][a ][b][b  ][c]
3:[a][b][c]
3:[a][b][c]
2:[héllo][wörld]
0:
2:[12][45]
3:[a][b][c]
3:[a][ab][c]
3:[1][2][3]
error: failed to compile regex "(": error parsing regexp: missing closing ): `+"`(`"+`
false res is not a table
false unknown flag "?" (flags "?")
`)
}

func TestNgxReModule(t *testing.T) {
	out := runRe(t, `
		local mod = require("ngx.re")
		say(mod ~= re, rawget(mod, "match"), mod.match == re.match, re.split)
		say(pcall(mod.opt, "jit_stack_size", 1024))
		say(pcall(mod.opt, "nope"))
	`)
	expectOut(t, out, "true nil true nil\ntrue\nfalse unrecognized option name\n")
}

func TestRequestVariables(t *testing.T) {
	r := httptest.NewRequest("POST", "/a%20b/c?x=1&y", strings.NewReader("body"))
	r.Header.Set("Content-Type", "text/plain; charset=utf-8")
	w, _, err := runLuaWithHTTPRequest(t, r, `
		local var = golapis.var
		golapis.say(var.uri, "|", var.document_uri, "|", var.request_uri)
		golapis.say(var.args, "|", var.query_string, "|", var.is_args)
		golapis.say(var.content_type, "|", var.content_length, "|", var.server_protocol)
		golapis.say(golapis.req.get_method())
	`)
	if err != nil {
		t.Fatalf("Lua error: %v", err)
	}
	expectOut(t, w.Body.String(), `/a b/c|/a b/c|/a%20b/c?x=1&y
x=1&y|x=1&y|?
text/plain; charset=utf-8|4|HTTP/1.1
POST
`)

	w, _, err = runLuaWithHTTP(t, `
		local var = golapis.var
		golapis.say(var.uri, "|", tostring(var.query_string), "|", var.is_args, "|",
			tostring(var.content_type), "|", tostring(var.content_length))
	`)
	if err != nil {
		t.Fatalf("Lua error: %v", err)
	}
	expectOut(t, w.Body.String(), "/test|nil||nil|nil\n")
}

func TestURIVariableIsNormalized(t *testing.T) {
	r := httptest.NewRequest("GET", "/admin%2f%2e%2e/secret/%2e/x", nil)
	w, _, err := runLuaWithHTTPRequest(t, r, `
		golapis.say(golapis.var.uri, "|", golapis.var.document_uri, "|", golapis.var.request_uri)
	`)
	if err != nil {
		t.Fatalf("Lua error: %v", err)
	}
	expectOut(t, w.Body.String(), "/secret/x|/secret/x|/admin%2f%2e%2e/secret/%2e/x\n")
}

func TestGetMethodOutsideRequest(t *testing.T) {
	expectOut(t, runCompat(t, `golapis.say(golapis.req.get_method())`), "nil\n")
}

// OpenResty fails these with a PCRE bad-offset error because it steps one byte
// past an empty match; golapis steps a whole character instead.
func TestReSplitEmptyMatchUTF8(t *testing.T) {
	out := runRe(t, `
		local split = require("ngx.re").split
		local function show(...)
			local res = split(...)
			say("[" .. table.concat(res, "][") .. "]")
		end
		show("héllo", "", "u")
		show("a😀b€c", "", "jou")
		show("héllo", "", "u", nil, 3)
		show("héllo", "")
	`)
	expectOut(t, out, "[h][é][l][l][o]\n[a][😀][b][€][c]\n[h][é][llo]\n[h][\xC3][\xA9][l][l][o]\n")
}

// As with split, OpenResty fails these with a PCRE bad-offset error
func TestReGmatchAndGsubEmptyMatchUTF8(t *testing.T) {
	out := runRe(t, `
		local function gm(...)
			local n = 0
			for m in golapis.re.gmatch(...) do n = n + 1 end
			return n
		end
		say(gm("héllo", "", "u"), " ", gm("héllo", "", "jo"), " ", gm("a😀b", "x*", "U"), " ", gm("é", "", "u"))
		say(golapis.re.gsub("héllo", "", "-", "u"))
		say(golapis.re.gsub("a😀b€", "x*", "<$0>", "jou"))
		say(golapis.re.gsub("hé", "é?", "-", "u"))
		say(#golapis.re.gsub("é", "", "-"))
		say(gm("\233ab", "", "u"), " ", (select(2, golapis.re.gsub("\233ab", "", "-", "u"))))
		say(gm("a\226\130", "", "u"), " ", (select(2, golapis.re.gsub("a\226\130", "", "-", "u"))))
		for _, s in ipairs{"\224\128\128", "\237\160\128", "\240\128\128\128", "\244\144\128\128", "\248\136\128\128"} do
			assert(gm(s, "", "u") == select(2, golapis.re.gsub(s, "", "-", "u")), s)
		end
	`)
	expectOut(t, out, "6   7   4   2\n-h-é-l-l-o- 6\n<>a<>😀<>b<>€<> 5\n-h-- 3\n5\n4   4\n4   4\n")
}

func TestGetURIArgsNegativeMaxIsDefault(t *testing.T) {
	var query strings.Builder
	for i := 0; i < 150; i++ {
		fmt.Fprintf(&query, "k%d=1&", i)
	}
	r := httptest.NewRequest("GET", "/test?"+query.String(), nil)
	w, _, err := runLuaWithHTTPRequest(t, r, `
		local args, err = golapis.req.get_uri_args(-1)
		local n = 0
		for _ in pairs(args) do n = n + 1 end
		golapis.say(n, " ", tostring(err))
	`)
	if err != nil {
		t.Fatalf("Lua error: %v", err)
	}
	expectOut(t, w.Body.String(), "100 truncated\n")
}

func TestRedirect(t *testing.T) {
	tests := []struct {
		code     string
		status   int
		location string
	}{
		{`golapis.redirect("/target")`, 302, "/target"},
		{`golapis.redirect("http://example.com/x?a=1", 301)`, 301, "http://example.com/x?a=1"},
		{`golapis.redirect("/t", golapis.HTTP_SEE_OTHER)`, 303, "/t"},
		{`golapis.redirect("/t", golapis.HTTP_TEMPORARY_REDIRECT)`, 307, "/t"},
		{`golapis.redirect("/t", golapis.HTTP_PERMANENT_REDIRECT)`, 308, "/t"},
		{`golapis.redirect("/a b\tc") golapis.say("not reached")`, 302, "/a b\tc"},
	}
	for _, tt := range tests {
		w, _, err := runLuaWithHTTP(t, tt.code)
		if err != nil {
			t.Fatalf("%s: %v", tt.code, err)
		}
		if w.Code != tt.status || w.Header().Get("Location") != tt.location || w.Body.Len() != 0 {
			t.Errorf("%s = %d %q %q, want %d %q", tt.code, w.Code, w.Header().Get("Location"), w.Body.String(), tt.status, tt.location)
		}
	}
}

// Messages are the ones OpenResty 1.31.9.1 raises
func TestRedirectErrors(t *testing.T) {
	w, _, err := runLuaWithHTTP(t, `
		local out = {}
		local function try(...)
			local ok, err = pcall(golapis.redirect, ...)
			out[#out + 1] = tostring(ok) .. " " .. tostring(err):gsub("^.-:%d+: ", "") .. "\n"
		end
		try()
		try("/a", 302, 3)
		try("/a", 200)
		try("/a", nil)
		try({})
		try("/a\r\nX: y")
		try("/a\0b")
		try("/q\"uo\\te\1\200\255end\127")
		golapis.print(out)
		out = {}
		golapis.flush()
		try("/late")
		golapis.print(out)
	`)
	if err != nil {
		t.Fatalf("Lua error: %v", err)
	}
	if w.Code != 200 || w.Header().Get("Location") != "" {
		t.Errorf("status %d, Location %q", w.Code, w.Header().Get("Location"))
	}
	expectOut(t, w.Body.String(), `false expecting one or two arguments
false expecting one or two arguments
false only ngx.HTTP_MOVED_TEMPORARILY, ngx.HTTP_MOVED_PERMANENTLY, ngx.HTTP_PERMANENT_REDIRECT, ngx.HTTP_SEE_OTHER, and ngx.HTTP_TEMPORARY_REDIRECT are allowed
false bad argument #2 to '?' (number expected, got nil)
false bad argument #1 to '?' (string expected, got table)
false unsafe byte "0x0d" in redirect uri "/a\x0D\x0AX: y"
false unsafe byte "0x00" in redirect uri "/a\x00b"
false unsafe byte "0x01" in redirect uri "/q\x22uo\x5Cte\x01\xC8\xFFend\x7F"
false attempt to call ngx.redirect after sending out the headers
`)

	out := runCompat(t, `golapis.say(select(2, pcall(golapis.redirect, "/a")))`)
	expectOut(t, out, "no request object found\n")
}

func TestReqSetAndClearHeader(t *testing.T) {
	r := httptest.NewRequest("GET", "/test", nil)
	r.Host = "orig.example"
	r.Header.Set("X-One", "1")
	r.Header.Set("X-Two", "2")
	r.Header.Set("User-Agent", "ua1")
	w, _, err := runLuaWithHTTPRequest(t, r, `
		local req = golapis.req
		local function show(label)
			local headers = req.get_headers()
			local keys = {}
			for k in pairs(headers) do keys[#keys + 1] = k end
			table.sort(keys)
			for i, k in ipairs(keys) do
				local v = headers[k]
				if type(v) == "table" then v = "{" .. table.concat(v, ",") .. "}" end
				keys[i] = k .. "=" .. v
			end
			golapis.say(label, ": ", table.concat(keys, " "), " | ", tostring(golapis.var.http_x_one), " ", golapis.var.http_host)
		end
		show("start")
		req.set_header("X-One", "changed") show("set")
		req.set_header("x-multi", {"a", "b", 3}) show("multi")
		req.set_header("X-Num", 42) req.set_header("X-Bool", true) show("tostring")
		req.set_header("X-One", nil) req.set_header("X-Multi", {}) show("removed")
		req.clear_header("X-Two") req.clear_header("x-num") req.clear_header("X-Missing") show("clear")
		req.set_header("Host", "other.example") req.set_header("User-Agent", "ua2") show("builtin")
		req.clear_header("User-Agent") req.set_header(5, "five") show("number name")
		req.set_header("X-Bool", "") req.set_header("X-New", "") show("empty string")
		req.set_header("X-M", {"", "a", ""}) req.set_header("X-E", {""}) req.set_header("Host", "") show("empty first")
		golapis.say(select(2, pcall(req.set_header)))
		golapis.say(tostring(req._set_header))
	`)
	if err != nil {
		t.Fatalf("Lua error: %v", err)
	}
	expectOut(t, w.Body.String(), `start: host=orig.example user-agent=ua1 x-one=1 x-two=2 | 1 orig.example
set: host=orig.example user-agent=ua1 x-one=changed x-two=2 | changed orig.example
multi: host=orig.example user-agent=ua1 x-multi={a,b,3} x-one=changed x-two=2 | changed orig.example
tostring: host=orig.example user-agent=ua1 x-bool=true x-multi={a,b,3} x-num=42 x-one=changed x-two=2 | changed orig.example
removed: host=orig.example user-agent=ua1 x-bool=true x-num=42 x-two=2 | nil orig.example
clear: host=orig.example user-agent=ua1 x-bool=true | nil orig.example
builtin: host=other.example user-agent=ua2 x-bool=true | nil other.example
number name: 5=five host=other.example x-bool=true | nil other.example
empty string: 5=five host=other.example | nil other.example
empty first: 5=five x-m={a,} | nil nil
bad 'name' argument: string expected, got nil
nil
`)

	out := runCompat(t, `
		golapis.say((select(2, pcall(golapis.req.set_header, "X-A", "1")):gsub("^.-:%d+: ", "")))
		golapis.say((select(2, pcall(golapis.req.clear_header, "X-A")):gsub("^.-:%d+: ", "")))
		golapis.say(golapis.HTTP_SEE_OTHER, golapis.HTTP_TEMPORARY_REDIRECT, golapis.HTTP_PERMANENT_REDIRECT,
			golapis.HTTP_TOO_MANY_REQUESTS, golapis.HTTP_CONTINUE, golapis.HTTP_CLOSE, golapis.HTTP_INSUFFICIENT_STORAGE)
	`)
	expectOut(t, out, "no request found\nno request found\n303307308429100444507\n")
}

func TestTimerEvery(t *testing.T) {
	out := runCompat(t, `
		local runs, starts = {}, {}
		local first_done = false
		local ok, err = golapis.timer.every("0.02", function(premature, a, b, c, ...)
			runs[#runs + 1] = table.concat({tostring(premature), tostring(a), tostring(b), tostring(c), select("#", ...)}, ",")
			-- the next run is scheduled before this one finishes
			if #runs == 1 then
				while #runs < 3 do golapis.sleep(0.01) end
				first_done = true
			end
		end, "x", nil, "z")
		golapis.say(tostring(ok), " ", tostring(err))
		while not first_done do golapis.sleep(0.01) end
		golapis.say(runs[1], " ", runs[3])
		golapis.debug.cancel_timers()
		local last = #runs + 1
		while not runs[last] do golapis.sleep(0.01) end
		golapis.sleep(0.1)
		golapis.say(#runs == last, " ", runs[last])

		local function try(...)
			local ok, err, err2 = pcall(golapis.timer.every, ...)
			golapis.say(tostring(ok), " ", tostring(err):gsub("^.-:%d+: ", ""), " ", tostring(err2))
		end
		try(0, function() end)
		try(0.0001, function() end)
		try("x", function() end)
		try(1, "nope")
		try(1, print)
		try(1)
		try()
		try(-1, function() end)
	`)
	expectOut(t, out, `true nil
false,x,nil,z,0 false,x,nil,z,0
true true,x,nil,z,0
false delay cannot be zero nil
false delay cannot be zero nil
false bad argument #1 to 'every' (number expected, got string) nil
false bad argument #2 to 'every' (Lua function expected) nil
false bad argument #2 to 'every' (Lua function expected) nil
false bad argument #2 to 'every' (Lua function expected) nil
false bad argument #1 to 'every' (number expected, got nil) nil
true nil delay must be >= 0
`)
}

// Expected values are what nginx 1.31.9 gives for the same query string
func TestArgVariables(t *testing.T) {
	r := httptest.NewRequest("GET", "/test?a=1&a=2&B=x%20y+z&c=&d&e=p=q&a_b=u&xf=no&f=yes&=empty", nil)
	w, _, err := runLuaWithHTTPRequest(t, r, `
		for _, k in ipairs{"a", "A", "b", "c", "d", "e", "missing", "a_b", "f", ""} do
			golapis.say(k, "=[", tostring(golapis.var["arg_" .. k]), "]")
		end
	`)
	if err != nil {
		t.Fatalf("Lua error: %v", err)
	}
	expectOut(t, w.Body.String(), "a=[1]\nA=[1]\nb=[x%20y+z]\nc=[]\nd=[nil]\ne=[p=q]\nmissing=[nil]\na_b=[u]\nf=[yes]\n=[nil]\n")
}
