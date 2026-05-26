package rethinkdb

// Map transform each element of the sequence by applying the given mapping
// function. It takes two arguments, a sequence and a function of type
// `func (r.Term) interface{}`.
//
// For example this query doubles each element in an array:
//
//	r.Map([]int{1,3,6}, func (row r.Term) interface{} {
//	    return row.Mul(2)
//	})
func Map(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Map transforms each element of the sequence by applying the given mapping
// function. It takes one argument of type `func (r.Term) interface{}`.
//
// For example this query doubles each element in an array:
//
//	r.Expr([]int{1,3,6}).Map(func (row r.Term) interface{} {
//	    return row.Mul(2)
//	})
func (t Term) Map(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// WithFields takes a sequence of objects and a list of fields. If any objects in the
// sequence don't have all of the specified fields, they're dropped from the
// sequence. The remaining objects have the specified fields plucked out.
// (This is identical to `HasFields` followed by `Pluck` on a sequence.)
func (t Term) WithFields(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// ConcatMap concatenates one or more elements into a single sequence using a
// mapping function. ConcatMap works in a similar fashion to Map, applying the
// given function to each element in a sequence, but it will always return a
// single sequence.
func (t Term) ConcatMap(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// OrderByOpts contains the optional arguments for the OrderBy term
type OrderByOpts struct {
	Index interface{} `rethinkdb:"index,omitempty"`
}

func (o OrderByOpts) toMap() map[string]interface{} { _ = "STUB: not implemented"; return nil }

// OrderBy sorts the sequence by document values of the given key(s). To specify
// the ordering, wrap the attribute with either r.Asc or r.Desc (defaults to
// ascending).
//
// Sorting without an index requires the server to hold the sequence in memory,
// and is limited to 100,000 documents (or the setting of the ArrayLimit option
// for run). Sorting with an index can be done on arbitrarily large tables, or
// after a between command using the same index.
func (t Term) OrderBy(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Look for options map

// Desc is used by the OrderBy term to specify the ordering to be descending.
func Desc(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Asc is used by the OrderBy term to specify that the ordering be ascending (the
// default).
func Asc(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Skip skips a number of elements from the head of the sequence.
func (t Term) Skip(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Limit ends the sequence after the given number of elements.
func (t Term) Limit(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// SliceOpts contains the optional arguments for the Slice term
type SliceOpts struct {
	LeftBound  interface{} `rethinkdb:"left_bound,omitempty"`
	RightBound interface{} `rethinkdb:"right_bound,omitempty"`
}

func (o SliceOpts) toMap() map[string]interface{} { _ = "STUB: not implemented"; return nil }

// Slice trims the sequence to within the bounds provided.
func (t Term) Slice(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Look for options map

// AtIndex gets a single field from an object or the nth element from a sequence.
func (t Term) AtIndex(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Nth gets the nth element from a sequence.
func (t Term) Nth(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// OffsetsOf gets the indexes of an element in a sequence. If the argument is a
// predicate, get the indexes of all elements matching it.
func (t Term) OffsetsOf(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// IsEmpty tests if a sequence is empty.
func (t Term) IsEmpty(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// UnionOpts contains the optional arguments for the Slice term
type UnionOpts struct {
	Interleave interface{} `rethinkdb:"interleave,omitempty"`
}

func (o UnionOpts) toMap() map[string]interface{} { _ = "STUB: not implemented"; return nil }

// Union concatenates two sequences.
func Union(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Union concatenates two sequences.
func (t Term) Union(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// UnionWithOpts like Union concatenates two sequences however allows for optional
// arguments to be passed.
func UnionWithOpts(optArgs UnionOpts, args ...interface{}) Term {
	_ = "STUB: not implemented"
	return *new(Term)
}

// UnionWithOpts like Union concatenates two sequences however allows for optional
// arguments to be passed.
func (t Term) UnionWithOpts(optArgs UnionOpts, args ...interface{}) Term {
	_ = "STUB: not implemented"
	return *new(Term)
}

// Sample selects a given number of elements from a sequence with uniform random
// distribution. Selection is done without replacement.
func (t Term) Sample(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }
