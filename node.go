package rethinkdb

import (
	"sync"

	"context"
)

// Node represents a database server in the cluster
type Node struct {
	ID      string
	Host    Host
	aliases []Host

	pool *Pool

	mu     sync.RWMutex
	closed bool
}

func newNode(id string, aliases []Host, pool *Pool) *Node { _ = "STUB: not implemented"; return nil }

// Closed returns true if the node is connClosed
func (n *Node) Closed() bool { _ = "STUB: not implemented"; return false }

// Close closes the session
func (n *Node) Close(optArgs ...CloseOpts) error { _ = "STUB: not implemented"; return nil }

// SetInitialPoolCap sets the initial capacity of the connection pool.
func (n *Node) SetInitialPoolCap(idleConns int) { _ = "STUB: not implemented"; return }

// SetMaxIdleConns sets the maximum number of connections in the idle
// connection pool.
func (n *Node) SetMaxIdleConns(idleConns int) { _ = "STUB: not implemented"; return }

// SetMaxOpenConns sets the maximum number of open connections to the database.
func (n *Node) SetMaxOpenConns(openConns int) { _ = "STUB: not implemented"; return }

// NoReplyWait ensures that previous queries with the noreply flag have been
// processed by the server. Note that this guarantee only applies to queries
// run on the given connection
func (n *Node) NoReplyWait() error { _ = "STUB: not implemented"; return nil }

// nil = connection opts' timeout

// Query executes a ReQL query using this nodes connection pool.
func (n *Node) Query(ctx context.Context, q Query) (cursor *Cursor, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Exec executes a ReQL query using this nodes connection pool.
func (n *Node) Exec(ctx context.Context, q Query) (err error) {
	_ = "STUB: not implemented"
	return nil
}

// Server returns the server name and server UUID being used by a connection.
func (n *Node) Server() (ServerResponse, error) {
	_ = "STUB: not implemented"
	return *new(ServerResponse), nil
}

type nodeStatus struct {
	ID      string            `rethinkdb:"id"`
	Name    string            `rethinkdb:"name"`
	Network nodeStatusNetwork `rethinkdb:"network"`
}

type nodeStatusNetwork struct {
	Hostname           string                  `rethinkdb:"hostname"`
	ClusterPort        int64                   `rethinkdb:"cluster_port"`
	ReqlPort           int64                   `rethinkdb:"reql_port"`
	CanonicalAddresses []nodeStatusNetworkAddr `rethinkdb:"canonical_addresses"`
}

type nodeStatusNetworkAddr struct {
	Host string `rethinkdb:"host"`
	Port int64  `rethinkdb:"port"`
}
