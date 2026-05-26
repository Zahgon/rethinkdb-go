package encoding

import "reflect"

func isEmptyValue(v reflect.Value) bool { _ = "STUB: not implemented"; return false }

func fieldByIndex(v reflect.Value, index []int) reflect.Value {
	_ = "STUB: not implemented"
	return *new(reflect.Value)
}

func typeByIndex(t reflect.Type, index []int) reflect.Type {
	_ = "STUB: not implemented"
	return *new(reflect.Type)
}
