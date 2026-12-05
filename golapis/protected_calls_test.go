package golapis

import "testing"

// Errors raised by user metamethods the bindings invoke must reach Lua as
// catchable errors carrying the original error value, and a headers table
// with array entries or a metamethod called on a non-table must not be fatal.
func TestUserMetamethodErrorsAreCatchable(t *testing.T) {
	w, _, err := runLuaWithHTTP(t, `
		local function raises(expected, fn, ...)
			local ok, err = pcall(fn, ...)
			assert(not ok, "expected an error")
			if type(expected) == "string" then
				assert(tostring(err):find(expected, 1, true), tostring(err))
			else
				assert(err == expected, "error value was not preserved")
			end
		end

		local err_value = { code = 7 }
		local bad_tostring = setmetatable({}, { __tostring = function() error("tostring boom") end })
		local bad_tostring_value = setmetatable({}, { __tostring = function() error(err_value) end })
		local yielding_tostring = setmetatable({}, { __tostring = function() golapis.sleep(0) return "x" end })
		local bad_index = setmetatable({}, { __index = function() error("index boom") end })
		local sock = golapis.socket.tcp()

		raises("tostring boom", golapis.log, golapis.ERR, bad_tostring)
		raises(err_value, golapis.log, golapis.ERR, bad_tostring_value)
		raises("attempt to yield across C-call boundary", golapis.log, golapis.ERR, yielding_tostring)
		raises("index boom", golapis.http._request, bad_index)
		raises("index boom", sock.connect, sock, "127.0.0.1", 1, bad_index)
		raises("index boom", sock.receiveuntil, sock, "x", bad_index)

		-- options still resolve through a working __index
		local inherited = setmetatable({}, { __index = { url = "http://127.0.0.1:1/" } })
		local body, req_err = golapis.http._request(inherited)
		assert(body == nil and req_err ~= "missing url", tostring(req_err))

		-- array entries in a headers table are skipped, not fatal
		body, req_err = golapis.http._request({
			url = "http://127.0.0.1:1/",
			headers = { "a", "b", ["X-Test"] = "1" },
		})
		assert(body == nil and req_err, "expected a connection error")

		local index = getmetatable(golapis.req.get_headers()).__index
		assert(index(5, "x") == nil)

		local main = getmetatable(golapis)
		raises("table expected", main.__index, 5, "x")
		raises("table expected", main.__newindex, 5, "x", 1)
		raises("table expected", main.__index)
		assert(main.__index(golapis) == nil)
		raises("index is nil", main.__newindex, golapis)

		golapis.say("ok")
	`)
	if err != nil {
		t.Fatalf("Lua error: %v", err)
	}
	if got := w.Body.String(); got != "ok\n" {
		t.Errorf("Body = %q, want %q", got, "ok\n")
	}
}
