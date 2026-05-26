package types

type Geometry struct {
	Type  string
	Point Point
	Line  Line
	Lines Lines
}

func (g Geometry) MarshalRQL() (interface{}, error) { _ = "STUB: not implemented"; return nil, nil }

func (g *Geometry) UnmarshalRQL(data interface{}) error { _ = "STUB: not implemented"; return nil }

type Point struct {
	Lon float64
	Lat float64
}
type Line []Point
type Lines []Line

func (p Point) Coords() interface{} { _ = "STUB: not implemented"; return nil }

func (p Point) MarshalRQL() (interface{}, error) { _ = "STUB: not implemented"; return nil, nil }

func (p *Point) UnmarshalRQL(data interface{}) error { _ = "STUB: not implemented"; return nil }

func (l Line) Coords() interface{} { _ = "STUB: not implemented"; return nil }

func (l Line) MarshalRQL() (interface{}, error) { _ = "STUB: not implemented"; return nil, nil }

func (l *Line) UnmarshalRQL(data interface{}) error { _ = "STUB: not implemented"; return nil }

func (l Lines) Coords() interface{} { _ = "STUB: not implemented"; return nil }

func (l Lines) MarshalRQL() (interface{}, error) { _ = "STUB: not implemented"; return nil, nil }

func (l *Lines) UnmarshalRQL(data interface{}) error { _ = "STUB: not implemented"; return nil }

func UnmarshalPoint(v interface{}) (Point, error) {
	_ = "STUB: not implemented"
	return *new(Point), nil
}

func UnmarshalLineString(v interface{}) (Line, error) {
	_ = "STUB: not implemented"
	return *new(Line), nil
}

func UnmarshalPolygon(v interface{}) (Lines, error) {
	_ = "STUB: not implemented"
	return *new(Lines), nil
}
