package rethinkdb

import (
	p "gopkg.in/rethinkdb/rethinkdb-go.v6/ql2"
)

// Helper functions for constructing terms

// constructRootTerm is an alias for creating a new term.
func constructRootTerm(name string, termType p.Term_TermType, args []interface{}, optArgs map[string]interface{}) Term {
	_ = "STUB: not implemented"
	return *new(Term)
}

// constructMethodTerm is an alias for creating a new term. Unlike constructRootTerm
// this function adds the previous expression in the tree to the argument list to
// create a method term.
func constructMethodTerm(prevVal Term, name string, termType p.Term_TermType, args []interface{}, optArgs map[string]interface{}) Term {
	_ = "STUB: not implemented"
	return *new(Term)
}

// Helper functions for creating internal RQL types

func newQuery(t Term, qopts map[string]interface{}, copts *ConnectOpts) (q Query, err error) {
	_ = "STUB: not implemented"
	return *new(Query), nil
}

// Construct query

// makeArray takes a slice of terms and produces a single MAKE_ARRAY term
func makeArray(args termsList) Term { _ = "STUB: not implemented"; return *new(Term) }

// makeObject takes a map of terms and produces a single MAKE_OBJECT term
func makeObject(args termsObj) Term { _ = "STUB: not implemented"; return *new(Term) }

var nextVarID int64

func makeFunc(f interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Get a slice of the VARs to use as the function arguments

// make sure all input arguments are of type Term

func funcWrap(value interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

func funcWrapArgs(args []interface{}) []interface{} { _ = "STUB: not implemented"; return nil }

// implVarScan recursively checks a value to see if it contains an
// IMPLICIT_VAR term. If it does it returns true
func implVarScan(value Term) bool { _ = "STUB: not implemented"; return false }

// Convert an opt args struct to a map.
func optArgsToMap(optArgs OptArgs) map[string]interface{} { _ = "STUB: not implemented"; return nil }

// Convert a list into a slice of terms
func convertTermList(l []interface{}) termsList { _ = "STUB: not implemented"; return *new(termsList) }

// Convert a map into a map of terms
func convertTermObj(o map[string]interface{}) termsObj {
	_ = "STUB: not implemented"
	return *new(termsObj)
}

// Helper functions for debugging

func allArgsToStringSlice(args termsList, optArgs termsObj) []string {
	_ = "STUB: not implemented"
	return nil
}

func argsToStringSlice(args termsList) []string { _ = "STUB: not implemented"; return nil }

func optArgsToStringSlice(optArgs termsObj) []string { _ = "STUB: not implemented"; return nil }

func splitAddress(address string) (hostname string, port int) {
	_ = "STUB: not implemented"
	return "", 0
}

func encode(data interface{}) (interface{}, error) { _ = "STUB: not implemented"; return nil, nil }

// shouldRetryQuery checks the result of a query and returns true if the query
// should be retried
func shouldRetryQuery(q Query, err error) bool { _ = "STUB: not implemented"; return false }
