package dhcp

import (
	"net"
	"testing"

	"beryju.io/gravity/pkg/tests"
	"github.com/insomniacslk/dhcp/dhcpv4"
	"github.com/miekg/dns"
	"github.com/stretchr/testify/assert"
)

// Root-zone scopes must publish a single-dot FQDN. Joining the hostname with
// zone "." used to yield "testhost..", which miekg/dns refuses while packing
// PTR rdata ("dns: bad rdata").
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
	if !assert.NoError(t, err) {
		return
	}
	scope.ipam = ipam

	lease := role.NewLease("aa:bb:cc:dd:ee:ff")
	lease.Hostname = "testhost"
	lease.Address = "10.100.0.100"
	lease.ScopeKey = scope.Name
	lease.scope = scope

	if !assert.NoError(t, lease.Put(ctx, 0)) {
		return
	}
	if !assert.NotEmpty(t, inst.events) {
		return
	}
	fqdn, _ := inst.events[0].Payload.Data["fqdn"].(string)

	t.Run("fqdn", func(t *testing.T) {
		assert.Equal(t, "testhost.", fqdn)
		assert.NotContains(t, fqdn, "..")

		msg := new(dns.Msg)
		msg.SetQuestion("100.0.100.10.in-addr.arpa.", dns.TypePTR)
		msg.Answer = []dns.RR{&dns.PTR{
			Hdr: dns.RR_Header{
				Name:   "100.0.100.10.in-addr.arpa.",
				Rrtype: dns.TypePTR,
				Class:  dns.ClassINET,
				Ttl:    3600,
			},
			Ptr: fqdn,
		}}
		_, err := msg.Pack()
		assert.NoError(t, err)
	})

	t.Run("hostname option", func(t *testing.T) {
		req, err := dhcpv4.New()
		if !assert.NoError(t, err) {
			return
		}
		req.ClientHWAddr = net.HardwareAddr{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}
		req.UpdateOption(dhcpv4.OptHostName("testhost"))
		rep := lease.createReply(role.NewRequest4(req))
		if !assert.NotNil(t, rep) {
			return
		}
		assert.Equal(t, "testhost", rep.HostName())
	})
}
