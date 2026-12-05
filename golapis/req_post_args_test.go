package golapis

import (
	"io"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// runLuaWithHTTPBody runs Lua code with a POST request body
func runLuaWithHTTPBody(t *testing.T, body string, code string) (*httptest.ResponseRecorder, error) {
	t.Helper()

	gls := NewGolapisLuaState()
	if gls == nil {
		t.Fatal("Failed to create Lua state")
	}
	defer gls.Close()

	gls.Start()
	defer gls.Stop()

	// Create mock HTTP POST request with body
	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/test", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	// Create GolapisRequest and wrap writer
	req := NewGolapisRequest(r)
	wrappedWriter := req.WrapResponseWriter(w)

	// Send event to Lua state
	resp := make(chan *StateResponse, 1)
	gls.eventChan <- &StateEvent{
		Type:         EventRunString,
		Code:         code,
		OutputWriter: wrappedWriter,
		Request:      req,
		Response:     resp,
	}

	result := <-resp
	gls.Wait()
	req.FlushHeaders(w)

	return w, result.Error
}

func TestGetPostArgsBasic(t *testing.T) {
	w, err := runLuaWithHTTPBody(t, "foo=bar&baz=qux", `
		golapis.req.read_body()
		local args, err = golapis.req.get_post_args()
		if not args then
			error("failed to get post args: " .. tostring(err))
		end
		golapis.say("foo: " .. tostring(args.foo))
		golapis.say("baz: " .. tostring(args.baz))
	`)
	if err != nil {
		t.Fatalf("Lua error: %v", err)
	}

	body := w.Body.String()
	expected := "foo: bar\nbaz: qux\n"
	if body != expected {
		t.Errorf("Unexpected body: %q, want %q", body, expected)
	}
}

func TestGetPostArgsMultipleValues(t *testing.T) {
	w, err := runLuaWithHTTPBody(t, "bar=baz&bar=blah", `
		golapis.req.read_body()
		local args = golapis.req.get_post_args()
		local vals = args.bar
		if type(vals) ~= "table" then
			error("expected table, got " .. type(vals))
		end
		golapis.say("bar: " .. table.concat(vals, ", "))
	`)
	if err != nil {
		t.Fatalf("Lua error: %v", err)
	}

	body := w.Body.String()
	expected := "bar: baz, blah\n"
	if body != expected {
		t.Errorf("Unexpected body: %q, want %q", body, expected)
	}
}

func TestGetPostArgsBooleanArgs(t *testing.T) {
	w, err := runLuaWithHTTPBody(t, "foo&bar", `
		golapis.req.read_body()
		local args = golapis.req.get_post_args()
		golapis.say("foo: " .. tostring(args.foo))
		golapis.say("bar: " .. tostring(args.bar))
		golapis.say("foo type: " .. type(args.foo))
	`)
	if err != nil {
		t.Fatalf("Lua error: %v", err)
	}

	body := w.Body.String()
	expected := "foo: true\nbar: true\nfoo type: boolean\n"
	if body != expected {
		t.Errorf("Unexpected body: %q, want %q", body, expected)
	}
}

func TestGetPostArgsEmptyValues(t *testing.T) {
	w, err := runLuaWithHTTPBody(t, "foo=&bar=", `
		golapis.req.read_body()
		local args = golapis.req.get_post_args()
		-- Empty string values should be empty strings, not booleans
		golapis.say("foo: [" .. tostring(args.foo) .. "]")
		golapis.say("bar: [" .. tostring(args.bar) .. "]")
		golapis.say("foo type: " .. type(args.foo))
	`)
	if err != nil {
		t.Fatalf("Lua error: %v", err)
	}

	body := w.Body.String()
	expected := "foo: []\nbar: []\nfoo type: string\n"
	if body != expected {
		t.Errorf("Unexpected body: %q, want %q", body, expected)
	}
}

func TestGetPostArgsEmptyKeys(t *testing.T) {
	w, err := runLuaWithHTTPBody(t, "=hello&=world", `
		golapis.req.read_body()
		local args = golapis.req.get_post_args()
		-- Empty keys should be discarded
		local count = 0
		for k, v in pairs(args) do
			count = count + 1
			golapis.say(k .. ": " .. tostring(v))
		end
		golapis.say("count: " .. count)
	`)
	if err != nil {
		t.Fatalf("Lua error: %v", err)
	}

	body := w.Body.String()
	expected := "count: 0\n"
	if body != expected {
		t.Errorf("Unexpected body: %q, want %q", body, expected)
	}
}

func TestGetPostArgsUrlDecoding(t *testing.T) {
	// Test from nginx docs: 'a%20b=1%61+2' should yield 'a b: 1a 2'
	w, err := runLuaWithHTTPBody(t, "a%20b=1%61+2", `
		golapis.req.read_body()
		local args = golapis.req.get_post_args()
		for k, v in pairs(args) do
			golapis.say(k .. ": " .. tostring(v))
		end
	`)
	if err != nil {
		t.Fatalf("Lua error: %v", err)
	}

	body := w.Body.String()
	expected := "a b: 1a 2\n"
	if body != expected {
		t.Errorf("Unexpected body: %q, want %q", body, expected)
	}
}

func TestGetPostArgsMaxLimit(t *testing.T) {
	w, err := runLuaWithHTTPBody(t, "a=1&b=2&c=3&d=4&e=5", `
		golapis.req.read_body()
		local args, err = golapis.req.get_post_args(3)
		local count = 0
		for k, v in pairs(args) do
			count = count + 1
		end
		golapis.say("count: " .. count)
		golapis.say("err: " .. tostring(err))
	`)
	if err != nil {
		t.Fatalf("Lua error: %v", err)
	}

	body := w.Body.String()
	// Should have at most 3 args and return "truncated" error
	if body != "count: 3\nerr: truncated\n" {
		t.Errorf("Unexpected body: %q", body)
	}
}

func TestGetPostArgsUnlimited(t *testing.T) {
	w, err := runLuaWithHTTPBody(t, "a=1&b=2&c=3&d=4&e=5", `
		golapis.req.read_body()
		local args, err = golapis.req.get_post_args(0)
		local count = 0
		for k, v in pairs(args) do
			count = count + 1
		end
		golapis.say("count: " .. count)
		golapis.say("err: " .. tostring(err))
	`)
	if err != nil {
		t.Fatalf("Lua error: %v", err)
	}

	body := w.Body.String()
	// Should have all 5 args and no error
	if body != "count: 5\nerr: nil\n" {
		t.Errorf("Unexpected body: %q", body)
	}
}

func TestGetPostArgsBodyNotRead(t *testing.T) {
	w, err := runLuaWithHTTPBody(t, "foo=bar", `
		-- Don't call read_body() first
		local args, err = golapis.req.get_post_args()
		if args == nil then
			golapis.say("args: nil")
		else
			golapis.say("args: table")
		end
		golapis.say("err: " .. tostring(err))
	`)
	if err != nil {
		t.Fatalf("Lua error: %v", err)
	}

	body := w.Body.String()
	expected := "args: nil\nerr: request body not read\n"
	if body != expected {
		t.Errorf("Unexpected body: %q, want %q", body, expected)
	}
}

func TestGetPostArgsEmptyBody(t *testing.T) {
	w, err := runLuaWithHTTPBody(t, "", `
		golapis.req.read_body()
		local args, err = golapis.req.get_post_args()
		if type(args) ~= "table" then
			error("expected table, got " .. type(args))
		end
		local count = 0
		for k, v in pairs(args) do
			count = count + 1
		end
		golapis.say("count: " .. count)
		golapis.say("err: " .. tostring(err))
	`)
	if err != nil {
		t.Fatalf("Lua error: %v", err)
	}

	body := w.Body.String()
	expected := "count: 0\nerr: nil\n"
	if body != expected {
		t.Errorf("Unexpected body: %q, want %q", body, expected)
	}
}

func TestGetPostArgsReadBodyTwice(t *testing.T) {
	w, err := runLuaWithHTTPBody(t, "foo=bar", `
		-- Call read_body() multiple times - should be safe
		golapis.req.read_body()
		golapis.req.read_body()
		local args = golapis.req.get_post_args()
		golapis.say("foo: " .. tostring(args.foo))
	`)
	if err != nil {
		t.Fatalf("Lua error: %v", err)
	}

	body := w.Body.String()
	expected := "foo: bar\n"
	if body != expected {
		t.Errorf("Unexpected body: %q, want %q", body, expected)
	}
}

func TestGetPostArgsNotInHTTPContext(t *testing.T) {
	// When not in HTTP context, should return nil
	gls := NewGolapisLuaState()
	if gls == nil {
		t.Fatal("Failed to create Lua state")
	}
	defer gls.Close()

	gls.Start()
	defer gls.Stop()

	resp := make(chan *StateResponse, 1)
	gls.eventChan <- &StateEvent{
		Type: EventRunString,
		Code: `
			local args = golapis.req.get_post_args()
			if args ~= nil then
				error("expected nil, got " .. type(args))
			end
		`,
		Response: resp,
	}

	result := <-resp
	gls.Wait()

	if result.Error != nil {
		t.Fatalf("Lua error: %v", result.Error)
	}
}

func TestGetBodyDataBasic(t *testing.T) {
	w, err := runLuaWithHTTPBody(t, "hello world", `
		golapis.req.read_body()
		local data = golapis.req.get_body_data()
		golapis.say("body: " .. tostring(data))
	`)
	if err != nil {
		t.Fatalf("Lua error: %v", err)
	}

	body := w.Body.String()
	expected := "body: hello world\n"
	if body != expected {
		t.Errorf("Unexpected body: %q, want %q", body, expected)
	}
}

func TestGetBodyDataMaxBytes(t *testing.T) {
	w, err := runLuaWithHTTPBody(t, "hello world", `
		golapis.req.read_body()
		local data = golapis.req.get_body_data(5)
		golapis.say("body: " .. tostring(data))
	`)
	if err != nil {
		t.Fatalf("Lua error: %v", err)
	}

	body := w.Body.String()
	expected := "body: hello\n"
	if body != expected {
		t.Errorf("Unexpected body: %q, want %q", body, expected)
	}
}

func TestGetBodyDataNotRead(t *testing.T) {
	w, err := runLuaWithHTTPBody(t, "hello world", `
		-- Don't call read_body() first
		local data = golapis.req.get_body_data()
		golapis.say("data: " .. tostring(data))
	`)
	if err != nil {
		t.Fatalf("Lua error: %v", err)
	}

	body := w.Body.String()
	expected := "data: nil\n"
	if body != expected {
		t.Errorf("Unexpected body: %q, want %q", body, expected)
	}
}

func TestGetBodyDataEmptyBody(t *testing.T) {
	w, err := runLuaWithHTTPBody(t, "", `
		golapis.req.read_body()
		local data = golapis.req.get_body_data()
		golapis.say("data: " .. tostring(data))
	`)
	if err != nil {
		t.Fatalf("Lua error: %v", err)
	}

	body := w.Body.String()
	expected := "data: nil\n"
	if body != expected {
		t.Errorf("Unexpected body: %q, want %q", body, expected)
	}
}

// runLuaWithHTTPBodyAndLimit runs Lua code with a POST request body and max body size limit
func runLuaWithHTTPBodyAndLimit(t *testing.T, body string, maxBodySize int64, code string) (*httptest.ResponseRecorder, error) {
	t.Helper()

	gls := NewGolapisLuaState()
	if gls == nil {
		t.Fatal("Failed to create Lua state")
	}
	defer gls.Close()

	gls.Start()
	defer gls.Stop()

	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/test", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	req := NewGolapisRequest(r)
	req.maxBodySize = maxBodySize
	wrappedWriter := req.WrapResponseWriter(w)

	resp := make(chan *StateResponse, 1)
	gls.eventChan <- &StateEvent{
		Type:         EventRunString,
		Code:         code,
		OutputWriter: wrappedWriter,
		Request:      req,
		Response:     resp,
	}

	result := <-resp
	gls.Wait()
	req.FlushHeaders(w)

	return w, result.Error
}

func TestReadBodyWithinLimit(t *testing.T) {
	w, err := runLuaWithHTTPBodyAndLimit(t, "hello world", 1024, `
		local ok, err = golapis.req.read_body()
		if err then
			error("unexpected error: " .. err)
		end
		local data = golapis.req.get_body_data()
		golapis.say("len: " .. #data)
	`)
	if err != nil {
		t.Fatalf("Lua error: %v", err)
	}

	body := w.Body.String()
	expected := "len: 11\n"
	if body != expected {
		t.Errorf("Unexpected body: %q, want %q", body, expected)
	}
}

func TestReadBodyExceedsLimit(t *testing.T) {
	largeBody := strings.Repeat("x", 100)
	w, err := runLuaWithHTTPBodyAndLimit(t, largeBody, 10, `
		local ok, err = golapis.req.read_body()
		if ok ~= nil then
			error("expected nil, got value")
		end
		golapis.say("err: " .. tostring(err))
	`)
	if err != nil {
		t.Fatalf("Lua error: %v", err)
	}

	body := w.Body.String()
	expected := "err: request body too large\n"
	if body != expected {
		t.Errorf("Unexpected body: %q, want %q", body, expected)
	}
}

func TestReadBodyContentLengthRejection(t *testing.T) {
	// Test that Content-Length header is checked before reading
	gls := NewGolapisLuaState()
	if gls == nil {
		t.Fatal("Failed to create Lua state")
	}
	defer gls.Close()

	gls.Start()
	defer gls.Stop()

	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/test", strings.NewReader("small"))
	r.ContentLength = 1000000 // Claim 1MB

	req := NewGolapisRequest(r)
	req.maxBodySize = 10 // Only allow 10 bytes
	wrappedWriter := req.WrapResponseWriter(w)

	resp := make(chan *StateResponse, 1)
	gls.eventChan <- &StateEvent{
		Type: EventRunString,
		Code: `
			local ok, err = golapis.req.read_body()
			golapis.say("err: " .. tostring(err))
		`,
		OutputWriter: wrappedWriter,
		Request:      req,
		Response:     resp,
	}

	result := <-resp
	gls.Wait()

	if result.Error != nil {
		t.Fatalf("Lua error: %v", result.Error)
	}

	body := w.Body.String()
	expected := "err: request body too large\n"
	if body != expected {
		t.Errorf("Unexpected body: %q, want %q", body, expected)
	}
}

func TestReadBodyUnlimited(t *testing.T) {
	largeBody := strings.Repeat("x", 10000)
	w, err := runLuaWithHTTPBodyAndLimit(t, largeBody, 0, `
		local ok, err = golapis.req.read_body()
		if err then
			error("unexpected error: " .. err)
		end
		local data = golapis.req.get_body_data()
		golapis.say("len: " .. #data)
	`)
	if err != nil {
		t.Fatalf("Lua error: %v", err)
	}

	body := w.Body.String()
	expected := "len: 10000\n"
	if body != expected {
		t.Errorf("Unexpected body: %q, want %q", body, expected)
	}
}

func TestDefaultBodyLimit(t *testing.T) {
	expected := int64(1 * 1024 * 1024)
	if DefaultClientMaxBodySize != expected {
		t.Errorf("DefaultClientMaxBodySize = %d, want %d", DefaultClientMaxBodySize, expected)
	}
}

func TestVarRequestBody(t *testing.T) {
	w, err := runLuaWithHTTPBody(t, "hello world", `
		golapis.req.read_body()
		golapis.say("body: " .. tostring(golapis.var.request_body))
	`)
	if err != nil {
		t.Fatalf("Lua error: %v", err)
	}

	body := w.Body.String()
	expected := "body: hello world\n"
	if body != expected {
		t.Errorf("Unexpected body: %q, want %q", body, expected)
	}
}

func TestVarRequestBodyNotRead(t *testing.T) {
	w, err := runLuaWithHTTPBody(t, "hello world", `
		-- Don't call read_body()
		golapis.say("body: " .. tostring(golapis.var.request_body))
	`)
	if err != nil {
		t.Fatalf("Lua error: %v", err)
	}

	body := w.Body.String()
	expected := "body: nil\n"
	if body != expected {
		t.Errorf("Unexpected body: %q, want %q", body, expected)
	}
}

// TestReadBodyDoesNotBlockVM verifies that read_body yields the coroutine
// while the body is read off the event loop: a timer scheduled before the
// read must run while a slow client is still uploading.
func TestReadBodyDoesNotBlockVM(t *testing.T) {
	gls := NewGolapisLuaState()
	if gls == nil {
		t.Fatal("Failed to create Lua state")
	}
	defer gls.Close()

	gls.Start()
	defer gls.Stop()

	// Simulate a slow client: the body arrives 300ms after the read starts.
	pr, pw := io.Pipe()
	go func() {
		time.Sleep(300 * time.Millisecond)
		pw.Write([]byte("hello"))
		pw.Close()
	}()

	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/test", pr)

	req := NewGolapisRequest(r)
	wrappedWriter := req.WrapResponseWriter(w)

	code := `
		timer_fired = false
		golapis.timer.at(0.1, function() timer_fired = true end)

		local ok, err = golapis.req.read_body()
		if err then
			error("unexpected error: " .. err)
		end
		golapis.say("body: ", golapis.req.get_body_data())
		golapis.say("timer fired: ", tostring(timer_fired))
	`

	resp := make(chan *StateResponse, 1)
	gls.eventChan <- &StateEvent{
		Type:         EventRunString,
		Code:         code,
		OutputWriter: wrappedWriter,
		Request:      req,
		Response:     resp,
	}

	result := <-resp
	gls.Wait()
	req.FlushHeaders(w)

	if result.Error != nil {
		t.Fatalf("Lua error: %v", result.Error)
	}

	body := w.Body.String()
	if !strings.Contains(body, "body: hello") {
		t.Errorf("expected body to be read, got: %q", body)
	}
	if !strings.Contains(body, "timer fired: true") {
		t.Errorf("expected timer to fire during blocked read_body, got: %q", body)
	}
}

// A yield under a C-call boundary (here a string.gsub callback) can't be
// unwound through the Go frame that issued it, so it must surface as a Lua
// error before any state is set, leaving a later read_body able to succeed.
func TestYieldingBindingsRaiseAcrossCCallBoundary(t *testing.T) {
	w, err := runLuaWithHTTPBody(t, "hello", `
		local function across_boundary(fn)
			local ok, err = pcall(string.gsub, "a", "a", fn)
			assert(not ok, "expected an error")
			assert(tostring(err):find("attempt to yield across C-call boundary", 1, true), tostring(err))
		end

		across_boundary(function() golapis.req.read_body() end)
		across_boundary(function() golapis.http.request("http://127.0.0.1:1/") end)
		across_boundary(function() golapis.socket.tcp():connect("127.0.0.1", 1) end)
		across_boundary(function() golapis.socket.udp():setpeername("localhost", 1) end)

		assert(golapis.req.get_body_data() == nil)
		golapis.req.read_body()
		golapis.say(golapis.req.get_body_data())
	`)
	if err != nil {
		t.Fatalf("Lua error: %v", err)
	}
	if body := w.Body.String(); body != "hello\n" {
		t.Errorf("Unexpected body: %q, want %q", body, "hello\n")
	}
}

// runLuaWithSlowBody runs code against a request whose body arrives 100ms
// after the request starts, so a read_body call has to park.
func runLuaWithSlowBody(t *testing.T, body string, maxBodySize int64, code string) (string, error) {
	t.Helper()

	gls := NewGolapisLuaState()
	if gls == nil {
		t.Fatal("Failed to create Lua state")
	}
	defer gls.Close()

	gls.Start()
	defer gls.Stop()

	pr, pw := io.Pipe()
	go func() {
		time.Sleep(100 * time.Millisecond)
		pw.Write([]byte(body))
		pw.Close()
	}()

	w := httptest.NewRecorder()
	req := NewGolapisRequest(httptest.NewRequest("POST", "/test", pr))
	req.maxBodySize = maxBodySize

	resp := make(chan *StateResponse, 1)
	gls.eventChan <- &StateEvent{
		Type:         EventRunString,
		Code:         code,
		OutputWriter: req.WrapResponseWriter(w),
		Request:      req,
		Response:     resp,
	}

	result := <-resp
	gls.Wait()
	req.FlushHeaders(w)
	return w.Body.String(), result.Error
}

// A read_body call made while another coroutine's read is still in flight
// must wait for that read, not report success with no body.
func TestReadBodyConcurrentCallers(t *testing.T) {
	out, err := runLuaWithSlowBody(t, "hello", 0, `
		local function read()
			local ok, err = golapis.req.read_body()
			return tostring(golapis.req.get_body_data()), tostring(err)
		end
		local a = golapis.thread.spawn(read)
		local b = golapis.thread.spawn(read)
		golapis.say("main: ", read())
		golapis.say("a: ", select(2, golapis.thread.wait(a)))
		golapis.say("b: ", select(2, golapis.thread.wait(b)))
		golapis.say("again: ", read())
	`)
	if err != nil {
		t.Fatalf("Lua error: %v", err)
	}
	want := "main: hellonil\na: hellonil\nb: hellonil\nagain: hellonil\n"
	if out != want {
		t.Errorf("output = %q, want %q", out, want)
	}
}

func TestReadBodyConcurrentCallersShareError(t *testing.T) {
	out, err := runLuaWithSlowBody(t, "too long for the limit", 4, `
		local function read()
			local ok, err = golapis.req.read_body()
			return tostring(ok) .. " " .. tostring(err)
		end
		local a = golapis.thread.spawn(read)
		golapis.say("main: ", read())
		golapis.say("a: ", select(2, golapis.thread.wait(a)))
		golapis.say("again: ", read())
	`)
	if err != nil {
		t.Fatalf("Lua error: %v", err)
	}
	msg := "nil " + ErrBodyTooLarge.Error()
	want := "main: " + msg + "\na: " + msg + "\nagain: " + msg + "\n"
	if out != want {
		t.Errorf("output = %q, want %q", out, want)
	}
}

// The reader being killed mid-read must not strand the callers waiting on it.
func TestReadBodyWaiterSurvivesKilledReader(t *testing.T) {
	out, err := runLuaWithSlowBody(t, "hello", 0, `
		local reader = golapis.thread.spawn(function() golapis.req.read_body() end)
		local waiter = golapis.thread.spawn(function()
			golapis.req.read_body()
			return golapis.req.get_body_data()
		end)
		assert(golapis.thread.kill(reader))
		golapis.say("waiter: ", select(2, golapis.thread.wait(waiter)))
		golapis.req.read_body()
		golapis.say("main: ", golapis.req.get_body_data())
	`)
	if err != nil {
		t.Fatalf("Lua error: %v", err)
	}
	want := "waiter: hello\nmain: hello\n"
	if out != want {
		t.Errorf("output = %q, want %q", out, want)
	}
}

// While a read is in flight the body is neither available nor free for a
// raw socket to take over.
func TestReadBodyInFlightIsNotYetRead(t *testing.T) {
	out, err := runLuaWithSlowBody(t, "a=1", 0, `
		local reader = golapis.thread.spawn(function() golapis.req.read_body() end)
		golapis.say("args: ", select(2, golapis.req.get_post_args()))
		golapis.say("data: ", tostring(golapis.req.get_body_data()))
		golapis.say("socket: ", select(2, golapis.req.socket(true)))
		golapis.thread.wait(reader)
		golapis.say("after: ", golapis.req.get_post_args().a)
	`)
	if err != nil {
		t.Fatalf("Lua error: %v", err)
	}
	want := "args: request body not read\ndata: nil\nsocket: request body is being read\nafter: 1\n"
	if out != want {
		t.Errorf("output = %q, want %q", out, want)
	}
}
