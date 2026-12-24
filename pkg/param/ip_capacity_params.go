package param

// IPCapacityScope selects exactly one kind of resource, or an explicit site-wide query.
type IPCapacityScope struct {
	L3NetworkUUIDs, IPRangeUUIDs, ZoneUUIDs []string
	All                                     bool
}
