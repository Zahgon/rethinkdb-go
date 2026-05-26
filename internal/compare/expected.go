package compare

type Expected struct {
	Fetch      bool
	Partial    bool
	Ordered    bool
	FetchCount int
	Val        interface{}
}

func (expected Expected) SetOrdered(ordered bool) Expected {
	_ = "STUB: not implemented"
	return *new(Expected)
}

func (expected Expected) SetPartial(partial bool) Expected {
	_ = "STUB: not implemented"
	return *new(Expected)
}

type Regex string

func IsUUID() Regex { _ = "STUB: not implemented"; return *new(Regex) }

func MatchesRegexp(expr string) Regex { _ = "STUB: not implemented"; return *new(Regex) }

func UnorderedMatch(v interface{}) Expected { _ = "STUB: not implemented"; return *new(Expected) }

func PartialMatch(v interface{}) Expected { _ = "STUB: not implemented"; return *new(Expected) }
