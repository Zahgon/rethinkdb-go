package tests

import (
	test "gopkg.in/check.v1"

	"gopkg.in/rethinkdb/rethinkdb-go.v6/types"
)

type jsonChecker struct {
	*test.CheckerInfo
}

func (j jsonChecker) Check(params []interface{}, names []string) (result bool, error string) {
	_ = "STUB: not implemented"
	return false, ""
}

// JsonEquals compares two interface{} objects by converting them to JSON and
// seeing if the strings match
var JsonEquals = &jsonChecker{
	&test.CheckerInfo{Name: "JsonEquals", Params: []string{"obtained", "expected"}},
}

type geometryChecker struct {
	*test.CheckerInfo
}

func (j geometryChecker) Check(params []interface{}, names []string) (result bool, error string) {
	_ = "STUB: not implemented"
	return false, ""
}

// geometryEquals compares two geometry values, all coordinates are compared with a small amount of tolerance
var geometryEquals = &geometryChecker{
	&test.CheckerInfo{Name: "geometryEquals", Params: []string{"obtained", "expectedType", "expectedCoords"}},
}

/* BEGIN FLOAT HELPERS */

// totally ripped off from math/all_test.go
// https://github.com/golang/go/blob/master/src/math/all_test.go#L1723-L1749
func tolerance(a, b, e float64) bool { _ = "STUB: not implemented"; return false }

func mehclose(a, b float64) bool    { _ = "STUB: not implemented"; return false }
func kindaclose(a, b float64) bool  { _ = "STUB: not implemented"; return false }
func prettyclose(a, b float64) bool { _ = "STUB: not implemented"; return false }
func veryclose(a, b float64) bool   { _ = "STUB: not implemented"; return false }
func soclose(a, b, e float64) bool  { _ = "STUB: not implemented"; return false }

func comparePolygon(expected [][][]float64, obtained types.Geometry) (result bool, error string) {
	_ = "STUB: not implemented"
	return false, ""
}

// Lon
// Lat

func compareLineString(expected [][]float64, obtained types.Geometry) (result bool, error string) {
	_ = "STUB: not implemented"
	return false, ""
}

// Lon
// Lat

func comparePoint(expected []float64, obtained types.Geometry) (result bool, error string) {
	_ = "STUB: not implemented"
	return false, ""
}

// Lon
// Lat

func assertPointsEqual(expectedLon, obtainedLon, expectedLat, obtainedLat float64) (result bool, error string) {
	_ = "STUB: not implemented"
	return false, ""
}

/* END FLOAT HELPERS */
