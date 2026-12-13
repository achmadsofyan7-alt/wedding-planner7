package database

import (
	"net/url"
	"testing"
)

func TestNormalizePostgresURL(t *testing.T) {
	raw := `"postgresql://postgres.ref:secret@aws-0-ap-southeast-1.pooler.supabase.com:6543/postgres?pgbouncer=true&supa=base-pooler.x&workaround=supabase-pooler.vercel&connection_limit=1"`
	got := NormalizePostgresURL(raw)

	u, err := url.Parse(got)
	if err != nil {
		t.Fatalf("failed to parse normalized url %q: %v", got, err)
	}
	q := u.Query()
	for _, removed := range []string{"pgbouncer", "supa", "workaround", "connection_limit"} {
		if q.Has(removed) {
			t.Errorf("expected query param %q to be stripped, got %q", removed, got)
		}
	}
	if q.Get("binary_parameters") != "yes" {
		t.Errorf("expected binary_parameters=yes for port 6543 pooler, got %q", q.Get("binary_parameters"))
	}
	if q.Get("sslmode") != "require" {
		t.Errorf("expected sslmode=require for remote supabase host, got %q", q.Get("sslmode"))
	}
}

func TestNormalizePostgresURL_LocalhostPreserved(t *testing.T) {
	raw := "postgres://postgres:postgres@localhost:5432/wedding_db?sslmode=disable"
	got := NormalizePostgresURL(raw)
	if got != raw {
		t.Errorf("expected localhost URL unchanged, got %q", got)
	}
}

func TestResolveDatabaseURL_Priority(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("POSTGRES_URL", "postgresql://postgres.ref:pw@aws-0-ap-southeast-1.pooler.supabase.com:6543/postgres")
	t.Setenv("POSTGRES_URL_NON_POOLING", "postgresql://postgres:pw@db.ref.supabase.co:5432/postgres")

	got := ResolveDatabaseURL()
	u, err := url.Parse(got)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if u.Port() != "6543" {
		t.Errorf("expected POSTGRES_URL (6543) to take precedence over NON_POOLING, got port %q", u.Port())
	}
}
