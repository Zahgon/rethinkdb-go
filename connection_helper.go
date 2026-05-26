package rethinkdb

import (
	"context"
)

// Write 'data' to conn
func (c *Connection) writeData(data []byte) error { _ = "STUB: not implemented"; return nil }

func (c *Connection) read(buf []byte) (total int, err error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (c *Connection) contextFromConnectionOpts() context.Context {
	_ = "STUB: not implemented"
	// back compatibility
	return *new(context.Context)
}
