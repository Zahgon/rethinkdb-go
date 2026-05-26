package reql_tests

import (
	"math"
	"regexp"
	"time"

	"github.com/stretchr/testify/suite"
	r "gopkg.in/rethinkdb/rethinkdb-go.v6"
	"gopkg.in/rethinkdb/rethinkdb-go.v6/internal/compare"
)

func maybeRun(query interface{}, session *r.Session, opts r.RunOpts) interface{} {
	_ = "STUB: not implemented"
	return nil
}

// If this is a changefeed then return the cursor without attempting
// to read any documents

func runAndAssert(suite suite.Suite, expected, v interface{}, session *r.Session, opts r.RunOpts) {
	_ = "STUB: not implemented"
	return
}

func fetchAndAssert(suite suite.Suite, expected, result interface{}, count int) {
	_ = "STUB: not implemented"
	return
}

func maybeLen(v interface{}) interface{} { _ = "STUB: not implemented"; return nil }

func assertExpected(suite suite.Suite, expected interface{}, obtainedCursor *r.Cursor, obtainedErr error) {
	_ = "STUB: not implemented"
	return
}

func assert(suite suite.Suite, expected compare.Expected, obtainedCursor *r.Cursor, obtainedErr error) {
	_ = "STUB: not implemented"
	return
}

// If expected value is nil then ensure cursor is nil (assume that an
// invalid reflect value is because expected value is nil)

// Decode byte slices slightly differently

func int_cmp(i int) int { _ = "STUB: not implemented"; return 0 }

func float_cmp(i float64) float64 { _ = "STUB: not implemented"; return 0 }

func arrlen(length int, vs ...interface{}) []interface{} { _ = "STUB: not implemented"; return nil }

func str(v interface{}) string { _ = "STUB: not implemented"; return "" }

func wait(s int) interface{} { _ = "STUB: not implemented"; return nil }

type Err struct {
	Type    string
	Message string
	Regex   string
}

var exceptionRegex = regexp.MustCompile("^(?P<message>[^\n]*?)((?: in:)?\n|\nFailed assertion:)(?s).*$")

func (expected Err) assert(suite suite.Suite, obtainerCursor *r.Cursor, obtainedErr error) {
	_ = "STUB: not implemented"
	// If the error is nil then attempt to read from the cursor and see if an
	// error is returned
	return
}

func err(errType, message string) Err { _ = "STUB: not implemented"; return *new(Err) }

func err_regex(errType, expr string) Err { _ = "STUB: not implemented"; return *new(Err) }

var Ast = struct {
	RqlTzinfo     func(tz string) *time.Location
	Fromtimestamp func(ts float64, loc *time.Location) time.Time
	Now           func() time.Time
}{
	func(tz string) *time.Location {
		t, _ := time.Parse("-07:00 UTC", tz+" UTC")

		return t.Location()
	},
	func(ts float64, loc *time.Location) time.Time {
		sec, nsec := math.Modf(ts)

		return time.Unix(int64(sec), int64(nsec*1000)*1000000).In(loc)
	},
	time.Now,
}

func UTCTimeZone() *time.Location { _ = "STUB: not implemented"; return nil }

func PacificTimeZone() *time.Location { _ = "STUB: not implemented"; return nil }

var FloatInfo = struct {
	Min, Max float64
}{math.SmallestNonzeroFloat64, math.MaxFloat64}

var sys = struct {
	FloatInfo struct {
		Min, Max float64
	}
}{FloatInfo}
