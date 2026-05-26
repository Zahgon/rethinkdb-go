package rethinkdb

// InnerJoin returns the inner product of two sequences (e.g. a table, a filter result)
// filtered by the predicate. The query compares each row of the left sequence
// with each row of the right sequence to find all pairs of rows which satisfy
// the predicate. When the predicate is satisfied, each matched pair of rows
// of both sequences are combined into a result row.
func (t Term) InnerJoin(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// OuterJoin computes a left outer join by retaining each row in the left table even
// if no match was found in the right table.
func (t Term) OuterJoin(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// EqJoinOpts contains the optional arguments for the EqJoin term.
type EqJoinOpts struct {
	Index   interface{} `rethinkdb:"index,omitempty"`
	Ordered interface{} `rethinkdb:"ordered,omitempty"`
}

func (o EqJoinOpts) toMap() map[string]interface{} { _ = "STUB: not implemented"; return nil }

// EqJoin is an efficient join that looks up elements in the right table by primary key.
//
// Optional arguments: "index" (string - name of the index to use in right table instead of the primary key)
func (t Term) EqJoin(left, right interface{}, optArgs ...EqJoinOpts) Term {
	_ = "STUB: not implemented"
	return *new(Term)
}

// Zip is used to 'zip' up the result of a join by merging the 'right' fields into 'left'
// fields of each member of the sequence.
func (t Term) Zip(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }
