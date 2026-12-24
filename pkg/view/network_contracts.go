package view

// CapacityCounts preserves absent fields independently of a real zero.
type CapacityCounts struct {
	TotalCapacity                                                     *int64
	AvailableCapacity                                                 *int64
	UsedIpAddressNumber                                               *int64
	IPv4TotalCapacity, IPv4AvailableCapacity, IPv4UsedIpAddressNumber *int64
	IPv6TotalCapacity, IPv6AvailableCapacity, IPv6UsedIpAddressNumber *int64
}
type IPCapacity struct {
	CapacityCounts
	ResourceType string
	CapacityData []struct {
		ResourceUUID string
		CapacityCounts
	}
}
