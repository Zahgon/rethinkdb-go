package encoding

import (
	"reflect"
)

// newTypeDecoder constructs an decoderFunc for a type.
func newTypeDecoder(dt, st reflect.Type, blank bool) decoderFunc {
	_ = "STUB: not implemented"
	return *new(decoderFunc)
}

func invalidValueDecoder(dv, sv reflect.Value) error { _ = "STUB: not implemented"; return nil }

func unsupportedTypeDecoder(dv, sv reflect.Value) error { _ = "STUB: not implemented"; return nil }

func decodeTypeError(dv, sv reflect.Value) error { _ = "STUB: not implemented"; return nil }

func newDecodeTypeError(err error) decoderFunc { _ = "STUB: not implemented"; return *new(decoderFunc) }

func interfaceDecoder(dv, sv reflect.Value) error { _ = "STUB: not implemented"; return nil }

func newInterfaceAsTypeDecoder(blank bool) decoderFunc {
	_ = "STUB: not implemented"
	return *new(decoderFunc)
}

type ptrDecoder struct {
	elemDec decoderFunc
}

func (d *ptrDecoder) decode(dv, sv reflect.Value) error { _ = "STUB: not implemented"; return nil }

func newPtrDecoder(dt, st reflect.Type, blank bool) decoderFunc {
	_ = "STUB: not implemented"
	return *new(decoderFunc)
}

func unmarshalerDecoder(dv, sv reflect.Value) error {
	_ = "STUB: not implemented"
	// modeled off of https://golang.org/src/encoding/json/decode.go?#L325
	return nil
}

// Boolean decoders

func boolAsBoolDecoder(dv, sv reflect.Value) error { _ = "STUB: not implemented"; return nil }

func boolAsIntDecoder(dv, sv reflect.Value) error { _ = "STUB: not implemented"; return nil }

func boolAsUintDecoder(dv, sv reflect.Value) error { _ = "STUB: not implemented"; return nil }

func boolAsFloatDecoder(dv, sv reflect.Value) error { _ = "STUB: not implemented"; return nil }

func boolAsStringDecoder(dv, sv reflect.Value) error { _ = "STUB: not implemented"; return nil }

// Int decoders

func intAsBoolDecoder(dv, sv reflect.Value) error { _ = "STUB: not implemented"; return nil }

func intAsIntDecoder(dv, sv reflect.Value) error { _ = "STUB: not implemented"; return nil }

func intAsUintDecoder(dv, sv reflect.Value) error { _ = "STUB: not implemented"; return nil }

func intAsFloatDecoder(dv, sv reflect.Value) error { _ = "STUB: not implemented"; return nil }

func intAsStringDecoder(dv, sv reflect.Value) error { _ = "STUB: not implemented"; return nil }

// Uint decoders

func uintAsBoolDecoder(dv, sv reflect.Value) error { _ = "STUB: not implemented"; return nil }

func uintAsIntDecoder(dv, sv reflect.Value) error { _ = "STUB: not implemented"; return nil }

func uintAsUintDecoder(dv, sv reflect.Value) error { _ = "STUB: not implemented"; return nil }

func uintAsFloatDecoder(dv, sv reflect.Value) error { _ = "STUB: not implemented"; return nil }

func uintAsStringDecoder(dv, sv reflect.Value) error { _ = "STUB: not implemented"; return nil }

// Float decoders

func floatAsBoolDecoder(dv, sv reflect.Value) error { _ = "STUB: not implemented"; return nil }

func floatAsIntDecoder(dv, sv reflect.Value) error { _ = "STUB: not implemented"; return nil }

func floatAsUintDecoder(dv, sv reflect.Value) error { _ = "STUB: not implemented"; return nil }

func floatAsFloatDecoder(dv, sv reflect.Value) error { _ = "STUB: not implemented"; return nil }

func floatAsStringDecoder(dv, sv reflect.Value) error { _ = "STUB: not implemented"; return nil }

// String decoders

func stringAsBoolDecoder(dv, sv reflect.Value) error { _ = "STUB: not implemented"; return nil }

func stringAsIntDecoder(dv, sv reflect.Value) error { _ = "STUB: not implemented"; return nil }

func stringAsUintDecoder(dv, sv reflect.Value) error { _ = "STUB: not implemented"; return nil }

func stringAsFloatDecoder(dv, sv reflect.Value) error { _ = "STUB: not implemented"; return nil }

func stringAsStringDecoder(dv, sv reflect.Value) error { _ = "STUB: not implemented"; return nil }

// Slice/Array decoder

type sliceDecoder struct {
	arrayDec decoderFunc
}

func (d *sliceDecoder) decode(dv, sv reflect.Value) error { _ = "STUB: not implemented"; return nil }

func newSliceDecoder(dt, st reflect.Type) decoderFunc {
	_ = "STUB: not implemented"
	return *new(decoderFunc)
}

type arrayDecoder struct {
	elemDec decoderFunc
}

func (d *arrayDecoder) decode(dv, sv reflect.Value) error {
	_ = "STUB: not implemented"
	// Iterate through the slice/array and decode each element before adding it
	// to the dest slice/array
	return nil
}

// Get element of array, growing if necessary.

// Decode into element.

// Ensure that the destination is the correct size

// Array.  Zero the rest.

func newArrayDecoder(dt, st reflect.Type) decoderFunc {
	_ = "STUB: not implemented"
	return *new(decoderFunc)
}

// Map decoder

type mapAsMapDecoder struct {
	keyDec, elemDec decoderFunc
	blank           bool
}

func (d *mapAsMapDecoder) decode(dv, sv reflect.Value) error { _ = "STUB: not implemented"; return nil }

func newMapAsMapDecoder(dt, st reflect.Type, blank bool) decoderFunc {
	_ = "STUB: not implemented"
	return *new(decoderFunc)
}

type mapAsStructDecoder struct {
	fields    []field
	fieldDecs []decoderFunc
	blank     bool
}

func (d *mapAsStructDecoder) decode(dv, sv reflect.Value) error {
	_ = "STUB: not implemented"
	return nil
}

func newMapAsStructDecoder(dt, st reflect.Type, blank bool) decoderFunc {
	_ = "STUB: not implemented"
	return *new(decoderFunc)
}
