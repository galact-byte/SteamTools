package httpx

import (
	"context"
	"errors"
	"net"
	"os"
	"strings"
	"syscall"
)

const (
	KindDial    = "dial"
	KindTimeout = "timeout"
	KindOther   = "other"
)

func Classify(err error) string {
	if err == nil {
		return ""
	}
	if isTimeoutErr(err) {
		return KindTimeout
	}
	if isDialErr(err) {
		return KindDial
	}
	return KindOther
}

func isTimeoutErr(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, os.ErrDeadlineExceeded) {
		return true
	}
	var ne net.Error
	if errors.As(err, &ne) && ne.Timeout() {
		return true
	}
	s := strings.ToLower(err.Error())
	return strings.Contains(s, "timeout") || strings.Contains(s, "deadline exceeded")
}

func isDialErr(err error) bool {
	if err == nil {
		return false
	}
	var op *net.OpError
	if errors.As(err, &op) {
		return true
	}
	var se syscall.Errno
	if errors.As(err, &se) {
		return true
	}
	s := strings.ToLower(err.Error())
	return strings.Contains(s, "connection refused") ||
		strings.Contains(s, "connection reset") ||
		strings.Contains(s, "no such host") ||
		strings.Contains(s, "network is unreachable") ||
		strings.Contains(s, "no route to host") ||
		strings.Contains(s, "connectex") ||
		strings.Contains(s, "wsarecv") ||
		strings.Contains(s, "eof")
}
