# 💍 Wedding Planner Web App

Aplikasi web modern untuk perencanaan pernikahan, manajemen checklist persiapan, daftar tamu RSVP, dan pencatatan arus kas (*cash flow*) secara *real-time*.

Dibangun menggunakan **Vue 3**, **TypeScript**, dan **Vite** pada sisi *frontend*, dengan dukungan backend **Golang + Supabase PostgreSQL** (lokal maupun *serverless* di **Vercel**) serta opsi backend **Google Apps Script + Google Sheets**.

---

## 📑 Daftar Isi

1. [Fitur Utama](#-fitur-utama)
2. [Teknologi yang Digunakan](#-teknologi-yang-digunakan)
3. [Struktur Proyek](#-struktur-proyek)
4. [Cara Menjalankan (Backend Golang & Supabase)](#-1-cara-menjalankan-backend-golang--supabase)
5. [Cara Menjalankan Frontend](#-2-cara-menjalankan-frontend)
6. [Deploy ke Vercel](#-3-deploy-ke-vercel)
7. [Opsi Alternatif: Google Sheets & Apps Script](#-4-opsi-alternatif-google-sheets--apps-script)
8. [Panduan Penggunaan](#-5-panduan-penggunaan)
9. [Troubleshooting & Tips](#-6-troubleshooting--tips)

---

## ✨ Fitur Utama

- 🔐 **Autentikasi & Registrasi Akun (`/`, `/register`)**:
  - Pengguna baru dapat langsung membuat akun melalui halaman **Register** (`/register`) dengan input Nama Lengkap, Username, Password, dan Konfirmasi Password.
  - Password di-hash menggunakan **MD5** di sisi klien sebelum dikirim ke server, dan sesi login/register dikelola melalui cookie (`token` & `user`).
- 👤 **Isolasi Data per Akun (`id_user`)**: Seluruh data (*Rencana*, *Transaksi*, *Tamu*, dan *Profil Pengantin*) dipisahkan berdasarkan `id_user` sehingga setiap akun hanya mengakses data miliknya sendiri.
- 📊 **Dashboard Ringkas & Countdown Hari-H**:
  - Menampilkan profil pasangan, hitung mundur otomatis menuju tanggal pernikahan, statistik ringkas (*Sisa Waktu*, *Progress*, *Tabungan*, *Tamu*), pratinjau *Checklist Persiapan*, serta *Transaksi Terakhir* dengan indikator Debit/Kredit.
- 📋 **Manajemen Rencana (Checklist)**: Tambah tugas persiapan, atur tenggat waktu (*deadline*), ubah status (`pending` / `selesai`), segarkan data, dan hapus tugas.
- 💰 **Pencatatan Tabungan & Transaksi**: Catat pemasukan (**Debit +**) dan pengeluaran (**Kredit −**) berdasarkan kategori beserta ringkasan total Debit, Kredit, dan Saldo.
- 👥 **Manajemen Tamu Undangan (RSVP)**: Kelola daftar tamu, kategori relasi, kontak/WhatsApp, dan status konfirmasi kehadiran (`Hadir`, `Tidak Hadir`, `Pending`).
- 👰🤵 **Profil Pernikahan (Menu Akun)**: Pengaturan nama calon pengantin pria & wanita, tanggal hari-H, dan lokasi acara.
- 📱 **Responsif & Mobile-Friendly**: Tampilan adaptif untuk desktop, tablet, dan smartphone lengkap dengan drawer sidebar dan aksesibilitas dialog.

---

## 🛠 Teknologi yang Digunakan

- **Frontend**: [Vue 3](https://vuejs.org/) (Composition API + `<script setup>`), [TypeScript](https://www.typescriptlang.org/), [Vite](https://vitejs.dev/)
- **Styling & UI**: [Bootstrap 5.3](https://getbootstrap.com/), [Bootstrap Icons](https://icons.getbootstrap.com/), dan custom CSS theme (`src/style.css`)
- **Routing & State**: [Vue Router 4](https://router.vuejs.org/), [Axios](https://axios-http.com/), [js-cookie](https://github.com/js-cookie/js-cookie)
- **Backend & Database**:
  - **Golang** (`net/http`, `github.com/lib/pq`, `golang.org/x/crypto`) + **Supabase PostgreSQL** *(Utama — mendukung server lokal maupun Vercel Serverless Functions)*
  - **Google Apps Script** + **Google Sheets** *(Opsional)*

---

## 📂 Struktur Proyek

```text
wedding planner/
├── api/
│   └── index.go                        # Entrypoint Vercel Serverless Function (/api/*)
│
├── apps-script/
│   └── Code.gs                         # Alternatif backend serverless (Google Apps Script)
│
├── backend/
│   ├── .env.example                    # Template environment backend Golang
│   ├── main.go                         # Server HTTP lokal Golang (default port 8080)
│   ├── README.md                       # Panduan singkat backend & Supabase
│   ├── database/
│   │   ├── db.go                       # Koneksi PostgreSQL, normalisasi URL, & AutoMigrate
│   │   ├── db_test.go                  # Unit test konfigurasi database
│   │   └── schema.sql                  # Skema SQL tabel users, pengantin, tamu, transaksi, rencana
│   ├── handlers/
│   │   ├── auth.go                     # Autentikasi login & registrasi akun (MD5/bcrypt)
│   │   ├── auth_test.go                # Unit test validasi registrasi & hash password
│   │   ├── dispatcher.go               # Single-endpoint RPC dispatcher (action-based)
│   │   ├── helpers.go                  # Helper JSON & scanner SQL nullable
│   │   ├── helpers_test.go             # Unit test scanner SQL
│   │   ├── pengantin.go                # Handler profil pengantin
│   │   ├── rencana.go                  # Handler checklist rencana
│   │   ├── tamu.go                     # Handler tamu & RSVP
│   │   └── transaksi.go                # Handler transaksi & cash flow
│   ├── middleware/
│   │   └── cors.go                     # Middleware CORS
│   └── models/
│       └── models.go                   # Struct model data & APIResponse
│
├── frontend/
│   ├── .env.example                    # Template environment frontend (VITE_API_URL)
│   ├── index.html                      # Entry HTML + Bootstrap CDN
│   ├── package.json                    # Dependensi & script NPM
│   ├── vite.config.ts                  # Konfigurasi Vite
│   └── src/
│       ├── App.vue
│       ├── main.ts
│       ├── style.css                   # Variabel tema (--shadcn-surface, dll.) & utility card/badge
│       ├── composables/
│       │   └── useDialogA11y.ts        # Helper aksesibilitas modal/dialog
│       ├── components/layout/
│       │   ├── header.vue              # Header atas + countdown mini + tombol logout
│       │   ├── sidebar.vue             # Navigasi sidebar & mobile drawer
│       │   └── footer.vue              # Footer aplikasi
│       ├── routes/
│       │   └── index.ts                # Vue Router (/, /register, /dashboard/*) & auth guard
│       ├── services/
│       │   ├── api.ts                  # Axios client & service Auth, Rencana, Transaksi, Tamu, Pengantin
│       │   └── superbase.ts            # Inisialisasi client Supabase (opsional)
│       ├── utils/
│       │   └── md5.ts                  # Helper hash MD5 untuk autentikasi
│       └── view/
│           ├── auth/
│           │   ├── login.vue           # Halaman login
│           │   └── register.vue        # Halaman pendaftaran akun baru
│           └── dashboard/
│               ├── dashboard.vue       # Layout wrapper dashboard
│               ├── dash-index.vue      # Ringkasan dashboard
│               ├── rencana-index.vue   # Kelola checklist rencana
│               ├── transaksi-index.vue # Kelola tabungan & transaksi
│               ├── tamu-index.vue      # Kelola tamu & RSVP
│               └── akun-index.vue      # Kelola profil pernikahan
│
├── gsheet/
│   └── database.ods                    # Template/backup spreadsheet offline
├── go.mod                              # Modul Go root (wedding-planner-backend)
├── go.sum
├── vercel.json                         # Konfigurasi build & rewrite Vercel
└── README.md                           # Dokumentasi utama proyek
```

---

## ⚙️ 1. Cara Menjalankan Backend (Golang & Supabase)

### Prasyarat
- **Go** (versi 1.22+ / sesuai `go.mod`)
- Database **PostgreSQL / Supabase**

### Langkah Setup
1. **Siapkan Database**:
   - Buat project di [Supabase](https://supabase.com) (atau gunakan PostgreSQL lokal).
   - Jalankan skema tabel dari `backend/database/schema.sql` (atau biarkan `AUTO_MIGRATE=true` membuat tabel otomatis saat server dijalankan).
2. **Konfigurasi Environment (`backend/.env`)**:
   Salin `backend/.env.example` menjadi `backend/.env` dan isi connection string PostgreSQL Anda:
   ```env
   PORT=8080
   DATABASE_URL=postgresql://postgres.[PROJECT-REF]:[PASSWORD]@aws-0-[REGION].pooler.supabase.com:6543/postgres?sslmode=require
   AUTO_MIGRATE=true
   ```
3. **Jalankan Backend Lokal** (dari root repository):
   ```bash
   go run ./backend/main.go
   ```
   Backend akan berjalan di `http://localhost:8080` dengan endpoint:
   - Dispatcher: `POST /api` (kompatibel dengan payload `action`: `login`, `register`, `getRencana`, `addRencana`, `updateStatusRencana`, `deleteRencana`, `getTransaksi`, `addTransaksi`, `updateTransaksi`, `deleteTransaksi`, `getTamu`, `addTamu`, `updateTamu`, `deleteTamu`, `getPengantin`, `savePengantin`)
   - REST Endpoints: `/api/health`, `/api/auth/login`, `/api/auth/register`, `/api/rencana`, `/api/transaksi`, `/api/tamu`, `/api/pengantin`
4. **Jalankan Unit Test Backend**:
   ```bash
   go test ./...
   ```

---

## 🚀 2. Cara Menjalankan Frontend

### Prasyarat
- [Node.js](https://nodejs.org/) (versi 18.x atau lebih baru)

### Langkah Setup
1. **Konfigurasi Environment (`frontend/.env`)**:
   Salin `frontend/.env.example` menjadi `frontend/.env`:
   ```env
   # Arahkan ke backend Golang lokal:
   VITE_API_URL=http://localhost:8080/api

   # Atau gunakan URL Web App Google Apps Script jika memakai Google Sheets:
   # VITE_API_URL=https://script.google.com/macros/s/YOUR_DEPLOYMENT_ID/exec
   ```
   > Saat mode production tanpa `VITE_API_URL`, frontend otomatis mengarah ke `/api`.

2. **Instal Dependensi & Jalankan Dev Server**:
   ```bash
   cd frontend
   npm install
   npm run dev
   ```
   Buka browser pada URL yang ditampilkan (default: [http://localhost:5173](http://localhost:5173)).

3. **Build untuk Production**:
   ```bash
   cd frontend
   npm run build
   npm run preview
   ```

---

## ☁️ 3. Deploy ke Vercel

Proyek ini sudah dilengkapi `vercel.json` dan `api/index.go` untuk deployment langsung ke Vercel:
1. Hubungkan repository ke project Vercel.
2. Tambahkan Environment Variable di **Project Settings -> Environment Variables**:
   - `DATABASE_URL` atau `POSTGRES_URL`: connection string PostgreSQL / Supabase Anda.
   - `AUTO_MIGRATE`: `true` (opsional, default aktif).
3. Vercel akan otomatis menjalankan `cd frontend && npm install && npm run build`, menyajikan `frontend/dist`, dan meneruskan `/api/*` ke `api/index.go`.

---

## 📊 4. Opsi Alternatif: Google Sheets & Apps Script

Jika ingin menjalankan aplikasi tanpa PostgreSQL, Anda dapat memakai **Google Sheets + Google Apps Script**:

1. Buat Google Spreadsheet dengan 5 tab (case-sensitive):
   - **`Users`**: `id_user` | `username` | `password` | `name` | `role`
   - **`Rencana`**: `id` | `id_user` | `TugasRencana` | `tgl_deadline` | `status`
   - **`Transaksi`**: `id_transaksi` | `tanggal` | `Keterangan` | `Kategori` | `Kredit_Debit` | `id_user`
   - **`Tamu`**: `id` | `nama_tamu` | `kategori` | `kontak` | `konfirmasi` | `id_user`
   - **`Pengantin`**: `id` | `id_user` | `calon_pengantin_pria` | `calon_pengantin_wanita` | `tanggal_pernikahan` | `Lokasi`
2. Buka **Extensions -> Apps Script**, salin seluruh isi file `apps-script/Code.gs`, lalu simpan.
3. Deploy sebagai **Web app** dengan konfigurasi **Execute as: Me** dan **Who has access: Anyone**.
4. Salin Web app URL (`/exec`) ke `VITE_API_URL` di `frontend/.env`.

> ⚠️ Setiap mengubah `Code.gs`, lakukan **Deploy -> Manage deployments -> Edit -> New version -> Deploy** agar perubahan aktif. *(Catatan: endpoint `register` tersedia pada backend Golang/Supabase; pada mode Google Sheets, akun didaftarkan di tab `Users`.)*

---

## 📖 5. Panduan Penggunaan

1. **Daftar Akun Baru (`/register`) atau Login (`/`)**:
   - Klik **Daftar sekarang** di halaman login untuk membuat akun baru (isi Nama Lengkap, Username minimal 3 karakter tanpa spasi, dan Password minimal 6 karakter).
   - Setelah berhasil mendaftar atau login, Anda otomatis masuk ke halaman **Dashboard**.
2. **Atur Profil Pernikahan (Menu "Akun")**:
   - Lengkapi nama calon pengantin pria, calon pengantin wanita, tanggal pernikahan, dan lokasi acara agar countdown hari-H tampil di Dashboard dan Header.
3. **Pantau Dashboard**:
   - Lihat ringkasan *Sisa Waktu*, *Progress* checklist, saldo *Tabungan*, jumlah *Tamu* hadir, serta pratinjau checklist & transaksi terakhir.
4. **Kelola Rencana, Transaksi, dan Tamu**:
   - Gunakan menu **Rencana** untuk menambah & mencentang tugas persiapan.
   - Gunakan menu **Transaksi** untuk mencatat pemasukan (**Debit +**) maupun pengeluaran (**Kredit −**).
   - Gunakan menu **Tamu** untuk mencatat daftar undangan dan status konfirmasi RSVP.
5. **Logout**:
   - Klik tombol **Logout** di header atau sidebar untuk mengakhiri sesi.

---

## ❓ 6. Troubleshooting & Tips

| Masalah | Penyebab Umum | Solusi |
| ------- | ------------- | ------ |
| **Gagal koneksi database di backend Golang** | `DATABASE_URL` belum diisi atau parameter pooler tidak cocok | Periksa `backend/.env`; jika memakai Supabase Transaction Pooler (port `6543`), pastikan password dan format URI benar. |
| **Error: CORS policy / Network Error saat akses API** | Backend belum berjalan, URL `VITE_API_URL` salah, atau Apps Script belum dibuka untuk `Anyone` | Pastikan backend berjalan di `http://localhost:8080` (atau `Who has access: Anyone` pada Apps Script). |
| **Username sudah terdaftar saat Register** | Username bersifat unik (case-insensitive) | Gunakan username lain yang belum dipakai. |
| **Nomor kontak tamu kehilangan angka `0` di Google Sheet** | Spreadsheet otomatis memformat nomor telepon sebagai angka | Awali nomor dengan tanda kutip satu `'` (contoh: `'08123456789`) atau ubah format kolom ke *Plain Text*. |
| **Perubahan di `Code.gs` tidak berpengaruh** | Deployment Apps Script belum diperbarui | Buka **Deploy -> Manage deployments -> Edit -> New version -> Deploy**. |

---

## 📄 Lisensi

Proyek ini dibuat untuk keperluan *personal project* dan bebas dikembangkan lebih lanjut sesuai kebutuhan Anda.
