package rethinkdb

// Config can be used to read and/or update the configurations for individual
// tables or databases.
func (t Term) Config() Term { _ = "STUB: not implemented"; return *new(Term) }

// Rebalance rebalances the shards of a table. When called on a database, all
// the tables in that database will be rebalanced.
func (t Term) Rebalance() Term { _ = "STUB: not implemented"; return *new(Term) }

// ReconfigureOpts contains the optional arguments for the Reconfigure term.
type ReconfigureOpts struct {
	Shards               interface{} `rethinkdb:"shards,omitempty"`
	Replicas             interface{} `rethinkdb:"replicas,omitempty"`
	DryRun               interface{} `rethinkdb:"dry_run,omitempty"`
	EmergencyRepair      interface{} `rethinkdb:"emergency_repair,omitempty"`
	NonVotingReplicaTags interface{} `rethinkdb:"nonvoting_replica_tags,omitempty"`
	PrimaryReplicaTag    interface{} `rethinkdb:"primary_replica_tag,omitempty"`
}

func (o ReconfigureOpts) toMap() map[string]interface{} { _ = "STUB: not implemented"; return nil }

// Reconfigure a table's sharding and replication.
func (t Term) Reconfigure(optArgs ...ReconfigureOpts) Term {
	_ = "STUB: not implemented"
	return *new(Term)
}

// Status return the status of a table
func (t Term) Status() Term { _ = "STUB: not implemented"; return *new(Term) }

// WaitOpts contains the optional arguments for the Wait term.
type WaitOpts struct {
	WaitFor interface{} `rethinkdb:"wait_for,omitempty"`
	Timeout interface{} `rethinkdb:"timeout,omitempty"`
}

func (o WaitOpts) toMap() map[string]interface{} { _ = "STUB: not implemented"; return nil }

// Wait for a table or all the tables in a database to be ready. A table may be
// temporarily unavailable after creation, rebalancing or reconfiguring. The
// wait command blocks until the given table (or database) is fully up to date.
//
// Deprecated: This function is not supported by RethinkDB 2.3 and above.
func Wait(optArgs ...WaitOpts) Term { _ = "STUB: not implemented"; return *new(Term) }

// Wait for a table or all the tables in a database to be ready. A table may be
// temporarily unavailable after creation, rebalancing or reconfiguring. The
// wait command blocks until the given table (or database) is fully up to date.
func (t Term) Wait(optArgs ...WaitOpts) Term { _ = "STUB: not implemented"; return *new(Term) }

// Grant modifies access permissions for a user account, globally or on a
// per-database or per-table basis.
func Grant(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }

// Grant modifies access permissions for a user account, globally or on a
// per-database or per-table basis.
func (t Term) Grant(args ...interface{}) Term { _ = "STUB: not implemented"; return *new(Term) }
