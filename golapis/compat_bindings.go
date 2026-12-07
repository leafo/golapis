package golapis

/*
#include "lua_helpers.h"
*/
import "C"

import (
	"fmt"
	"net/http"
	"strings"
	"time"
)

const sqlTimeFormat = "2006-01-02 15:04:05"

//export golapis_localtime
func golapis_localtime(L *C.lua_State) C.int {
	pushGoString(L, time.Now().Format(sqlTimeFormat))
	return 1
}

//export golapis_utctime
func golapis_utctime(L *C.lua_State) C.int {
	pushGoString(L, time.Now().UTC().Format(sqlTimeFormat))
	return 1
}

//export golapis_http_time
func golapis_http_time(L *C.lua_State) C.int {
	t := time.Unix(int64(C.lua_tonumber(L, 1)), 0).UTC()
	pushGoString(L, t.Format(http.TimeFormat))
	return 1
}

//export golapis_cookie_time
func golapis_cookie_time(L *C.lua_State) C.int {
	t := time.Unix(int64(C.lua_tonumber(L, 1)), 0).UTC()
	// nginx writes a two-digit year until it would be ambiguous
	layout := "Mon, 02-Jan-06 15:04:05 GMT"
	if t.Year() > 2037 {
		layout = "Mon, 02-Jan-2006 15:04:05 GMT"
	}
	pushGoString(L, t.Format(layout))
	return 1
}

//export golapis_parse_http_time
func golapis_parse_http_time(L *C.lua_State) C.int {
	sec, ok := parseHTTPTime(luaStringBytes(L, 1))
	if !ok {
		C.lua_pushnil(L)
		return 1
	}
	C.lua_pushinteger(L, C.lua_Integer(sec))
	return 1
}

var httpTimeMonthDays = [...]int{31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}

// parseHTTPTime follows nginx's ngx_parse_http_time rather than
// http.ParseTime: the weekday is skipped unread, the dashed form takes only a
// two-digit year, months are told apart by as few letters as it takes, and
// anything after the seconds (or the year, in asctime form) is ignored.
func parseHTTPTime(value []byte) (int64, bool) {
	const (
		rfc822 = iota + 1 // Tue, 10 Nov 2002 23:50:13
		rfc850            // Tuesday, 10-Dec-02 23:50:13
		isoc              // Tue Dec 10 23:50:13 2002
	)

	// Reading past the end yields 0, which no check below accepts
	at := func(i int) byte {
		if i < len(value) {
			return value[i]
		}
		return 0
	}
	digit := func(i int) bool { return at(i) >= '0' && at(i) <= '9' }
	num := func(i, n int) (v int, ok bool) {
		for j := i; j < i+n; j++ {
			if !digit(j) {
				return 0, false
			}
			v = v*10 + int(at(j)-'0')
		}
		return v, true
	}

	format := 0
	p := 0
	for ; p < len(value); p++ {
		if value[p] == ',' {
			break
		}
		if value[p] == ' ' {
			format = isoc
			break
		}
	}
	for p++; p < len(value) && value[p] == ' '; p++ {
	}
	if len(value)-p < 18 {
		return 0, false
	}

	var day, year int
	var ok bool

	if format != isoc {
		if day, ok = num(p, 2); !ok {
			return 0, false
		}
		p += 2
		switch at(p) {
		case ' ':
			if len(value)-p < 18 {
				return 0, false
			}
			format = rfc822
		case '-':
			format = rfc850
		default:
			return 0, false
		}
		p++
	}

	var month int
	switch at(p) {
	case 'J':
		switch {
		case at(p+1) == 'a':
			month = 0
		case at(p+2) == 'n':
			month = 5
		default:
			month = 6
		}
	case 'F':
		month = 1
	case 'M':
		if at(p+2) == 'r' {
			month = 2
		} else {
			month = 4
		}
	case 'A':
		if at(p+1) == 'p' {
			month = 3
		} else {
			month = 7
		}
	case 'S':
		month = 8
	case 'O':
		month = 9
	case 'N':
		month = 10
	case 'D':
		month = 11
	default:
		return 0, false
	}
	p += 3

	if (format == rfc822 && at(p) != ' ') || (format == rfc850 && at(p) != '-') {
		return 0, false
	}
	p++

	switch format {
	case rfc822:
		if year, ok = num(p, 4); !ok {
			return 0, false
		}
		p += 4
	case rfc850:
		if year, ok = num(p, 2); !ok {
			return 0, false
		}
		if year < 70 {
			year += 2000
		} else {
			year += 1900
		}
		p += 2
	case isoc:
		if at(p) == ' ' {
			p++
		}
		if !digit(p) {
			return 0, false
		}
		day = int(at(p) - '0')
		p++
		if at(p) != ' ' {
			if !digit(p) {
				return 0, false
			}
			day = day*10 + int(at(p)-'0')
			p++
		}
		if len(value)-p < 14 {
			return 0, false
		}
	}

	if at(p) != ' ' {
		return 0, false
	}
	p++

	hour, okH := num(p, 2)
	min, okM := num(p+3, 2)
	sec, okS := num(p+6, 2)
	if !okH || !okM || !okS || at(p+2) != ':' || at(p+5) != ':' {
		return 0, false
	}
	p += 8

	if format == isoc {
		if at(p) != ' ' {
			return 0, false
		}
		if year, ok = num(p+1, 4); !ok {
			return 0, false
		}
	}

	if hour > 23 || min > 59 || sec > 59 {
		return 0, false
	}
	if day == 29 && month == 1 {
		if year%4 != 0 || (year%100 == 0 && year%400 != 0) {
			return 0, false
		}
	} else if day > httpTimeMonthDays[month] {
		return 0, false
	}

	return time.Date(year, time.Month(month+1), day, hour, min, sec, 0, time.UTC).Unix(), true
}

//export golapis_decode_args
func golapis_decode_args(L *C.lua_State) C.int {
	maxArgs := 100
	if C.lua_gettop(L) >= 2 {
		maxArgs = int(C.lua_tonumber(L, 2))
	}

	args, truncated := parseQueryString(string(luaStringBytes(L, 1)), maxArgs)
	pushQueryArgsToLuaTable(L, args)
	if truncated {
		pushGoString(L, "truncated")
		return 2
	}
	return 1
}

//export golapis_req_get_method
func golapis_req_get_method(L *C.lua_State) C.int {
	thread := getLuaThreadFromRegistry(L)
	if thread == nil || thread.request == nil {
		C.lua_pushnil(L)
		return 1
	}
	pushGoString(L, thread.request.Request.Method)
	return 1
}

// redirectUnsafeByte finds the first byte nginx refuses in a redirect target:
// the control characters other than tab.
func redirectUnsafeByte(uri []byte) (byte, bool) {
	for _, c := range uri {
		if c < 0x20 && c != '\t' || c == 0x7f {
			return c, true
		}
	}
	return 0, false
}

//export golapis_redirect
func golapis_redirect(L *C.lua_State, yieldable C.int) C.int {
	uri := luaStringBytes(L, 1)
	status := http.StatusFound
	if C.lua_gettop(L) == 2 {
		status = int(C.lua_tonumber(L, 2))
		switch status {
		case http.StatusMovedPermanently, http.StatusFound, http.StatusSeeOther,
			http.StatusTemporaryRedirect, http.StatusPermanentRedirect:
		default:
			pushGoString(L, "only ngx.HTTP_MOVED_TEMPORARILY, ngx.HTTP_MOVED_PERMANENTLY, "+
				"ngx.HTTP_PERMANENT_REDIRECT, ngx.HTTP_SEE_OTHER, and "+
				"ngx.HTTP_TEMPORARY_REDIRECT are allowed")
			return C.GOLAPIS_RAISE
		}
	}

	thread := getLuaThreadFromRegistry(L)
	if thread == nil || thread.request == nil {
		pushGoString(L, "no request object found")
		return C.GOLAPIS_RAISE
	}
	if thread.request.HeadersSent {
		pushGoString(L, "attempt to call ngx.redirect after sending out the headers")
		return C.GOLAPIS_RAISE
	}
	if c, unsafe := redirectUnsafeByte(uri); unsafe {
		var escaped strings.Builder
		for _, b := range uri {
			if b < 0x20 || b >= 0x7f || b == '"' || b == '\\' {
				fmt.Fprintf(&escaped, "\\x%02X", b)
			} else {
				escaped.WriteByte(b)
			}
		}
		pushGoString(L, fmt.Sprintf("unsafe byte \"0x%02x\" in redirect uri \"%s\"", c, escaped.String()))
		return C.GOLAPIS_RAISE
	}
	if !checkYieldable(L, yieldable) {
		return C.GOLAPIS_RAISE
	}

	thread.request.ResponseHeaders.Set("Location", string(uri))
	thread.request.ResponseStatus = status
	thread.exited = true
	thread.exitCode = status
	return C.GOLAPIS_PARK
}

// _set_header(name, value): value is nil to remove the header, a string, or
// an array of strings; bootstrap.lua does the tostring conversions.
//
//export golapis_req_set_header
func golapis_req_set_header(L *C.lua_State) C.int {
	thread := getLuaThreadFromRegistry(L)
	if thread == nil || thread.request == nil {
		pushGoString(L, "no request found")
		return C.GOLAPIS_RAISE
	}

	var values []string
	switch C.lua_type(L, 2) {
	case C.LUA_TSTRING:
		values = []string{string(luaStringBytes(L, 2))}
	case C.LUA_TTABLE:
		n := int(C.lua_objlen(L, 2))
		for i := 1; i <= n; i++ {
			C.lua_rawgeti(L, 2, C.int(i))
			values = append(values, string(luaStringBytes(L, -1)))
			C.lua_pop_wrapper(L, 1)
		}
	}

	// nginx removes the header on an empty first value, then appends the rest
	if len(values) > 0 && values[0] == "" {
		values = values[1:]
	}

	req := thread.request.Request
	name := http.CanonicalHeaderKey(string(luaStringBytes(L, 1)))
	// net/http keeps Host out of the header map
	if name == "Host" {
		req.Host = ""
		if len(values) > 0 {
			req.Host = values[len(values)-1]
		}
		return 0
	}
	if len(values) == 0 {
		req.Header.Del(name)
	} else {
		req.Header[name] = values
	}
	return 0
}
