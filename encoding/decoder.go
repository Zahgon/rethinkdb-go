package encoding

import (
	"reflect"
	"sync"
)

type decoderFunc func(dv reflect.Value, sv reflect.Value) error

// Decode decodes map[string]interface{} into a struct. The first parameter
// must be a pointer.
func Decode(dst interface{}, src interface{}) (err error) { _ = "STUB: not implemented"; return nil }

func Merge(dst interface{}, src interface{}) (err error) { _ = "STUB: not implemented"; return nil }

func decode(dst interface{}, src interface{}, blank bool) (err error) {
	_ = "STUB: not implemented"
	return nil
}

// decodeValue decodes the source value into the destination value
func decodeValue(dv, sv reflect.Value, blank bool) error { _ = "STUB: not implemented"; return nil }

type decoderCacheKey struct {
	dt, st reflect.Type
}

var decoderCache struct {
	sync.RWMutex
	m map[decoderCacheKey]decoderFunc
}

func valueDecoder(dv, sv reflect.Value, blank bool) decoderFunc {
	_ = "STUB: not implemented"
	return *new(decoderFunc)
}

func typeDecoder(dt, st reflect.Type, blank bool) decoderFunc {
	_ = "STUB: not implemented"
	return *new(decoderFunc)
}

// To deal with recursive types, populate the map with an
// indirect func before we build it. This type waits on the
// real func (f) to be ready and then calls it.  This indirect
// func is only used for recursive types.

// Compute fields without lock.
// Might duplicate effort but won't hold other computations back.

// indirect walks down v allocating pointers as needed,
// until it gets to a non-pointer.
func indirect(v reflect.Value, decodeNull bool) reflect.Value {
	_ = "STUB: not implemented"
	// If v is a named type and is addressable,
	// start with its address, so that if the type has pointer methods,
	// we find them.
	return *new(reflect.Value)
}

// Load value from interface, but only if the result will be
// usefully addressable.
