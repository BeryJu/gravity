package utils

import (
	"strings"

	"beryju.io/gravity/pkg/roles/dns/types"
)

func EnsureTrailingPeriod(name string) string {
	if strings.HasSuffix(name, types.DNSSep) {
		return name
	}
	return name + types.DNSSep
}

// HostnameFQDN joins a hostname and a DNS zone into an FQDN with exactly one
// trailing dot. The root zone is "" or "."; joining those with a separator
// produces an empty label ("host.."), which cannot be serialized as PTR rdata.
func HostnameFQDN(hostname, zone string) string {
	if zone == "" || zone == types.DNSRootZone {
		return hostname + types.DNSSep
	}
	return hostname + types.DNSSep + strings.TrimSuffix(zone, types.DNSSep) + types.DNSSep
}

func EnsureLeadingPeriod(name string) string {
	if strings.HasPrefix(name, types.DNSSep) {
		return name
	}
	return types.DNSSep + name
}
