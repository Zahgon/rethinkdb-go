package rethinkdb

import (
	"encoding/json"
	"net"
	"time"

	"context"
	"sync"

	"github.com/opentracing/opentracing-go"
	p "gopkg.in/rethinkdb/rethinkdb-go.v6/ql2"
)

const (
	respHeaderLen          = 12
	defaultKeepAlivePeriod = time.Second * 30

	connNotBad = 0
	connBad    = 1

	connWorking = 0
	connClosed  = 1
)

// Response represents the raw response from a query, most of the time you
// should instead use a Cursor when reading from the database.
type Response struct {
	Token     int64
	Type      p.Response_ResponseType   `json:"t"`
	ErrorType p.Response_ErrorType      `json:"e"`
	Notes     []p.Response_ResponseNote `json:"n"`
	Responses []json.RawMessage         `json:"r"`
	Backtrace []interface{}             `json:"b"`
	Profile   interface{}               `json:"p"`
}

// Connection is a connection to a rethinkdb database. Connection is not thread
// safe and should only be accessed be a single goroutine
type Connection struct {
	net.Conn

	address string
	opts    *ConnectOpts

	_                  [4]byte
	token              int64
	cursors            map[int64]*Cursor
	bad                int32 // 0 - not bad, 1 - bad
	closed             int32 // 0 - working, 1 - closed
	stopReadChan       chan bool
	readRequestsChan   chan tokenAndPromise
	responseChan       chan responseAndError
	stopProcessingChan chan struct{}
	mu                 sync.Mutex
}

type responseAndError struct {
	response *Response
	err      error
}

type responseAndCursor struct {
	response *Response
	cursor   *Cursor
	err      error
}

type tokenAndPromise struct {
	ctx     context.Context
	query   *Query
	promise chan responseAndCursor
	span    opentracing.Span
}

// NewConnection creates a new connection to the database server
func NewConnection(address string, opts *ConnectOpts) (*Connection, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Connect to Server

// Send handshake

// NOTE: mock.go: Mock.Query()
// NOTE: connection_test.go: runConnection()

func newConnection(conn net.Conn, address string, opts *ConnectOpts) *Connection {
	_ = "STUB: not implemented"
	return nil
}

// Close closes the underlying net.Conn
func (c *Connection) Close() error { _ = "STUB: not implemented"; return nil }

// Query sends a Query to the database, returning both the raw Response and a
// Cursor which should be used to view the query's response.
//
// This function is used internally by Run which should be used for most queries.
func (c *Connection) Query(ctx context.Context, q Query) (*Response, *Cursor, error) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}

// Add token if query is a START/NOREPLY_WAIT

// will be Finished when cursor connClosed

// will be Finished when response arrived

// connection readRequests processing stopped, promise can be never answered

func (c *Connection) stopQuery(q *Query) (*Response, *Cursor, error) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}

func (c *Connection) startTracingSpan(parentSpan opentracing.Span, q *Query) opentracing.Span {
	_ = "STUB: not implemented"
	return *new(opentracing.Span)
}

func (c *Connection) readSocket() { _ = "STUB: not implemented"; return }

func (c *Connection) processResponses() { _ = "STUB: not implemented"; return }

// Transport socket error, can't continue to work
// Don't know return to who (no token) - return to all

// next `if` will be called indirect cascade by closing chans

// responseChan is connClosed (stopReadChan is closed too)

func broadcastError(readRequests []tokenAndPromise, err error) { _ = "STUB: not implemented"; return }

type ServerResponse struct {
	ID   string `rethinkdb:"id"`
	Name string `rethinkdb:"name"`
}

// Server returns the server name and server UUID being used by a connection.
func (c *Connection) Server() (ServerResponse, error) {
	_ = "STUB: not implemented"
	return *new(ServerResponse), nil
}

// sendQuery marshals the Query and sends the JSON to the server.
func (c *Connection) sendQuery(q Query) error { _ = "STUB: not implemented"; return nil }

// reserve for header

// Build query

// Write header

// Send the JSON encoding of the query itself.

// getToken generates the next query token, used to number requests and match
// responses with requests.
func (c *Connection) nextToken() int64 {
	_ = "STUB: not implemented"
	// requires c.token to be 64-bit aligned on ARM
	return 0
}

// readResponse attempts to read a Response from the server, if no response
// could be read then an error is returned.
func (c *Connection) readResponse() (*Response, error) {
	_ = "STUB: not implemented"
	// due to this is pooled connection, it always reads from socket even if idle
	// timeouts should be only on query-level with context
	return nil, nil
}

// Read response header (token+length)

// Read the JSON encoding of the Response itself.

// Decode the response

// Called to fill response for the query
func (c *Connection) processResponse(ctx context.Context, q Query, response *Response, span opentracing.Span) (r *Response, cur *Cursor, err error) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}

func (c *Connection) processErrorResponse(response *Response) *Cursor {
	_ = "STUB: not implemented"
	return nil
}

func (c *Connection) processAtomResponse(ctx context.Context, q Query, response *Response) (*Response, *Cursor, error) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}

func (c *Connection) processPartialResponse(ctx context.Context, q Query, response *Response) (*Response, *Cursor, error) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}

// Create a new cursor if needed

func (c *Connection) processSequenceResponse(ctx context.Context, q Query, response *Response) (*Response, *Cursor, error) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}

// Create a new cursor if needed

func (c *Connection) processWaitResponse(response *Response) (*Response, *Cursor, error) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}

func (c *Connection) setBad() { _ = "STUB: not implemented"; return }

func (c *Connection) isBad() bool { _ = "STUB: not implemented"; return false }

func (c *Connection) setClosed() { _ = "STUB: not implemented"; return }

func (c *Connection) isClosed() bool { _ = "STUB: not implemented"; return false }

func getReadRequest(list []tokenAndPromise, token int64) (tokenAndPromise, bool) {
	_ = "STUB: not implemented"
	return *new(tokenAndPromise), false
}

func getResponse(list []*Response, token int64) (*Response, bool) {
	_ = "STUB: not implemented"
	return nil, false
}

func removeReadRequest(list []tokenAndPromise, token int64) []tokenAndPromise {
	_ = "STUB: not implemented"
	return nil
}

func removeResponse(list []*Response, token int64) []*Response {
	_ = "STUB: not implemented"
	return nil
}
