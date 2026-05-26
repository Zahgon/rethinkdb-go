package rethinkdb

// CircleOpts contains the optional arguments for the Circle term.
type CircleOpts struct {
	NumVertices interface{} `rethinkdb:"num_vertices,omitempty"`
	GeoSystem   interface{} `rethinkdb:"geo_system,omitempty"`
	Unit        interface{} `rethinkdb:"unit,omitempty"`
	Fill        interface{} `rethinkdb:"fill,omitempty"`
}

func (o CircleOpts) toMap() map[string]interface{} { _ = "STUB: not implemented"; return nil }

// Circle constructs a circular line or polygon. A circle in RethinkDB is
// a polygon or line approximating a circle of a given radius around a given
// center, consisting of a specified number of vertices (default 32).
func Circle(point, radius interface{}, optArgs ...CircleOpts) Term {
	_ = "STUB: not implemented"
	return *new(Term)
}

// DistanceOpts contains the optional arguments for the Distance term.
type DistanceOpts struct {
	GeoSystem interface{} `rethinkdb:"geo_system,omitempty"`
	Unit      interface{} `rethinkdb:"unit,omitempty"`
}

func (o DistanceOpts) toMap() map[string]interface{} { _ = "STUB: not implemented"; return nil }

// Distance calculates the Haversine distance between two points. At least one
// of the geometry objects specified must be a point.
func (t Term) Distance(point interface{}, optArgs ...DistanceOpts) Term {
	_ = "STUB: not implemented"
	return *new(Term)
}

// Distance calculates the Haversine distance between two points. At least one
// of the geometry objects specified must be a point.
func Distance(point1, point2 interface{}, optArgs ...DistanceOpts) Term {
	_ = "STUB: not implemented"
	return *new(Term)
}

// Fill converts a Line object into a Polygon object. If the last point does not
// specify the same coordinates as the first point, polygon will close the
// polygon by connecting them
func (t Term) Fill() Term { _ = "STUB: not implemented"; return *new(Term) }

// GeoJSON converts a GeoJSON object to a ReQL geometry object.
func GeoJSON(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// ToGeoJSON converts a ReQL geometry object to a GeoJSON object.
func (t Term) ToGeoJSON(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// GetIntersectingOpts contains the optional arguments for the GetIntersecting term.
type GetIntersectingOpts struct {
	Index interface{} `rethinkdb:"index,omitempty"`
}

func (o GetIntersectingOpts) toMap() map[string]interface{} { _ = "STUB: not implemented"; return nil }

// GetIntersecting gets all documents where the given geometry object intersects
// the geometry object of the requested geospatial index.
func (t Term) GetIntersecting(args interface{}, optArgs ...GetIntersectingOpts) Term {
	_ = "STUB: not implemented"
	return *new(Term)
}

// GetNearestOpts contains the optional arguments for the GetNearest term.
type GetNearestOpts struct {
	Index      interface{} `rethinkdb:"index,omitempty"`
	MaxResults interface{} `rethinkdb:"max_results,omitempty"`
	MaxDist    interface{} `rethinkdb:"max_dist,omitempty"`
	Unit       interface{} `rethinkdb:"unit,omitempty"`
	GeoSystem  interface{} `rethinkdb:"geo_system,omitempty"`
}

func (o GetNearestOpts) toMap() map[string]interface{} { _ = "STUB: not implemented"; return nil }

// GetNearest gets all documents where the specified geospatial index is within a
// certain distance of the specified point (default 100 kilometers).
func (t Term) GetNearest(point interface{}, optArgs ...GetNearestOpts) Term {
	_ = "STUB: not implemented"
	return *new(Term)
}

// Includes tests whether a geometry object is completely contained within another.
// When applied to a sequence of geometry objects, includes acts as a filter,
// returning a sequence of objects from the sequence that include the argument.
func (t Term) Includes(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Intersects tests whether two geometry objects intersect with one another.
// When applied to a sequence of geometry objects, intersects acts as a filter,
// returning a sequence of objects from the sequence that intersect with the
// argument.
func (t Term) Intersects(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Line constructs a geometry object of type Line. The line can be specified in
// one of two ways:
//   - Two or more two-item arrays, specifying longitude and latitude numbers of
//     the line's vertices;
//   - Two or more Point objects specifying the line's vertices.
func Line(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Point constructs a geometry object of type Point. The point is specified by
// two floating point numbers, the longitude (−180 to 180) and latitude
// (−90 to 90) of the point on a perfect sphere.
func Point(lon, lat interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Polygon constructs a geometry object of type Polygon. The Polygon can be
// specified in one of two ways:
//   - Three or more two-item arrays, specifying longitude and latitude numbers of the polygon's vertices;
//   - Three or more Point objects specifying the polygon's vertices.
func Polygon(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// PolygonSub "punches a hole" out of the parent polygon using the polygon passed
// to the function.
//
//	polygon1.PolygonSub(polygon2) -> polygon
//
// In the example above polygon2 must be completely contained within polygon1
// and must have no holes itself (it must not be the output of polygon_sub itself).
func (t Term) PolygonSub(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }
