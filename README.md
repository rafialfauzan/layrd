# Layrd Framework (Go Universal Backend Chassis)

> **Layrd** (/ˈleɪ.əd/) adalah starter framework backend modular berbasis **Golang** untuk membangun REST API dengan arsitektur berlapis dan module yang dapat diperluas. Evaluasi performa dan kesiapan production bergantung pada aplikasi yang dibangun di atasnya.

---

## 📦 Go Framework
```bash
git clone github.com/rafialfauzan/layrd
```

---

## 🌟 Fitur Utama Framework

1. **Modular Architecture (`core.Module`)**  
   Setiap domain fitur (User, Produk, Billing, KDS, Order, dll.) berdiri sendiri sebagai modul independen dengan rute, migrasi, dan dependency-nya sendiri tanpa mengotori `main.go`.
2. **Generic CRUD Repository (`database.BaseRepository[T]`)**  
   Memanfaatkan **Go Generics** sehingga Anda tidak perlu menulis ulang query CRUD (`FindByID`, `FindAll` + pagination/filter, `Create`, `Update`, `Delete`) untuk puluhan entitas model.
3. **Multi-Database Connection Manager (`database.DBManager`)**  
   Dukungan koneksi ke banyak database sekaligus (contoh: Database Resto, Database User, Database Reporting/Trip) dengan manajemen *connection pooling* otomatis.
4. **Real-time WebSocket Hub (`websocket.Hub`)**  
   Sistem WebSocket berbasis *Room/Channel* bawaan yang siap pakai untuk aplikasi kasir/KDS (Kitchen Display System), status pesanan meja, atau notifikasi push.
5. **Standardized Response Envelope (`response.Response`)**  
   Format respon JSON konsisten untuk seluruh endpoint (`Success`, `Paginated`, `Error`, `BadRequest`, `Unauthorized`, `NotFound`, `InternalError`).
6. **Built-in Middlewares**
   Termasuk CORS dinamis, JWT Authentication & RBAC role checker, IP/Token Token-Bucket Rate Limiter, Panic Recovery dengan stack tracing aman, dan Unique `X-Request-ID`.
7. **Graceful Shutdown**  
   Mencegah hilangnya koneksi saat server restart atau deploy dengan menangani sinyal OS `SIGINT` / `SIGTERM` secara tertib.
8. **Dual Mode: Pure REST API atau Fullstack SPA (`SPA_ENABLED`)**  
   Bisa difungsikan sebagai backend API murni (default) atau diaktifkan mode SPA untuk melayani frontend Vue yang disematkan ke binary Go dengan HTML5 history fallback otomatis.

---

## 📁 Struktur Direktori

```
layrd/
├── cmd/
│   ├── layrd/
│   │   └── main.go                  # CLI generator modul (`make:module`)
│   ├── server/
│   │   └── main.go                  # Entry point aplikasi
│   └── migrate/
│       └── main.go                  # Perintah migrasi schema eksplisit
├── internal/
│   ├── bootstrap/                   # Inisialisasi aplikasi dan wiring
│   │   ├── bootstrap.go             # Orkestrasi bootstrap dan server
│   │   ├── dependencies.go          # Registrasi dependency/module
│   │   ├── routes.go                # Registrasi route aplikasi
│   │   └── storage.go               # Setup static file storage
│   ├── buildinfo/                   # Metadata versi yang diisi saat build
│   └── modules/                     # Domain modules aplikasi
│       ├── user/                    # Modul User (model, repo, service, handler, routes)
│       │   ├── model.go
│       │   ├── repository.go        # Embed BaseRepository[User]
│       │   ├── service.go
│       │   ├── handler.go
│       │   └── module.go
│       └── product/                 # Modul katalog produk dan API CRUD
├── pkg/
│   ├── config/
│   │   └── config.go                # Loader konfigurasi lingkungan (.env / OS env)
│   ├── core/
│   │   ├── app.go                   # Orchestrator inti (Router, DB, WebSocket, Server)
│   │   └── module.go                # Kontrak interface modul & lifecycle hooks
│   ├── database/
│   │   ├── manager.go               # Multi-DB manager & connection pooling
│   │   └── generic_repository.go    # Generic Base Repository CRUD (Go Generics)
│   ├── middleware/
│   │   ├── cors.go                  # Dynamic CORS origin handler
│   │   ├── jwt_auth.go              # JWT Validator & Role Access Control
│   │   ├── rate_limiter.go          # IP-based rate limiting (token-bucket)
│   │   ├── recovery.go              # Panic recovery mengembalikan JSON terstruktur
│   │   └── request_id.go            # Request correlation ID generator
│   ├── response/
│   │   └── response.go              # Standard response helper & pagination calculator
│   ├── utils/
│   │   ├── password.go              # Bcrypt hash & password verification
│   │   ├── token.go                 # JWT generator & claim parser
│   │   └── uploader.go              # Helper upload file & validasi gambar/dokumen
│   └── websocket/
│       ├── hub.go                   # Thread-safe multi-room WebSocket hub
│       └── client.go                # Client connection pump & ping/pong
├── storage/
│   └── uploads/                     # Tempat file fisik upload pengguna (avatars, dll)
├── frontend/                        # Aplikasi Frontend (Vue.js / Vite SPA)
│   ├── src/
│   └── dist/                        # Hasil build yang disematkan ke binary Go
├── .env.example                     # Template konfigurasi environment variables
├── .gitignore                       # Daftar file/folder yang diabaikan oleh Git (bin/, .env, uploads/)
├── build.sh                         # Script kompilasi multi-platform (Linux & Windows) dengan version injection
├── go.mod                           # Definisi modul Go dan dependensi
├── go.sum                           # Checksum verifikasi integritas dependensi
└── README.md                        # Dokumentasi panduan framework dan panduan penggunaan
```

### Build aplikasi dengan frontend tertanam

Build frontend terlebih dahulu agar `frontend/dist` tersedia, lalu build server Go:

```bash
cd frontend
npm ci
npm run build
cd ..
go build -o layrd.exe ./cmd/server
```

Binary akan menyajikan frontend tertanam saat `SPA_ENABLED=true`; folder `frontend/dist`
tidak perlu disertakan saat menjalankan binary. Setiap perubahan frontend memerlukan
build frontend dan build Go ulang.

Khusus build Windows melalui `build.sh` (`-H=windowsgui`), aplikasi berjalan dengan
jendela console native yang langsung tampil saat dibuka dan akan bersembunyi ke
**System Tray** saat tombol `X` diklik (server tetap aktif). Klik kanan ikon di
System Tray menyediakan menu **Show/Hide Console**, **Buka di Browser**, dan **Exit**
(dengan dialog konfirmasi). Jika ingin menjalankan di terminal biasa tanpa tray di
Windows, gunakan flag `-no-tray`.

Seluruh log error (HTTP 4xx/5xx, panic recovery beserta stack trace, error handler
internal, error query database, dan error startup/migrasi) dicatat otomatis ke
`./storage/logs/error.log` (dapat diubah via `ERROR_LOG_PATH`, dengan rotasi otomatis
`ERROR_LOG_MAX_SIZE_MB=5` MB) dan dapat dibuka langsung menggunakan Notepad saat server
sedang berjalan.

---

## 🚀 Cara Menambah Modul Baru

### Cara Cepat dengan CLI Generator

Anda dapat membuat kerangka modul lengkap sekaligus melakukan auto-wiring ke `internal/bootstrap/dependencies.go` menggunakan perintah:

```bash
go run ./cmd/layrd make:module <name>
```

Secara default, perintah ini akan:
1. Membuat folder `internal/modules/<name>/` berisi `model.go`, `repository.go`, `service.go`, `handler.go`, dan `module.go` (termasuk kerangka CRUD, `AutoMigrate`, dan `Seed`, serta proteksi middleware JWT).
2. Mendaftarkan import dan `<name>.NewModule(app)` secara otomatis ke `internal/bootstrap/dependencies.go`.

Jika endpoint modul ingin dibuat publik tanpa middleware JWT, tambahkan flag `--public`:

```bash
go run ./cmd/layrd make:module <name> --public
```

Setelah itu, sesuaikan field di `model.go` dan jalankan `go run ./cmd/migrate` untuk memigrasikan tabel baru.

### Cara Manual

Membuat modul baru secara manual juga sederhana:

### 1. Definisikan Model
```go
package product

type Product struct {
    ID    uint   `gorm:"primaryKey" json:"id"`
    Name  string `json:"name"`
    Price int64  `json:"price"`
}
```

### 2. Buat Repository dengan Generic Base
```go
package product

import "github.com/rafialfauzan/layrd/pkg/database"

type Repository interface {
    database.BaseRepository[Product]
}

func NewRepository(db *gorm.DB) Repository {
    return &struct{ database.BaseRepository[Product] }{
        BaseRepository: database.NewBaseRepository[Product](db),
    }
}
```
*Anda otomatis mendapatkan `FindByID`, `FindAll` (pagination), `Create`, `Update`, dan `Delete` tanpa coding tambahan.*

### 3. Daftarkan Modul di `internal/bootstrap/dependencies.go`
```go
return app.RegisterModule(product.NewModule(app))
```

### Keamanan dan migrasi

Endpoint login tersedia di `POST /api/v1/auth/login` dan menerima `identifier`
(username atau email) serta `password`. Password diverifikasi terhadap hash bcrypt
dan akun nonaktif tidak dapat login. Respons sukses berisi `access_token` bertipe
Bearer beserta data publik user. Gunakan token tersebut pada endpoint module user:
`Authorization: Bearer <access_token>`. Role dan status aktif user tidak dapat
diubah lewat request module user, dan user baru selalu mendapat role `user`.
Semua token valid saat ini memiliki akses yang sama ke operasi CRUD user; tambahkan
otorisasi berbasis kepemilikan atau role sebelum aplikasi multi-user digunakan.

API produk tersedia di `/api/v1/products` dan seluruh endpoint-nya membutuhkan
`Authorization: Bearer <JWT>`. Endpoint mendukung daftar berpaginasi (`GET`),
detail (`GET /:id`), tambah (`POST`), ubah (`PUT /:id`), dan hapus (`DELETE /:id`).
Migrasi produk dijalankan bersama modul lain melalui `go run ./cmd/migrate`.

API sales tersedia di `/api/v1/sales` untuk melihat daftar/detail dan membuat
transaksi. Pembuatan sales memakai produk dan jumlah; user diambil dari JWT,
harga disimpan sebagai snapshot, dan stok dikurangi secara atomik. Transaksi
bersifat permanen (tidak bisa diedit atau dihapus) dan semua pengguna terautentikasi
dapat melihat seluruh sales.

Schema tidak dimigrasikan otomatis saat server start. Setelah mengatur koneksi
database dan membuat database kosong, jalankan migrasi secara eksplisit:
```bash
go run ./cmd/migrate
```
Untuk sekaligus menjalankan seeder awal (akun admin awal di semua environment serta
sampel produk awal pada environment non-production), gunakan flag `-seed`:
```bash
go run ./cmd/migrate -seed
```
Untuk menjalankan seeder saja tanpa migrasi schema, gunakan `-seed-only`:
```bash
go run ./cmd/migrate -seed-only
```
Seeder bersifat idempoten dan mendukung PostgreSQL maupun MySQL. Kredensial admin awal
dapat diatur melalui `SEED_ADMIN_USERNAME`, `SEED_ADMIN_EMAIL`, dan `SEED_ADMIN_PASSWORD`
di `.env` (default development: `admin` / `admin@layrd.local` / `admin12345`; di
environment `production`, `SEED_ADMIN_PASSWORD` wajib diisi secara eksplisit).
Perintah ini menjalankan migrator module yang terdaftar sesuai urutan dependensi
(`users`, `products`, `sales`). Tinjau perubahan schema dan gunakan mekanisme
backup/roll-forward yang sesuai sebelum menjalankannya di production.

---

## 🗄️ Mengakses Multi-Database

Layrd mendukung PostgreSQL (`DB_DRIVER=postgres`, default) dan MySQL (`DB_DRIVER=mysql`).
Driver dapat dipilih terpisah untuk database utama dan database sekunder melalui
`DB_USER_DRIVER`. Port default mengikuti driver: `5432` untuk PostgreSQL dan `3306`
untuk MySQL.

Contoh konfigurasi database utama MySQL di `.env`:
```dotenv
DB_DRIVER=mysql
DB_HOST=127.0.0.1
DB_PORT=3306
DB_USER=root
DB_PASSWORD=your-password
DB_NAME=layrd_main
```

Database sekunder mewarisi driver utama secara default; atur `DB_USER_DRIVER`
untuk memilih driver yang berbeda.

Di environment production, `JWT_SECRET` harus ditentukan eksplisit dan memiliki
panjang minimal 32 karakter.

Jika aplikasi Anda menggunakan lebih dari 1 database (misal `default` dan `user_db`):
```go
// Mengambil database default (Resto)
dbResto := app.DBManager.Default()

// Mengambil database sekunder
dbUser, err := app.DBManager.Get("user")
```

---

## 📡 Menggunakan WebSocket Real-time

Untuk broadcast ke room tertentu (misalnya pesanan meja baru ke Kitchen Display System):
```go
// Broadcast pesan JSON ke room "kitchen-outlet-1"
app.WSHub.BroadcastToRoom("kitchen-outlet-1", orderPayload)
```
Client frontend dapat terhubung ke:
```
ws://localhost:8080/ws?room=kitchen-outlet-1
```
