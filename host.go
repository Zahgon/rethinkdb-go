package rethinkdb

// Host name and port of server
type Host struct {
	Name string
	Port int
}

// NewHost create a new Host
func NewHost(name string, port int) Host { _ = "STUB: not implemented"; return *new(Host) }

// Returns host address (name:port)
func (h Host) String() string { _ = "STUB: not implemented"; return "" }
