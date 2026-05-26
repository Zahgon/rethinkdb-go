package rethinkdb

// Expr converts any value to an expression and is also used by many other terms
// such as Insert and Update. This function can convert the following basic Go
// types (bool, int, uint, string, float) and even pointers, maps and structs.
//
// When evaluating structs they are encoded into a map before being sent to the
// server. Each exported field is added to the map unless
//
//   - the field's tag is "-", or
//   - the field is empty and its tag specifies the "omitempty" option.
//
// Each fields default name in the map is the field name but can be specified
// in the struct field's tag value. The "rethinkdb" key in the struct field's
// tag value is the key name, followed by an optional comma and options. Examples:
//
//	// Field is ignored by this package.
//	Field int `rethinkdb:"-"`
//	// Field appears as key "myName".
//	Field int `rethinkdb:"myName"`
//	// Field appears as key "myName" and
//	// the field is omitted from the object if its value is empty,
//	// as defined above.
//	Field int `rethinkdb:"myName,omitempty"`
//	// Field appears as key "Field" (the default), but
//	// the field is skipped if empty.
//	// Note the leading comma.
//	Field int `rethinkdb:",omitempty"`
func Expr(val interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Use reflection to check for other types

// Check if slice is a byte slice

// JSOpts contains the optional arguments for the JS term
type JSOpts struct {
	Timeout interface{} `rethinkdb:"timeout,omitempty"`
}

func (o JSOpts) toMap() map[string]interface{} { _ = "STUB: not implemented"; return nil }

// JS creates a JavaScript expression which is evaluated by the database when
// running the query.
func JS(jssrc interface{}, optArgs ...JSOpts) Term { _ = "STUB: not implemented"; return *new(Term) }

// HTTPOpts contains the optional arguments for the HTTP term
type HTTPOpts struct {
	// General Options
	Timeout      interface{} `rethinkdb:"timeout,omitempty"`
	Reattempts   interface{} `rethinkdb:"reattempts,omitempty"`
	Redirects    interface{} `rethinkdb:"redirect,omitempty"`
	Verify       interface{} `rethinkdb:"verify,omitempty"`
	ResultFormat interface{} `rethinkdb:"result_format,omitempty"`

	// Request Options
	Method interface{} `rethinkdb:"method,omitempty"`
	Auth   interface{} `rethinkdb:"auth,omitempty"`
	Params interface{} `rethinkdb:"params,omitempty"`
	Header interface{} `rethinkdb:"header,omitempty"`
	Data   interface{} `rethinkdb:"data,omitempty"`

	// Pagination
	Page      interface{} `rethinkdb:"page,omitempty"`
	PageLimit interface{} `rethinkdb:"page_limit,omitempty"`
}

func (o HTTPOpts) toMap() map[string]interface{} { _ = "STUB: not implemented"; return nil }

// HTTP retrieves data from the specified URL over HTTP. The return type depends
// on the resultFormat option, which checks the Content-Type of the response by
// default.
func HTTP(url interface{}, optArgs ...HTTPOpts) Term { _ = "STUB: not implemented"; return *new(Term) }

// JSON parses a JSON string on the server.
func JSON(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Error throws a runtime error. If called with no arguments inside the second argument
// to `default`, re-throw the current error.
func Error(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Args is a special term used to splice an array of arguments into another term.
// This is useful when you want to call a variadic term such as GetAll with a set
// of arguments provided at runtime.
func Args(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Binary encapsulates binary data within a query.
//
// The type of data binary accepts depends on the client language. In Go, it
// expects either a byte array/slice or a bytes.Buffer.
//
// Only a limited subset of ReQL commands may be chained after binary:
//   - coerceTo can coerce binary objects to string types
//   - count will return the number of bytes in the object
//   - slice will treat bytes like array indexes (i.e., slice(10,20) will return bytes 10–19)
//   - typeOf returns PTYPE<BINARY>
//   - info will return information on a binary object.
func Binary(data interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

func binaryTerm(data string) Term { _ = "STUB: not implemented"; return *new(Term) }

// Do evaluates the expr in the context of one or more value bindings. The type of
// the result is the type of the value returned from expr.
func (t Term) Do(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Do evaluates the expr in the context of one or more value bindings. The type of
// the result is the type of the value returned from expr.
func Do(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Branch evaluates one of two control paths based on the value of an expression.
// branch is effectively an if renamed due to language constraints.
//
// The type of the result is determined by the type of the branch that gets executed.
func Branch(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Branch evaluates one of two control paths based on the value of an expression.
// branch is effectively an if renamed due to language constraints.
//
// The type of the result is determined by the type of the branch that gets executed.
func (t Term) Branch(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// ForEach loops over a sequence, evaluating the given write query for each element.
//
// It takes one argument of type `func (r.Term) interface{}`, for
// example clones a table:
//
//	r.Table("table").ForEach(func (row r.Term) interface{} {
//	    return r.Table("new_table").Insert(row)
//	})
func (t Term) ForEach(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Range generates a stream of sequential integers in a specified range. It
// accepts 0, 1, or 2 arguments, all of which should be numbers.
func Range(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Default handles non-existence errors. Tries to evaluate and return its first argument.
// If an error related to the absence of a value is thrown in the process, or if
// its first argument returns null, returns its second argument. (Alternatively,
// the second argument may be a function which will be called with either the
// text of the non-existence error or null.)
func (t Term) Default(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// CoerceTo converts a value of one type into another.
//
// You can convert: a selection, sequence, or object into an ARRAY, an array of
// pairs into an OBJECT, and any DATUM into a STRING.
func (t Term) CoerceTo(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// TypeOf gets the type of a value.
func TypeOf(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// TypeOf gets the type of a value.
func (t Term) TypeOf(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// ToJSON converts a ReQL value or object to a JSON string.
func (t Term) ToJSON() Term { _ = "STUB: not implemented"; return *new(Term) }

// Info gets information about a RQL value.
func (t Term) Info(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// UUID returns a UUID (universally unique identifier), a string that can be used
// as a unique ID. If a string is passed to uuid as an argument, the UUID will be
// deterministic, derived from the string’s SHA-1 hash.
func UUID(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// RawQuery creates a new query from a JSON string, this bypasses any encoding
// done by RethinkDB-go. The query should not contain the query type or any options
// as this should be handled using the normal driver API.
//
// THis query will only work if this is the only term in the query.
func RawQuery(q []byte) Term { _ = "STUB: not implemented"; return *new(Term) }
