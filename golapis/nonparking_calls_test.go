package golapis

import "testing"

// Under a C-call boundary only a call that actually needs to park is
// refused. One that completes synchronously, or fails its own validation,
// behaves as it does anywhere else.

const underBoundaryLua = `
	-- runs fn inside a string.gsub callback and returns what it returned
	local function under_boundary(fn)
		local results
		local ok, err = pcall(string.gsub, "a", "a", function()
			results = { fn() }
			return ""
		end)
		return ok, err, results
	end
`

func TestNonParkingTCPConnectUnderBoundary(t *testing.T) {
	serverAddr, cleanup := startTCPEchoServer(t)
	defer cleanup()
	host, port := serverAddr.IP.String(), itoa(serverAddr.Port)

	output, err := runTCPTest(t, underBoundaryLua+`
		local host, port = "`+host+`", `+port+`
		local sock = golapis.socket.tcp()
		sock:settimeout(1000)
		assert(sock:connect(host, port))
		assert(sock:send("ab\ncd"))
		assert(sock:receive("*l") == "ab")

		-- argument errors are reported as such and keep the connection
		local ok, err, res = under_boundary(function() return sock:connect() end)
		assert(ok and res[1] == nil and res[2] == "connect requires host argument", tostring(err or res[2]))
		ok, err, res = under_boundary(function() return sock:connect(host, 0) end)
		assert(ok and res[1] == nil and res[2] == "invalid port", tostring(err or res[2]))

		-- so does an options table that raises
		local bad_opts = setmetatable({}, { __index = function() error("opts boom") end })
		ok, err = under_boundary(function() return sock:connect(host, port, bad_opts) end)
		assert(not ok and tostring(err):find("opts boom", 1, true), tostring(err))
		assert(sock:receive(2) == "cd")

		-- a pooled connection satisfies the reconnect without parking
		local spare = golapis.socket.tcp()
		assert(spare:connect(host, port))
		assert(spare:setkeepalive())
		ok, err, res = under_boundary(function() return sock:connect(host, port) end)
		assert(ok and res[1] == 1, tostring(err or res[2]))
		assert(sock:getreusedtimes() == 1)
		assert(sock:send("ef"))
		golapis.say(assert(sock:receive(2)))
	`)
	if err != nil {
		t.Fatalf("Lua error: %v", err)
	}
	if output != "ef\n" {
		t.Errorf("output = %q, want %q", output, "ef\n")
	}
}

func TestNonParkingUDPSetpeernameUnderBoundary(t *testing.T) {
	serverAddr, cleanup := startUDPEchoServer(t)
	defer cleanup()
	host, port := serverAddr.IP.String(), itoa(serverAddr.Port)

	output, err := runUDPTest(t, underBoundaryLua+`
		local host, port = "`+host+`", `+port+`
		local sock = golapis.socket.udp()
		sock:settimeout(1000)
		assert(sock:setpeername(host, port))

		local ok, err, res = under_boundary(function() return sock:setpeername() end)
		assert(ok and res[1] == nil and res[2] == "setpeername requires host argument", tostring(err or res[2]))
		assert(sock:send("kept"))
		golapis.say(assert(sock:receive()))

		ok, err, res = under_boundary(function() return sock:setpeername(host, port) end)
		assert(ok and res[1] == 1, tostring(err or res[2]))
		assert(sock:send("again"))
		golapis.say(assert(sock:receive()))
	`)
	if err != nil {
		t.Fatalf("Lua error: %v", err)
	}
	if output != "kept\nagain\n" {
		t.Errorf("output = %q, want %q", output, "kept\nagain\n")
	}
}

func TestNonParkingExitAndWaitUnderBoundary(t *testing.T) {
	w, _, err := runLuaWithHTTP(t, underBoundaryLua+`
		local ok, err = under_boundary(function() golapis.exit("abc") end)
		assert(not ok and tostring(err):find("exit status must be a number", 1, true), tostring(err))
		ok, err = under_boundary(function() golapis.exit(9999) end)
		assert(not ok and tostring(err):find("invalid exit status", 1, true), tostring(err))

		ok, err = under_boundary(function() golapis.thread.wait() end)
		assert(not ok and tostring(err):find("at least one coroutine should be specified", 1, true), tostring(err))

		local finished = golapis.thread.spawn(function() return "done" end)
		local res
		ok, err, res = under_boundary(function() return golapis.thread.wait(finished) end)
		assert(ok and res[1] == true and res[2] == "done", tostring(err))

		golapis.say("ok")
	`)
	if err != nil {
		t.Fatalf("Lua error: %v", err)
	}
	if got := w.Body.String(); got != "ok\n" {
		t.Errorf("Body = %q, want %q", got, "ok\n")
	}
}
