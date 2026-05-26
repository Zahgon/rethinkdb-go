package encoding

import (
	"reflect"
)

// newTypeEncoder constructs an encoderFunc for a type.
// The returned encoder only checks CanAddr when allowAddr is true.
func newTypeEncoder(t reflect.Type, allowAddr bool) encoderFunc {
	_ = "STUB: not implemented"
	return *new(encoderFunc)
}

// Check for pseudo-types first

// functions are a special case as they can be used internally for
// optional arguments. Just return the raw function, if somebody tries
// to pass a function to the database the JSON marshaller will catch this
// anyway.

func invalidValueEncoder(v reflect.Value) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func doNothingEncoder(v reflect.Value) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func marshalerEncoder(v reflect.Value) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func addrMarshalerEncoder(v reflect.Value) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func boolEncoder(v reflect.Value) (interface{}, error) { _ = "STUB: not implemented"; return nil, nil }

func intEncoder(v reflect.Value) (interface{}, error) { _ = "STUB: not implemented"; return nil, nil }

func uintEncoder(v reflect.Value) (interface{}, error) { _ = "STUB: not implemented"; return nil, nil }

func floatEncoder(v reflect.Value) (interface{}, error) { _ = "STUB: not implemented"; return nil, nil }

func float32Encoder(v reflect.Value) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func stringEncoder(v reflect.Value) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func interfaceEncoder(v reflect.Value) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func funcEncoder(v reflect.Value) (interface{}, error) { _ = "STUB: not implemented"; return nil, nil }

func asStringEncoder(v reflect.Value) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func unsupportedTypeEncoder(v reflect.Value) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

type structEncoder struct {
	fields    []field
	fieldEncs []encoderFunc
}

func (se *structEncoder) encode(v reflect.Value) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// If this field is a referenced field then attempt to extract the value.

// Override the encoded field with the referenced field

func getReferenceField(f field, v reflect.Value, encField interface{}) interface{} {
	_ = "STUB: not implemented"
	return nil
}

func extractValue(encField interface{}, v reflect.Value, name string, refName string) interface{} {
	_ = "STUB: not implemented"
	// referenced fields can only handle maps so return an error if the
	// encoded field is of a different type
	return nil
}

func (se *structEncoder) isEmptyValue(v reflect.Value) bool {
	_ = "STUB: not implemented"
	return false
}

func newStructEncoder(t reflect.Type) encoderFunc {
	_ = "STUB: not implemented"
	return *new(encoderFunc)
}

type mapEncoder struct {
	keyEnc, elemEnc encoderFunc
}

func (me *mapEncoder) encode(v reflect.Value) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func newMapEncoder(t reflect.Type) encoderFunc { _ = "STUB: not implemented"; return *new(encoderFunc) }

// sliceEncoder just wraps an arrayEncoder, checking to make sure the value isn't nil.
type sliceEncoder struct {
	arrayEnc encoderFunc
}

func (se *sliceEncoder) encode(v reflect.Value) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func newSliceEncoder(t reflect.Type) encoderFunc {
	_ = "STUB: not implemented"
	// Byte slices get special treatment; arrays don't.
	return *new(encoderFunc)
}

type arrayEncoder struct {
	elemEnc encoderFunc
}

func (ae *arrayEncoder) encode(v reflect.Value) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func newArrayEncoder(t reflect.Type) encoderFunc {
	_ = "STUB: not implemented"
	return *new(encoderFunc)
}

type ptrEncoder struct {
	elemEnc encoderFunc
}

func (pe *ptrEncoder) encode(v reflect.Value) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func newPtrEncoder(t reflect.Type) encoderFunc { _ = "STUB: not implemented"; return *new(encoderFunc) }

type condAddrEncoder struct {
	canAddrEnc, elseEnc encoderFunc
}

func (ce *condAddrEncoder) encode(v reflect.Value) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// newCondAddrEncoder returns an encoder that checks whether its value
// CanAddr and delegates to canAddrEnc if so, else to elseEnc.
func newCondAddrEncoder(canAddrEnc, elseEnc encoderFunc) encoderFunc {
	_ = "STUB: not implemented"
	return *new(encoderFunc)
}

// Pseudo-type encoders

// Encode a time.Time value to the TIME RQL type
func timePseudoTypeEncoder(v reflect.Value) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// use seconds-since-epoch precision if time.Time `t`
// is before the oldest nanosecond time

// Encode a byte slice to the BINARY RQL type
func encodeByteSlice(v reflect.Value) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Encode a byte array to the BINARY RQL type
func encodeByteArray(v reflect.Value) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
