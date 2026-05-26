// This code is based on encoding/json and gorilla/schema

package encoding

import (
	"reflect"
)

var (
	Tags []string
)

const (
	TagName       = "rethinkdb"
	OldTagName    = "gorethink"
	JSONTagName   = "json"
	RefTagName    = "rethinkdb_ref"
	OldRefTagName = "gorethink_ref"
)

// tagOptions is the string following a comma in a struct field's
// tag, or the empty string. It does not include the leading comma.
type tagOptions string

func getTag(sf reflect.StructField) string { _ = "STUB: not implemented"; return "" }

func getRefTag(sf reflect.StructField) string { _ = "STUB: not implemented"; return "" }

// parseTag splits a struct field's tag into its name and
// comma-separated options.
func parseTag(tag string) (string, tagOptions) {
	_ = "STUB: not implemented"
	return "", *new(tagOptions)
}

func parseCompoundIndex(tag string) (string, int, bool) {
	_ = "STUB: not implemented"
	return "", 0, false
}

func isValidTag(s string) bool { _ = "STUB: not implemented"; return false }

// Backslash and quote chars are reserved, but
// otherwise any punctuation chars are allowed
// in a tag name.

// Contains returns whether checks that a comma-separated list of options
// contains a particular substr flag. substr must be surrounded by a
// string boundary or commas.
func (o tagOptions) Contains(optionName string) bool { _ = "STUB: not implemented"; return false }
