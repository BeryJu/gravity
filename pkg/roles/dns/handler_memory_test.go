package dns_test

import (
	"slices"
	"testing"
	"time"

	"beryju.io/gravity/pkg/instance"
	"beryju.io/gravity/pkg/roles/dns"
	"beryju.io/gravity/pkg/roles/dns/types"
	"beryju.io/gravity/pkg/tests"
	d "github.com/miekg/dns"
	"github.com/stretchr/testify/assert"
)

func TestRoleDNS_Memory(t *testing.T) {
	tests.Setup(t)
	rootInst := instance.New()
	ctx := tests.Context()
	inst := rootInst.ForRole("dns", ctx)
	tests.PanicIfError(inst.KV().Put(
		ctx,
		inst.KV().Key(
			types.KeyRole,
			types.KeyZones,
			types.DNSRootZone,
		).String(),
		tests.MustJSON(dns.Zone{
			HandlerConfigs: []map[string]interface{}{
				{
					"type": "memory",
				},
			},
		}),
	))
	tests.PanicIfError(inst.KV().Put(
		ctx,
		inst.KV().Key(
			types.KeyRole,
			types.KeyZones,
			types.DNSRootZone,
			"foo",
			types.DNSRecordTypeA,
			"0",
		).String(),
		tests.MustJSON(dns.Record{
			Data: "10.1.2.3",
		}),
	))

	role := dns.New(inst)
	assert.NotNil(t, role)
	assert.Nil(t, role.Start(ctx, RoleConfig()))
	defer role.Stop()

	AssertDNS(t, role, []d.Question{
		{
			Name:   "foo.",
			Qtype:  d.TypeA,
			Qclass: d.ClassINET,
		},
	}, "foo.	0	IN	A	10.1.2.3")
}

func TestRoleDNS_Memory_Wildcard(t *testing.T) {
	tests.Setup(t)
	rootInst := instance.New()
	ctx := tests.Context()
	inst := rootInst.ForRole("dns", ctx)
	tests.PanicIfError(inst.KV().Put(
		ctx,
		inst.KV().Key(
			types.KeyRole,
			types.KeyZones,
			types.DNSRootZone,
		).String(),
		tests.MustJSON(dns.Zone{
			HandlerConfigs: []map[string]interface{}{
				{
					"type": "memory",
				},
			},
		}),
	))
	tests.PanicIfError(inst.KV().Put(
		ctx,
		inst.KV().Key(
			types.KeyRole,
			types.KeyZones,
			types.DNSRootZone,
			"*",
			types.DNSRecordTypeA,
			"0",
		).String(),
		tests.MustJSON(dns.Record{
			Data: "10.1.2.3",
		}),
	))

	role := dns.New(inst)
	assert.NotNil(t, role)
	assert.Nil(t, role.Start(ctx, RoleConfig()))
	defer role.Stop()

	AssertDNS(t, role, []d.Question{
		{
			Name:   "foo.",
			Qtype:  d.TypeA,
			Qclass: d.ClassINET,
		},
	}, "foo.	0	IN	A	10.1.2.3")
}

func TestRoleDNS_Memory_CNAME(t *testing.T) {
	tests.Setup(t)
	rootInst := instance.New()
	ctx := tests.Context()
	inst := rootInst.ForRole("dns", ctx)
	tests.PanicIfError(inst.KV().Put(
		ctx,
		inst.KV().Key(
			types.KeyRole,
			types.KeyZones,
			"test.",
		).String(),
		tests.MustJSON(dns.Zone{
			HandlerConfigs: []map[string]interface{}{
				{
					"type": "memory",
				},
			},
		}),
	))
	tests.PanicIfError(inst.KV().Put(
		ctx,
		inst.KV().Key(
			types.KeyRole,
			types.KeyZones,
			"test.",
			"foo",
			types.DNSRecordTypeCNAME,
			"0",
		).String(),
		tests.MustJSON(dns.Record{
			Data: "bar.test.",
		}),
	))
	tests.PanicIfError(inst.KV().Put(
		ctx,
		inst.KV().Key(
			types.KeyRole,
			types.KeyZones,
			"test.",
			"bar",
			types.DNSRecordTypeA,
			"0",
		).String(),
		tests.MustJSON(dns.Record{
			Data: "10.2.3.4",
		}),
	))

	role := dns.New(inst)
	assert.NotNil(t, role)
	assert.Nil(t, role.Start(ctx, RoleConfig()))
	defer role.Stop()

	t.Run("A", func(t *testing.T) {
		AssertDNS(t, role, []d.Question{
			{
				Name:   "bar.test.",
				Qtype:  d.TypeA,
				Qclass: d.ClassINET,
			},
		}, "bar.test.	0	IN	A	10.2.3.4")
	})

	t.Run("CNAME", func(t *testing.T) {
		AssertDNS(t, role,
			[]d.Question{
				{
					Name:   "foo.test.",
					Qtype:  d.TypeCNAME,
					Qclass: d.ClassINET,
				},
			},
			"foo.test.	0	IN	CNAME	bar.test.",
		)
	})

	t.Run("Anything", func(t *testing.T) {
		AssertDNS(t, role,
			[]d.Question{
				{
					Name:   "foo.test.",
					Qtype:  d.TypeA,
					Qclass: d.ClassINET,
				},
			},
			"foo.test.	0	IN	CNAME	bar.test.",
			"bar.test.	0	IN	A	10.2.3.4",
		)
	})
}

func TestRoleDNS_Memory_WildcardNested(t *testing.T) {
	tests.Setup(t)
	rootInst := instance.New()
	ctx := tests.Context()
	inst := rootInst.ForRole("dns", ctx)
	tests.PanicIfError(inst.KV().Put(
		ctx,
		inst.KV().Key(
			types.KeyRole,
			types.KeyZones,
			types.DNSRootZone,
		).String(),
		tests.MustJSON(dns.Zone{
			HandlerConfigs: []map[string]interface{}{
				{
					"type": "memory",
				},
			},
		}),
	))
	tests.PanicIfError(inst.KV().Put(
		ctx,
		inst.KV().Key(
			types.KeyRole,
			types.KeyZones,
			types.DNSRootZone,
			"*.*",
			types.DNSRecordTypeA,
			"0",
		).String(),
		tests.MustJSON(dns.Record{
			Data: "10.1.2.3",
		}),
	))

	role := dns.New(inst)
	assert.NotNil(t, role)
	assert.Nil(t, role.Start(ctx, RoleConfig()))
	defer role.Stop()

	AssertDNS(t, role, []d.Question{
		{
			Name:   "foo.bar.",
			Qtype:  d.TypeA,
			Qclass: d.ClassINET,
		},
	}, "foo.bar.	0	IN	A	10.1.2.3")
}

func TestRoleDNS_Memory_MixedCase(t *testing.T) {
	tests.Setup(t)
	rootInst := instance.New()
	ctx := tests.Context()
	inst := rootInst.ForRole("dns", ctx)
	tests.PanicIfError(inst.KV().Put(
		ctx,
		inst.KV().Key(
			types.KeyRole,
			types.KeyZones,
			"TesT.",
		).String(),
		tests.MustJSON(dns.Zone{
			HandlerConfigs: []map[string]interface{}{
				{
					"type": "memory",
				},
			},
		}),
	))
	tests.PanicIfError(inst.KV().Put(
		ctx,
		inst.KV().Key(
			types.KeyRole,
			types.KeyZones,
			"TesT.",
			"bar",
			types.DNSRecordTypeA,
			"0",
		).String(),
		tests.MustJSON(dns.Record{
			Data: "10.1.2.3",
		}),
	))

	role := dns.New(inst)
	assert.NotNil(t, role)
	assert.Nil(t, role.Start(ctx, RoleConfig()))
	defer role.Stop()

	AssertDNS(t, role, []d.Question{
		{
			Name:   "bar.test.",
			Qtype:  d.TypeA,
			Qclass: d.ClassINET,
		},
	}, "bar.test.	0	IN	A	10.1.2.3")
}

func TestRoleDNS_Memory_MixedCase_Reverse(t *testing.T) {
	tests.Setup(t)
	rootInst := instance.New()
	ctx := tests.Context()
	inst := rootInst.ForRole("dns", ctx)
	tests.PanicIfError(inst.KV().Put(
		ctx,
		inst.KV().Key(
			types.KeyRole,
			types.KeyZones,
			"test.",
		).String(),
		tests.MustJSON(dns.Zone{
			HandlerConfigs: []map[string]interface{}{
				{
					"type": "memory",
				},
			},
		}),
	))
	tests.PanicIfError(inst.KV().Put(
		ctx,
		inst.KV().Key(
			types.KeyRole,
			types.KeyZones,
			"test.",
			"bar",
			types.DNSRecordTypeA,
			"0",
		).String(),
		tests.MustJSON(dns.Record{
			Data: "10.1.2.3",
		}),
	))

	role := dns.New(inst)
	assert.NotNil(t, role)
	assert.Nil(t, role.Start(ctx, RoleConfig()))
	defer role.Stop()

	AssertDNS(t, role, []d.Question{
		{
			Name:   "bar.TesT.",
			Qtype:  d.TypeA,
			Qclass: d.ClassINET,
		},
	}, "bar.test.	0	IN	A	10.1.2.3")
}

func TestRoleDNS_Memory_MultipleRecords(t *testing.T) {
	tests.Setup(t)
	rootInst := instance.New()
	ctx := tests.Context()
	inst := rootInst.ForRole("dns", ctx)
	tests.PanicIfError(inst.KV().Put(
		ctx,
		inst.KV().Key(
			types.KeyRole,
			types.KeyZones,
			"test.",
		).String(),
		tests.MustJSON(dns.Zone{
			HandlerConfigs: []map[string]interface{}{
				{
					"type": "memory",
				},
			},
		}),
	))
	recordKey := func(uid string) string {
		return inst.KV().Key(
			types.KeyRole,
			types.KeyZones,
			"test.",
			"foo",
			types.DNSRecordTypeAAAA,
			uid,
		).String()
	}
	putRecord := func(uid string, data string) {
		tests.PanicIfError(inst.KV().Put(ctx, recordKey(uid), tests.MustJSON(dns.Record{
			Data: data,
		})))
	}
	putRecord("a", "2001:db8::1")
	putRecord("b", "2001:db8::2")

	role := dns.New(inst)
	assert.NotNil(t, role)
	assert.Nil(t, role.Start(ctx, RoleConfig()))
	defer role.Stop()

	answers := func() []string {
		fw := NewNullDNSWriter()
		role.Handler(fw, &d.Msg{
			Question: []d.Question{
				{
					Name:   "foo.test.",
					Qtype:  d.TypeAAAA,
					Qclass: d.ClassINET,
				},
			},
		})
		data := []string{}
		for _, a := range fw.Msg().Answer {
			data = append(data, a.(*d.AAAA).AAAA.String())
		}
		slices.Sort(data)
		return data
	}
	assertAnswers := func(expected ...string) {
		t.Helper()
		assert.Eventually(t, func() bool {
			return slices.Equal(expected, answers())
		}, 5*time.Second, 10*time.Millisecond, "expected %v", expected)
	}

	// Records loaded when the zone is initialised
	assert.Equal(t, []string{"2001:db8::1", "2001:db8::2"}, answers())

	// Records added, updated and removed while the zone is being watched. The watch is started in the
	// background, so repeat the first write until it is picked up
	assert.Eventually(t, func() bool {
		putRecord("c", "2001:db8::3")
		return slices.Equal([]string{"2001:db8::1", "2001:db8::2", "2001:db8::3"}, answers())
	}, 5*time.Second, 10*time.Millisecond)

	putRecord("b", "2001:db8::4")
	assertAnswers("2001:db8::1", "2001:db8::3", "2001:db8::4")

	tests.PanicIfError(inst.KV().Delete(ctx, recordKey("a")))
	assertAnswers("2001:db8::3", "2001:db8::4")

	tests.PanicIfError(inst.KV().Delete(ctx, recordKey("b")))
	tests.PanicIfError(inst.KV().Delete(ctx, recordKey("c")))
	assertAnswers()
}
