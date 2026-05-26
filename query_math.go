package rethinkdb

import (
	p "gopkg.in/rethinkdb/rethinkdb-go.v6/ql2"
)

var (
	// MinVal represents the smallest possible value RethinkDB can store
	MinVal = constructRootTerm("MinVal", p.Term_MINVAL, []interface{}{}, map[string]interface{}{})
	// MaxVal represents the largest possible value RethinkDB can store
	MaxVal = constructRootTerm("MaxVal", p.Term_MAXVAL, []interface{}{}, map[string]interface{}{})
)

// Add sums two numbers or concatenates two arrays.
func (t Term) Add(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Add sums two numbers or concatenates two arrays.
func Add(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Sub subtracts two numbers.
func (t Term) Sub(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Sub subtracts two numbers.
func Sub(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Mul multiplies two numbers.
func (t Term) Mul(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Mul multiplies two numbers.
func Mul(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Div divides two numbers.
func (t Term) Div(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Div divides two numbers.
func Div(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Mod divides two numbers and returns the remainder.
func (t Term) Mod(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Mod divides two numbers and returns the remainder.
func Mod(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// And performs a logical and on two values.
func (t Term) And(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// And performs a logical and on two values.
func And(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Or performs a logical or on two values.
func (t Term) Or(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Or performs a logical or on two values.
func Or(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Eq returns true if two values are equal.
func (t Term) Eq(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Eq returns true if two values are equal.
func Eq(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Ne returns true if two values are not equal.
func (t Term) Ne(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Ne returns true if two values are not equal.
func Ne(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Gt returns true if the first value is greater than the second.
func (t Term) Gt(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Gt returns true if the first value is greater than the second.
func Gt(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Ge returns true if the first value is greater than or equal to the second.
func (t Term) Ge(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Ge returns true if the first value is greater than or equal to the second.
func Ge(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Lt returns true if the first value is less than the second.
func (t Term) Lt(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Lt returns true if the first value is less than the second.
func Lt(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Le returns true if the first value is less than or equal to the second.
func (t Term) Le(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Le returns true if the first value is less than or equal to the second.
func Le(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Not performs a logical not on a value.
func (t Term) Not(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Not performs a logical not on a value.
func Not(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// RandomOpts contains the optional arguments for the Random term.
type RandomOpts struct {
	Float interface{} `rethinkdb:"float,omitempty"`
}

func (o RandomOpts) toMap() map[string]interface{} { _ = "STUB: not implemented"; return nil }

// Random generates a random number between given (or implied) bounds. Random
// takes zero, one or two arguments.
//
// With zero arguments, the result will be a floating-point number in the range
// [0,1).
//
// With one argument x, the result will be in the range [0,x), and will be an
// integer unless the Float option is set to true. Specifying a floating point
// number without the Float option will raise an error.
//
// With two arguments x and y, the result will be in the range [x,y), and will
// be an integer unless the Float option is set to true. If x and y are equal an
// error will occur, unless the floating-point option has been specified, in
// which case x will be returned. Specifying a floating point number without the
// float option will raise an error.
//
// Note: Any integer responses can be be coerced to floating-points, when
// unmarshalling to a Go floating-point type. The last argument given will always
// be the ‘open’ side of the range,  but when generating a floating-point
// number, the ‘open’ side may be less than the ‘connClosed’ side.
func Random(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Look for options map

// Round causes the input number to be rounded the given value to the nearest whole integer.
func (t Term) Round(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Round causes the input number to be rounded the given value to the nearest whole integer.
func Round(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Ceil rounds the given value up, returning the smallest integer value greater
// than or equal to the given value (the value’s ceiling).
func (t Term) Ceil(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Ceil rounds the given value up, returning the smallest integer value greater
// than or equal to the given value (the value’s ceiling).
func Ceil(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Floor rounds the given value down, returning the largest integer value less
// than or equal to the given value (the value’s floor).
func (t Term) Floor(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Floor rounds the given value down, returning the largest integer value less
// than or equal to the given value (the value’s floor).
func Floor(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }
