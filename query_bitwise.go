package rethinkdb

// Rethinkdb proposal: https://github.com/rethinkdb/rethinkdb/pull/6534

// Or performs a bitwise And.
func (t Term) BitAnd(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Or performs a bitwise And.
func BitAnd(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Or performs a bitwise Or.
func (t Term) BitOr(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Or performs a bitwise Or.
func BitOr(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Or performs a bitwise XOR.
func (t Term) BitXor(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Or performs a bitwise XOR.
func BitXor(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Or performs a bitwise complement.
func (t Term) BitNot() Term { _ = "STUB: not implemented"; return *new(Term) }

// Or performs a bitwise complement.
func BitNot(arg interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Or performs a bitwise shift arithmetic left.
func (t Term) BitSal(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Or performs a bitwise shift arithmetic left.
func BitSal(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

//// Or performs a bitwise left shift.
//func (t Term) BitShl(args ...interface{}) Term {
//	return constructMethodTerm(t, "BitShl", p.Term_BIT_SAL, args, map[string]interface{}{})
//}
//
//// Or performs a bitwise left shift.
//func BitShl(args ...interface{}) Term {
//	return constructRootTerm("BitShl", p.Term_BIT_SAL, args, map[string]interface{}{})
//}

// Or performs a bitwise shift arithmetic right.
func (t Term) BitSar(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Or performs a bitwise shift arithmetic right.
func BitSar(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

//// Or performs a bitwise right shift.
//func (t Term) BitShr(args ...interface{}) Term {
//	return constructMethodTerm(t, "BitShr", p.Term_BIT_SHR, args, map[string]interface{}{})
//}
//
//// Or performs a bitwise right shift.
//func BitShr(args ...interface{}) Term {
//	return constructRootTerm("BitShr", p.Term_BIT_SHR, args, map[string]interface{}{})
//}
