package encoding

import (
	"reflect"
)

type MarshalerError struct {
	Type reflect.Type
	Err  error
}

func (e *MarshalerError) Error() string { _ = "STUB: not implemented"; return "" }

type InvalidUnmarshalError struct {
	Type reflect.Type
}

func (e *InvalidUnmarshalError) Error() string { _ = "STUB: not implemented"; return "" }

// An InvalidTypeError describes a value that was
// not appropriate for a value of a specific Go type.
type DecodeTypeError struct {
	DestType, SrcType reflect.Type
	Reason            string
}

func (e *DecodeTypeError) Error() string { _ = "STUB: not implemented"; return "" }

// An UnsupportedTypeError is returned by Marshal when attempting
// to encode an unsupported value type.
type UnsupportedTypeError struct {
	Type reflect.Type
}

func (e *UnsupportedTypeError) Error() string { _ = "STUB: not implemented"; return "" }

// An UnsupportedTypeError is returned by Marshal when attempting
// to encode an unexpected value type.
type UnexpectedTypeError struct {
	DestType, SrcType reflect.Type
}

func (e *UnexpectedTypeError) Error() string { _ = "STUB: not implemented"; return "" }

type UnsupportedValueError struct {
	Value reflect.Value
	Str   string
}

func (e *UnsupportedValueError) Error() string { _ = "STUB: not implemented"; return "" }

// Error implements the error interface and can represents multiple
// errors that occur in the course of a single decode.
type Error struct {
	Errors []string
}

func (e *Error) Error() string { _ = "STUB: not implemented"; return "" }
