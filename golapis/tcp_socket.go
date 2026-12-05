package golapis

/*
#include "lua_helpers.h"
*/
import "C"
import (
	"bytes"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"
	"unsafe"
)

// =============================================================================
// TCP Socket Implementation
// =============================================================================

// TCPSocket represents a TCP cosocket compatible with ngx.socket.tcp
type TCPSocket struct {
	conn            net.Conn      // *net.TCPConn or *net.UnixConn
	connectTimeout  time.Duration // per-socket connect timeout (0 = no timeout)
	readTimeout     time.Duration // per-socket read timeout (0 = no timeout)
	writeTimeout    time.Duration // per-socket write timeout (0 = no timeout)
	connected       bool          // true after successful connect
	closed          bool          // true after close() called
	isUnix          bool          // true for unix:/ domain sockets
	isRequestSocket bool          // true for the downstream connection from req.socket(true)
	gen             uint64        // increments to invalidate in-flight async operations
	ownerThread     *LuaThread    // thread context that created this socket (for request affinity)

	// TCP-specific: internal read buffer for exact byte reads
	readBuf    []byte
	readBufPos int

	// The receiveuntil reader currently withholding partial-pattern-match
	// bytes from the stream (nil if none). When a different read operation
	// runs, those bytes are restored to the front of readBuf first; see
	// restorePendingPattern.
	activeUntilReader *tcpUntilReader

	// Connection pooling tracking
	reusedTimes int    // number of times retrieved from pool
	poolKey     string // pool key set at connect time; used by setkeepalive
	poolSize    int    // optional opts.pool_size override (0 = use setkeepalive arg)
	host        string // saved for default key construction
	port        int    // 0 for unix sockets
	unixPath    string // empty for TCP

	// Busy state tracking (OpenResty-style)
	connecting bool
	reading    bool
	writing    bool
}

// TCP socket registry - maps socket ID to Go object
var (
	tcpSocketMap     = make(map[uint64]*TCPSocket)
	tcpSocketMu      sync.Mutex
	tcpSocketIDSeq   uint64
	cStrTCPMetatable = C.CString("golapis.socket.tcp") // allocated once, never freed
)

func registerTCPSocket(sock *TCPSocket) uint64 {
	tcpSocketMu.Lock()
	defer tcpSocketMu.Unlock()
	tcpSocketIDSeq++
	tcpSocketMap[tcpSocketIDSeq] = sock
	return tcpSocketIDSeq
}

func getTCPSocketByID(id uint64) *TCPSocket {
	tcpSocketMu.Lock()
	defer tcpSocketMu.Unlock()
	return tcpSocketMap[id]
}

func unregisterTCPSocket(id uint64) {
	tcpSocketMu.Lock()
	defer tcpSocketMu.Unlock()
	delete(tcpSocketMap, id)
}

// pushTCPSocketUserdata pushes a userdata holding the socket ID with the TCP
// socket metatable applied
func pushTCPSocketUserdata(L *C.lua_State, id uint64) {
	ptr := C.lua_newuserdata(L, C.size_t(unsafe.Sizeof(uint64(0))))
	*(*uint64)(ptr) = id
	C.luaL_getmetatable_wrapper(L, cStrTCPMetatable)
	C.lua_setmetatable(L, -2)
}

// getTCPSocketFromUserdata extracts the TCPSocket from Lua userdata at stack index
func getTCPSocketFromUserdata(L *C.lua_State, idx C.int) (*TCPSocket, uint64) {
	if !hasMetatable(L, idx, cStrTCPMetatable) {
		return nil, 0
	}
	ptr := C.lua_touserdata_wrapper(L, idx)
	if ptr == nil {
		return nil, 0
	}
	id := *(*uint64)(ptr)
	return getTCPSocketByID(id), id
}

// checkTCPSocketAffinity verifies the socket belongs to the current thread context.
// Returns true if affinity check passes.
// Returns false and pushes (nil, "bad request") to Lua stack if it fails.
func checkTCPSocketAffinity(L *C.lua_State, sock *TCPSocket, sockID uint64) bool {
	currentThread := getLuaThreadFromRegistry(L)
	if sock.ownerThread != currentThread {
		if debugEnabled {
			debugLog("tcp: id=%d affinity check failed: owner=%p current=%p (co=%p)", sockID, sock.ownerThread, currentThread, L)
		}
		C.lua_pushnil(L)
		pushGoString(L, "bad request")
		return false
	}
	return true
}

func checkTCPSocketBusy(L *C.lua_State, sock *TCPSocket, checkConnect, checkRead, checkWrite bool) bool {
	if checkConnect && sock.connecting {
		C.lua_pushnil(L)
		pushGoString(L, "socket busy connecting")
		return false
	}
	if checkRead && sock.reading {
		C.lua_pushnil(L)
		pushGoString(L, "socket busy reading")
		return false
	}
	if checkWrite && sock.writing {
		C.lua_pushnil(L)
		pushGoString(L, "socket busy writing")
		return false
	}
	return true
}

// closeOnError tears down the connection after a fatal (non-timeout) send or
// receive error, matching OpenResty's auto-close semantics: timeout errors
// leave the connection open, every other error puts the socket in the
// "closed" state (subsequent operations return nil, "closed") so the dead
// connection can't be pooled via setkeepalive. Must run on the event-loop
// goroutine (i.e. from an OnResume callback).
// cancelPendingIO abandons an in-flight operation by closing the socket; the
// operation's goroutine then fails and its (stale) completion is discarded.
// A pending connect has no conn yet; its result is dropped on arrival.
func (sock *TCPSocket) cancelPendingIO() {
	sock.closeOnError()
}

func (sock *TCPSocket) closeOnError() {
	if sock.closed || sock.conn == nil {
		return
	}
	sock.conn.Close()
	sock.conn = nil
	sock.closed = true
	sock.connected = false
	sock.readBuf = nil
	sock.readBufPos = 0
	sock.activeUntilReader = nil
	sock.connecting = false
	sock.reading = false
	sock.writing = false
	sock.gen++
}

func consumeLineFromBuffer(sock *TCPSocket) (string, bool) {
	// OpenResty line-mode semantics: stop at LF, strip any CR bytes in the line.
	if sock.readBufPos >= len(sock.readBuf) {
		sock.readBuf = nil
		sock.readBufPos = 0
		return "", false
	}

	data := sock.readBuf[sock.readBufPos:]
	lfIndex := bytes.IndexByte(data, '\n')
	if lfIndex == -1 {
		return "", false
	}

	line := data[:lfIndex]
	sock.readBufPos += lfIndex + 1
	if sock.readBufPos >= len(sock.readBuf) {
		sock.readBuf = nil
		sock.readBufPos = 0
	}

	if bytes.IndexByte(line, '\r') == -1 {
		return string(line), true
	}

	filtered := make([]byte, 0, len(line))
	for _, b := range line {
		if b != '\r' {
			filtered = append(filtered, b)
		}
	}
	return string(filtered), true
}

// =============================================================================
// Exported Functions (called from C wrappers)
// =============================================================================

//export golapis_socket_tcp_new
func golapis_socket_tcp_new(L *C.lua_State) C.int {
	thread := getLuaThreadFromRegistry(L)
	sock := &TCPSocket{
		connectTimeout: defaultSocketTimeout,
		readTimeout:    defaultSocketTimeout,
		writeTimeout:   defaultSocketTimeout,
		ownerThread:    thread,
	}
	id := registerTCPSocket(sock)
	pushTCPSocketUserdata(L, id)

	if debugEnabled {
		debugLog("tcp.new: id=%d co=%p", id, L)
	}
	return 1
}

//export golapis_tcp_settimeout
func golapis_tcp_settimeout(L *C.lua_State) C.int {
	sock, sockID := getTCPSocketFromUserdata(L, 1)
	if sock == nil {
		return 0
	}
	if !checkTCPSocketAffinity(L, sock, sockID) {
		return 2
	}

	n := int(C.lua_gettop(L))
	if n != 2 {
		pushGoString(L, fmt.Sprintf("golapis.socket settimeout: expecting 2 arguments (including the object) but seen %d", n))
		return -1
	}

	// Per OpenResty semantics, zero restores the default timeout and a
	// negative value raises a Lua error
	ms := float64(C.lua_tonumber(L, 2))
	if ms < 0 {
		pushGoString(L, "bad timeout value")
		return -1
	}
	timeout := defaultSocketTimeout
	if ms > 0 {
		timeout = time.Duration(ms) * time.Millisecond
	}
	sock.connectTimeout = timeout
	sock.readTimeout = timeout
	sock.writeTimeout = timeout
	return 0 // settimeout returns nothing per OpenResty spec
}

//export golapis_tcp_settimeouts
func golapis_tcp_settimeouts(L *C.lua_State) C.int {
	sock, sockID := getTCPSocketFromUserdata(L, 1)
	if sock == nil {
		return 0
	}
	if !checkTCPSocketAffinity(L, sock, sockID) {
		return 2
	}

	n := int(C.lua_gettop(L))
	if n != 4 {
		pushGoString(L, fmt.Sprintf("golapis.socket settimeouts: expecting 4 arguments (including the object) but seen %d", n))
		return -1
	}

	// Per OpenResty semantics, zero restores the default timeout and a
	// negative value raises a Lua error
	connectMs := float64(C.lua_tonumber(L, 2))
	sendMs := float64(C.lua_tonumber(L, 3))
	readMs := float64(C.lua_tonumber(L, 4))
	if connectMs < 0 || sendMs < 0 || readMs < 0 {
		pushGoString(L, "bad timeout value")
		return -1
	}

	msToTimeout := func(ms float64) time.Duration {
		if ms > 0 {
			return time.Duration(ms) * time.Millisecond
		}
		return defaultSocketTimeout
	}

	sock.connectTimeout = msToTimeout(connectMs)
	sock.writeTimeout = msToTimeout(sendMs)
	sock.readTimeout = msToTimeout(readMs)
	return 0
}

// dropConn closes the connection a socket is being pointed away from
func (sock *TCPSocket) dropConn() {
	if sock.connected && sock.conn != nil {
		sock.conn.Close()
		sock.conn = nil
		sock.connected = false
		sock.isUnix = false
		sock.readBuf = nil
		sock.readBufPos = 0
		sock.activeUntilReader = nil
		sock.gen++
	}
}

//export golapis_tcp_connect
func golapis_tcp_connect(L *C.lua_State, yieldable C.int) C.int {
	sock, sockID := getTCPSocketFromUserdata(L, 1)
	if sock == nil {
		C.lua_pushnil(L)
		pushGoString(L, "invalid socket")
		return 2
	}
	if !checkTCPSocketAffinity(L, sock, sockID) {
		return 2
	}

	if sock.closed {
		C.lua_pushnil(L)
		pushGoString(L, "closed")
		return 2
	}

	if !checkTCPSocketBusy(L, sock, true, true, true) {
		return 2
	}

	if sock.isRequestSocket {
		C.lua_pushnil(L)
		pushGoString(L, "attempt to connect a request socket")
		return 2
	}

	thread := getLuaThreadFromRegistry(L)
	if thread == nil {
		C.lua_pushnil(L)
		pushGoString(L, "connect: could not find thread context")
		return 2
	}
	issuingCo := thread.curCo // captured now; goroutines below must not read thread state

	if C.lua_gettop(L) < 2 || C.lua_isstring(L, 2) == 0 {
		C.lua_pushnil(L)
		pushGoString(L, "connect requires host argument")
		return 2
	}

	arg1 := C.GoString(C.lua_tostring_wrapper(L, 2))
	isUnix := strings.HasPrefix(arg1, "unix:")

	// Parse opts table (3rd arg for unix, 4th for TCP).
	optsIdx := C.int(0)
	if isUnix {
		if C.lua_gettop(L) >= 3 && C.lua_istable_wrapper(L, 3) != 0 {
			optsIdx = 3
		}
	} else {
		if C.lua_gettop(L) >= 4 && C.lua_istable_wrapper(L, 4) != 0 {
			optsIdx = 4
		}
	}
	var customPool string
	customPoolSize := 0
	if optsIdx != 0 {
		opts := optTable{L: L, idx: optsIdx}
		customPool = opts.str("pool")
		customPoolSize = opts.intDefault("pool_size", 0)
		if opts.failed {
			return C.GOLAPIS_RETHROW
		}
	}

	// Unix domain socket: "unix:/path"
	if isUnix {
		path := arg1[5:]
		timeout := sock.connectTimeout

		poolKey := customPool
		if poolKey == "" {
			poolKey = "unix:" + path
		}
		// Run only once the call can no longer be refused, so a connect that
		// raises or returns an argument error leaves the socket on the
		// connection it had
		retarget := func() {
			sock.dropConn()
			sock.poolKey = poolKey
			sock.poolSize = customPoolSize
			sock.host = ""
			sock.port = 0
			sock.unixPath = path
		}

		// Try pool first — synchronous fast path on hit.
		if entry, ok := tryTakeFromPool(thread.state, poolKey); ok {
			retarget()
			sock.conn = entry.conn
			sock.connected = true
			sock.isUnix = true
			sock.reusedTimes = entry.reused + 1
			entry.conn.SetReadDeadline(time.Time{})
			if debugEnabled {
				debugLog("tcp.connect: id=%d unix=%s reused=%d", sockID, path, sock.reusedTimes)
			}
			C.lua_pushinteger(L, 1)
			return 1
		}

		if debugEnabled {
			debugLog("tcp.connect: id=%d unix=%s timeout=%v", sockID, path, timeout)
		}
		if !checkYieldable(L, yieldable) {
			return C.GOLAPIS_RAISE
		}
		retarget()
		gen := sock.gen
		sock.connecting = true
		issuingCo.pendingIO = sock
		go func() {
			var conn net.Conn
			var err error

			if timeout > 0 {
				conn, err = net.DialTimeout("unix", path, timeout)
			} else {
				conn, err = net.Dial("unix", path)
			}

			if err != nil {
				if debugEnabled {
					debugLog("tcp.connect: id=%d unix=%s error=%s", sockID, path, normalizeNetError(err))
				}
				thread.state.eventChan <- &StateEvent{
					Type:         EventResumeThread,
					Thread:       thread,
					Co:           issuingCo,
					ResumeValues: []interface{}{nil, normalizeNetError(err)},
					OnResume: func(event *StateEvent) {
						sock.connecting = false
					},
				}
				return
			}

			if debugEnabled {
				debugLog("tcp.connect: id=%d unix=%s connected", sockID, path)
			}
			thread.state.eventChan <- &StateEvent{
				Type:         EventResumeThread,
				Thread:       thread,
				Co:           issuingCo,
				ResumeValues: []interface{}{1},
				OnResume: func(event *StateEvent) {
					sock.connecting = false
					if event.Stale || sock.closed || sock.gen != gen {
						if conn != nil {
							conn.Close()
						}
						event.ResumeValues = []interface{}{nil, "closed"}
						return
					}
					sock.conn = conn
					sock.connected = true
					sock.isUnix = true
					sock.reusedTimes = 0
				},
			}
		}()

		return C.GOLAPIS_PARK
	}

	// TCP socket - requires port
	if C.lua_gettop(L) < 3 || C.lua_isnumber(L, 3) == 0 {
		C.lua_pushnil(L)
		pushGoString(L, "connect requires port argument")
		return 2
	}

	portNum := float64(C.lua_tonumber(L, 3))
	if portNum != float64(int(portNum)) || portNum < 1 || portNum > 65535 {
		C.lua_pushnil(L)
		pushGoString(L, "invalid port")
		return 2
	}

	port := int(portNum)
	host := arg1
	timeout := sock.connectTimeout
	addr := net.JoinHostPort(host, strconv.Itoa(port))

	poolKey := customPool
	if poolKey == "" {
		poolKey = host + ":" + strconv.Itoa(port)
	}
	retarget := func() {
		sock.dropConn()
		sock.poolKey = poolKey
		sock.poolSize = customPoolSize
		sock.host = host
		sock.port = port
		sock.unixPath = ""
	}

	// Try pool first — synchronous fast path on hit.
	if entry, ok := tryTakeFromPool(thread.state, poolKey); ok {
		retarget()
		sock.conn = entry.conn
		sock.connected = true
		sock.isUnix = false
		sock.reusedTimes = entry.reused + 1
		entry.conn.SetReadDeadline(time.Time{})
		if debugEnabled {
			debugLog("tcp.connect: id=%d addr=%s reused=%d", sockID, addr, sock.reusedTimes)
		}
		C.lua_pushinteger(L, 1)
		return 1
	}

	if debugEnabled {
		debugLog("tcp.connect: id=%d addr=%s timeout=%v", sockID, addr, timeout)
	}
	if !checkYieldable(L, yieldable) {
		return C.GOLAPIS_RAISE
	}
	retarget()
	gen := sock.gen
	sock.connecting = true
	issuingCo.pendingIO = sock
	go func() {
		var conn net.Conn
		var err error

		dialer := &net.Dialer{}
		if timeout > 0 {
			dialer.Timeout = timeout
		}

		conn, err = dialer.Dial("tcp", addr)

		if err != nil {
			if debugEnabled {
				debugLog("tcp.connect: id=%d addr=%s error=%s", sockID, addr, normalizeNetError(err))
			}
			thread.state.eventChan <- &StateEvent{
				Type:         EventResumeThread,
				Thread:       thread,
				Co:           issuingCo,
				ResumeValues: []interface{}{nil, normalizeNetError(err)},
				OnResume: func(event *StateEvent) {
					sock.connecting = false
				},
			}
			return
		}

		if debugEnabled {
			debugLog("tcp.connect: id=%d addr=%s connected", sockID, addr)
		}
		thread.state.eventChan <- &StateEvent{
			Type:         EventResumeThread,
			Thread:       thread,
			Co:           issuingCo,
			ResumeValues: []interface{}{1},
			OnResume: func(event *StateEvent) {
				sock.connecting = false
				if event.Stale || sock.closed || sock.gen != gen {
					conn.Close()
					event.ResumeValues = []interface{}{nil, "closed"}
					return
				}
				sock.conn = conn
				sock.connected = true
				sock.reusedTimes = 0
			},
		}
	}()

	return C.GOLAPIS_PARK
}

//export golapis_tcp_send
func golapis_tcp_send(L *C.lua_State, yieldable C.int) C.int {
	sock, sockID := getTCPSocketFromUserdata(L, 1)
	if sock == nil {
		C.lua_pushnil(L)
		pushGoString(L, "invalid socket")
		return 2
	}
	if !checkTCPSocketAffinity(L, sock, sockID) {
		return 2
	}

	if sock.closed {
		C.lua_pushnil(L)
		pushGoString(L, "closed")
		return 2
	}

	if !sock.connected {
		C.lua_pushnil(L)
		pushGoString(L, "not connected")
		return 2
	}

	if !checkTCPSocketBusy(L, sock, true, false, true) {
		return 2
	}

	thread := getLuaThreadFromRegistry(L)
	if thread == nil {
		C.lua_pushnil(L)
		pushGoString(L, "send: could not find thread context")
		return 2
	}
	issuingCo := thread.curCo // captured now; goroutines below must not read thread state

	if C.lua_gettop(L) < 2 {
		C.lua_pushnil(L)
		pushGoString(L, "send requires data argument")
		return 2
	}

	var data []byte
	ok, errMsg := appendLuaValue(L, 2, &data, false)
	if !ok {
		C.lua_pushnil(L)
		pushGoString(L, errMsg)
		return 2
	}

	if len(data) == 0 {
		C.lua_pushinteger(L, 0)
		return 1
	}

	// Capture values for goroutine; data was copied out of the Lua string by
	// appendLuaValue so it stays valid after the coroutine yields.
	timeout := sock.writeTimeout
	conn := sock.conn
	gen := sock.gen

	if debugEnabled {
		debugLog("tcp.send: id=%d bytes=%d timeout=%v", sockID, len(data), timeout)
	}
	if !checkYieldable(L, yieldable) {
		return C.GOLAPIS_RAISE
	}
	sock.writing = true
	issuingCo.pendingIO = sock
	go func() {
		if timeout > 0 {
			conn.SetWriteDeadline(time.Now().Add(timeout))
		} else {
			conn.SetWriteDeadline(time.Time{})
		}

		n, err := conn.Write(data)
		if err != nil {
			errStr := normalizeNetError(err)
			if debugEnabled {
				debugLog("tcp.send: id=%d bytes=%d error=%s", sockID, len(data), errStr)
			}
			thread.state.eventChan <- &StateEvent{
				Type:         EventResumeThread,
				Thread:       thread,
				Co:           issuingCo,
				ResumeValues: []interface{}{nil, errStr},
				OnResume: func(event *StateEvent) {
					sock.writing = false
					if errStr != "timeout" && sock.gen == gen {
						sock.closeOnError()
					}
				},
			}
			return
		}

		if debugEnabled {
			debugLog("tcp.send: id=%d bytes=%d sent=%d", sockID, len(data), n)
		}
		thread.state.eventChan <- &StateEvent{
			Type:         EventResumeThread,
			Thread:       thread,
			Co:           issuingCo,
			ResumeValues: []interface{}{n},
			OnResume: func(event *StateEvent) {
				sock.writing = false
				if event.Stale || sock.closed || sock.gen != gen {
					event.ResumeValues = []interface{}{nil, "closed"}
				}
			},
		}
	}()

	return C.GOLAPIS_PARK
}

//export golapis_tcp_receive
func golapis_tcp_receive(L *C.lua_State, yieldable C.int) C.int {
	sock, sockID := getTCPSocketFromUserdata(L, 1)
	if sock == nil {
		C.lua_pushnil(L)
		pushGoString(L, "invalid socket")
		return 2
	}
	if !checkTCPSocketAffinity(L, sock, sockID) {
		return 2
	}

	if sock.closed {
		C.lua_pushnil(L)
		pushGoString(L, "closed")
		return 2
	}

	if !sock.connected {
		C.lua_pushnil(L)
		pushGoString(L, "not connected")
		return 2
	}

	if !checkTCPSocketBusy(L, sock, true, true, false) {
		return 2
	}

	thread := getLuaThreadFromRegistry(L)
	if thread == nil {
		C.lua_pushnil(L)
		pushGoString(L, "receive: could not find thread context")
		return 2
	}
	issuingCo := thread.curCo // captured now; goroutines below must not read thread state

	// Restore any partial-match bytes withheld by a receiveuntil reader
	sock.restorePendingPattern(nil)

	argCount := C.lua_gettop(L)
	mode := "line"
	var size int

	if argCount >= 2 {
		if C.lua_isnumber(L, 2) != 0 {
			size = int(C.lua_tonumber(L, 2))
			if size < 0 {
				C.lua_pushnil(L)
				pushGoString(L, "bad number argument")
				return 2
			}
			if size == 0 {
				pushGoString(L, "")
				return 1
			}
			mode = "size"
		} else if C.lua_isstring(L, 2) != 0 {
			pattern := C.GoString(C.lua_tostring_wrapper(L, 2))
			switch pattern {
			case "*a":
				mode = "all"
			case "*l":
				mode = "line"
			default:
				C.lua_pushnil(L)
				pushGoString(L, "bad pattern")
				return 2
			}
		} else {
			C.lua_pushnil(L)
			pushGoString(L, "bad argument")
			return 2
		}
	}

	if mode == "line" {
		if line, ok := consumeLineFromBuffer(sock); ok {
			pushGoString(L, line)
			return 1
		}
	}

	if mode == "size" {
		// Check if we already have enough buffered data
		bufferedLen := len(sock.readBuf) - sock.readBufPos
		if bufferedLen >= size {
			// Return from buffer without I/O
			data := sock.readBuf[sock.readBufPos : sock.readBufPos+size]
			sock.readBufPos += size
			// Compact buffer if fully consumed
			if sock.readBufPos >= len(sock.readBuf) {
				sock.readBuf = nil
				sock.readBufPos = 0
			}
			C.lua_pushlstring(L, (*C.char)(unsafe.Pointer(&data[0])), C.size_t(len(data)))
			return 1
		}
	}

	if !checkYieldable(L, yieldable) {
		return C.GOLAPIS_RAISE
	}

	// Need to read from network
	// Copy any existing buffered data first
	bufferedLen := len(sock.readBuf) - sock.readBufPos
	var existingData []byte
	if bufferedLen > 0 {
		existingData = make([]byte, bufferedLen)
		copy(existingData, sock.readBuf[sock.readBufPos:])
	}
	sock.readBuf = nil
	sock.readBufPos = 0

	// Capture values for goroutine
	timeout := sock.readTimeout
	conn := sock.conn
	gen := sock.gen

	if debugEnabled {
		if mode == "size" {
			debugLog("tcp.receive: id=%d mode=%s size=%d timeout=%v", sockID, mode, size, timeout)
		} else {
			debugLog("tcp.receive: id=%d mode=%s timeout=%v", sockID, mode, timeout)
		}
	}
	sock.reading = true
	issuingCo.pendingIO = sock
	switch mode {
	case "size":
		go func() {
			result := make([]byte, 0, size)
			if len(existingData) > 0 {
				result = append(result, existingData...)
			}

			remaining := size - len(result)
			buf := socketBufPool.Get().([]byte)
			defer socketBufPool.Put(buf)

			if timeout > 0 {
				conn.SetReadDeadline(time.Now().Add(timeout))
			} else {
				conn.SetReadDeadline(time.Time{})
			}

			for remaining > 0 {
				readSize := remaining
				if readSize > len(buf) {
					readSize = len(buf)
				}

				n, err := conn.Read(buf[:readSize])
				if n > 0 {
					result = append(result, buf[:n]...)
					remaining -= n
				}
				if err != nil {
					errStr := normalizeNetError(err)
					if debugEnabled {
						debugLog("tcp.receive: id=%d mode=size error=%s partial=%d", sockID, errStr, len(result))
					}
					thread.state.eventChan <- &StateEvent{
						Type:         EventResumeThread,
						Thread:       thread,
						Co:           issuingCo,
						ResumeValues: []interface{}{nil, errStr, string(result)},
						OnResume: func(event *StateEvent) {
							sock.reading = false
							if errStr != "timeout" && sock.gen == gen {
								sock.closeOnError()
							}
						},
					}
					return
				}
			}

			if debugEnabled {
				debugLog("tcp.receive: id=%d mode=size received=%d", sockID, len(result))
			}
			dataStr := string(result)
			thread.state.eventChan <- &StateEvent{
				Type:         EventResumeThread,
				Thread:       thread,
				Co:           issuingCo,
				ResumeValues: []interface{}{dataStr},
				OnResume: func(event *StateEvent) {
					sock.reading = false
					if event.Stale || sock.closed || sock.gen != gen {
						event.ResumeValues = []interface{}{nil, "closed"}
					}
				},
			}
		}()
	case "all":
		go func() {
			result := make([]byte, 0)
			if len(existingData) > 0 {
				result = append(result, existingData...)
			}

			buf := socketBufPool.Get().([]byte)
			defer socketBufPool.Put(buf)

			if timeout > 0 {
				conn.SetReadDeadline(time.Now().Add(timeout))
			} else {
				conn.SetReadDeadline(time.Time{})
			}

			for {
				n, err := conn.Read(buf)
				if n > 0 {
					result = append(result, buf[:n]...)
				}
				if err != nil {
					if err == io.EOF {
						if debugEnabled {
							debugLog("tcp.receive: id=%d mode=all received=%d (EOF)", sockID, len(result))
						}
						thread.state.eventChan <- &StateEvent{
							Type:         EventResumeThread,
							Thread:       thread,
							Co:           issuingCo,
							ResumeValues: []interface{}{string(result)},
							OnResume: func(event *StateEvent) {
								sock.reading = false
								if event.Stale || sock.closed || sock.gen != gen {
									event.ResumeValues = []interface{}{nil, "closed"}
								}
							},
						}
						return
					}

					errStr := normalizeNetError(err)
					if debugEnabled {
						debugLog("tcp.receive: id=%d mode=all error=%s partial=%d", sockID, errStr, len(result))
					}
					thread.state.eventChan <- &StateEvent{
						Type:         EventResumeThread,
						Thread:       thread,
						Co:           issuingCo,
						ResumeValues: []interface{}{nil, errStr, string(result)},
						OnResume: func(event *StateEvent) {
							sock.reading = false
							if errStr != "timeout" && sock.gen == gen {
								sock.closeOnError()
							}
						},
					}
					return
				}
			}
		}()
	case "line":
		go func() {
			lineBuf := make([]byte, 0)
			if len(existingData) > 0 {
				lineBuf = append(lineBuf, existingData...)
			}

			buf := socketBufPool.Get().([]byte)
			defer socketBufPool.Put(buf)

			if timeout > 0 {
				conn.SetReadDeadline(time.Now().Add(timeout))
			} else {
				conn.SetReadDeadline(time.Time{})
			}

			for {
				n, err := conn.Read(buf)
				if n > 0 {
					data := buf[:n]
					if idx := bytes.IndexByte(data, '\n'); idx >= 0 {
						lineBuf = append(lineBuf, data[:idx]...)
						remainder := data[idx+1:]

						line := lineBuf
						if bytes.IndexByte(line, '\r') != -1 {
							filtered := make([]byte, 0, len(line))
							for _, b := range line {
								if b != '\r' {
									filtered = append(filtered, b)
								}
							}
							line = filtered
						}

						if debugEnabled {
							debugLog("tcp.receive: id=%d mode=line received=%d", sockID, len(line))
						}
						thread.state.eventChan <- &StateEvent{
							Type:         EventResumeThread,
							Thread:       thread,
							Co:           issuingCo,
							ResumeValues: []interface{}{string(line)},
							OnResume: func(event *StateEvent) {
								sock.reading = false
								if event.Stale || sock.closed || sock.gen != gen {
									event.ResumeValues = []interface{}{nil, "closed"}
									return
								}
								if len(remainder) > 0 {
									sock.readBuf = append([]byte(nil), remainder...)
									sock.readBufPos = 0
								} else {
									sock.readBuf = nil
									sock.readBufPos = 0
								}
							},
						}
						return
					}
					lineBuf = append(lineBuf, data...)
				}

				if err != nil {
					errStr := normalizeNetError(err)
					partial := lineBuf
					if bytes.IndexByte(partial, '\r') != -1 {
						filtered := make([]byte, 0, len(partial))
						for _, b := range partial {
							if b != '\r' {
								filtered = append(filtered, b)
							}
						}
						partial = filtered
					}
					if debugEnabled {
						debugLog("tcp.receive: id=%d mode=line error=%s partial=%d", sockID, errStr, len(partial))
					}
					thread.state.eventChan <- &StateEvent{
						Type:         EventResumeThread,
						Thread:       thread,
						Co:           issuingCo,
						ResumeValues: []interface{}{nil, errStr, string(partial)},
						OnResume: func(event *StateEvent) {
							sock.reading = false
							if errStr != "timeout" && sock.gen == gen {
								sock.closeOnError()
							}
						},
					}
					return
				}
			}
		}()
	}

	return C.GOLAPIS_PARK
}

//export golapis_tcp_receiveany
func golapis_tcp_receiveany(L *C.lua_State, yieldable C.int) C.int {
	sock, sockID := getTCPSocketFromUserdata(L, 1)
	if sock == nil {
		C.lua_pushnil(L)
		pushGoString(L, "invalid socket")
		return 2
	}
	if !checkTCPSocketAffinity(L, sock, sockID) {
		return 2
	}

	if sock.closed {
		C.lua_pushnil(L)
		pushGoString(L, "closed")
		return 2
	}

	if !sock.connected {
		C.lua_pushnil(L)
		pushGoString(L, "not connected")
		return 2
	}

	if !checkTCPSocketBusy(L, sock, true, true, false) {
		return 2
	}

	// receiveany requires a max argument
	if C.lua_gettop(L) < 2 || C.lua_isnumber(L, 2) == 0 {
		C.lua_pushnil(L)
		pushGoString(L, "expecting max size as first argument")
		return 2
	}

	max := int(C.lua_tonumber(L, 2))
	if max <= 0 {
		C.lua_pushnil(L)
		pushGoString(L, "bad max argument")
		return 2
	}

	// Restore any partial-match bytes withheld by a receiveuntil reader
	sock.restorePendingPattern(nil)

	// Check if we have buffered data - return immediately if so
	bufferedLen := len(sock.readBuf) - sock.readBufPos
	if bufferedLen > 0 {
		readLen := bufferedLen
		if readLen > max {
			readLen = max
		}
		data := sock.readBuf[sock.readBufPos : sock.readBufPos+readLen]
		sock.readBufPos += readLen
		// Compact buffer if fully consumed
		if sock.readBufPos >= len(sock.readBuf) {
			sock.readBuf = nil
			sock.readBufPos = 0
		}
		if debugEnabled {
			debugLog("tcp.receiveany: id=%d max=%d returned=%d (from buffer)", sockID, max, readLen)
		}
		C.lua_pushlstring(L, (*C.char)(unsafe.Pointer(&data[0])), C.size_t(len(data)))
		return 1
	}

	thread := getLuaThreadFromRegistry(L)
	if thread == nil {
		C.lua_pushnil(L)
		pushGoString(L, "receiveany: could not find thread context")
		return 2
	}
	issuingCo := thread.curCo // captured now; goroutines below must not read thread state

	// Capture values for goroutine
	timeout := sock.readTimeout
	conn := sock.conn
	gen := sock.gen

	if debugEnabled {
		debugLog("tcp.receiveany: id=%d max=%d timeout=%v", sockID, max, timeout)
	}

	if !checkYieldable(L, yieldable) {
		return C.GOLAPIS_RAISE
	}
	sock.reading = true
	issuingCo.pendingIO = sock
	go func() {
		// Allocate buffer up to max size
		buf := make([]byte, max)

		if timeout > 0 {
			conn.SetReadDeadline(time.Now().Add(timeout))
		} else {
			conn.SetReadDeadline(time.Time{})
		}

		n, err := conn.Read(buf)
		if n > 0 {
			// Got data - return it even if there was also an error
			dataStr := string(buf[:n])
			if debugEnabled {
				debugLog("tcp.receiveany: id=%d max=%d received=%d", sockID, max, n)
			}
			thread.state.eventChan <- &StateEvent{
				Type:         EventResumeThread,
				Thread:       thread,
				Co:           issuingCo,
				ResumeValues: []interface{}{dataStr},
				OnResume: func(event *StateEvent) {
					sock.reading = false
					if event.Stale || sock.closed || sock.gen != gen {
						event.ResumeValues = []interface{}{nil, "closed"}
					}
				},
			}
			return
		}

		// No data read - handle the error
		errStr := normalizeNetError(err)

		if debugEnabled {
			debugLog("tcp.receiveany: id=%d max=%d error=%s", sockID, max, errStr)
		}

		thread.state.eventChan <- &StateEvent{
			Type:         EventResumeThread,
			Thread:       thread,
			Co:           issuingCo,
			ResumeValues: []interface{}{nil, errStr},
			OnResume: func(event *StateEvent) {
				sock.reading = false
				// Per OpenResty docs: no auto-close on timeout, but
				// auto-close on any other connection error
				if errStr != "timeout" && sock.gen == gen {
					sock.closeOnError()
				}
			},
		}
	}()

	return C.GOLAPIS_PARK
}

//export golapis_tcp_close
func golapis_tcp_close(L *C.lua_State) C.int {
	sock, sockID := getTCPSocketFromUserdata(L, 1)
	if sock == nil {
		C.lua_pushnil(L)
		pushGoString(L, "invalid socket")
		return 2
	}
	if !checkTCPSocketAffinity(L, sock, sockID) {
		return 2
	}

	if sock.closed {
		C.lua_pushnil(L)
		pushGoString(L, "already closed")
		return 2
	}

	if !checkTCPSocketBusy(L, sock, true, true, true) {
		return 2
	}

	if sock.conn != nil {
		sock.conn.Close()
	}
	sock.conn = nil
	sock.closed = true
	sock.connected = false
	sock.readBuf = nil
	sock.readBufPos = 0
	sock.activeUntilReader = nil
	sock.connecting = false
	sock.reading = false
	sock.writing = false
	sock.gen++

	if debugEnabled {
		debugLog("tcp.close: id=%d", sockID)
	}
	C.lua_pushinteger(L, 1)
	return 1
}

//export golapis_tcp_setkeepalive
func golapis_tcp_setkeepalive(L *C.lua_State) C.int {
	sock, sockID := getTCPSocketFromUserdata(L, 1)
	if sock == nil {
		C.lua_pushnil(L)
		pushGoString(L, "invalid socket")
		return 2
	}
	if !checkTCPSocketAffinity(L, sock, sockID) {
		return 2
	}

	if sock.closed {
		C.lua_pushnil(L)
		pushGoString(L, "closed")
		return 2
	}

	if !sock.connected || sock.conn == nil {
		C.lua_pushnil(L)
		pushGoString(L, "not connected")
		return 2
	}

	// The client connection can't be reused for outgoing requests
	if sock.isRequestSocket {
		C.lua_pushnil(L)
		pushGoString(L, "cannot pool a request socket")
		return 2
	}

	if !checkTCPSocketBusy(L, sock, true, true, true) {
		return 2
	}

	// Reject if there's unread buffered data — the connection is in an
	// indeterminate state and should not be returned to the pool.
	if sock.readBufPos < len(sock.readBuf) {
		C.lua_pushnil(L)
		pushGoString(L, "unread data in buffer")
		return 2
	}

	thread := getLuaThreadFromRegistry(L)
	if thread == nil {
		C.lua_pushnil(L)
		pushGoString(L, "setkeepalive: could not find thread context")
		return 2
	}

	// Parse args: setkeepalive([max_idle_timeout_ms], [pool_size])
	// Per OpenResty semantics an explicit timeout of 0 means the entry
	// never expires; omitting the argument uses the 60s default.
	maxIdleMs := 60000
	poolSize := 30
	if C.lua_gettop(L) >= 2 && C.lua_isnumber(L, 2) != 0 {
		maxIdleMs = int(C.lua_tonumber(L, 2))
		if maxIdleMs < 0 {
			C.lua_pushnil(L)
			pushGoString(L, "bad timeout value")
			return 2
		}
	}
	if C.lua_gettop(L) >= 3 && C.lua_isnumber(L, 3) != 0 {
		poolSize = int(C.lua_tonumber(L, 3))
	}
	if sock.poolSize > 0 {
		// connect-time opts.pool_size wins
		poolSize = sock.poolSize
	}
	if poolSize < 1 {
		C.lua_pushnil(L)
		pushGoString(L, "bad pool_size")
		return 2
	}

	state := thread.state
	state.tcpPoolsMu.Lock()
	if state.tcpPoolsClosed {
		state.tcpPoolsMu.Unlock()
		sock.conn.Close()
		sock.conn = nil
		sock.connected = false
		sock.closed = true
		sock.gen++
		C.lua_pushnil(L)
		pushGoString(L, "closed")
		return 2
	}
	pool, ok := state.tcpPools[sock.poolKey]
	if !ok {
		pool = newTCPPool(sock.poolKey, poolSize)
		state.tcpPools[sock.poolKey] = pool
	} else if poolSize > pool.maxSize {
		pool.maxSize = poolSize
	}
	// Best-effort eviction of one LRU entry if at capacity. If every entry
	// is currently CAS-claimed (e.g. by a watcher that hasn't yet released
	// itself from the list), we accept temporary over-capacity rather than
	// spinning — the watcher will free space momentarily.
	var evicted *tcpPoolEntry
	if pool.list.Len() >= pool.maxSize {
		evicted = pool.evictLRUUnlocked()
	}
	entry := &tcpPoolEntry{
		conn:        sock.conn,
		reused:      sock.reusedTimes,
		pool:        pool,
		state:       tcpEntryAvailable,
		idleTimeout: time.Duration(maxIdleMs) * time.Millisecond,
		owner:       state,
		done:        make(chan struct{}),
	}
	entry.listElem = pool.list.PushFront(entry)
	state.tcpPoolsMu.Unlock()

	// Close evicted conn outside the lock so we don't hold it through a
	// potentially blocking syscall.
	if evicted != nil {
		closePoolEntry(evicted)
	}

	go entry.watch()

	if debugEnabled {
		debugLog("tcp.setkeepalive: id=%d key=%s reused=%d idle_ms=%d pool_size=%d", sockID, sock.poolKey, sock.reusedTimes, maxIdleMs, poolSize)
	}

	// Detach connection from socket so the GC finalizer doesn't double-close.
	// Mark the userdata closed — subsequent ops on it will return "closed".
	sock.conn = nil
	sock.connected = false
	sock.closed = true
	sock.readBuf = nil
	sock.readBufPos = 0
	sock.activeUntilReader = nil
	sock.connecting = false
	sock.reading = false
	sock.writing = false
	sock.gen++

	C.lua_pushinteger(L, 1)
	return 1
}

//export golapis_tcp_getreusedtimes
func golapis_tcp_getreusedtimes(L *C.lua_State) C.int {
	sock, sockID := getTCPSocketFromUserdata(L, 1)
	if sock == nil {
		C.lua_pushnil(L)
		pushGoString(L, "closed")
		return 2
	}
	if !checkTCPSocketAffinity(L, sock, sockID) {
		return 2
	}
	if sock.closed {
		C.lua_pushnil(L)
		pushGoString(L, "closed")
		return 2
	}
	C.lua_pushinteger(L, C.lua_Integer(sock.reusedTimes))
	return 1
}

//export golapis_tcp_gc
func golapis_tcp_gc(L *C.lua_State) C.int {
	sock, id := getTCPSocketFromUserdata(L, 1)
	if sock != nil {
		if debugEnabled {
			debugLog("tcp.gc: id=%d closed=%v connected=%v", id, sock.closed, sock.connected)
		}
		if !sock.closed && sock.conn != nil {
			sock.conn.Close()
		}
		sock.conn = nil
		sock.closed = true
		sock.connected = false
		sock.readBuf = nil
		sock.readBufPos = 0
		sock.activeUntilReader = nil
		sock.connecting = false
		sock.reading = false
		sock.writing = false
		sock.gen++
		unregisterTCPSocket(id)
	}
	return 0
}

//export golapis_get_phase
func golapis_get_phase(L *C.lua_State) C.int {
	thread := getLuaThreadFromRegistry(L)
	if thread == nil {
		// Not in a thread context - return "init"
		// This will cause pgmoon to fall back to luasocket
		pushGoString(L, "init")
		return 1
	}

	// Any phase other than "init" enables cosocket usage
	switch {
	case thread.phase != "":
		pushGoString(L, thread.phase)
	case thread.timerRun:
		pushGoString(L, "timer")
	default:
		pushGoString(L, "content")
	}
	return 1
}
