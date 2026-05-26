package utils

import (
	"net"
	"regexp"
	"sync"
)

var connsCount int64
var printer sync.Once

var mu sync.Mutex
var createdStacks = make(map[string]int)
var reg = regexp.MustCompile(`0[xX][0-9a-fA-F]+`)

type connCounting struct {
	net.Conn

	closed bool
}

// Socket leak debug net.Conn wrapper
func NewCountingConn(conn net.Conn) net.Conn { _ = "STUB: not implemented"; return *new(net.Conn) }

func (c *connCounting) Close() error { _ = "STUB: not implemented"; return nil }

func printStacks() { _ = "STUB: not implemented"; return }
