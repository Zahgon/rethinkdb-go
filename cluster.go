package rethinkdb

import (
	"errors"
	"log/slog"
	"sync"
	"time"

	"context"

	"github.com/hailocab/go-hostpool"
)

var errClusterClosed = errors.New("rethinkdb: cluster is closed")

const (
	clusterWorking = 0
	clusterClosed  = 1
)

// A Cluster represents a connection to a RethinkDB cluster, a cluster is created
// by the Session and should rarely be created manually.
//
// The cluster keeps track of all nodes in the cluster and if requested can listen
// for cluster changes and start tracking a new node if one appears. Currently
// nodes are removed from the pool if they become unhealthy (100 failed queries).
// This should hopefully soon be replaced by a backoff system.
type Cluster struct {
	opts *ConnectOpts
	log  *slog.Logger

	mu     sync.RWMutex
	seeds  []Host // Initial host nodes specified by user.
	hp     hostpool.HostPool
	nodes  map[string]*Node // Active nodes in cluster.
	closed int32            // 0 - working, 1 - closed

	connFactory connFactory

	discoverInterval time.Duration
}

// NewCluster creates a new cluster by connecting to the given hosts.
func NewCluster(hosts []Host, opts *ConnectOpts) (*Cluster, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func newHostPool(opts *ConnectOpts) hostpool.HostPool {
	_ = "STUB: not implemented"
	return *new(hostpool.HostPool)
}

func (c *Cluster) run() error {
	_ = "STUB: not implemented"
	// Attempt to connect to each host and discover any additional hosts if host
	// discovery is enabled
	return nil
}

// Query executes a ReQL query using the cluster to connect to the database
func (c *Cluster) Query(ctx context.Context, q Query) (cursor *Cursor, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Exec executes a ReQL query using the cluster to connect to the database
func (c *Cluster) Exec(ctx context.Context, q Query) (err error) {
	_ = "STUB: not implemented"
	return nil
}

// Server returns the server name and server UUID being used by a connection.
func (c *Cluster) Server() (response ServerResponse, err error) {
	_ = "STUB: not implemented"
	return *new(ServerResponse), nil
}

// This query should not fail so retry if any error is detected

// SetInitialPoolCap sets the initial capacity of the connection pool.
func (c *Cluster) SetInitialPoolCap(n int) { _ = "STUB: not implemented"; return }

// SetMaxIdleConns sets the maximum number of connections in the idle
// connection pool.
func (c *Cluster) SetMaxIdleConns(n int) { _ = "STUB: not implemented"; return }

// SetMaxOpenConns sets the maximum number of open connections to the database.
func (c *Cluster) SetMaxOpenConns(n int) { _ = "STUB: not implemented"; return }

// Close closes the cluster
func (c *Cluster) Close(optArgs ...CloseOpts) error { _ = "STUB: not implemented"; return nil }

func (c *Cluster) isClosed() bool { _ = "STUB: not implemented"; return false }

// discover attempts to find new nodes in the cluster using the current nodes
func (c *Cluster) discover() {
	_ = "STUB: not implemented"
	// Keep retrying with exponential backoff.
	return
}

// Never finish retrying (max interval is still 60s)

// Keep trying to discover new nodes

// If no hosts try seeding nodes

// listenForNodeChanges listens for changes to node status using change feeds.
// This function will block until the query fails
func (c *Cluster) listenForNodeChanges() error {
	_ = "STUB: not implemented"
	// Start listening to changes from a random active node
	return nil
}

// no need for timeout due to Changes()

// Keep reading node status updates from changefeed

// added new node

// Connect to node using exponential backoff (give up after waiting 5s)
// to give the node time to start-up.

// removed old node

// node updated
// nothing to do - assuming node can't change it's hostname in a single Changes() message

func (c *Cluster) connectCluster() error { _ = "STUB: not implemented"; return nil }

// Attempt to connect to each seed host

// duplicate node

// If no nodes were contactable then return the last error, this does not
// include driver errors such as if there was an issue building the
// query

func (c *Cluster) connectNodeWithStatus(s *nodeStatus) (*Node, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (c *Cluster) connectNode(id string, aliases []Host) (*Node, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Ping successful so break out of loop

// IsConnected returns true if cluster has nodes and is not already connClosed.
func (c *Cluster) IsConnected() bool { _ = "STUB: not implemented"; return false }

// GetNextNode returns a random node on the cluster
func (c *Cluster) GetNextNode() (*Node, hostpool.HostPoolResponse, error) {
	_ = "STUB: not implemented"
	return nil, *new(hostpool.HostPoolResponse), nil
}

// GetNodes returns a list of all nodes in the cluster
func (c *Cluster) GetNodes() []*Node { _ = "STUB: not implemented"; return nil }

func (c *Cluster) nodeExists(nodeID string) bool { _ = "STUB: not implemented"; return false }

func (c *Cluster) addNode(node *Node) { _ = "STUB: not implemented"; return }

// addNode() should be called only if the node doesn't exist

func (c *Cluster) replaceNodes(nodes []*Node) { _ = "STUB: not implemented"; return }

// unit tests stability

func (c *Cluster) removeNode(nodeID string) *Node { _ = "STUB: not implemented"; return nil }

func (c *Cluster) numRetries() int { _ = "STUB: not implemented"; return 0 }
