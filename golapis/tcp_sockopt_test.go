package golapis

import (
	"io"
	"net"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func runSockoptTest(t *testing.T, body string) string {
	t.Helper()
	addr, cleanup := startTCPEchoServer(t)
	defer cleanup()

	out, err := runTCPTest(t, `
		local function connected()
			local s = golapis.socket.tcp()
			assert(s:connect("`+addr.IP.String()+`", `+itoa(addr.Port)+`))
			return s
		end
	`+body)
	if err != nil {
		t.Fatalf("Lua error: %v", err)
	}
	return out
}

func TestTCPSetoptionToggles(t *testing.T) {
	for _, name := range []string{"keepalive", "reuseaddr", "tcp-nodelay"} {
		t.Run(name, func(t *testing.T) {
			out := runSockoptTest(t, `
				local s = connected()
				local out = {}
				for _, v in ipairs{1, 0, true, false, 10, 0} do
					assert(s:setoption("`+name+`", v) == true)
					out[#out + 1] = assert(s:getoption("`+name+`"))
				end
				golapis.say(table.concat(out, ","))
			`)
			if out != "1,0,1,0,1,0\n" {
				t.Errorf("got %q", out)
			}
		})
	}
}

func TestTCPSetoptionBufferSizes(t *testing.T) {
	// The kernel may round or double the size it is given
	out := runSockoptTest(t, `
		local s = connected()
		for _, name in ipairs{"sndbuf", "rcvbuf"} do
			assert(s:setoption(name, 8192))
			golapis.say(name, ": ", assert(s:getoption(name)) >= 8192)
		end
	`)
	if out != "sndbuf: true\nrcvbuf: true\n" {
		t.Errorf("got %q", out)
	}
}

func TestTCPSetoptionKeepaliveTunables(t *testing.T) {
	if _, ok := socketOptions["keepintvl"]; !ok {
		t.Skip("keepalive tunables not available on this platform")
	}
	out := runSockoptTest(t, `
		local s = connected()
		assert(s:setoption("keepintvl", 7))
		assert(s:setoption("keepcnt", 4))
		golapis.say(s:getoption("keepintvl"), ",", s:getoption("keepcnt"))
	`)
	if out != "7,4\n" {
		t.Errorf("got %q", out)
	}
}

func TestTCPSetoptionArgumentErrors(t *testing.T) {
	out := runSockoptTest(t, `
		local s = connected()
		golapis.say(s:setoption())
		golapis.say(s:setoption("sndbuf"))
		golapis.say(s:getoption())
		golapis.say(s:setoption("abc", 123))
		golapis.say(s:getoption("abc"))
		golapis.say(s:setoption("ip-transparent", true))
		golapis.say(pcall(s.setoption, s, "sndbuf", "big"))
		golapis.say(pcall(s.setoption, s, "sndbuf", 2^32))
		golapis.say(pcall(s.setoption, s, "sndbuf", 0/0))
		golapis.say(s:setoption("sndbuf\0junk", 4096))
	`)
	want := `nilmissing the "option" argument
nilmissing the "value" argument
nilmissing the "option" argument
nilunsupported option abc
nilunsupported option abc
nilunsupported option ip-transparent
falsebad argument #2 to 'setoption' (number or boolean expected)
falsebad argument #2 to 'setoption' (value out of range)
falsebad argument #2 to 'setoption' (value out of range)
nilunsupported option sndbuf` + "\x00" + `junk
`
	if out != want {
		t.Errorf("got %q", out)
	}
}

func TestTCPSetoptionSocketStates(t *testing.T) {
	out := runSockoptTest(t, `
		local fresh = golapis.socket.tcp()
		golapis.say(pcall(fresh.setoption, fresh, "sndbuf", 4000))
		golapis.say(pcall(fresh.getoption, fresh))
		-- setoption checks its arguments before it looks at the socket
		golapis.say(fresh:setoption())

		local s = connected()
		s:close()
		golapis.say(s:setoption("sndbuf", 4000))
		golapis.say(s:getoption("sndbuf"))
		golapis.say(s:getoption("abc"))

		local failed = golapis.socket.tcp()
		assert(not failed:connect("127.0.0.1", 1))
		golapis.say(failed:getoption("sndbuf"))
	`)
	want := `falsesocket is never created nor connected
falsesocket is never created nor connected
nilmissing the "option" argument
nilclosed
nilclosed
nilunsupported option abc
nilclosed
`
	if out != want {
		t.Errorf("got %q", out)
	}
}

func TestTCPSetoptionSurvivesPool(t *testing.T) {
	out := runSockoptTest(t, `
		local s = connected()
		assert(s:setoption("keepalive", false))
		assert(s:setkeepalive())
		local s2 = connected()
		golapis.say(s2:getreusedtimes(), ",", s2:getoption("keepalive"))
	`)
	if out != "1,0\n" {
		t.Errorf("got %q", out)
	}
}

func TestTCPSetoptionUnixSocket(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix sockets not supported on windows")
	}
	sockPath := filepath.Join(t.TempDir(), "opt.sock")
	listener, err := net.Listen("unix", sockPath)
	if err != nil {
		t.Fatalf("listen unix: %v", err)
	}
	defer listener.Close()
	go func() {
		for {
			c, err := listener.Accept()
			if err != nil {
				return
			}
			go func() { defer c.Close(); io.Copy(io.Discard, c) }()
		}
	}()

	out, err := runTCPTest(t, `
		local s = golapis.socket.tcp()
		assert(s:connect("unix:`+sockPath+`"))
		assert(s:setoption("keepalive", true))
		golapis.say(s:getoption("keepalive"))
		local ok, err = s:setoption("tcp-nodelay", true)
		golapis.say(ok, " ", type(err))
	`)
	if err != nil {
		t.Fatalf("Lua error: %v", err)
	}
	if out != "1\nnil string\n" {
		t.Errorf("got %q", out)
	}
}

func TestTCPSetoptionTLSSocket(t *testing.T) {
	_, host, port, _ := tlsTestServer(t, nil)
	out, err := runTLS(t, newTLSState(t), host, port, `
		local s = connected()
		assert(s:sslhandshake())
		assert(s:setoption("keepalive", false))
		say(s:getoption("keepalive"))
	`)
	if err != nil {
		t.Fatalf("Lua error: %v", err)
	}
	if strings.TrimSpace(out) != "0" {
		t.Errorf("got %q", out)
	}
}

func TestReqSocketSetoption(t *testing.T) {
	_, server := startRawSocketServer(t, `
		golapis.status = 101
		assert(golapis.send_headers())
		local sock = assert(golapis.req.socket(true))
		assert(sock:setoption("tcp-nodelay", false))
		sock:send("nodelay:" .. sock:getoption("tcp-nodelay") .. "\n")
	`)

	_, reader, _ := dialRaw(t, server, "")
	if line, _ := reader.ReadString('\n'); line != "nodelay:0\n" {
		t.Errorf("line = %q", line)
	}
}
