//go:build darwin || linux

package golapis

import "syscall"

var socketOptions = map[string]socketOption{
	"keepalive":   {syscall.SOL_SOCKET, syscall.SO_KEEPALIVE},
	"reuseaddr":   {syscall.SOL_SOCKET, syscall.SO_REUSEADDR},
	"tcp-nodelay": {syscall.IPPROTO_TCP, syscall.TCP_NODELAY},
	"sndbuf":      {syscall.SOL_SOCKET, syscall.SO_SNDBUF},
	"rcvbuf":      {syscall.SOL_SOCKET, syscall.SO_RCVBUF},
	"keepintvl":   {syscall.IPPROTO_TCP, syscall.TCP_KEEPINTVL},
	"keepcnt":     {syscall.IPPROTO_TCP, syscall.TCP_KEEPCNT},
}

func setsockoptInt(fd uintptr, opt socketOption, value int) error {
	return syscall.SetsockoptInt(int(fd), opt.level, opt.name, value)
}

func getsockoptInt(fd uintptr, opt socketOption) (int, error) {
	return syscall.GetsockoptInt(int(fd), opt.level, opt.name)
}
