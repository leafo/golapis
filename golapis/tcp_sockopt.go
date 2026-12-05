package golapis

/*
#include "lua_helpers.h"
*/
import "C"

import (
	"crypto/tls"
	"errors"
	"math"
	"net"
	"syscall"
)

type socketOption struct {
	level int
	name  int
}

// rawSocketConn returns the descriptor-level view of the transport under conn,
// looking through the wrappers a cosocket can hold.
func rawSocketConn(conn net.Conn) (syscall.RawConn, error) {
	for {
		switch c := conn.(type) {
		case *tlsClientConn:
			conn = c.NetConn()
			continue
		case *tls.Conn:
			conn = c.NetConn()
			continue
		case *hijackedConn:
			conn = c.Conn
			continue
		}
		break
	}
	sc, ok := conn.(syscall.Conn)
	if !ok {
		return nil, errors.New("socket options not supported on this connection")
	}
	return sc.SyscallConn()
}

// tcpOptionSocket returns the socket setoption/getoption was called on. As in
// lua-resty-core, a socket that never attempted a connect raises. On failure
// the count is what the binding should return.
func tcpOptionSocket(L *C.lua_State) (*TCPSocket, C.int) {
	sock, sockID := getTCPSocketFromUserdata(L, 1)
	if sock == nil {
		C.lua_pushnil(L)
		pushGoString(L, "closed")
		return nil, 2
	}
	if !checkTCPSocketAffinity(L, sock, sockID) {
		return nil, 2
	}
	// poolKey is assigned when a connect gets as far as picking a target
	if sock.conn == nil && !sock.closed && sock.poolKey == "" {
		pushGoString(L, "socket is never created nor connected")
		return nil, C.GOLAPIS_RAISE
	}
	if !checkTCPSocketBusy(L, sock, true, false, false) {
		return nil, 2
	}
	return sock, 0
}

// tcpOptionTarget resolves the option named by argument 2 and the descriptor
// to apply it to. On failure it pushes nil and an error message.
func tcpOptionTarget(L *C.lua_State, sock *TCPSocket) (syscall.RawConn, socketOption, bool) {
	var name string
	switch C.lua_type(L, 2) {
	case C.LUA_TSTRING, C.LUA_TNUMBER:
		name = string(luaStringBytes(L, 2))
	default:
		name = C.GoString(C.lua_typename(L, C.lua_type(L, 2)))
	}
	opt, ok := socketOptions[name]
	if !ok {
		C.lua_pushnil(L)
		pushGoString(L, "unsupported option "+name)
		return nil, opt, false
	}
	if sock.conn == nil {
		C.lua_pushnil(L)
		pushGoString(L, "closed")
		return nil, opt, false
	}
	raw, err := rawSocketConn(sock.conn)
	if err != nil {
		C.lua_pushnil(L)
		pushGoString(L, err.Error())
		return nil, opt, false
	}
	return raw, opt, true
}

func pushMissingArgument(L *C.lua_State, name string) C.int {
	C.lua_pushnil(L)
	pushGoString(L, `missing the "`+name+`" argument`)
	return 2
}

//export golapis_tcp_setoption
func golapis_tcp_setoption(L *C.lua_State) C.int {
	if C.lua_type(L, 2) <= C.LUA_TNIL {
		return pushMissingArgument(L, "option")
	}

	var value int
	switch C.lua_type(L, 3) {
	case C.LUA_TNONE, C.LUA_TNIL:
		return pushMissingArgument(L, "value")
	case C.LUA_TBOOLEAN:
		if C.lua_toboolean(L, 3) != 0 {
			value = 1
		}
	case C.LUA_TNUMBER:
		n := float64(C.lua_tonumber(L, 3))
		// NaN fails both comparisons
		if !(n >= math.MinInt32 && n <= math.MaxInt32) {
			pushGoString(L, "bad argument #2 to 'setoption' (value out of range)")
			return C.GOLAPIS_RAISE
		}
		value = int(n)
	default:
		pushGoString(L, "bad argument #2 to 'setoption' (number or boolean expected)")
		return C.GOLAPIS_RAISE
	}

	sock, failed := tcpOptionSocket(L)
	if sock == nil {
		return failed
	}
	raw, opt, ok := tcpOptionTarget(L, sock)
	if !ok {
		return 2
	}

	var setErr error
	if err := raw.Control(func(fd uintptr) {
		setErr = setsockoptInt(fd, opt, value)
	}); err != nil {
		setErr = err
	}
	if setErr != nil {
		C.lua_pushnil(L)
		pushGoString(L, setErr.Error())
		return 2
	}
	C.lua_pushboolean(L, 1)
	return 1
}

//export golapis_tcp_getoption
func golapis_tcp_getoption(L *C.lua_State) C.int {
	sock, failed := tcpOptionSocket(L)
	if sock == nil {
		return failed
	}
	if C.lua_type(L, 2) <= C.LUA_TNIL {
		return pushMissingArgument(L, "option")
	}
	raw, opt, ok := tcpOptionTarget(L, sock)
	if !ok {
		return 2
	}

	var value int
	var getErr error
	if err := raw.Control(func(fd uintptr) {
		value, getErr = getsockoptInt(fd, opt)
	}); err != nil {
		getErr = err
	}
	if getErr != nil {
		C.lua_pushnil(L)
		pushGoString(L, getErr.Error())
		return 2
	}
	C.lua_pushinteger(L, C.lua_Integer(value))
	return 1
}
