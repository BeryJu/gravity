package dns

import (
	"context"
	"encoding/json"
	"maps"
	"net"
	"net/netip"
	"strings"
	"time"

	"beryju.io/gravity/pkg/roles"
	"beryju.io/gravity/pkg/roles/dns/types"
	"beryju.io/gravity/pkg/roles/dns/utils"
	tsdbTypes "beryju.io/gravity/pkg/roles/tsdb/types"
	"beryju.io/gravity/pkg/storage/watcher"
	"github.com/getsentry/sentry-go"
	"github.com/miekg/dns"
	"go.etcd.io/etcd/api/v3/mvccpb"
	"go.uber.org/zap"
)

const (
	DefaultTTL = 3600
)

type Zone struct {
	inst    roles.Instance
	role    *Role
	log     *zap.Logger
	etcdKey string

	h []Handler

	records *watcher.Watcher[map[string]*Record]

	Name           string                   `json:"-"`
	HandlerConfigs []map[string]interface{} `json:"handlerConfigs"`
	DefaultTTL     uint32                   `json:"defaultTTL"`
	Authoritative  bool                     `json:"authoritative"`
	Hook           string                   `json:"hook"`
}

func (z *Zone) Handlers() []Handler {
	return append([]Handler{
		// Internal SOA handler
		&SOAIntHandler{z},
	}, z.h...)
}

func (z *Zone) resolveUpdateMetrics(dur time.Duration, q *utils.DNSRequest, h Handler) {
	for _, question := range q.Question {
		dnsQueries.WithLabelValues(
			dns.TypeToString[question.Qtype],
			h.Identifier(),
			z.Name,
		).Inc()
		dnsQueryDuration.WithLabelValues(
			dns.TypeToString[question.Qtype],
			h.Identifier(),
			z.Name,
		).Observe(dur.Seconds())
		go z.inst.DispatchEvent(tsdbTypes.EventTopicTSDBInc, roles.NewEvent(
			context.Background(),
			map[string]interface{}{
				"key": z.inst.KV().Key(
					types.KeyRole,
					types.KeyHandlerType,
					h.Identifier(),
				).String(),
				"default": tsdbTypes.Metric{
					ResetOnWrite: true,
				},
			},
		))
		go z.inst.DispatchEvent(tsdbTypes.EventTopicTSDBInc, roles.NewEvent(
			context.Background(),
			map[string]interface{}{
				"key": z.inst.KV().Key(
					types.KeyRole,
					types.KeyZones,
					z.Name,
				).String(),
				"default": tsdbTypes.Metric{
					ResetOnWrite: true,
				},
			},
		))
	}
}

func stripOPTRecords(extra []dns.RR) []dns.RR {
	filtered := make([]dns.RR, 0, len(extra))
	for _, rr := range extra {
		if rr.Header().Rrtype != dns.TypeOPT {
			filtered = append(filtered, rr)
		}
	}
	return filtered
}

func getIP(addr net.Addr) *netip.Addr {
	clientIP := ""
	switch addr := addr.(type) {
	case *net.UDPAddr:
		clientIP = addr.IP.String()
	case *net.TCPAddr:
		clientIP = addr.IP.String()
	}
	i, err := netip.ParseAddr(clientIP)
	if err != nil {
		return nil
	}
	return &i
}

func (z *Zone) resolve(w dns.ResponseWriter, r *utils.DNSRequest, span *sentry.Span) {
	z.inst.ExecuteHook(roles.HookOptions{
		Source: z.Hook,
		Method: "onDNSRequestBefore",
	}, r)
	for idx, handler := range z.Handlers() {
		ss := span.StartChild("gravity.dns.request.handler")
		ss.Description = handler.Identifier()
		z.log.Debug("sending request to handler", zap.String("handler", handler.Identifier()))
		ss.SetTag("gravity.dns.handler", handler.Identifier())
		// Create new request for handler with the correct context
		hr := r.Chain(r.Msg, ss.Context(), utils.DNSRoutingMeta{
			HandlerIdx:      idx,
			HasMoreHandlers: len(z.h)-(idx+1) > 0,
			ResolveRequest: func(w dns.ResponseWriter, r *utils.DNSRequest) {
				z.log.Debug("Next lookup iteration", zap.Int("iter", r.Iteration()))
				z.role.rootHandler(w, r)
			},
		})

		handlerReply := handler.Handle(utils.NewFakeDNSWriter(w), hr)
		ss.Finish()

		if handlerReply != nil {
			z.log.Debug("returning reply from handler", zap.String("handler", handler.Identifier()))
			if i := getIP(w.RemoteAddr()); i != nil && (i.IsPrivate() || i.IsLoopback()) {
				handlerReply.RecursionAvailable = r.RecursionDesired
			}
			// Strip any OPT records from upstream to avoid duplicate OPT records,
			// which violates RFC 6891 and causes "overflowing header size" errors downstream.
			handlerReply.Extra = stripOPTRecords(handlerReply.Extra)
			// Only add EDNS0 if the client advertised support for it, and mirror
			// the client's advertised UDP size and DO bit.
			if clientOpt := r.IsEdns0(); clientOpt != nil {
				handlerReply.SetEdns0(clientOpt.UDPSize(), clientOpt.Do())
			}
			handlerReply.SetReply(r.Msg)
			z.inst.ExecuteHook(roles.HookOptions{
				Source: z.Hook,
				Method: "onDNSRequestAfter",
			}, r, handlerReply)
			err := w.WriteMsg(handlerReply)
			if err != nil {
				z.log.Warn("failed to write response", zap.Error(err))
			}
			z.resolveUpdateMetrics(ss.EndTime.Sub(ss.StartTime), r, handler)
			return
		}
		z.log.Debug("no reply, trying next handler", zap.String("handler", handler.Identifier()))
	}
	z.log.Debug("no handler has a reply")
	fallback := new(dns.Msg)
	fallback.SetReply(r.Msg)
	err := w.WriteMsg(fallback)
	if err != nil {
		z.log.Warn("failed to write response", zap.Error(err))
	}
}

func (r *Role) newZone(name string) *Zone {
	z := &Zone{
		Name:       strings.ToLower(name),
		DefaultTTL: DefaultTTL,
		inst:       r.i,
		h:          make([]Handler, 0),
		role:       r,
	}
	return z
}

func (r *Role) zoneFromKV(raw *mvccpb.KeyValue) (*Zone, error) {
	prefix := r.i.KV().Key(types.KeyRole, types.KeyZones).Prefix(true).String()
	name := strings.TrimPrefix(string(raw.Key), prefix)
	z := r.newZone(name)
	z.etcdKey = string(raw.Key)
	err := json.Unmarshal(raw.Value, &z)
	if err != nil {
		return nil, err
	}
	z.log = r.log.With(zap.String("zone", z.Name))
	return z, nil
}

func (z *Zone) Init(ctx context.Context) {
	z.records = watcher.New(
		func(kv *mvccpb.KeyValue) (map[string]*Record, error) {
			rr, err := z.recordFromKV(kv)
			if err != nil {
				return nil, err
			}
			// Copy the existing map as it might be in use by a handler
			uidMap := make(map[string]*Record)
			maps.Copy(uidMap, z.records.Get(rr.recordKey))
			uidMap[rr.uid] = rr
			return uidMap, nil
		},
		z.inst.KV(),
		z.inst.KV().Key(z.etcdKey).Prefix(true),
		watcher.WithPrefix[map[string]*Record](),
		watcher.WithKeyFunc[map[string]*Record](func(key string) string {
			// Trim the UID from the key, which we save in a map
			// and not as part of the outside cache key
			return z.recordFromKey(key).recordKey
		}),
		watcher.WithDelete(func(entry map[string]*Record, kv *mvccpb.KeyValue) (map[string]*Record, bool) {
			uidMap := maps.Clone(entry)
			delete(uidMap, z.recordFromKey(string(kv.Key)).uid)
			return uidMap, len(uidMap) > 0
		}),
		watcher.WithBeforeUpdate[map[string]*Record](func(entry map[string]*Record, direction mvccpb.Event_EventType) {
			// Update metrics
			switch direction {
			case mvccpb.DELETE:
				dnsRecordsMetric.WithLabelValues(z.Name).Dec()
			case mvccpb.PUT:
				dnsRecordsMetric.WithLabelValues(z.Name).Inc()
			}
		}),
	)
	z.records.Start(ctx)
	for _, handlerCfg := range z.HandlerConfigs {
		tt := handlerCfg["type"]
		if tt == nil {
			z.log.Warn("forwarder entry without type")
			continue
		}
		t := tt.(string)
		hc, ok := HandlerRegistry.Find(t)
		if !ok {
			z.log.Warn("invalid forwarder type", zap.String("type", t))
			continue
		}
		z.h = append(z.h, hc(z, handlerCfg))
	}
}

func (z *Zone) StopWatchingRecords() {
	if z != nil && z.records != nil {
		z.records.Stop()
	}
}

func (z *Zone) put(ctx context.Context) error {
	raw, err := json.Marshal(&z)
	if err != nil {
		return err
	}

	_, err = z.inst.KV().Put(
		ctx,
		z.inst.KV().Key(
			types.KeyRole,
			types.KeyZones,
			strings.ToLower(z.Name),
		).String(),
		string(raw),
	)
	if err != nil {
		return err
	}
	return nil
}
