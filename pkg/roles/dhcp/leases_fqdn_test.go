package dhcp

import (
	"net"
	"testing"

	"beryju.io/gravity/pkg/tests"
	"github.com/insomniacslk/dhcp/dhcpv4"
	"github.com/miekg/dns"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Root-zone scopes must publish a single-dot FQDN. Joining the hostname with
// zone "." used to yield "testhost..", which miekg/dns refuses as PTR rdata.
func TestLeasePut_RootZoneFQDN(t *testing.T) {
	tests.Setup(t)
	ctx := tests.Context()
	inst := newDHCPTestInstance(ctx)
	role := New(inst)

	scope := role.NewScope("root")
	scope.SubnetCIDR = "10.100.0.0/24"
	scope.TTL = 3600
	scope.DNS = &ScopeDNS{
		Zone:              ".",
		AddZoneInHostname: true,
	}
	scope.IPAM = map[string]string{
		"type":        InternalIPAMType,
		"range_start": "10.100.0.100",
		"range_end":   "10.100.0.250",
	}
	ipam, err := NewInternalIPAM(role, scope)
	require.NoError(t, err)
	scope.ipam = ipam

	lease := role.NewLease("aa:bb:cc:dd:ee:ff")
	lease.Hostname = "testhost"
	lease.Address = "10.100.0.100"
	lease.ScopeKey = scope.Name
	lease.scope = scope

	require.NoError(t, lease.Put(ctx, 0))
	require.NotEmpty(t, inst.events)

	fqdn, _ := inst.events[0].Payload.Data["fqdn"].(string)
	assert.Equal(t, "testhost.", fqdn)
	assert.NotContains(t, fqdn, "..")

	// This is the value stored as PTR rdata. A double trailing dot is rejected
	// by miekg/dns with "dns: bad rdata", which makes the query time out.
	rr, err := dns.NewRR("100.0.100.10.in-addr.arpa. 3600 IN PTR " + fqdn)
	require.NoError(t, err)
	ptr, ok := rr.(*dns.PTR)
	require.True(t, ok)
	assert.Equal(t, "testhost.", ptr.Ptr)

	req, err := dhcpv4.New()
	require.NoError(t, err)
	req.ClientHWAddr = net.HardwareAddr{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}
	req.UpdateOption(dhcpv4.OptHostName("testhost"))
	rep := lease.createReply(role.NewRequest4(req))
	require.NotNil(t, rep)
	assert.Equal(t, "testhost", rep.HostName())
}
