package rethinkdb

// DBCreate creates a database. A RethinkDB database is a collection of tables,
// similar to relational databases.
//
// Note: that you can only use alphanumeric characters and underscores for the
// database name.
func DBCreate(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// DBDrop drops a database. The database, all its tables, and corresponding data
// will be deleted.
func DBDrop(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// DBList lists all database names in the system.
func DBList(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }
