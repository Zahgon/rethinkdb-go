package rethinkdb

import (
	"net"
	"sync"
	"time"

	"context"
)

// Mocking is based on the amazing package github.com/stretchr/testify

// testingT is an interface wrapper around *testing.T
type testingT interface {
	Logf(format string, args ...interface{})
	Errorf(format string, args ...interface{})
	FailNow()
}

// MockAnything can be used in place of any term, this is useful when you want
// mock similar queries or queries that you don't quite know the exact structure
// of.
func MockAnything() Term { _ = "STUB: not implemented"; return *new(Term) }

func (t Term) MockAnything() Term { _ = "STUB: not implemented"; return *new(Term) }

// MockQuery represents a mocked query and is used for setting expectations,
// as well as recording activity.
type MockQuery struct {
	parent *Mock

	// Holds the query and term
	Query Query

	// Holds the JSON representation of query
	BuiltQuery []byte

	// Holds the response that should be returned when this method is executed.
	Response interface{}

	// Holds the error that should be returned when this method is executed.
	Error error

	// The number of times to return the return arguments when setting
	// expectations. 0 means to always return the value.
	Repeatability int

	// Holds a channel that will be used to block the Return until it either
	// recieves a message or is connClosed. nil means it returns immediately.
	WaitFor <-chan time.Time

	// Amount of times this query has been executed
	executed int
}

func newMockQuery(parent *Mock, q Query) *MockQuery {
	_ = "STUB: not implemented"
	// Build and marshal term
	return nil
}

func newMockQueryFromTerm(parent *Mock, t Term, opts map[string]interface{}) *MockQuery {
	_ = "STUB: not implemented"
	return nil
}

func (mq *MockQuery) lock() { _ = "STUB: not implemented"; return }

func (mq *MockQuery) unlock() { _ = "STUB: not implemented"; return }

// Return specifies the return arguments for the expectation.
//
//	mock.On(r.Table("test")).Return(nil, errors.New("failed"))
//
// values of `chan []interface{}` type will turn to delayed data that produce data
// when there is an elements available on the channel. These elements are chunk of responses.
// Values of `func() []interface{}` type will produce data by calling the function. E.g.
// Closing channel or returning nil from func means end of data.
//
//	f := func() []interface{} { return []interface{}{1, 2} }
//	mock.On(r.Table("test1")).Return(f)
//
//	ch := make(chan []interface{})
//	mock.On(r.Table("test1")).Return(ch)
//
//	Running the query above will block until a value is pushed onto ch.
func (mq *MockQuery) Return(response interface{}, err error) *MockQuery {
	_ = "STUB: not implemented"
	return nil
}

// Once indicates that that the mock should only return the value once.
//
//	mock.On(r.Table("test")).Return(result, nil).Once()
func (mq *MockQuery) Once() *MockQuery {
	_ = "STUB: not implemented"

	// Twice indicates that that the mock should only return the value twice.
	//
	//	mock.On(r.Table("test")).Return(result, nil).Twice()
	return nil
}

func (mq *MockQuery) Twice() *MockQuery {
	_ = "STUB: not implemented"

	// Times indicates that that the mock should only return the indicated number
	// of times.
	//
	//	mock.On(r.Table("test")).Return(result, nil).Times(5)
	return nil
}

func (mq *MockQuery) Times(i int) *MockQuery { _ = "STUB: not implemented"; return nil }

// WaitUntil sets the channel that will block the mock's return until its connClosed
// or a message is received.
//
//	mock.On(r.Table("test")).WaitUntil(time.After(time.Second))
func (mq *MockQuery) WaitUntil(w <-chan time.Time) *MockQuery {
	_ = "STUB: not implemented"
	return nil
}

// After sets how long to block until the query returns
//
//	mock.On(r.Table("test")).After(time.Second)
func (mq *MockQuery) After(d time.Duration) *MockQuery { _ = "STUB: not implemented"; return nil }

// On chains a new expectation description onto the mocked interface. This
// allows syntax like.
//
//	Mock.
//	   On(r.Table("test")).Return(result, nil).
//	   On(r.Table("test2")).Return(nil, errors.New("Some Error"))
func (mq *MockQuery) On(t Term) *MockQuery { _ = "STUB: not implemented"; return nil }

// Mock is used to mock query execution and verify that the expected queries are
// being executed. Mocks are used by creating an instance using NewMock and then
// passing this when running your queries instead of a session. For example:
//
//	mock := r.NewMock()
//	mock.On(r.Table("test")).Return([]interface{}{data}, nil)
//
//	cursor, err := r.Table("test").Run(mock)
//
//	mock.AssertExpectations(t)
type Mock struct {
	mu   sync.Mutex
	opts ConnectOpts

	ExpectedQueries []*MockQuery
	Queries         []MockQuery
}

// NewMock creates an instance of Mock, you can optionally pass ConnectOpts to
// the function, if passed any mocked query will be generated using those
// options.
func NewMock(opts ...ConnectOpts) *Mock { _ = "STUB: not implemented"; return nil }

// On starts a description of an expectation of the specified query
// being executed.
//
//	mock.On(r.Table("test"))
func (m *Mock) On(t Term, opts ...map[string]interface{}) *MockQuery {
	_ = "STUB: not implemented"
	return nil
}

// AssertExpectations asserts that everything specified with On and Return was
// in fact executed as expected. Queries may have been executed in any order.
func (m *Mock) AssertExpectations(t testingT) bool { _ = "STUB: not implemented"; return false }

// iterate through each expectation

// AssertNumberOfExecutions asserts that the query was executed expectedExecutions times.
func (m *Mock) AssertNumberOfExecutions(t testingT, expectedQuery *MockQuery, expectedExecutions int) bool {
	_ = "STUB: not implemented"
	return false
}

// if bytes.Equal(query.BuiltQuery, expectedQuery.BuiltQuery) {

// AssertExecuted asserts that the method was executed.
// It can produce a false result when an argument is a pointer type and the underlying value changed after executing the mocked method.
func (m *Mock) AssertExecuted(t testingT, expectedQuery *MockQuery) bool {
	_ = "STUB: not implemented"
	return false
}

// AssertNotExecuted asserts that the method was not executed.
// It can produce a false result when an argument is a pointer type and the underlying value changed after executing the mocked method.
func (m *Mock) AssertNotExecuted(t testingT, expectedQuery *MockQuery) bool {
	_ = "STUB: not implemented"
	return false
}

func (m *Mock) IsConnected() bool { _ = "STUB: not implemented"; return false }

func (m *Mock) Query(ctx context.Context, q Query) (*Cursor, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// add the query

// block if specified

// Return error without building cursor if non-nil

// Build cursor and return

func (m *Mock) Exec(ctx context.Context, q Query) error { _ = "STUB: not implemented"; return nil }

func (m *Mock) newQuery(t Term, opts map[string]interface{}) (Query, error) {
	_ = "STUB: not implemented"
	return *new(Query), nil
}

func (m *Mock) findExpectedQuery(q Query) (int, *MockQuery) {
	_ = "STUB: not implemented"
	return 0, nil
}

// if bytes.Equal(query.BuiltQuery, builtQuery) && query.Repeatability > -1 {

func (m *Mock) queryWasExecuted(expectedQuery *MockQuery) bool {
	_ = "STUB: not implemented"
	return false
}

// if bytes.Equal(query.BuiltQuery, expectedQuery.BuiltQuery) {

// we didn't find the expected query

func (m *Mock) expectedQueries() []*MockQuery { _ = "STUB: not implemented"; return nil }

func (m *Mock) queries() []MockQuery { _ = "STUB: not implemented"; return nil }

type mockConn struct {
	mu          sync.Mutex
	value       []byte
	tokens      chan int64
	valueGetter func() []interface{}
}

func newMockConn(response interface{}) *mockConn { _ = "STUB: not implemented"; return nil }

func funcGetter(responses []interface{}) func() []interface{} {
	_ = "STUB: not implemented"
	return nil
}

func (c *mockConn) Read(b []byte) (n int, err error) { _ = "STUB: not implemented"; return 0, nil }

func (c *mockConn) Write(b []byte) (n int, err error) { _ = "STUB: not implemented"; return 0, nil }

func (c *mockConn) Close() error                       { _ = "STUB: not implemented"; return nil }
func (c *mockConn) LocalAddr() net.Addr                { _ = "STUB: not implemented"; return *new(net.Addr) }
func (c *mockConn) RemoteAddr() net.Addr               { _ = "STUB: not implemented"; return *new(net.Addr) }
func (c *mockConn) SetDeadline(t time.Time) error      { _ = "STUB: not implemented"; return nil }
func (c *mockConn) SetReadDeadline(t time.Time) error  { _ = "STUB: not implemented"; return nil }
func (c *mockConn) SetWriteDeadline(t time.Time) error { _ = "STUB: not implemented"; return nil }
