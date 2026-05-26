// This code is based on encoding/json and gorilla/schema

package encoding

import (
	"reflect"
	"sync"
)

type encoderFunc func(v reflect.Value) (interface{}, error)

// Encode returns the encoded value of v.
//
// Encode  traverses the value v recursively and looks for structs. If a struct
// is found then it is checked for tagged fields and convert to
// map[string]interface{}
func Encode(v interface{}) (ev interface{}, err error) { _ = "STUB: not implemented"; return nil, nil }

func encode(v reflect.Value) (interface{}, error) { _ = "STUB: not implemented"; return nil, nil }

var encoderCache struct {
	sync.RWMutex
	m map[reflect.Type]encoderFunc
}

func valueEncoder(v reflect.Value) encoderFunc { _ = "STUB: not implemented"; return *new(encoderFunc) }

func typeEncoder(t reflect.Type) encoderFunc { _ = "STUB: not implemented"; return *new(encoderFunc) }

// To deal with recursive types, populate the map with an
// indirect func before we build it. This type waits on the
// real func (f) to
//  be ready and then calls it.  This indirect
// func is only used for recursive types.

// Compute fields without lock.
// Might duplicate effort but won't hold other computations back.
