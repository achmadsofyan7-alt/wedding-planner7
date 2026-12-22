package database

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/lib/pq"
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
	if !isLocalhost && q.Get("connect_timeout") == "" {
		q.Set("connect_timeout", "10")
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

	connector, err := pq.NewConnector(normalized)
	if err != nil {
		return nil, fmt.Errorf("error creating database connector: %w", err)
	}
	connector.Dialer(&resilientDialer{primary: net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}})
	db := sql.OpenDB(connector)

	// Supabase recommends connection pooling settings for serverless / cloud apps
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)
	db.SetConnMaxIdleTime(5 * time.Minute)

	// Verify connection (with retry for transient mobile DNS/network failures)
	var pingErr error
	for attempt := 1; attempt <= 3; attempt++ {
		pingCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		pingErr = db.PingContext(pingCtx)
		cancel()
		if pingErr == nil {
			break
		}
		if attempt < 3 {
			log.Printf("⚠️  Database ping attempt %d failed: %v (retrying...)", attempt, pingErr)
			time.Sleep(time.Duration(attempt) * 2 * time.Second)
		}
	}
	if pingErr != nil {
		_ = db.Close()
		return nil, fmt.Errorf("error pinging database (check DATABASE_URL / Supabase credentials): %w", pingErr)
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
		`ALTER TABLE transaksi ADD COLUMN IF NOT EXISTS owner VARCHAR(20) NOT NULL DEFAULT 'vian';`,
		`ALTER TABLE transaksi ADD COLUMN IF NOT EXISTS category_scope VARCHAR(30) NOT NULL DEFAULT 'umum';`,
		`UPDATE transaksi SET category_scope = 'luar_target' WHERE kredit_debit < 0 AND category_scope = 'umum';`,
		`CREATE TABLE IF NOT EXISTS savings_targets (
			id BIGSERIAL PRIMARY KEY,
			name VARCHAR(100) NOT NULL,
			description TEXT NOT NULL DEFAULT '',
			is_default BOOLEAN NOT NULL DEFAULT FALSE,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);`,
		`CREATE TABLE IF NOT EXISTS savings_target_items (
			id BIGSERIAL PRIMARY KEY,
			target_id BIGINT NOT NULL REFERENCES savings_targets(id) ON DELETE RESTRICT,
			name VARCHAR(120) NOT NULL,
			target_vian BIGINT NOT NULL DEFAULT 0 CHECK (target_vian >= 0),
			target_vio BIGINT NOT NULL DEFAULT 0 CHECK (target_vio >= 0),
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);`,
		`CREATE INDEX IF NOT EXISTS idx_savings_target_items_target ON savings_target_items(target_id);`,
		`CREATE TABLE IF NOT EXISTS savings_item_contributions (
			id BIGSERIAL PRIMARY KEY,
			item_id BIGINT NOT NULL REFERENCES savings_target_items(id) ON DELETE RESTRICT,
			owner VARCHAR(10) NOT NULL CHECK (owner IN ('vian', 'vio')),
			amount BIGINT NOT NULL CHECK (amount > 0),
			date DATE NOT NULL,
			note TEXT NOT NULL DEFAULT '',
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);`,
		`CREATE INDEX IF NOT EXISTS idx_savings_contributions_item ON savings_item_contributions(item_id);`,
		`ALTER TABLE savings_targets ADD COLUMN IF NOT EXISTS id_user BIGINT REFERENCES users(id_user) ON DELETE CASCADE;`,
		`UPDATE savings_targets SET id_user = (SELECT MIN(id_user) FROM users) WHERE id_user IS NULL;`,
		`DROP INDEX IF EXISTS idx_savings_targets_name_lower;`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_savings_targets_user_name_lower ON savings_targets (id_user, LOWER(name));`,
		`CREATE INDEX IF NOT EXISTS idx_savings_targets_user ON savings_targets(id_user);`,
		`INSERT INTO savings_targets (id_user,name,description,is_default)
		 SELECT u.id_user,'Lamaran','Anggaran persiapan acara lamaran',TRUE
		 FROM users u
		 WHERE NOT EXISTS (SELECT 1 FROM savings_targets t WHERE t.id_user=u.id_user AND LOWER(t.name)='lamaran')
		 ON CONFLICT DO NOTHING;`,
		`INSERT INTO savings_targets (id_user,name,description,is_default)
		 SELECT u.id_user,'Nikah','Anggaran persiapan acara pernikahan',TRUE
		 FROM users u
		 WHERE NOT EXISTS (SELECT 1 FROM savings_targets t WHERE t.id_user=u.id_user AND LOWER(t.name)='nikah')
		 ON CONFLICT DO NOTHING;`,
		`CREATE TABLE IF NOT EXISTS budget_sub_events (
			id BIGSERIAL PRIMARY KEY,
			target_id BIGINT NOT NULL REFERENCES savings_targets(id) ON DELETE RESTRICT,
			name VARCHAR(100) NOT NULL,
			sort_order INT NOT NULL DEFAULT 0,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);`,
		`CREATE INDEX IF NOT EXISTS idx_budget_sub_events_target ON budget_sub_events(target_id);`,
		`CREATE TABLE IF NOT EXISTS budget_groups (
			id BIGSERIAL PRIMARY KEY,
			sub_event_id BIGINT NOT NULL REFERENCES budget_sub_events(id) ON DELETE RESTRICT,
			name VARCHAR(120) NOT NULL,
			sort_order INT NOT NULL DEFAULT 0,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);`,
		`CREATE INDEX IF NOT EXISTS idx_budget_groups_sub_event ON budget_groups(sub_event_id);`,
		`CREATE TABLE IF NOT EXISTS budget_items (
			id BIGSERIAL PRIMARY KEY,
			group_id BIGINT NOT NULL REFERENCES budget_groups(id) ON DELETE RESTRICT,
			name VARCHAR(150) NOT NULL,
			total_price BIGINT NOT NULL DEFAULT 0 CHECK (total_price >= 0),
			notes TEXT NOT NULL DEFAULT '',
			sort_order INT NOT NULL DEFAULT 0,
			legacy_item_id BIGINT UNIQUE,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);`,
		`CREATE INDEX IF NOT EXISTS idx_budget_items_group ON budget_items(group_id);`,
		`CREATE TABLE IF NOT EXISTS budget_item_payments (
			id BIGSERIAL PRIMARY KEY,
			item_id BIGINT NOT NULL REFERENCES budget_items(id) ON DELETE RESTRICT,
			owner VARCHAR(10) NOT NULL CHECK (owner IN ('vian', 'vio')),
			amount BIGINT NOT NULL CHECK (amount > 0),
			payment_date DATE NOT NULL,
			note TEXT NOT NULL DEFAULT '',
			linked_transaction_id BIGINT REFERENCES transaksi(id_transaksi) ON DELETE SET NULL,
			legacy_contribution_id BIGINT UNIQUE,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);`,
		`CREATE INDEX IF NOT EXISTS idx_budget_item_payments_item ON budget_item_payments(item_id);`,
		`CREATE INDEX IF NOT EXISTS idx_budget_item_payments_linked_tx ON budget_item_payments(linked_transaction_id);`,
		`CREATE TABLE IF NOT EXISTS budget_seed_state (
			id_user BIGINT PRIMARY KEY REFERENCES users(id_user) ON DELETE CASCADE,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);`,
		`INSERT INTO budget_sub_events (target_id, name, sort_order)
		 SELECT t.id, 'Acara Utama', 0 FROM savings_targets t
		 WHERE NOT EXISTS (SELECT 1 FROM budget_sub_events se WHERE se.target_id = t.id);`,
		`INSERT INTO budget_sub_events (target_id, name, sort_order)
		 SELECT t.id, 'Kunjungan Balik', 1 FROM savings_targets t
		 WHERE LOWER(t.name) = 'lamaran' AND NOT EXISTS (SELECT 1 FROM budget_sub_events se WHERE se.target_id = t.id AND LOWER(se.name) = 'kunjungan balik');`,
		`INSERT INTO budget_groups (sub_event_id, name, sort_order)
		 SELECT se.id, g.name, g.ord FROM budget_sub_events se
		 JOIN savings_targets t ON t.id = se.target_id
		 CROSS JOIN (VALUES ('VENUE', 0), ('SESERAHAN DAN HANTARAN', 1), ('MAKE UP', 2), ('OUTFIT', 3), ('TRANSPORTASI', 4)) AS g(name, ord)
		 WHERE LOWER(t.name) = 'lamaran' AND LOWER(se.name) = 'acara utama'
		   AND NOT EXISTS (SELECT 1 FROM budget_groups bg WHERE bg.sub_event_id = se.id);`,
		`INSERT INTO budget_groups (sub_event_id, name, sort_order)
		 SELECT se.id, 'UMUM', 0 FROM budget_sub_events se
		 WHERE LOWER(se.name) = 'acara utama'
		   AND NOT EXISTS (SELECT 1 FROM budget_groups bg WHERE bg.sub_event_id = se.id);`,
		`INSERT INTO budget_items (group_id, name, total_price, sort_order, legacy_item_id)
		 SELECT g.id, i.name, i.target_vian + i.target_vio, 0, i.id
		 FROM savings_target_items i
		 JOIN LATERAL (SELECT se.id FROM budget_sub_events se WHERE se.target_id = i.target_id AND LOWER(se.name) = 'acara utama' ORDER BY se.id LIMIT 1) se ON true
		 JOIN LATERAL (SELECT bg.id FROM budget_groups bg WHERE bg.sub_event_id = se.id ORDER BY bg.sort_order, bg.id LIMIT 1) g ON true
		 WHERE NOT EXISTS (SELECT 1 FROM budget_items bi WHERE bi.legacy_item_id = i.id);`,
		`INSERT INTO budget_item_payments (item_id, owner, amount, payment_date, note, legacy_contribution_id)
		 SELECT bi.id, c.owner, c.amount, c.date, c.note, c.id
		 FROM savings_item_contributions c JOIN budget_items bi ON bi.legacy_item_id = c.item_id
		 WHERE NOT EXISTS (SELECT 1 FROM budget_item_payments p WHERE p.legacy_contribution_id = c.id);`,
		`UPDATE transaksi AS trx SET category_scope = 'target:' || target.id::text
		 FROM savings_targets AS target
		 WHERE LOWER(trx.kategori) = LOWER(target.name) AND trx.category_scope = 'umum' AND trx.id_user = target.id_user;`,
		`ALTER TABLE transaksi ADD COLUMN IF NOT EXISTS target_id BIGINT REFERENCES savings_targets(id) ON DELETE RESTRICT;`,
		`CREATE INDEX IF NOT EXISTS idx_transaksi_target ON transaksi(target_id);`,
		`UPDATE transaksi AS trx
		 SET target_id = (
			SELECT t.id FROM savings_targets t
			WHERE LOWER(t.name) = 'lamaran' AND t.id_user = trx.id_user
			ORDER BY t.id ASC LIMIT 1
		 )
		 WHERE trx.target_id IS NULL
		   AND EXISTS (SELECT 1 FROM savings_targets t WHERE LOWER(t.name) = 'lamaran' AND t.id_user = trx.id_user);`,
		`UPDATE transaksi AS trx
		 SET target_id = (
			SELECT t.id FROM savings_targets t
			WHERE t.id_user = trx.id_user
			ORDER BY t.id ASC LIMIT 1
		 )
		 WHERE trx.target_id IS NULL
		   AND EXISTS (SELECT 1 FROM savings_targets t WHERE t.id_user = trx.id_user);`,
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
