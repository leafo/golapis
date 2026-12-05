//go:build windows

package golapis

import "syscall"

// keepintvl and keepcnt are left out: syscall has no constants for them here
var socketOptions = map[string]socketOption{
	"keepalive":   {syscall.SOL_SOCKET, syscall.SO_KEEPALIVE},
	"reuseaddr":   {syscall.SOL_SOCKET, syscall.SO_REUSEADDR},
	"tcp-nodelay": {syscall.IPPROTO_TCP, syscall.TCP_NODELAY},
	"sndbuf":      {syscall.SOL_SOCKET, syscall.SO_SNDBUF},
	"rcvbuf":      {syscall.SOL_SOCKET, syscall.SO_RCVBUF},
}

func setsockoptInt(fd uintptr, opt socketOption, value int) error {
	return syscall.SetsockoptInt(syscall.Handle(fd), opt.level, opt.name, value)
}

func getsockoptInt(fd uintptr, opt socketOption) (int, error) {
	return syscall.GetsockoptInt(syscall.Handle(fd), opt.level, opt.name)
}
