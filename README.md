# EventHub — Sistem Pengelolaan Event Kampus

Backend untuk membuat event kampus, mengelola pendaftaran, dan mengatur peserta kegiatan. Dibangun dengan **Go** dan **Clean Architecture** mengikuti modul praktikum, dengan tiga penyimpanan: **PostgreSQL**, **Redis**, dan **MongoDB**.

## Deskripsi

EventHub membantu panitia kegiatan dan mahasiswa mengelola event kampus (seminar, workshop, lomba) secara online.

Alurnya: Admin membuat event beserta kategori dan kuotanya. Peserta mencari event, lalu mengajukan pendaftaran dan menerima **kode tiket**. Panitia menyetujui atau menolak pendaftaran, dan setiap perubahan status mengirim **notifikasi otomatis** ke peserta secara asinkron. Pada hari pelaksanaan, panitia melakukan **check-in** peserta memakai kode tiket. Setelah event selesai, peserta yang hadir dapat memberi **ulasan dan rating**. Seluruh aksi penting tercatat pada **activity log**.

Sistem menjamin satu peserta hanya punya satu pendaftaran aktif per event, dan jumlah pendaftaran yang disetujui tidak pernah melebihi kuota event meskipun ada banyak pendaftar bersamaan.

## Role pada Sistem

| Role | Hak akses utama |
| --- | --- |
| **Admin** | Mengelola data event & kategori, melihat activity log |
| **Panitia** | Menyetujui / menolak pendaftaran, melihat daftar peserta, melakukan check-in kehadiran |
| **Peserta** | Mencari & melihat event, mendaftar, membatalkan pendaftaran, melihat riwayat & notifikasi, memberi ulasan |

## Fitur

Status: ✅ selesai

### A. Autentikasi & Sesi

| No | Fitur | Role | Status |
| --- | --- | --- | --- |
| 1 | Registrasi akun | Semua | ✅ |
| 2 | Login (JWT *access token* + *refresh token*) | Semua | ✅ |
| 3 | Perpanjang sesi lewat *refresh token* | Semua | ✅ |
| 4 | Logout (token lama di-*blacklist*) | Semua | ✅ |
| 5 | Lihat profil sendiri | Semua | ✅ |
| 6 | Pembatasan percobaan login (*rate limit*) | Sistem | ✅ |

### B. Katalog Event

| No | Fitur | Role | Status |
| --- | --- | --- | --- |
| 7 | Kelola data event (tambah, lihat, ubah, hapus) | Admin | ✅ |
| 8 | Lihat daftar & detail event | Semua | ✅ |
| 9 | Pencarian, filter & pagination event | Semua | ✅ |
| 10 | Kelola kategori event | Admin | ✅ |

### C. Pendaftaran

| No | Fitur | Role | Status |
| --- | --- | --- | --- |
| 11 | Ajukan pendaftaran ke event (dapat kode tiket) | Peserta | ✅ |
| 12 | Setujui / tolak pendaftaran | Panitia | ✅ |
| 13 | Batalkan pendaftaran | Peserta | ✅ |
| 14 | Riwayat pendaftaran sendiri | Peserta | ✅ |
| 15 | Lihat daftar peserta per event | Panitia | ✅ |

### D. Kehadiran Peserta

| No | Fitur | Role | Status |
| --- | --- | --- | --- |
| 16 | Check-in peserta memakai kode tiket | Panitia | ✅ |
| 17 | Rekap kehadiran per event | Panitia | ✅ |

### E. Notifikasi

| No | Fitur | Role | Status |
| --- | --- | --- | --- |
| 18 | Notifikasi otomatis (asinkron) saat status pendaftaran berubah | Peserta | ✅ |
| 19 | Lihat & tandai sudah dibaca | Semua | ✅ |

### F. Ulasan Event

| No | Fitur | Role | Status |
| --- | --- | --- | --- |
| 20 | Beri ulasan & rating event (khusus peserta yang hadir) | Peserta | ✅ |
| 21 | Lihat ulasan & rata-rata rating event | Semua | ✅ |

### G. Audit

| No | Fitur | Role | Status |
| --- | --- | --- | --- |
| 22 | Lihat activity log seluruh aksi penting | Admin | ✅ |

### Di luar scope (pengembangan lanjutan)

Kelola user oleh Admin (ubah role, aktif/nonaktif), *waiting list* saat kuota penuh, export daftar peserta ke CSV, dashboard statistik, dan sertifikat peserta.

## Pembagian Penyimpanan Data

Tiga penyimpanan dipakai sesuai karakter datanya, bukan sekadar ditempelkan:

| Penyimpanan | Menyimpan | Alasan dipilih |
| --- | --- | --- |
| **PostgreSQL** | `users`, `event_categories`, `events`, `registrations`, `attendances`, `notifications` | Data relasional & transaksional. Butuh jaminan konsistensi: kuota tidak boleh terlampaui, satu pendaftaran aktif per user per event. |
| **Redis** | Cache event, *refresh token* & *blacklist* JWT, penghitung *rate limit*, *lock* kuota, antrean notifikasi | Akses sangat cepat, TTL otomatis (token & cache kedaluwarsa sendiri), operasi atomik untuk *lock*, sekaligus *broker* antrean. |
| **MongoDB** | `event_reviews`, `activity_logs` | Dokumen berskema fleksibel dan sifatnya *append-heavy*. Ulasan bisa punya struktur bersarang, dan activity log menyimpan cuplikan data sebelum/sesudah yang bentuknya berbeda tiap entitas. |

## Rancangan Database

### PostgreSQL

| Tabel | Kolom utama | Relasi |
| --- | --- | --- |
| `users` | id, name, email (unik), password_hash, role, is_active, created_at | Satu user punya banyak pendaftaran |
| `event_categories` | id, name, slug (unik), created_at | Satu kategori punya banyak event |
| `events` | id, category_id, created_by, title, description, location, start_time, end_time, quota, is_active, created_at | Milik satu kategori, punya banyak pendaftaran |
| `registrations` | id, user_id, event_id, ticket_code (unik), status, created_at, updated_at | Milik satu user dan satu event |
| `attendances` | id, registration_id (unik), checked_in_by, checked_in_at | Satu pendaftaran maksimal satu kehadiran |
| `notifications` | id, user_id, type, title, body, is_read, created_at | Milik satu user |

**Status pendaftaran:** `pending`, `approved`, `rejected`, `cancelled`.

**Aturan bisnis yang dijaga di tingkat basis data dan aplikasi:**

- Indeks unik *partial* pada `registrations (user_id, event_id)` untuk status `pending` dan `approved` — mencegah pendaftaran ganda.
- Jumlah `registrations` berstatus `approved` tidak boleh melebihi `events.quota` — dijaga dengan *lock* Redis dan dicek ulang di dalam transaksi.
- Check-in hanya boleh untuk pendaftaran berstatus `approved`.
- Ulasan hanya boleh dari peserta yang tercatat hadir pada event yang sudah selesai.

### MongoDB

| Koleksi | Field utama | Keterangan |
| --- | --- | --- |
| `event_reviews` | `_id`, `event_id`, `user_id`, `user_name`, `rating` (1–5), `comment`, `created_at`, `updated_at` | Satu ulasan per peserta per event |
| `activity_logs` | `_id`, `actor_id`, `actor_role`, `action`, `entity` { type, id }, `before`, `after`, `note`, `request_id`, `ip`, `created_at` | Catatan audit semua aksi penting |

### Redis

| Pola kunci | Isi | TTL |
| --- | --- | --- |
| `event:list:<hash-query>` | Hasil daftar event per kombinasi filter | 60 detik |
| `event:detail:<id>` | Detail satu event | 5 menit |
| `refresh:<user_id>:<jti>` | *Refresh token* aktif milik user | sesuai masa refresh token |
| `blacklist:<jti>` | Penanda *access token* yang sudah logout | sisa masa access token |
| `ratelimit:login:<email>` | Penghitung percobaan login gagal | 15 menit |
| `lock:event:<id>:register` | *Lock* saat memproses persetujuan pendaftaran | 5 detik |
| antrean `notification:send` | *Job* pengiriman notifikasi (Asynq) | — |

### ERD

![ERD EventHub](docs/erd.png)

*[Buka gambar ukuran penuh](docs/erd.png)*

Diagram mencakup enam tabel PostgreSQL dan dua koleksi MongoDB. Koleksi MongoDB digambarkan sebagai kotak terpisah karena tidak memakai *foreign key*; nilai `event_id`, `user_id`, dan `actor_id` pada koleksi tersebut adalah referensi logis ke data PostgreSQL.

## Daftar Endpoint API

Semua endpoint fitur diawali `/api/v1`; endpoint kesehatan berada di `/health`. Tanda 🔒 berarti wajib *access token*.

| Method | Endpoint | Akses |
| --- | --- | --- |
| `GET` | `/health` | Publik |
| `POST` | `/auth/register` | Publik |
| `POST` | `/auth/login` | Publik |
| `POST` | `/auth/refresh` | Publik |
| `POST` | `/auth/logout` | 🔒 Semua |
| `GET` | `/auth/me` | 🔒 Semua |
| `GET` | `/categories` · `/categories/:id` | Publik |
| `POST` `PUT` `PATCH` `DELETE` | `/categories` · `/categories/:id` | 🔒 Admin |
| `GET` | `/events` (`?q=&category=&from=&to=&page=&limit=`) | Publik |
| `GET` | `/events/:id` | Publik |
| `POST` `PUT` `DELETE` | `/events` · `/events/:id` | 🔒 Admin |
| `POST` | `/events/:id/registrations` | 🔒 Peserta |
| `GET` | `/events/:id/registrations` | 🔒 Panitia |
| `GET` | `/registrations/me` | 🔒 Peserta |
| `PATCH` | `/registrations/:id/approve` · `/reject` | 🔒 Panitia |
| `PATCH` | `/registrations/:id/cancel` | 🔒 Peserta |
| `POST` | `/events/:id/attendances` | 🔒 Panitia |
| `GET` | `/events/:id/attendances` | 🔒 Panitia |
| `GET` | `/notifications` | 🔒 Semua |
| `PATCH` | `/notifications/:id/read` | 🔒 Semua |
| `POST` | `/events/:id/reviews` | 🔒 Peserta |
| `GET` | `/events/:id/reviews` (`?page=&limit=`) | Publik |
| `GET` | `/activity-logs` (`?actor_id=&action=&from=&to=&page=&limit=`) | 🔒 Admin |

## Dokumentasi API

Dua format request tersedia:

- **Postman Collection** — [`docs/EventHub.postman_collection.json`](docs/EventHub.postman_collection.json) dan environment [`docs/EventHub.postman_environment.json`](docs/EventHub.postman_environment.json). Token, `categoryId`, `eventId`, `registrationId`, dan `notificationId` diisi otomatis dari response lewat test script, sehingga collection bisa dijalankan dengan **Collection Runner**.
- **HTTP Client** — [`docs/api.http`](docs/api.http) untuk **VS Code REST Client** atau **JetBrains HTTP Client**.

### Menjalankan Postman Collection

1. Import collection dan environment di atas.
2. Jalankan folder **01 - Register Accounts** untuk membuat akun uji.
3. Jalankan [`docs/postman_setup.sql`](docs/postman_setup.sql) untuk mengubah role `admin`/`panitia`.
4. Jalankan folder **02 - Login & Session** sampai **11 - Cleanup**, atau jalankan seluruh collection dengan Collection Runner.

Collection mencakup 40 request: autentikasi, CRUD kategori/event, pendaftaran (approve/reject/cancel), check-in, ulasan, notifikasi, activity log dengan filter, dan cleanup. Folder cleanup menghapus event serta kategori uji; ulasan tersimpan di MongoDB dan tidak punya endpoint hapus.

Untuk `docs/api.http`, alur manualnya: jalankan aplikasi, daftarkan akun, atur role lewat SQL (lihat bagian **Membuat Akun Admin & Panitia**), login, lalu salin `access_token` ke variabel di bagian atas file. Sesuaikan `categoryId`, `eventId`, `registrationId`, dan `notificationId` dengan data hasil request sebelumnya.

## Struktur Proyek (Clean Architecture)

Mengikuti penamaan layer dari modul praktikum — **tanpa layer `controller` / `handler`**.

```
eventhub/
├── main.go                            # Composition root: pilih role api | worker | all
├── worker.go                          # Composition root worker (Asynq consumer)
├── app/                               # Core: domain + application
│   ├── model/                         # Entity & DTO request/response
│   │   ├── user.go
│   │   ├── auth.go
│   │   ├── category.go
│   │   ├── event.go
│   │   ├── registration.go
│   │   ├── attendance.go
│   │   ├── notification.go
│   │   ├── review.go
│   │   └── activity_log.go
│   ├── repository/                    # Akses data
│   │   ├── common.go                  #   error sentinel bersama
│   │   ├── tx.go                      #   transaction manager
│   │   ├── user_repository.go         #   PostgreSQL
│   │   ├── token_repository.go        #   Redis (refresh token & blacklist)
│   │   ├── category_repository.go     #   PostgreSQL
│   │   ├── event_repository.go        #   PostgreSQL
│   │   ├── event_cache_repository.go  #   Redis (cache daftar & detail)
│   │   ├── registration_repository.go
│   │   ├── attendance_repository.go
│   │   ├── notification_repository.go
│   │   ├── review_repository.go       #   MongoDB
│   │   └── activity_log_repository.go #   MongoDB
│   └── service/                       # Use case + business rules
│       ├── auth_service.go
│       ├── category_service.go
│       ├── event_service.go
│       ├── registration_service.go
│       ├── registration_rules.go
│       ├── attendance_service.go
│       ├── notification_service.go
│       ├── notification_worker.go     #   consumer antrean notifikasi
│       ├── review_service.go
│       ├── activity_log_service.go
│       └── activity_recorder.go       #   pencatat activity log asinkron
├── route/                             # Endpoint + injeksi dependency
│   ├── route.go                       #   Setup + Dependencies
│   ├── auth_routes.go
│   ├── event_routes.go
│   ├── registration_routes.go
│   ├── attendance_routes.go
│   ├── notification_routes.go
│   ├── category_routes.go
│   ├── review_routes.go
│   └── activity_log_routes.go
├── middleware/                        # HTTP middleware
│   ├── middleware.go                  #   recover, CORS, helmet, request logger
│   ├── auth.go                        #   RequireAuth (JWT)
│   ├── authorize.go                   #   RequireRole (RBAC)
│   └── ratelimit.go                   #   pembatas percobaan login
├── helper/                            # Lintas-layer
│   ├── response.go                    #   WebResponse / envelope
│   ├── errors.go                      #   AppError
│   ├── auth.go                        #   CurrentUser
│   ├── jwt.go                         #   JWTManager
│   ├── validator.go
│   ├── pagination.go
│   └── ticket.go                      #   generator kode tiket
├── config/
│   ├── config.go                      #   env, NewApp (Fiber) + ErrorHandler
│   └── queue.go                       #   RedisOpt, NewWorkerServer (Asynq)
├── database/
│   ├── postgres.go
│   ├── redis.go
│   └── mongo.go
├── migrations/                        # skema SQL 001..00n
├── docs/                              # ERD & dokumentasi request API
│   ├── erd.png
│   ├── api.http                       #   HTTP Client
│   ├── EventHub.postman_collection.json
│   ├── EventHub.postman_environment.json
│   └── postman_setup.sql              #   ubah role akun uji Postman
├── Dockerfile
├── docker-compose.yml                 # postgres + redis + mongo
├── .dockerignore
├── .env.example
├── .gitignore
├── go.mod
└── README.md
```

## Tech Stack

- **Bahasa:** Go
- **Web framework:** Fiber v2
- **Basis data:** PostgreSQL (pgx), Redis (go-redis), MongoDB (mongo-driver)
- **Antrean:** Asynq (broker Redis)
- **Autentikasi:** JWT (access + refresh token), bcrypt
- **Kontainerisasi:** Docker & Docker Compose
- **Arsitektur:** Clean Architecture (model → repository → service → route)

## Cara Menjalankan

### 1. Jalankan service pendukung

```bash
cp .env.example .env            # sesuaikan konfigurasi
docker compose up -d db redis mongo
```

### 2. Jalankan aplikasi

```bash
go mod tidy
go run . -role=all              # API + worker notifikasi dalam satu proses
```

Atau pisahkan prosesnya:

```bash
go run . -role=api              # hanya API
go run . -role=worker           # hanya worker notifikasi
```

API berjalan di `http://localhost:8080` (sesuaikan dengan `.env`). Cek dengan:

```bash
curl http://localhost:8080/health
```

## Membuat Akun Admin & Panitia

Registrasi publik selalu membuat akun dengan role `peserta`. Role `admin` dan `panitia` tidak dapat dipilih lewat body registrasi, jadi buat akun terlebih dahulu lalu ubah role-nya langsung di PostgreSQL.

### 1. Daftarkan akun

```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"name":"Admin EventHub","email":"admin@eventhub.test","password":"AdminEvent123"}'

curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"name":"Panitia EventHub","email":"panitia@eventhub.test","password":"PanitiaEvent123"}'
```

### 2. Ubah role lewat PostgreSQL

Jika PostgreSQL berjalan lewat Docker Compose:

```bash
docker compose exec db psql -U eventhub -d eventhub -c \
  "UPDATE users SET role = 'admin' WHERE email = 'admin@eventhub.test';"

docker compose exec db psql -U eventhub -d eventhub -c \
  "UPDATE users SET role = 'panitia' WHERE email = 'panitia@eventhub.test';"
```

Jika PostgreSQL berjalan di luar Docker, gunakan `psql` dengan connection string dari `.env`:

```bash
psql "$DATABASE_URL" -c "UPDATE users SET role = 'admin' WHERE email = 'admin@eventhub.test';"
psql "$DATABASE_URL" -c "UPDATE users SET role = 'panitia' WHERE email = 'panitia@eventhub.test';"
```

Sesuaikan `-U` dan `-d` bila `DB_USER`/`DB_NAME` di `.env` berbeda.

Jika memakai Postman Collection, [`docs/postman_setup.sql`](docs/postman_setup.sql) menjalankan perubahan role untuk ketiga akun uji sekaligus. Pastikan migrasi `migrations/006_create_notifications.sql` sudah diterapkan agar endpoint notifikasi dapat diuji.

### 3. Verifikasi dan login ulang

```bash
docker compose exec db psql -U eventhub -d eventhub -c \
  "SELECT id, name, email, role FROM users WHERE email IN ('admin@eventhub.test','panitia@eventhub.test');"
```

Setelah role diubah, **login ulang** agar token JWT memuat role baru. Access token lama masih membawa role lama sampai masa berlakunya habis.

> Role `admin`/`panitia` hanya untuk pengelolaan. Ganti email dan password contoh di atas sebelum dipakai di lingkungan nyata.

### Menjalankan dengan Docker

`docker-compose.yml` saat ini menyediakan service pendukung PostgreSQL, Redis, dan MongoDB. Jalankan aplikasi Go dari host dengan `go run . -role=all` seperti pada langkah sebelumnya.

> Catatan: migrasi SQL dijalankan otomatis oleh PostgreSQL saat volume data masih baru. Jika skema berubah, jalankan `docker compose down -v` lalu `up` lagi.

## Anggota Kelompok

Pembagian dibuat per fitur agar ketiganya bisa berjalan paralel. Anggota yang lebih berpengalaman juga bertugas membimbing dan mereview pekerjaan anggota lain.

| Anggota | Pengalaman | Fitur yang dipegang |
| --- | --- | --- |
| Ziyaa Danil Mubarok | Terbiasa Git & Go | **Git Master** · Autentikasi & Sesi (Redis) · Notifikasi & Antrean (Asynq) |
| Syihaabuddin Irfan Ahmadi | Pernah membuat REST API | Skema & Migrasi · Pendaftaran Event (lock kuota) · Kehadiran Peserta |
| Muhamad Ainul Yaqin | Masih belajar Go | Katalog Event: kategori, pencarian & cache (Redis) · Ulasan & Activity Log (MongoDB) · Dokumentasi |
