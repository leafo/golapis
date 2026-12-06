package golapis

/*
#include "lua_helpers.h"
*/
import "C"

import (
	"net/http"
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
