-- ========================================================
-- Schema Database Wedding Planner (Supabase PostgreSQL)
-- Dibuat sesuai dengan struktur spreadsheet gsheet/database.ods
-- ========================================================

-- Aktifkan ekstensi uuid jika dibutuhkan di masa mendatang
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- 1. TABEL USERS (Sesuai Sheet Users)
-- Kolom: id_user, username, password, name, role
-- Catatan Keamanan: Kolom password menyimpan hash MD5 (32 karakter heksadesimal)
CREATE TABLE IF NOT EXISTS users (
    id_user BIGSERIAL PRIMARY KEY,
    username VARCHAR(100) UNIQUE NOT NULL,
    password VARCHAR(32) NOT NULL, -- Menyimpan hash MD5 (32 karakter hex)
    name VARCHAR(255) NOT NULL,
    role VARCHAR(50) DEFAULT 'admin',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- 2. TABEL PENGANTIN / PROFIL PERNIKAHAN (Sesuai Sheet Pengantin)
-- Kolom: id, id_user, calon_pengantin_pria, calon_pengantin_wanita, tanggal_pernikahan, Lokasi
CREATE TABLE IF NOT EXISTS pengantin (
    id BIGSERIAL PRIMARY KEY,
    id_user BIGINT UNIQUE REFERENCES users(id_user) ON DELETE CASCADE,
    calon_pengantin_pria VARCHAR(255) DEFAULT '',
    calon_pengantin_wanita VARCHAR(255) DEFAULT '',
    tanggal_pernikahan VARCHAR(100) DEFAULT '',
    lokasi TEXT DEFAULT '',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- 3. TABEL TAMU (Sesuai Sheet Tamu)
-- Kolom: id, nama_tamu, kategori, kontak, konfirmasi, id_user
CREATE TABLE IF NOT EXISTS tamu (
    id BIGINT PRIMARY KEY,
    id_user BIGINT REFERENCES users(id_user) ON DELETE CASCADE,
    nama_tamu VARCHAR(255) NOT NULL,
    kategori VARCHAR(100) DEFAULT '',
    kontak VARCHAR(100) DEFAULT '',
    konfirmasi VARCHAR(50) DEFAULT 'Pending',
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- 4. TABEL TRANSAKSI (Sesuai Sheet Transaksi)
-- Kolom: id_transaksi, tanggal, Keterangan, Kategori, Kredit_Debit, id_user
CREATE TABLE IF NOT EXISTS transaksi (
    id_transaksi BIGINT PRIMARY KEY,
    id_user BIGINT REFERENCES users(id_user) ON DELETE CASCADE,
    tanggal VARCHAR(50) NOT NULL,
    keterangan TEXT NOT NULL,
    kategori VARCHAR(100) DEFAULT '',
    kredit_debit NUMERIC(15, 2) NOT NULL DEFAULT 0,
    owner VARCHAR(20) NOT NULL DEFAULT 'vian',
    category_scope VARCHAR(30) NOT NULL DEFAULT 'umum',
    created_at TIMESTAMPTZ DEFAULT NOW()
);

ALTER TABLE transaksi ADD COLUMN IF NOT EXISTS owner VARCHAR(20) NOT NULL DEFAULT 'vian';
ALTER TABLE transaksi ADD COLUMN IF NOT EXISTS category_scope VARCHAR(30) NOT NULL DEFAULT 'umum';
UPDATE transaksi SET category_scope = 'luar_target' WHERE kredit_debit < 0 AND category_scope = 'umum';

CREATE TABLE IF NOT EXISTS savings_targets (
    id BIGSERIAL PRIMARY KEY,
    id_user BIGINT REFERENCES users(id_user) ON DELETE CASCADE,
    name VARCHAR(100) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    is_default BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
ALTER TABLE savings_targets ADD COLUMN IF NOT EXISTS id_user BIGINT REFERENCES users(id_user) ON DELETE CASCADE;
UPDATE savings_targets SET id_user = (SELECT MIN(id_user) FROM users) WHERE id_user IS NULL;
DROP INDEX IF EXISTS idx_savings_targets_name_lower;
CREATE UNIQUE INDEX IF NOT EXISTS idx_savings_targets_user_name_lower ON savings_targets (id_user, LOWER(name));

-- Seed default target (Lamaran, Nikah) untuk user yang sudah ada sebelum migrasi transaksi lama
INSERT INTO savings_targets (id_user, name, description, is_default)
SELECT u.id_user, 'Lamaran', 'Anggaran persiapan acara lamaran', TRUE
FROM users u
WHERE NOT EXISTS (SELECT 1 FROM savings_targets t WHERE t.id_user = u.id_user AND LOWER(t.name) = 'lamaran')
ON CONFLICT DO NOTHING;
INSERT INTO savings_targets (id_user, name, description, is_default)
SELECT u.id_user, 'Nikah', 'Anggaran persiapan acara pernikahan', TRUE
FROM users u
WHERE NOT EXISTS (SELECT 1 FROM savings_targets t WHERE t.id_user = u.id_user AND LOWER(t.name) = 'nikah')
ON CONFLICT DO NOTHING;

CREATE TABLE IF NOT EXISTS savings_target_items (
    id BIGSERIAL PRIMARY KEY,
    target_id BIGINT NOT NULL REFERENCES savings_targets(id) ON DELETE RESTRICT,
    name VARCHAR(120) NOT NULL,
    target_vian BIGINT NOT NULL DEFAULT 0 CHECK (target_vian >= 0),
    target_vio BIGINT NOT NULL DEFAULT 0 CHECK (target_vio >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_savings_target_items_target ON savings_target_items(target_id);

CREATE TABLE IF NOT EXISTS savings_item_contributions (
    id BIGSERIAL PRIMARY KEY,
    item_id BIGINT NOT NULL REFERENCES savings_target_items(id) ON DELETE RESTRICT,
    owner VARCHAR(10) NOT NULL CHECK (owner IN ('vian', 'vio')),
    amount BIGINT NOT NULL CHECK (amount > 0),
    date DATE NOT NULL,
    note TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_savings_contributions_item ON savings_item_contributions(item_id);

-- Level 2: Sub-Acara di dalam Event / Target Utama
CREATE TABLE IF NOT EXISTS budget_sub_events (
    id BIGSERIAL PRIMARY KEY,
    target_id BIGINT NOT NULL REFERENCES savings_targets(id) ON DELETE RESTRICT,
    name VARCHAR(100) NOT NULL,
    sort_order INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_budget_sub_events_target ON budget_sub_events(target_id);

-- Level 3: Grup Kategori di dalam Sub-Acara
CREATE TABLE IF NOT EXISTS budget_groups (
    id BIGSERIAL PRIMARY KEY,
    sub_event_id BIGINT NOT NULL REFERENCES budget_sub_events(id) ON DELETE RESTRICT,
    name VARCHAR(120) NOT NULL,
    sort_order INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_budget_groups_sub_event ON budget_groups(sub_event_id);

-- Level 4: Item Anggaran
CREATE TABLE IF NOT EXISTS budget_items (
    id BIGSERIAL PRIMARY KEY,
    group_id BIGINT NOT NULL REFERENCES budget_groups(id) ON DELETE RESTRICT,
    name VARCHAR(150) NOT NULL,
    total_price BIGINT NOT NULL DEFAULT 0 CHECK (total_price >= 0),
    notes TEXT NOT NULL DEFAULT '',
    sort_order INT NOT NULL DEFAULT 0,
    legacy_item_id BIGINT UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_budget_items_group ON budget_items(group_id);

-- Riwayat Pembayaran Aktual per Item (multi-pembayaran + link atomik ke transaksi)
CREATE TABLE IF NOT EXISTS budget_item_payments (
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
);
CREATE INDEX IF NOT EXISTS idx_budget_item_payments_item ON budget_item_payments(item_id);
CREATE INDEX IF NOT EXISTS idx_budget_item_payments_linked_tx ON budget_item_payments(linked_transaction_id);

-- Penanda seed default budget per user (agar default tidak muncul kembali setelah dihapus user)
CREATE TABLE IF NOT EXISTS budget_seed_state (
    id_user BIGINT PRIMARY KEY REFERENCES users(id_user) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

UPDATE transaksi AS trx SET category_scope = 'target:' || target.id::text
FROM savings_targets AS target
WHERE LOWER(trx.kategori) = LOWER(target.name) AND trx.category_scope = 'umum' AND trx.id_user = target.id_user;

-- Migrasi v3: setiap transaksi terikat ke Target (savings_targets.id)
ALTER TABLE transaksi ADD COLUMN IF NOT EXISTS target_id BIGINT REFERENCES savings_targets(id) ON DELETE RESTRICT;
CREATE INDEX IF NOT EXISTS idx_transaksi_target ON transaksi(target_id);

-- Kaitkan transaksi lama tanpa target_id ke target 'Lamaran' milik user (fallback target pertama user)
UPDATE transaksi AS trx
SET target_id = (
    SELECT t.id FROM savings_targets t
    WHERE LOWER(t.name) = 'lamaran' AND t.id_user = trx.id_user
    ORDER BY t.id ASC LIMIT 1
)
WHERE trx.target_id IS NULL
  AND EXISTS (SELECT 1 FROM savings_targets t WHERE LOWER(t.name) = 'lamaran' AND t.id_user = trx.id_user);

UPDATE transaksi AS trx
SET target_id = (
    SELECT t.id FROM savings_targets t
    WHERE t.id_user = trx.id_user
    ORDER BY t.id ASC LIMIT 1
)
WHERE trx.target_id IS NULL
  AND EXISTS (SELECT 1 FROM savings_targets t WHERE t.id_user = trx.id_user);

-- 5. TABEL RENCANA (Sesuai Sheet Rencana)
-- Kolom: id, TugasRencana, tgl_deadline, status, id_user
CREATE TABLE IF NOT EXISTS rencana (
    id BIGINT PRIMARY KEY,
    id_user BIGINT REFERENCES users(id_user) ON DELETE CASCADE,
    tugas_rencana TEXT NOT NULL,
    tgl_deadline VARCHAR(50) DEFAULT '',
    status VARCHAR(50) DEFAULT 'pending',
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- Index untuk performa query berdasarkan id_user
CREATE INDEX IF NOT EXISTS idx_pengantin_user ON pengantin(id_user);
CREATE INDEX IF NOT EXISTS idx_tamu_user ON tamu(id_user);
CREATE INDEX IF NOT EXISTS idx_transaksi_user ON transaksi(id_user);
CREATE INDEX IF NOT EXISTS idx_rencana_user ON rencana(id_user);
