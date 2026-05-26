package compare

import (
	"reflect"
	"testing"
)

var AnythingIsFine = "reql_test.AnythingIsFine"

func Assert(t *testing.T, expected, actual interface{}) { _ = "STUB: not implemented"; return }

func AssertFalse(t *testing.T, expected, actual interface{}) { _ = "STUB: not implemented"; return }

func AssertPrecision(t *testing.T, expected, actual interface{}, precision float64) {
	_ = "STUB: not implemented"
	return
}

func AssertPrecisionFalse(t *testing.T, expected, actual interface{}, precision float64) {
	_ = "STUB: not implemented"
	return
}

func Compare(expected, actual interface{}) (bool, string) {
	_ = "STUB: not implemented"
	return false, ""
}

func ComparePrecision(expected, actual interface{}, precision float64) (bool, string) {
	_ = "STUB: not implemented"
	return false, ""
}

func compare(expected, actual interface{}, ordered, partial bool, precision float64) (bool, string) {
	_ = "STUB: not implemented"
	return false, ""
}

// Anything

// Nil

// Regex

// Bool

// Number

// String

// Struct

// Convert expected struct to map and compare with actual value

// Map

// Convert actual struct to map and compare with expected map

// Slice/Array

// Other

func reflectNumber(v reflect.Value) float64 { _ = "STUB: not implemented"; return 0 }

func reflectMap(v reflect.Value) map[interface{}]interface{} { _ = "STUB: not implemented"; return nil }

// unexported

func reflectSlice(v reflect.Value) []interface{} { _ = "STUB: not implemented"; return nil }

func reflectMapKeys(keys []reflect.Value) []interface{} { _ = "STUB: not implemented"; return nil }
