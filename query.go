package rethinkdb

import (
	"context"

	p "gopkg.in/rethinkdb/rethinkdb-go.v6/ql2"
)

// A Query represents a query ready to be sent to the database, A Query differs
// from a Term as it contains both a query type and token. These values are used
// by the database to determine if the query is continuing a previous request
// and also allows the driver to identify the response as they can come out of
// order.
type Query struct {
	Type      p.Query_QueryType
	Token     int64
	Term      *Term
	Opts      map[string]interface{}
	builtTerm interface{}
}

func (q *Query) Build() []interface{} { _ = "STUB: not implemented"; return nil }

// Clone opts and remove custom rethinkdb options

type termsList []Term
type termsObj map[string]Term

// A Term represents a query that is being built. Terms consist of a an array of
// "sub-terms" and a term type. When a Term is a sub-term the first element of
// the terms data is its parent Term.
//
// When built the term becomes a JSON array, for more information on the format
// see http://rethinkdb.com/docs/writing-drivers/.
type Term struct {
	name           string
	rawQuery       bool
	rootTerm       bool
	termType       p.Term_TermType
	data           interface{}
	args           []Term
	optArgs        map[string]Term
	lastErr        error
	isMockAnything bool
}

func (t Term) compare(t2 Term, varMap map[int64]int64) bool {
	_ = "STUB: not implemented"
	return false
}

// Functions need to be compared differently as each variable
// will have a different var ID so first try to create a mapping
// between the two sets of IDs

// When comparing vars use our var map

// build takes the query tree and prepares it to be sent as a JSON
// expression
func (t Term) Build() (interface{}, error) { _ = "STUB: not implemented"; return nil, nil }

// String returns a string representation of the query tree
func (t Term) String() string { _ = "STUB: not implemented"; return "" }

// Get string representation of each argument

// OptArgs is an interface used to represent a terms optional arguments. All
// optional argument types have a toMap function, the returned map can be encoded
// and sent as part of the query.
type OptArgs interface {
	toMap() map[string]interface{}
}

func (t Term) OptArgs(args interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

type QueryExecutor interface {
	IsConnected() bool
	Query(context.Context, Query) (*Cursor, error)
	Exec(context.Context, Query) error

	newQuery(t Term, opts map[string]interface{}) (Query, error)
}

// WriteResponse is a helper type used when dealing with the response of a
// write query. It is also returned by the RunWrite function.
type WriteResponse struct {
	Errors        int              `rethinkdb:"errors"`
	Inserted      int              `rethinkdb:"inserted"`
	Updated       int              `rethinkdb:"updated"`
	Unchanged     int              `rethinkdb:"unchanged"`
	Replaced      int              `rethinkdb:"replaced"`
	Renamed       int              `rethinkdb:"renamed"`
	Skipped       int              `rethinkdb:"skipped"`
	Deleted       int              `rethinkdb:"deleted"`
	Created       int              `rethinkdb:"created"`
	DBsCreated    int              `rethinkdb:"dbs_created"`
	TablesCreated int              `rethinkdb:"tables_created"`
	Dropped       int              `rethinkdb:"dropped"`
	DBsDropped    int              `rethinkdb:"dbs_dropped"`
	TablesDropped int              `rethinkdb:"tables_dropped"`
	GeneratedKeys []string         `rethinkdb:"generated_keys"`
	FirstError    string           `rethinkdb:"first_error"` // populated if Errors > 0
	ConfigChanges []ChangeResponse `rethinkdb:"config_changes"`
	Changes       []ChangeResponse
}

// ChangeResponse is a helper type used when dealing with changefeeds. The type
// contains both the value before the query and the new value.
type ChangeResponse struct {
	NewValue  interface{} `rethinkdb:"new_val,omitempty"`
	OldValue  interface{} `rethinkdb:"old_val,omitempty"`
	State     string      `rethinkdb:"state,omitempty"`
	Error     string      `rethinkdb:"error,omitempty"`
	Type      string      `rethinkdb:"type,omitempty"`
	OldOffset int         `rethinkdb:"old_offset,omitempty"`
	NewOffset int         `rethinkdb:"new_offset,omitempty"`
}

// RunOpts contains the optional arguments for the Run function.
type RunOpts struct {
	DB                  interface{} `rethinkdb:"db,omitempty"`
	Db                  interface{} `rethinkdb:"db,omitempty"` // Deprecated
	Profile             interface{} `rethinkdb:"profile,omitempty"`
	Durability          interface{} `rethinkdb:"durability,omitempty"`
	UseOutdated         interface{} `rethinkdb:"use_outdated,omitempty"` // Deprecated
	ArrayLimit          interface{} `rethinkdb:"array_limit,omitempty"`
	TimeFormat          interface{} `rethinkdb:"time_format,omitempty"`
	GroupFormat         interface{} `rethinkdb:"group_format,omitempty"`
	BinaryFormat        interface{} `rethinkdb:"binary_format,omitempty"`
	GeometryFormat      interface{} `rethinkdb:"geometry_format,omitempty"`
	ReadMode            interface{} `rethinkdb:"read_mode,omitempty"`
	ChangefeedQueueSize interface{} `rethinkdb:"changefeed_queue_size,omitempty"`

	MinBatchRows              interface{} `rethinkdb:"min_batch_rows,omitempty"`
	MaxBatchRows              interface{} `rethinkdb:"max_batch_rows,omitempty"`
	MaxBatchBytes             interface{} `rethinkdb:"max_batch_bytes,omitempty"`
	MaxBatchSeconds           interface{} `rethinkdb:"max_batch_seconds,omitempty"`
	FirstBatchScaledownFactor interface{} `rethinkdb:"first_batch_scaledown_factor,omitempty"`

	Context context.Context `rethinkdb:"-"`
}

func (o RunOpts) toMap() map[string]interface{} { _ = "STUB: not implemented"; return nil }

// Run runs a query using the given connection.
//
//		rows, err := query.Run(sess)
//		if err != nil {
//			// error
//		}
//
//	 var doc MyDocumentType
//		for rows.Next(&doc) {
//	     // Do something with document
//		}
func (t Term) Run(s QueryExecutor, optArgs ...RunOpts) (*Cursor, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// if it's nil connection will form context from connection opts

// RunWrite runs a query using the given connection but unlike Run automatically
// scans the result into a variable of type WriteResponse. This function should be used
// if you are running a write query (such as Insert,  Update, TableCreate, etc...).
//
// If an error occurs when running the write query the first error is returned.
//
//	res, err := r.DB("database").Table("table").Insert(doc).RunWrite(sess)
func (t Term) RunWrite(s QueryExecutor, optArgs ...RunOpts) (WriteResponse, error) {
	_ = "STUB: not implemented"
	return *new(WriteResponse), nil
}

// ReadOne is a shortcut method that runs the query on the given connection
// and reads one response from the cursor before closing it.
//
// It returns any errors encountered from running the query or reading the response
func (t Term) ReadOne(dest interface{}, s QueryExecutor, optArgs ...RunOpts) error {
	_ = "STUB: not implemented"
	return nil
}

// ReadAll is a shortcut method that runs the query on the given connection
// and reads all of the responses from the cursor before closing it.
//
// It returns any errors encountered from running the query or reading the responses
func (t Term) ReadAll(dest interface{}, s QueryExecutor, optArgs ...RunOpts) error {
	_ = "STUB: not implemented"
	return nil
}

// ExecOpts contains the optional arguments for the Exec function and  inherits
// its options from RunOpts, the only difference is the addition of the NoReply
// field.
//
// When NoReply is true it causes the driver not to wait to receive the result
// and return immediately.
type ExecOpts struct {
	DB             interface{} `rethinkdb:"db,omitempty"`
	Db             interface{} `rethinkdb:"db,omitempty"` // Deprecated
	Profile        interface{} `rethinkdb:"profile,omitempty"`
	Durability     interface{} `rethinkdb:"durability,omitempty"`
	UseOutdated    interface{} `rethinkdb:"use_outdated,omitempty"` // Deprecated
	ArrayLimit     interface{} `rethinkdb:"array_limit,omitempty"`
	TimeFormat     interface{} `rethinkdb:"time_format,omitempty"`
	GroupFormat    interface{} `rethinkdb:"group_format,omitempty"`
	BinaryFormat   interface{} `rethinkdb:"binary_format,omitempty"`
	GeometryFormat interface{} `rethinkdb:"geometry_format,omitempty"`

	MinBatchRows              interface{} `rethinkdb:"min_batch_rows,omitempty"`
	MaxBatchRows              interface{} `rethinkdb:"max_batch_rows,omitempty"`
	MaxBatchBytes             interface{} `rethinkdb:"max_batch_bytes,omitempty"`
	MaxBatchSeconds           interface{} `rethinkdb:"max_batch_seconds,omitempty"`
	FirstBatchScaledownFactor interface{} `rethinkdb:"first_batch_scaledown_factor,omitempty"`

	NoReply interface{} `rethinkdb:"noreply,omitempty"`

	Context context.Context `rethinkdb:"-"`
}

func (o ExecOpts) toMap() map[string]interface{} { _ = "STUB: not implemented"; return nil }

// Exec runs the query but does not return the result. Exec will still wait for
// the response to be received unless the NoReply field is true.
//
//	err := r.DB("database").Table("table").Insert(doc).Exec(sess, r.ExecOpts{
//		NoReply: true,
//	})
func (t Term) Exec(s QueryExecutor, optArgs ...ExecOpts) error {
	_ = "STUB: not implemented"
	return nil
}

// if it's nil connection will form context from connection opts
