package golapis

import "testing"

// Each binding that parks must refuse a call made under a C-call boundary
// with a catchable error, and work again from a context that can yield.

const acrossBoundaryLua = `
	local function across_boundary(fn)
		local ok, err = pcall(string.gsub, "a", "a", fn)
		assert(not ok, "expected an error")
		assert(tostring(err):find("attempt to yield across C-call boundary", 1, true), tostring(err))
	end
`

func TestYieldRefusalTCP(t *testing.T) {
	serverAddr, cleanup := startTCPEchoServer(t)
	defer cleanup()

	output, err := runTCPTest(t, acrossBoundaryLua+`
		local unix = golapis.socket.tcp()
		across_boundary(function() unix:connect("unix:/nonexistent/golapis-test.sock") end)
		local ok, err = unix:connect("unix:/nonexistent/golapis-test.sock")
		assert(not ok and err, "expected a dial error")

		local sock = golapis.socket.tcp()
		sock:settimeout(1000)
		assert(sock:connect("`+serverAddr.IP.String()+`", `+itoa(serverAddr.Port)+`))
		assert(sock:send("hello"))
		across_boundary(function() sock:receiveany(10) end)
		golapis.say(assert(sock:receiveany(10)))
	`)
	if err != nil {
		t.Fatalf("Lua error: %v", err)
	}
	if output != "hello\n" {
		t.Errorf("output = %q, want %q", output, "hello\n")
	}
}

func TestYieldRefusalUDP(t *testing.T) {
	serverAddr, cleanup := startUDPEchoServer(t)
	defer cleanup()

	output, err := runUDPTest(t, acrossBoundaryLua+`
		local sock = golapis.socket.udp()
		sock:settimeout(1000)
		assert(sock:setpeername("`+serverAddr.IP.String()+`", `+itoa(serverAddr.Port)+`))
		assert(sock:send("hello"))
		across_boundary(function() sock:receive() end)
		golapis.say(assert(sock:receive()))
	`)
	if err != nil {
		t.Fatalf("Lua error: %v", err)
	}
	if output != "hello\n" {
		t.Errorf("output = %q, want %q", output, "hello\n")
	}
}

func TestYieldRefusalSSLHandshake(t *testing.T) {
	_, host, port, _ := tlsTestServer(t, nil)
	gls := newTLSState(t)
	out, err := runTLS(t, gls, host, port, acrossBoundaryLua+`
		local s = connected()
		across_boundary(function() s:sslhandshake() end)
		local sess, err = s:sslhandshake()
		say(type(sess), err)
		s:close()
	`)
	if err != nil {
		t.Fatalf("Lua error: %v", err)
	}
	if out != "table nil\n" {
		t.Errorf("output = %q, want %q", out, "table nil\n")
	}
}

func TestYieldRefusalHTTPRequest(t *testing.T) {
	w, _, err := runLuaWithHTTP(t, acrossBoundaryLua+`
		across_boundary(function() golapis.http._request({ url = "http://127.0.0.1:1/" }) end)
		local body, err = golapis.http._request({ url = "http://127.0.0.1:1/" })
		assert(body == nil and err, "expected a connection error")
		golapis.say("ok")
	`)
	if err != nil {
		t.Fatalf("Lua error: %v", err)
	}
	if got := w.Body.String(); got != "ok\n" {
		t.Errorf("Body = %q, want %q", got, "ok\n")
	}
}

func TestYieldRefusalLocationCapture(t *testing.T) {
	w, err := runLuaEntryPointHTTP(t, "/test", acrossBoundaryLua+`
		if golapis.var.request_uri == "/inner" then
			golapis.print("inner")
			return
		end
		across_boundary(function() golapis.location.capture("/inner") end)
		local res = golapis.location.capture("/inner")
		golapis.print(res.status, " ", res.body)
	`)
	if err != nil {
		t.Fatalf("Lua error: %v", err)
	}
	if got := w.Body.String(); got != "200 inner" {
		t.Errorf("Body = %q, want %q", got, "200 inner")
	}
}
