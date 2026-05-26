package rethinkdb

import (
	"errors"
	"sync"

	"context"
)

var (
	errPoolClosed = errors.New("rethinkdb: pool is closed")
)

const (
	poolIsNotClosed int32 = 0
	poolIsClosed    int32 = 1
)

type connFactory func(host string, opts *ConnectOpts) (*Connection, error)

// A Pool is used to store a pool of connections to a single RethinkDB server
type Pool struct {
	host Host
	opts *ConnectOpts

	conns   []*Connection
	pointer int32
	closed  int32

	connFactory connFactory

	mu sync.Mutex // protects lazy creating connections
}

// NewPool creates a new connection pool for the given host
func NewPool(host Host, opts *ConnectOpts) (*Pool, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func newPool(host Host, opts *ConnectOpts, connFactory connFactory) (*Pool, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Fallback to MaxIdle if InitialCap is zero, this should be removed
// when MaxIdle is removed

// Ping verifies a connection to the database is still alive,
// establishing a connection if necessary.
func (p *Pool) Ping() error { _ = "STUB: not implemented"; return nil }

// Close closes the database, releasing any open resources.
//
// It is rare to Close a Pool, as the Pool handle is meant to be
// long-lived and shared between many goroutines.
func (p *Pool) Close() error { _ = "STUB: not implemented"; return nil }

func (p *Pool) conn() (*Connection, error) { _ = "STUB: not implemented"; return nil, nil }

// connBad connection needs to be reconnected

// SetInitialPoolCap sets the initial capacity of the connection pool.
//
// Deprecated: This value should only be set when connecting
func (p *Pool) SetInitialPoolCap(n int) {
	_ = "STUB: not implemented"

	// SetMaxIdleConns sets the maximum number of connections in the idle
	// connection pool.
	//
	// Deprecated: This value should only be set when connecting
	return
}

func (p *Pool) SetMaxIdleConns(n int) {
	_ = "STUB: not implemented"

	// SetMaxOpenConns sets the maximum number of open connections to the database.
	//
	// Deprecated: This value should only be set when connecting
	return
}

func (p *Pool) SetMaxOpenConns(n int) {
	_ = "STUB: not implemented"

	// Query execution functions
	return
}

// Exec executes a query without waiting for any response.
func (p *Pool) Exec(ctx context.Context, q Query) error { _ = "STUB: not implemented"; return nil }

// Query executes a query and waits for the response
func (p *Pool) Query(ctx context.Context, q Query) (*Cursor, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Server returns the server name and server UUID being used by a connection.
func (p *Pool) Server() (ServerResponse, error) {
	_ = "STUB: not implemented"
	return *new(ServerResponse), nil
}
