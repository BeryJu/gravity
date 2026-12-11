package utils

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHostnameFQDN(t *testing.T) {
	cases := []struct {
		name     string
		hostname string
		zone     string
		want     string
	}{
		{name: "root zone dot", hostname: "testhost", zone: ".", want: "testhost."},
		{name: "empty zone", hostname: "testhost", zone: "", want: "testhost."},
		{name: "zone with trailing dot", hostname: "testhost", zone: "example.com.", want: "testhost.example.com."},
		{name: "zone without trailing dot", hostname: "testhost", zone: "example.com", want: "testhost.example.com."},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			got := HostnameFQDN(tt.hostname, tt.zone)
			assert.Equal(t, tt.want, got)
			assert.True(t, strings.HasSuffix(got, "."))
			assert.NotContains(t, got, "..")
		})
	}
}
