package encoding

import (
	"reflect"
	"time"
)

var (
	// type constants
	timeType = reflect.TypeOf(new(time.Time)).Elem()

	marshalerType   = reflect.TypeOf(new(Marshaler)).Elem()
	unmarshalerType = reflect.TypeOf(new(Unmarshaler)).Elem()

	emptyInterfaceType = reflect.TypeOf((*interface{})(nil)).Elem()
	mapInterfaceType   = reflect.TypeOf((map[string]interface{})(nil))
)

// Marshaler is the interface implemented by objects that
// can marshal themselves into a valid RQL pseudo-type.
type Marshaler interface {
	MarshalRQL() (interface{}, error)
}

// Unmarshaler is the interface implemented by objects
// that can unmarshal a pseudo-type object of themselves.
type Unmarshaler interface {
	UnmarshalRQL(interface{}) error
}

func init() {
	encoderCache.m = make(map[reflect.Type]encoderFunc)
	decoderCache.m = make(map[decoderCacheKey]decoderFunc)
}

// IgnoreType causes the encoder to ignore a type when encoding
func IgnoreType(t reflect.Type) { _ = "STUB: not implemented"; return }

func SetTypeEncoding(
	t reflect.Type,
	encode func(value interface{}) (interface{}, error),
	decode func(encoded interface{}, value reflect.Value) error,
) {
	_ = "STUB: not implemented"
	return
}

// decode as pointer

// decode as value
