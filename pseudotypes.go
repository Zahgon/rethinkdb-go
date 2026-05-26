package rethinkdb

import (
	"time"
)

func convertPseudotype(obj map[string]interface{}, opts map[string]interface{}) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// load timeFormat, set to native if the option was not set

// load groupFormat, set to native if the option was not set

func recursivelyConvertPseudotype(obj interface{}, opts map[string]interface{}) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Pseudo-type helper functions

func reqlTimeToNativeTime(timestamp float64, timezone string) (time.Time, error) {
	_ = "STUB: not implemented"
	return *new(time.Time), nil
}

// Convert to native time rounding to milliseconds

// Calculate the timezone

func reqlGroupedDataToSlice(obj map[string]interface{}) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func reqlGroupedDataToMap(obj map[string]interface{}) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func reqlBinaryToNativeBytes(obj map[string]interface{}) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func reqlGeometryToNativeGeometry(obj map[string]interface{}) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
