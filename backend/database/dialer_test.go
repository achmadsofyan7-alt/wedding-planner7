package database

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"testing"
)

func TestIsDNSLookupError(t *testing.T) {
	cases := []struct {
		err  error
		want bool
	}{
		{&net.DNSError{Err: "no such host", Name: "example.invalid"}, true},
		{fmt.Errorf("dial tcp: lookup aws-1-eu-west-1.pooler.supabase.com: no such host"), true},
		{errors.New("dial tcp 1.2.3.4:6543: connect: connection refused"), false},
		{nil, false},
	}
	for _, tc := range cases {
		if got := isDNSLookupError(tc.err); got != tc.want {
			t.Fatalf("isDNSLookupError(%v) = %v, want %v", tc.err, got, tc.want)
		}
	}
}

func TestNormalizePostgresURLSetsConnectTimeoutForRemote(t *testing.T) {
	got := NormalizePostgresURL("postgresql://postgres.ref:pw@aws-1-eu-west-1.pooler.supabase.com:6543/postgres")
	u, err := url.Parse(got)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if u.Query().Get("connect_timeout") != "10" {
		t.Fatalf("expected connect_timeout=10, got %q", u.Query().Get("connect_timeout"))
	}
}
