//go:build linux

package golapis

/*
#cgo LDFLAGS: ${SRCDIR}/../luajit/src/libluajit.a -lm -ldl -rdynamic
*/
import "C"
