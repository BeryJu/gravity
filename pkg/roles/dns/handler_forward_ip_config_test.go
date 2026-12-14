package dns

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestIPForwarderCacheTTLFromZoneJSON(t *testing.T) {
	for _, tt := range []struct {
		name string
		ttl  string
		want int
	}{
		{name: "never cache", ttl: `-1`, want: -1},
		{name: "cache forever", ttl: `-2`, want: -2},
		{name: "configured TTL", ttl: `60`, want: 60},
		{name: "string TTL", ttl: `"-1"`, want: -1},
		{name: "fractional TTL", ttl: `-1.5`, want: 0},
		{name: "out of range TTL", ttl: `9223372036854775808`, want: 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			zone := &Zone{log: zap.NewNop()}
			require.NoError(t, json.Unmarshal([]byte(`{"handlerConfigs":[{"type":"forward_ip","cache_ttl":`+tt.ttl+`}]}`), zone))
			handler := NewIPForwarderHandler(zone, zone.HandlerConfigs[0])
			require.Equal(t, tt.want, handler.CacheTTL)
		})
	}
}
