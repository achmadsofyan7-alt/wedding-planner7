package database

import (
	"database/sql"
	"fmt"
	"log"
	"net/url"
	"os"
	"strings"
	"time"

	_ "github.com/lib/pq"
)

var DB *sql.DB

// ResolveDatabaseURL returns the best available Postgres connection string from
// common local and Vercel-Supabase environment variables, normalized for lib/pq.
func ResolveDatabaseURL() string {
	candidates := []string{
		os.Getenv("DATABASE_URL"),
		os.Getenv("POSTGRES_URL"),
		os.Getenv("POSTGRES_PRISMA_URL"),
		os.Getenv("POSTGRES_URL_NON_POOLING"),
	}
	for _, c := range candidates {
		if trimmed := strings.TrimSpace(c); trimmed != "" {
			return NormalizePostgresURL(trimmed)
		}
	}
	return ""
}

// NormalizePostgresURL strips query parameters rejected by github.com/lib/pq
// (such as Prisma/Supavisor hints) and enables binary_parameters for pooler ports.
func NormalizePostgresURL(raw string) string {
	clean := strings.Trim(strings.TrimSpace(raw), `"'`)
	if clean == "" {
		return ""
	}

	u, err := url.Parse(clean)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return clean
	}

	q := u.Query()
	for _, unsupported := range []string{"pgbouncer", "supa", "workaround", "connection_limit"} {
		q.Del(unsupported)
	}

	hostLower := strings.ToLower(u.Hostname())
	isLocalhost := hostLower == "localhost" || hostLower == "127.0.0.1" || hostLower == "::1"
	if !isLocalhost && q.Get("sslmode") == "" {
		q.Set("sslmode", "require")
	}

	if (u.Port() == "6543" || strings.Contains(hostLower, "pooler.supabase.com")) && q.Get("binary_parameters") == "" {
		q.Set("binary_parameters", "yes")
	}

	u.RawQuery = q.Encode()
	return u.String()
}

// InitDB initializes PostgreSQL connection to Supabase
func InitDB(dataSourceName string) (*sql.DB, error) {
	normalized := NormalizePostgresURL(dataSourceName)
	if normalized == "" {
		return nil, fmt.Errorf("DATABASE_URL connection string is empty")
	}

	db, err := sql.Open("postgres", normalized)
	if err != nil {
		return nil, fmt.Errorf("error opening database connection: %w", err)
	}

	// Supabase recommends connection pooling settings for serverless / cloud apps
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	// Verify connection
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("error pinging database (check DATABASE_URL / Supabase credentials): %w", err)
	}

	DB = db
	log.Println("✅ Successfully connected to Supabase PostgreSQL!")
	return db, nil
}

// AutoMigrate creates tables if they do not exist
func AutoMigrate(db *sql.DB) error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id_user BIGSERIAL PRIMARY KEY,
			username VARCHAR(100) UNIQUE NOT NULL,
			password VARCHAR(32) NOT NULL,
			name VARCHAR(255) NOT NULL,
			role VARCHAR(50) DEFAULT 'admin',
			created_at TIMESTAMPTZ DEFAULT NOW(),
			updated_at TIMESTAMPTZ DEFAULT NOW()
		);`,
		`ALTER TABLE users ALTER COLUMN password TYPE VARCHAR(32);`,
		`CREATE TABLE IF NOT EXISTS pengantin (
			id BIGSERIAL PRIMARY KEY,
			id_user BIGINT UNIQUE REFERENCES users(id_user) ON DELETE CASCADE,
			calon_pengantin_pria VARCHAR(255) DEFAULT '',
			calon_pengantin_wanita VARCHAR(255) DEFAULT '',
			tanggal_pernikahan VARCHAR(100) DEFAULT '',
			lokasi TEXT DEFAULT '',
			created_at TIMESTAMPTZ DEFAULT NOW(),
			updated_at TIMESTAMPTZ DEFAULT NOW()
		);`,
		`CREATE TABLE IF NOT EXISTS tamu (
			id BIGINT PRIMARY KEY,
			id_user BIGINT REFERENCES users(id_user) ON DELETE CASCADE,
			nama_tamu VARCHAR(255) NOT NULL,
			kategori VARCHAR(100) DEFAULT '',
			kontak VARCHAR(100) DEFAULT '',
			konfirmasi VARCHAR(50) DEFAULT 'Pending',
			created_at TIMESTAMPTZ DEFAULT NOW()
		);`,
		`CREATE TABLE IF NOT EXISTS transaksi (
			id_transaksi BIGINT PRIMARY KEY,
			id_user BIGINT REFERENCES users(id_user) ON DELETE CASCADE,
			tanggal VARCHAR(50) NOT NULL,
			keterangan TEXT NOT NULL,
			kategori VARCHAR(100) DEFAULT '',
			kredit_debit NUMERIC(15, 2) NOT NULL DEFAULT 0,
			created_at TIMESTAMPTZ DEFAULT NOW()
		);`,
		`CREATE TABLE IF NOT EXISTS rencana (
			id BIGINT PRIMARY KEY,
			id_user BIGINT REFERENCES users(id_user) ON DELETE CASCADE,
			tugas_rencana TEXT NOT NULL,
			tgl_deadline VARCHAR(50) DEFAULT '',
			status VARCHAR(50) DEFAULT 'pending',
			created_at TIMESTAMPTZ DEFAULT NOW()
		);`,
		`CREATE INDEX IF NOT EXISTS idx_pengantin_user ON pengantin(id_user);`,
		`CREATE INDEX IF NOT EXISTS idx_tamu_user ON tamu(id_user);`,
		`CREATE INDEX IF NOT EXISTS idx_transaksi_user ON transaksi(id_user);`,
		`CREATE INDEX IF NOT EXISTS idx_rencana_user ON rencana(id_user);`,
	}

	for _, q := range queries {
		if _, err := db.Exec(q); err != nil {
			return fmt.Errorf("error running migration: %w", err)
		}
	}

	log.Println("✅ Database migration checked / tables created.")
	return nil
}
