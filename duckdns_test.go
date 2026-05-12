package duckdns_test

import (
	"context"
	"duckdns"
	"net"
	"os"
	"strings"
	"testing"
)

func TestClient_Update(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		domain  string
		token   string
		opts    []duckdns.ClientOption
		want    string
		wantErr bool
	}{
		struct {
			name    string
			domain  string
			token   string
			opts    []duckdns.ClientOption
			want    string
			wantErr bool
		}{
			name:   "update both ipv4 and ipv6 addresses using environment variables",
			domain: os.Getenv("DUCK_DOMAIN"),
			token:  os.Getenv("DUCK_TOKEN"),
			opts: []duckdns.ClientOption{
				duckdns.IP(net.ParseIP(os.Getenv("DUCK_IP"))),
				duckdns.IPv6(net.ParseIP(os.Getenv("DUCK_IPV6"))),
			},
			want: "OK",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := duckdns.New(tt.domain, tt.token, tt.opts...)
			got, gotErr := c.Update(context.Background())
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("Update() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("Update() succeeded unexpectedly")
			}
			if strings.TrimSpace(got) != tt.want {
				t.Errorf("Update() = %v, want %v", got, tt.want)
			}
		})
	}
}
