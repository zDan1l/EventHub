# Script & Alur Presentasi — EventHub

> **Sistem Pengelolaan Event Kampus** · Pemrograman Backend Lanjut · Tugas Proyek 1
> Format: presentasi estafet 3 orang · Durasi target **±30 menit** (25 menit materi + 5 menit Q&A)

---

## Cara membaca dokumen ini

| Simbol | Artinya |
| --- | --- |
| 🗣️ | **Naskah yang diucapkan.** Boleh diparafrase, jangan dihafal kaku. |
| 💻 | **Yang ditampilkan di layar** (file + baris kode yang di-*scroll*). |
| 💡 | **Poin kunci** — kalimat yang wajib tersampaikan, ini yang dinilai dosen. |
| 🔁 | **Kalimat estafet** — penanda giliran pindah ke orang berikutnya. |

**Aturan main estafet:** yang sedang tidak bicara **tidak menyela**. Kalau dosen bertanya di tengah segmen, yang menjawab adalah **pemilik segmen itu**; kalau pertanyaannya lintas-fitur, Ziyaa yang menjawab sebagai Git Master.

---

## Ringkasan Alur Estafet

| # | Pembicara | Segmen | Durasi | Inti yang dibuktikan |
| --- | --- | --- | --- | --- |
| 0 | **Ziyaa** | Pembuka + Fondasi, Arsitektur, Keamanan | ±9 mnt | Arsitektur bersih tanpa controller, auth berlapis, 3 penyimpanan punya alasan |
| 1 | **Irfan** | Jantung Sistem: Pendaftaran, Kuota, Kehadiran | ±9 mnt | Anti rebutan kuota 2 lapis + integritas transaksi |
| 2 | **Yaqin** | Performa Baca & Data Fleksibel: Cache, Ulasan, Audit | ±7 mnt | Cache-aside Redis + pemakaian MongoDB yang tepat guna |
| 3 | **Yaqin → Ziyaa** | Penutup: ringkasan, workflow Git, keterbatasan | ±3 mnt | Proses kerja tim & kejujuran teknis |
| 4 | Bertiga | Tanya jawab | ±5 mnt | Lihat lampiran antisipasi pertanyaan |

**Kenapa urutannya begini?** Mengikuti perjalanan nyata satu pengguna: **masuk sistem** (Ziyaa) → **mendaftar event sampai hadir** (Irfan) → **ulasan & jejak audit** setelah hadir (Yaqin). Jadi setiap fitur dijelaskan tepat setelah prasyaratnya sudah dijelaskan, dan masing-masing orang mempresentasikan kode yang memang dia tulis sendiri.

---

## Checklist Sebelum Maju (10 menit sebelum mulai)

**Teknis:**
- [ ] `docker compose up -d` — pastikan PostgreSQL, Redis, MongoDB hidup
- [ ] Migrasi sudah dijalankan (`migrations/001` s.d. `006`)
- [ ] `go run . -role=all` jalan tanpa error, cek `GET /health` → harus `200`
- [ ] Postman/Thunder Client sudah berisi koleksi urutan demo (lihat **Lampiran B**)
- [ ] Sudah login duluan sebagai **admin**, **panitia**, dan **peserta** → simpan 3 token di variable

**Editor (buka tab ini supaya tidak panik mencari file):**
```
README.md
app/service/auth_service.go
helper/jwt.go
middleware/auth.go
app/service/registration_service.go      ← bintang presentasi
app/repository/tx.go
migrations/004_create_registrations.sql
app/service/event_service.go
app/repository/event_cache_repository.go
app/service/review_service.go
```

- [ ] **Zoom editor diperbesar** (font minimal 16pt) — dosen harus bisa baca dari belakang
- [ ] Matikan notifikasi & tab pribadi

---

# SEGMEN 0 — ZIYAA
## Pembuka, Arsitektur & Keamanan · ±9 menit

### 0.1 Pembuka & masalah yang diselesaikan (±1,5 menit)

🗣️ *"Selamat pagi/siang Pak/Bu. Kami bertiga — saya Ziyaa, lalu Irfan, dan Yaqin — akan mempresentasikan Tugas Proyek 1 kami yang berjudul **EventHub, Sistem Pengelolaan Event Kampus**.*

*Masalah yang kami angkat sederhana tapi nyata: pendaftaran event kampus seperti seminar dan workshop masih sering dikelola lewat Google Form dan grup WhatsApp. Akibatnya ada tiga masalah: panitia kesulitan memverifikasi siapa yang benar-benar berhak hadir, **kuota sering kelebihan karena pendaftar masuk bersamaan**, dan tidak ada jejak siapa menyetujui siapa.*

*EventHub menyelesaikan ketiganya lewat satu REST API. Alurnya: Admin membuat event beserta kuota, Peserta mendaftar dan mendapat kode tiket, Panitia menyetujui atau menolak, sistem mengirim notifikasi otomatis secara asinkron, lalu di hari-H Panitia melakukan check-in pakai kode tiket itu. Setelah event selesai, peserta yang hadir boleh memberi ulasan, dan seluruh aksi penting tercatat di activity log.*

*Total ada **22 fitur** yang terbagi dalam 7 kelompok, dan seluruhnya sudah terimplementasi."*

💻 Tampilkan `README.md` bagian **Fitur** — scroll cepat tabel A sampai G supaya terlihat 22 baris ✅.

💡 **Wajib tersampaikan:** masalah → solusi → angka fitur. Jangan langsung loncat ke kode.

---

### 0.2 Role & hak akses (±1 menit)

🗣️ *"Sistem ini punya tiga role dengan batas wewenang yang tegas:*

- ***Admin*** *— mengelola data event dan kategori, serta satu-satunya yang boleh membaca activity log.*
- ***Panitia*** *— menyetujui atau menolak pendaftaran, melihat daftar peserta, dan melakukan check-in.*
- ***Peserta*** *— mencari event, mendaftar, membatalkan, melihat riwayat dan notifikasi, serta memberi ulasan.*

*Pemisahan ini bukan cuma di dokumen — nanti saya tunjukkan role ini dipaksakan di lapisan middleware, bukan dicek manual di tiap fungsi."*

💻 `README.md` → tabel **Role pada Sistem**.

---

### 0.3 Arsitektur: Clean Architecture tanpa controller (±2,5 menit)

🗣️ *"Sesuai ketentuan panduan, proyek ini memakai **Clean Architecture tanpa layer controller atau handler**. Ini keputusan desain yang paling menentukan bentuk seluruh kode kami, jadi izinkan saya jelaskan.*

*Pada arsitektur Go yang umum, request mampir ke controller dulu, baru diteruskan ke service. Di sini controller itu **dihapus** — jadi **service yang langsung menerima `*fiber.Ctx`**. Konsekuensinya: tidak ada satu pun file perantara yang kerjanya cuma mengoper data, dan satu fitur bisa ditelusuri cuma lewat tiga file: route, service, repository."*

💻 Tampilkan struktur folder (`README.md` → **Struktur Proyek**):

```
route/        → mendaftarkan endpoint + memasang middleware   (siapa boleh akses apa)
app/service/  → aturan bisnis, menerima *fiber.Ctx langsung   (otak sistem)
app/repository/ → akses data: PostgreSQL, Redis, MongoDB      (tangan ke database)
app/model/    → struct entitas + DTO request/response
middleware/   → auth, RBAC, rate limit, logger, CORS
helper/       → JWT, response, error, pagination, kode tiket
config/       → Load() env + NewApp() + setup Asynq
database/     → koneksi postgres.go, redis.go, mongo.go
migrations/   → 001–006 skema SQL
```

🗣️ *"Aturan ketergantungannya satu arah: **route → service → repository**. Repository tidak pernah tahu soal HTTP, dan service tidak pernah tahu soal SQL — service bicara ke repository lewat **interface**, bukan ke struct konkret.*

*Satu bukti nyata manfaatnya: karena service hanya bergantung pada interface, Irfan bisa menulis fitur pendaftaran yang memicu notifikasi **sebelum** saya selesai membuat sistem notifikasinya. Dia cukup bergantung pada interface `NotificationPublisher`, implementasinya saya pasang belakangan. Itu yang membuat kami bertiga bisa kerja paralel tanpa saling menunggu."*

💻 Tampilkan `route/route.go:39-54` — fungsi `Setup`:

```go
func Setup(app *fiber.App, deps Dependencies) {
	app.Get("/health", healthCheck(deps.DB, deps.Mongo))

	api := app.Group("/api")
	api.Use(middleware.RequireJSON)
	v1 := api.Group("/v1")

	registerAuthRoutes(v1, deps)
	registerEventRoutes(v1, deps)
	registerCategoryRoutes(v1, deps)
	registerRegistrationRoutes(v1, deps)
	registerAttendanceRoutes(v1, deps)
	registerNotificationRoutes(v1, deps)
	registerReviewRoutes(v1, deps)
	registerActivityLogRoutes(v1, deps)
}
```

🗣️ *"Satu fitur, satu file route. Delapan baris ini adalah peta seluruh sistem — dan karena tiap orang memegang file route-nya sendiri, kami hampir tidak pernah kena konflik Git di sini."*

💡 **Wajib tersampaikan:** *"tanpa controller → service terima `*fiber.Ctx` langsung"* dan *"service bergantung ke interface, bukan implementasi"*.

---

### 0.4 Kenapa tiga penyimpanan sekaligus (±1,5 menit)

🗣️ *"Kami memakai tiga penyimpanan, dan ini bukan supaya terlihat ramai — masing-masing dipilih karena karakter datanya memang beda:*

| Penyimpanan | Menyimpan | Alasan |
| --- | --- | --- |
| **PostgreSQL** | user, event, kategori, pendaftaran, kehadiran, notifikasi | Data transaksional yang butuh relasi, constraint, dan **transaksi ACID**. Kuota tidak boleh jebol, jadi wajib relasional. |
| **Redis** | cache event, sesi/refresh token, blacklist, rate limit, **lock kuota** | Data berumur pendek yang butuh akses sangat cepat dan punya TTL otomatis. |
| **MongoDB** | ulasan event, activity log | Dokumen dengan bentuk tidak seragam dan hanya bertambah. Activity log menyimpan `before`/`after` yang isinya beda tiap jenis aksi — dipaksakan ke tabel SQL malah jadi kolom kosong di mana-mana. |

*Jadi aturannya: **yang wajib konsisten masuk PostgreSQL, yang wajib cepat masuk Redis, yang bentuknya bebas masuk MongoDB.**"*

💻 `README.md` → **Pembagian Penyimpanan Data**.

💡 Ini pertanyaan favorit dosen. Lihat juga **Lampiran A no. 2**.

---

### 0.5 Autentikasi: dua token dengan tugas berbeda (±2 menit)

🗣️ *"Sekarang ke bagian yang saya kerjakan. Autentikasi memakai **dua** JWT, bukan satu:*

- ***Access token*** *— umurnya pendek, hitungan menit. Dipakai di setiap request.*
- ***Refresh token*** *— umurnya panjang, hitungan jam. Tugasnya cuma satu: menukar access token baru kalau yang lama kedaluwarsa.*

*Alasannya trade-off keamanan: kalau access token bocor, kerusakannya terbatas karena cepat mati. Tapi kalau umurnya pendek saja, user harus login ulang terus — makanya ada refresh token supaya pengalaman tetap nyaman."*

💻 `helper/jwt.go:50` — `GenerateTokenPair`, tunjukkan dua secret yang berbeda dan `RegisteredClaims.ID` (jti).

🗣️ *"Perhatikan dua hal penting di sini. Pertama, access dan refresh **ditandatangani dengan secret yang berbeda**, jadi refresh token tidak bisa dipakai sebagai access token. Kedua, setiap token punya **jti** — ID unik — yang jadi kunci untuk mencabut token."*

💻 `app/service/auth_service.go:125` — `Refresh`:

🗣️ *"Di endpoint refresh kami menerapkan **rotasi token**: begitu refresh token dipakai, token lama **langsung dihapus** dan diganti yang baru. Jadi satu refresh token hanya sah sekali pakai. Kalau ada yang mencuri lalu memakainya kedua kali, dia ditolak."*

💻 `app/service/auth_service.go:173` — `Logout`:

🗣️ *"Dan ini masalah klasik JWT: JWT itu stateless, server tidak menyimpan sesi, jadi secara default **token yang sudah dikeluarkan tidak bisa dibatalkan** sampai dia kedaluwarsa sendiri. Logout jadi palsu — token masih sah dipakai.*

*Solusi kami: saat logout, jti token dimasukkan ke **blacklist di Redis**, dengan TTL **persis sisa umur token itu**. Jadi Redis otomatis membersihkan sendiri, tidak menumpuk. Logout jadi benar-benar mencabut akses."*

💡 **Wajib tersampaikan:** *"access pendek + refresh panjang"*, *"refresh dirotasi sekali pakai"*, *"logout = blacklist jti di Redis dengan TTL sisa umur token"*.

---

### 0.6 Pertahanan berlapis di middleware (±1,5 menit)

🗣️ *"Keamanan tidak kami tulis berulang-ulang di tiap fungsi, tapi dipasang sebagai lapisan di route."*

💻 `route/registration_routes.go` — tampilkan utuh, ini contoh terbaiknya:

```go
authed  := middleware.RequireAuth(deps.JWT, deps.TokenRepository)
peserta := middleware.RequireRole(helper.RolePeserta)
panitia := middleware.RequireRole(helper.RolePanitia)

router.Post("/events/:id/registrations", authed, peserta, deps.RegistrationService.Register)
router.Get("/events/:id/registrations",  authed, panitia, deps.RegistrationService.ListParticipants)

registrations := router.Group("/registrations", authed)
registrations.Get("/me",             peserta, deps.RegistrationService.MyRegistrations)
registrations.Patch("/:id/approve",  panitia, deps.RegistrationService.Approve)
registrations.Patch("/:id/reject",   panitia, deps.RegistrationService.Reject)
registrations.Patch("/:id/cancel",   peserta, deps.RegistrationService.Cancel)
```

🗣️ *"Dibaca dari kiri ke kanan: **`authed`** memastikan dia sudah login, **`peserta`/`panitia`** memastikan rolenya benar, baru service dijalankan. Service-nya sendiri bersih dari urusan 'apakah dia boleh' — itu sudah dijamin sebelum masuk."*

💻 `middleware/auth.go:14` — `RequireAuth`, tunjukkan tiga langkahnya:

🗣️ *"`RequireAuth` melakukan tiga hal: ambil token dari header Bearer, verifikasi tanda tangannya, lalu — ini yang penting — **cek apakah jti-nya ada di blacklist Redis**. Jadi token hasil logout tadi ditolak di sini, di baris 26."*

💻 `middleware/ratelimit.go:16` — `LoginRateLimit`:

🗣️ *"Terakhir, perlindungan brute force di endpoint login. Satu detail teknis yang kami temukan di sini: di Fiber, error handler berjalan **setelah** middleware selesai, jadi kalau kami mengecek status response, nilainya masih 200 dan rate limit-nya tidak pernah jalan. Jadi kami memeriksa **error yang dikembalikan `c.Next()`** — kalau 401 berarti password salah, hitungannya di-`INCR` dan diberi `EXPIRE`; kalau login berhasil, hitungannya di-`DEL`. Setelah batas percobaan terlampaui, akun diblokir sementara."*

💡 Sebutkan temuan Fiber ini — menunjukkan kalian paham framework-nya, bukan sekadar menyalin.

---

### 🔁 Estafet Ziyaa → Irfan

🗣️ *"Sampai sini pengguna sudah bisa masuk sistem dengan aman dan sudah jelas role-nya apa. Pertanyaan berikutnya: apa yang terjadi saat ratusan mahasiswa menekan tombol daftar di detik yang sama, padahal kuotanya cuma 100? Itu bagian paling menantang di proyek ini, dan dikerjakan oleh Irfan. Silakan, Fan."*

---

# SEGMEN 1 — IRFAN
## Jantung Sistem: Pendaftaran, Kuota & Kehadiran · ±9 menit

### 1.1 Skema data & pertahanan di level database (±2 menit)

🗣️ *"Terima kasih, Ziyaa. Saya memegang skema inti, pendaftaran event, dan kehadiran.*

*Saya mulai dari database, karena prinsip kami: **aturan yang tidak boleh dilanggar dipasang sedekat mungkin dengan datanya**. Kalau hanya dicek di kode aplikasi, dia bisa jebol saat ada dua request bersamaan."*

💻 `migrations/004_create_registrations.sql` — tampilkan utuh:

```sql
CREATE TABLE IF NOT EXISTS registrations (
    id          BIGSERIAL PRIMARY KEY,
    user_id     BIGINT      NOT NULL REFERENCES users(id)  ON DELETE CASCADE,
    event_id    BIGINT      NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    ticket_code VARCHAR(20) NOT NULL UNIQUE,
    status      VARCHAR(20) NOT NULL DEFAULT 'pending'
                CHECK (status IN ('pending','approved','rejected','cancelled')),
    ...
);

-- Satu pendaftaran aktif per user per event.
CREATE UNIQUE INDEX IF NOT EXISTS uq_registration_active
    ON registrations (user_id, event_id)
    WHERE status IN ('pending','approved');
```

🗣️ *"Ada tiga pengaman di sini, dan saya ingin menyorot yang ketiga.*

*Pertama, `CHECK` pada kolom status — database sendiri menolak status di luar empat nilai itu.*

*Kedua, `ticket_code` dibuat `UNIQUE`, jadi mustahil ada dua tiket kembar.*

*Ketiga, dan ini yang paling menarik: **partial unique index** `uq_registration_active`. Dia menjamin satu user hanya punya **satu pendaftaran aktif** per event. Tapi perhatikan klausa `WHERE status IN ('pending','approved')` — indeksnya **hanya berlaku untuk status aktif**.*

*Kenapa harus partial, tidak unique biasa? Karena kalau unique biasa dipasang di `(user_id, event_id)`, peserta yang pernah membatalkan atau pernah ditolak **selamanya tidak bisa mendaftar lagi** ke event itu. Dengan partial index, baris berstatus `cancelled` dan `rejected` diabaikan indeks, jadi dia boleh mendaftar ulang — tapi tetap tidak bisa punya dua pendaftaran aktif sekaligus. Satu baris SQL ini menggantikan pengecekan manual yang rawan bocor."*

💡 **Wajib tersampaikan:** alasan *partial*, bukan sekadar menyebut ada unique index. Ini poin teknis paling kuat di segmen ini selain lock.

---

### 1.2 Alur pendaftaran & kode tiket (±1,5 menit)

🗣️ *"Alur pendaftarannya begini."*

💻 `app/service/registration_service.go:52` — `Register`:

🗣️ *"Urutannya: ambil identitas peserta dari token, validasi id event, ambil datanya, lalu cek **aturan kelayakan event** — ini saya pisahkan ke file tersendiri."*

💻 `app/service/registration_rules.go` — tampilkan `canRegisterEvent`:

```go
func canRegisterEvent(event *model.Event, now time.Time) error {
	if !event.IsActive {
		return helper.Conflict("event tidak aktif")
	}
	if !event.EndTime.IsZero() && now.After(event.EndTime) {
		return helper.Conflict("event sudah berakhir")
	}
	return nil
}
```

🗣️ *"Saya sengaja memisahkan seluruh aturan bisnis ke `registration_rules.go` sebagai **fungsi murni** — tidak menyentuh database, tidak menyentuh HTTP, hanya input dan output. Ada empat: `hasAvailableQuota`, `canRegisterEvent`, `canTransitionByPanitia`, dan `validateCancelByParticipant`. Keuntungannya, aturan bisnisnya bisa dibaca dalam satu layar tanpa tercampur kode teknis, dan paling gampang diuji.*

*Kalau lolos, peserta mendapat **kode tiket** berformat `EVT-` plus 6 karakter acak, misalnya `EVT-7KQ2M9`. Kode inilah yang nanti dipakai untuk check-in di hari-H."*

🗣️ *"Satu hal yang perlu saya tegaskan: pendaftaran masuk dengan status **`pending`**, dan di tahap ini kuota **belum** dipotong. Kuota baru dipotong saat panitia menyetujui. Jadi titik rawan rebutan kuota ada di approve, bukan di register — dan itu yang berikutnya saya bahas."*

---

### 1.3 ⭐ Anti-rebutan kuota: pertahanan dua lapis (±3,5 menit)

> **Ini bagian paling penting dari seluruh presentasi. Pelan-pelan, jangan buru-buru.**

🗣️ *"Sekarang masalah inti yang tadi disinggung Ziyaa: **race condition** pada kuota.*

*Skenario gagalnya begini. Kuota tersisa 1. Dua panitia menekan approve di saat bersamaan. Panitia A membaca jumlah yang sudah disetujui — dapat 99 dari kuota 100, masih muat. Panitia B juga membaca di saat yang sama — juga dapat 99, juga merasa masih muat. Keduanya lanjut menyimpan. Hasilnya **101 peserta disetujui padahal kuota 100**. Ini yang disebut *lost update*, dan tidak akan muncul saat dites satu per satu — hanya muncul saat beban bersamaan.*

*Kami menanganinya dengan **dua lapis**, bukan satu."*

💻 `app/service/registration_service.go:120-137` — **Lapis 1**:

```go
// Lapis 1: Redis lock per event untuk mencegah proses approve bersamaan.
if s.redis != nil {
	lockKey := fmt.Sprintf("lock:event:%d:register", reg.EventID)
	lockVal := uuid.NewString()

	acquired, lockErr := s.redis.SetNX(ctx, lockKey, lockVal, 5*time.Second).Result()
	...
	if !acquired {
		return helper.Conflict("sedang ada proses lain, coba lagi")
	}
	defer releaseRedisLock(s.redis, lockKey, lockVal)
}
```

🗣️ *"**Lapis pertama: distributed lock di Redis.** Kuncinya per-event — `lock:event:<id>:register` — jadi approve untuk event yang berbeda tetap bisa jalan bersamaan, yang diserialkan hanya event yang sama.*

*Tiga detail yang sengaja kami pilih:*

*Pertama, **`SetNX`** artinya 'set kalau belum ada'. Operasi ini **atomik** di Redis, jadi dari dua request bersamaan dijamin hanya satu yang berhasil mendapat lock.*

*Kedua, lock-nya diberi **TTL 5 detik**. Ini penting: andai prosesnya crash di tengah jalan sebelum sempat melepas lock, lock-nya akan hilang sendiri setelah 5 detik. Tanpa TTL, event itu akan terkunci selamanya — *deadlock*.*

*Ketiga, lock-nya diisi **nilai acak UUID**, dan pelepasannya seperti ini."*

💻 `app/service/registration_service.go:346` — `releaseRedisLock`:

```go
const script = `if redis.call("get", KEYS[1]) == ARGV[1] then return redis.call("del", KEYS[1]) else return 0 end`
```

🗣️ *"Kami tidak langsung `DEL`, tapi pakai **script Lua**: 'hapus kunci ini **hanya kalau nilainya masih milik saya**'. Alasannya begini — misal proses saya melambat sampai lebih dari 5 detik, lock saya sudah kedaluwarsa, lalu proses lain mengambil lock yang sama. Kalau saya `DEL` begitu saja, saya akan **menghapus lock milik orang lain**. Pengecekan nilai ini mencegah itu, dan dijalankan sebagai script Lua supaya cek-lalu-hapusnya **atomik**, tidak bisa disela di antaranya."*

💻 `app/service/registration_service.go:139-168` — **Lapis 2**:

```go
// Lapis 2: Cek ulang kuota & update status di dalam transaksi PostgreSQL.
err = s.tx.WithTx(ctx, func(tx repository.DBTX) error {
	txRepo := s.registrations.WithTx(tx)

	current, err := txRepo.GetByID(ctx, regID)
	if !canTransitionByPanitia(current.Status, model.StatusApproved) {
		return errInvalidStatusTransition
	}

	event, err = s.events.GetByID(ctx, current.EventID)
	approvedCount, err := txRepo.CountApprovedByEvent(ctx, current.EventID)
	if !hasAvailableQuota(approvedCount, event.Quota) {
		return errEventQuotaFull
	}

	updated, err = txRepo.UpdateStatus(ctx, regID, model.StatusApproved)
	return err
})
```

🗣️ *"**Lapis kedua: cek ulang di dalam transaksi PostgreSQL.***

*Pertanyaan wajarnya: kalau sudah ada lock Redis, kenapa masih dicek lagi? Jawabannya — **karena Redis bisa mati, dan lock bisa kedaluwarsa.** Kalau kami hanya mengandalkan Redis, begitu Redis tidak tersedia, kuota langsung tidak terlindungi sama sekali. Lihat di baris 121, lock-nya kami bungkus `if s.redis != nil` dan kegagalan lock hanya dicatat sebagai log, tidak menggagalkan request.*

*Jadi Redis itu **optimasi** — dia mencegah request bertabrakan sejak awal supaya tidak membebani database. Yang menjadi **penjamin kebenaran** adalah transaksi PostgreSQL ini. Di dalam transaksi, status dibaca ulang, kuota dihitung ulang dengan `CountApprovedByEvent`, lalu status diubah — semuanya dalam satu unit atomik. Kalau kuota ternyata sudah penuh, seluruh transaksi di-rollback.*

*Prinsipnya: **jangan pernah menaruh satu-satunya pengaman di komponen yang boleh mati.**"*

💡 **Wajib tersampaikan:** *"Redis = optimasi, PostgreSQL = penjamin kebenaran"*. Kalimat ini yang paling membedakan jawaban paham dengan jawaban hafalan.

---

### 1.4 TxManager: satu-satunya tempat transaksi dibuka (±1,5 menit)

💻 `app/repository/tx.go:56` — `WithTx`:

🗣️ *"Transaksinya sendiri dikelola satu kelas, `TxManager`, supaya tidak ada `Begin` dan `Commit` yang berceceran di mana-mana.*

*Dua hal yang ingin saya tunjukkan.*

*Pertama, lihat tanda tangannya: `fn func(tx DBTX) error` — bukan `pgx.Tx`. `DBTX` adalah interface kami sendiri yang mencakup `Exec`, `Query`, dan `QueryRow`. Karena `*pgxpool.Pool` dan `pgx.Tx` sama-sama memenuhi interface ini, **satu fungsi repository yang sama bisa dipakai di dalam maupun di luar transaksi**. Efek sampingnya bagus: layer service **tidak perlu mengimpor pgx sama sekali** — jadi kalau suatu saat ganti driver database, service tidak ikut berubah.*

*Kedua, baris 93, `isRetryable`. PostgreSQL bisa menggagalkan transaksi karena **serialization failure** kode 40001 atau **deadlock** kode 40P01. Dua error ini sifatnya sementara, bukan salah logika — jadi transaksinya **diulang otomatis sampai 3 kali** dengan jeda acak, supaya kalau dua proses bentrok mereka tidak mengulang di waktu yang sama persis."*

🗣️ *"Dan ada satu catatan penting yang kami tulis sebagai komentar di atas fungsi ini: **jangan pernah melakukan apa pun di luar database dari dalam transaksi** — misalnya mengirim notifikasi. Sebabnya dua: kalau transaksinya rollback, notifikasinya tidak ikut dibatalkan, dan kalau transaksinya diulang 3 kali, notifikasinya terkirim 3 kali juga.*

*Karena itu di kode approve tadi, pemanggilan `publishNotification` ada di **baris 179 — setelah transaksi selesai**, bukan di dalamnya. Notifikasi hanya dikirim kalau datanya benar-benar sudah tersimpan."*

💡 Poin "notifikasi di luar transaksi" sangat disukai penguji. Jangan dilewat.

---

### 1.5 Transisi status & kepemilikan data (±1 menit)

💻 `app/service/registration_rules.go` — `canTransitionByPanitia` dan `validateCancelByParticipant`:

🗣️ *"Status pendaftaran tidak boleh berubah sembarangan. Panitia hanya boleh mengubah dari **`pending`** ke `approved` atau `rejected` — jadi pendaftaran yang sudah disetujui tidak bisa diam-diam ditolak lagi, dan yang sudah dibatalkan peserta tidak bisa disetujui.*

*Untuk pembatalan oleh peserta aturannya: dari `pending` selalu boleh, tapi dari `approved` **hanya boleh selama event belum dimulai** — supaya peserta tidak membatalkan di tengah acara setelah kursinya terlanjur dipesan.*

*Dan soal kepemilikan data —"*

💻 `app/service/registration_service.go:252-254`:

```go
if reg.UserID != claims.UserID {
	return helper.Forbidden("tidak memiliki akses untuk membatalkan pendaftaran ini")
}
```

🗣️ *"Middleware tadi hanya menjamin 'dia seorang peserta'. Dia tidak tahu 'pendaftaran nomor 57 ini miliknya atau bukan'. Jadi pengecekan kepemilikan tetap harus di service — tanpa baris ini, peserta mana pun bisa membatalkan pendaftaran orang lain hanya dengan mengganti angka di URL."*

💡 Ini pembedaan **autentikasi vs otorisasi vs kepemilikan**. Sering ditanya.

---

### 1.6 Check-in & rekap kehadiran (±1,5 menit)

💻 `app/service/attendance_service.go:40` — `CheckIn`:

🗣️ *"Terakhir dari saya, kehadiran. Panitia melakukan check-in dengan memasukkan kode tiket peserta. Validasinya berlapis:*

*Satu, kode tiketnya dinormalkan dulu — `TrimSpace` dan `ToUpper` — supaya panitia tidak gagal hanya karena spasi atau huruf kecil.*

*Dua, dan ini yang menarik: tiketnya dicek **apakah memang milik event ini**. Kalau tiket valid tapi untuk event lain, kami balas **400 dengan pesan 'kode tiket milik event lain'** — bukan 404. Bedanya penting: 404 berarti 'tiket tidak ada', sedangkan ini tiketnya ada, cuma salah acara. Pesan yang tepat membantu panitia tahu masalahnya apa.*

*Tiga, hanya pendaftaran berstatus **`approved`** yang boleh check-in. Yang masih pending ditolak.*

*Empat, check-in ganda dicegah dua kali: dicek dulu lewat `ExistsByRegistrationID`, dan tetap ditangkap lewat `ErrAttendanceDuplicate` dari unique constraint kalau ada dua request bersamaan lolos pengecekan pertama. Pola yang sama seperti kuota tadi — cek di aplikasi untuk pesan error yang ramah, constraint database sebagai penjamin terakhir.*

*Untuk rekapnya, endpoint list mengembalikan **jumlah yang disetujui dan jumlah yang sudah hadir** sekaligus, jadi panitia langsung tahu tingkat kehadirannya tanpa menghitung manual."*

---

### 🔁 Estafet Irfan → Yaqin

🗣️ *"Itu sisi tulis sistem ini — yang harus konsisten dan tidak boleh salah hitung. Tapi sisi yang paling sering diakses justru sisi baca: mahasiswa membuka daftar event berkali-kali. Bagaimana kami menjaganya tetap cepat, dan bagaimana kami menyimpan data yang bentuknya tidak seragam, akan dijelaskan Yaqin. Silakan, Yaqin."*

---

# SEGMEN 2 — YAQIN
## Performa Baca & Data Fleksibel · ±7 menit

### 2.1 Katalog event: pencarian, filter & pagination (±1,5 menit)

🗣️ *"Terima kasih, Irfan. Saya memegang katalog event, cache, serta dua fitur yang memakai MongoDB: ulasan dan activity log.*

*Dimulai dari katalog. Daftar event bisa dicari dan disaring lewat query parameter: kata kunci, kategori, serta rentang tanggal `from` dan `to`, plus pagination `page` dan `limit`."*

💻 `app/service/event_service.go:269` — `buildEventListFilter`:

🗣️ *"Semua parameter itu dikumpulkan jadi satu struct `EventListFilter`. Jadi service tidak membaca query string berceceran di banyak tempat — satu fungsi yang bertugas mengurai dan memvalidasinya, termasuk format tanggalnya. Kalau formatnya salah, dibalas 400, tidak diteruskan ke database.*

*Pagination-nya memakai helper bersama `helper.ParsePagination` dan `helper.BuildMeta`, jadi bentuk metadata — page, limit, total — **seragam di semua endpoint berdaftar**, baik event maupun ulasan. Frontend cukup belajar satu format."*

---

### 2.2 Cache-aside Redis & invalidasi (±2,5 menit)

🗣️ *"Daftar event ini endpoint publik yang paling sering dibuka, padahal isinya jarang berubah. Jadi di sinilah Redis dipakai sebagai cache, dengan pola **cache-aside**."*

💻 `app/service/event_service.go:90-125` — `GetAllEvents`:

```go
if s.eventCache != nil {
	cached, cacheErr := s.eventCache.GetList(ctx, filter)
	if cacheErr != nil {
		log.Printf("event cache: gagal membaca daftar event: %v", cacheErr)
	} else if cached != nil {
		return helper.SuccessList(c, "daftar event", cached.Items,
			helper.BuildMeta(filter.Page, filter.Limit, cached.Total))
	}
}
// ... ambil dari PostgreSQL ...
if s.eventCache != nil {
	data := &repository.EventListCache{Items: responses, Total: total}
	s.eventCache.SetList(ctx, filter, data, eventListCacheTTL)
}
```

🗣️ *"Alurnya: **cek cache dulu — kalau ada, langsung kembalikan; kalau tidak ada, ambil dari PostgreSQL lalu simpan ke cache.** TTL-nya 60 detik untuk daftar, dan 5 menit untuk detail event karena detail lebih jarang berubah.*

*Ada tiga keputusan desain yang ingin saya tunjukkan.*

***Pertama, cache yang gagal tidak boleh menjatuhkan request.*** *Lihat, setiap error dari cache hanya di-`log.Printf`, lalu alurnya **lanjut ke database**. Jadi kalau Redis mati, daftar event tetap bisa dibuka — hanya jadi lebih lambat. Di repository-nya juga ada penjagaan `if r == nil || r.client == nil { return nil, nil }`, artinya tanpa Redis sekalipun sistem tetap jalan.*

***Kedua, kunci cache-nya di-hash.***"

💻 `app/repository/event_cache_repository.go` — `EventListCacheKey`:

```go
values := url.Values{}
values.Set("q", filter.Q)
values.Set("category", filter.Category)
... from, to, page, limit ...
sum := sha256.Sum256([]byte(values.Encode()))
return eventListKeyPrefix + hex.EncodeToString(sum[:])
```

🗣️ *"Setiap kombinasi filter yang berbeda adalah hasil yang berbeda, jadi harus jadi entri cache yang berbeda. Kalau kombinasinya kami sambung jadi string apa adanya, kuncinya bisa sangat panjang dan bermasalah kalau kata kuncinya mengandung karakter aneh. Jadi seluruh filter diurutkan lewat `url.Values.Encode()` — yang otomatis mengurutkan key-nya, jadi urutan parameter tidak mengubah kunci — lalu di-**hash SHA-256**. Hasilnya kunci yang panjangnya selalu sama dan pasti aman.*

*Dan **`Total` ikut disimpan** di dalam cache. Ini sering terlewat: kalau yang di-cache cuma daftar isinya, metadata pagination jadi salah saat cache hit.*

***Ketiga, invalidasi.*** *Cache basi lebih berbahaya daripada tidak ada cache."*

💻 `app/repository/event_cache_repository.go` — `Invalidate`:

🗣️ *"Setiap kali event dibuat, diubah, atau dihapus, `invalidateEventCache` dipanggil — bisa dilihat di `event_service.go` baris 69, 213, dan 247. Dia menghapus cache detail event itu, lalu **menyapu seluruh cache daftar** dengan `SCAN` dan `DEL` bertahap.*

*Kenapa semua daftar dihapus, tidak yang relevan saja? Karena satu event bisa muncul di banyak kombinasi filter sekaligus — di halaman 1, di hasil pencarian kata tertentu, di filter kategori tertentu. Menelusuri mana saja yang terdampak jauh lebih rumit dan rawan salah daripada menghapus semuanya; toh daftar itu akan terbangun ulang otomatis pada request berikutnya. Kami memakai `SCAN`, bukan `KEYS`, karena `KEYS` memblokir Redis saat datanya banyak."*

💡 **Wajib tersampaikan:** *"cache gagal → tetap jalan lewat database"* dan *"kenapa seluruh daftar diinvalidasi"*.

---

### 2.3 MongoDB untuk ulasan (±2 menit)

🗣️ *"Sekarang dua fitur yang memakai MongoDB. Yang pertama ulasan event.*

*Syarat memberi ulasan sengaja kami buat ketat, karena ulasan yang bisa diisi siapa saja tidak ada nilainya."*

💻 `app/service/review_service.go:40` — `Create`:

```go
if !event.EndTime.Before(time.Now()) {
	return helper.Conflict("event belum selesai")
}

attended, err := s.attendances.HasAttended(ctx, eventID, claims.UserID)
if !attended {
	return helper.Forbidden("hanya peserta yang hadir yang dapat memberi ulasan")
}

exists, err := s.reviews.ExistsByEventAndUser(ctx, eventID, claims.UserID)
if exists {
	return helper.Conflict("kamu sudah memberi ulasan untuk event ini")
}
```

🗣️ *"Ada tiga syarat berlapis:*

*Satu, **event harus sudah selesai** — tidak bisa mengulas acara yang belum berlangsung.*

*Dua, **peserta harus benar-benar hadir**. Dan perhatikan, ini bukan 'harus terdaftar' tapi 'harus **hadir**' — yang diperiksa adalah data check-in yang tadi dijelaskan Irfan. Jadi ada ketergantungan nyata antar fitur: tanpa check-in, ulasan tidak bisa diberi.*

*Tiga, **satu peserta satu ulasan** per event.*

*Syarat ketiga ini dijaga dua kali, sama seperti pola Irfan tadi: dicek dulu di aplikasi supaya pesan errornya ramah, lalu dijamin **unique index di MongoDB** pada gabungan `event_id` dan `user_id` — supaya dua request bersamaan tetap tidak bisa menembus. Index-nya dibuat otomatis saat aplikasi start lewat `EnsureIndexes`."*

🗣️ *"Lalu kenapa ulasan di MongoDB, bukan PostgreSQL? Dua alasan. Pertama, ulasan itu **dokumen yang berdiri sendiri** — tidak ikut dalam transaksi kuota atau pembayaran, jadi tidak butuh jaminan ACID yang ketat. Kedua, isinya mudah berkembang: nanti mau menambah foto, tag, atau balasan panitia, tidak perlu migrasi tabel. Di endpoint listnya, rata-rata rating dihitung langsung di MongoDB lewat **aggregation**, bukan ditarik semua lalu dirata-rata di Go — jadi yang dikirim lewat jaringan hanya hasilnya."*

---

### 2.4 Activity log & notifikasi asinkron (±1 menit)

💻 `app/service/activity_recorder.go` — `Record`:

🗣️ *"Fitur MongoDB kedua, activity log. Setiap aksi penting — registrasi, login, approve, reject, cancel, check-in — tercatat lengkap dengan **siapa pelakunya, rolenya, IP-nya, request ID-nya**, serta kondisi data **sebelum dan sesudah** perubahan.*

*Bagian `before`/`after` inilah alasan utama memilih MongoDB: isinya berbeda-beda tergantung jenis aksinya. Di tabel SQL, itu berarti banyak kolom yang kosong di sebagian besar baris.*

*Dua keputusan teknis di sini. Pertama, pencatatannya **asinkron** — dijalankan di goroutine terpisah dengan timeout 5 detik dan `recover` untuk menangkap panic. Alasannya, **kegagalan mencatat log tidak boleh menggagalkan aksi utamanya**. Kalau MongoDB sedang lambat, approve pendaftaran tetap berhasil, hanya log-nya yang tercatat terlambat atau gagal dan tercatat di log aplikasi.*

*Kedua, data konteks seperti IP dan request ID **diambil dari `*fiber.Ctx` lebih dulu**, sebelum masuk goroutine. Ini penting karena Fiber memakai ulang objek context setelah response terkirim — kalau diakses dari dalam goroutine, isinya bisa sudah berubah jadi milik request lain.*

*Pola asinkron yang sama juga dipakai Ziyaa untuk notifikasi, tapi dengan **antrean Asynq di Redis**: saat approve, aplikasi hanya menitipkan pesan ke antrean lalu langsung membalas request. Ada proses **worker terpisah** — dijalankan lewat `go run . -role=worker` — yang mengambil dari antrean dan menyimpan notifikasinya ke PostgreSQL. Jadi peserta tidak perlu menunggu proses notifikasi selesai, dan kalau gagal, Asynq mencoba ulang sampai 5 kali."*

---

### 🔁 Estafet Yaqin → Penutup

🗣️ *"Itu seluruh fitur dari sisi saya. Sekarang izinkan saya menutup dengan ringkasan, lalu Ziyaa akan menjelaskan cara kami bekerja sebagai tim."*

---

# SEGMEN 3 — PENUTUP
## ±3 menit

### 3.1 Ringkasan teknis — Yaqin (±1 menit)

🗣️ *"Singkatnya, yang sudah kami bangun:*

- ***22 fitur*** *dalam 7 kelompok, seluruhnya berjalan dan terhubung penuh dari route sampai database.*
- ***Clean Architecture tanpa controller*** *— service menerima `*fiber.Ctx` langsung, bergantung pada interface, bukan implementasi.*
- ***Tiga penyimpanan sesuai karakter datanya:*** *PostgreSQL untuk yang wajib konsisten, Redis untuk yang wajib cepat, MongoDB untuk yang bentuknya bebas.*
- ***Keamanan berlapis:*** *JWT dua token dengan rotasi, blacklist logout, RBAC di middleware, dan rate limit login.*
- ***Konkurensi ditangani serius:*** *distributed lock Redis plus verifikasi ulang dalam transaksi PostgreSQL.*
- ***Asinkron di dua tempat:*** *notifikasi lewat antrean Asynq dengan worker terpisah, dan activity log lewat goroutine.*

*Dan satu prinsip yang konsisten kami pakai di seluruh sistem: **setiap aturan penting dijaga dua kali** — sekali di aplikasi supaya pesan errornya jelas bagi pengguna, sekali di database sebagai penjamin terakhir saat ada akses bersamaan."*

---

### 3.2 Cara kerja tim & keterbatasan — Ziyaa (±2 menit)

🗣️ *"Saya tutup dengan proses kerja kami, karena ini bagian dari penilaian juga.*

*Kami bertiga bekerja **paralel per fitur**, bukan bergiliran per layer. Supaya bisa paralel, di awal kami menyepakati tiga hal sebelum menulis kode: **kontrak interface** antar fitur, **pembagian kepemilikan file**, dan **penomoran migrasi yang sudah dipesan** masing-masing orang.*

*Hasilnya, kami nyaris tidak kena konflik Git, karena dua orang tidak pernah menyentuh file yang sama. `main.go` kami jadikan pengecualian — hanya saya yang boleh mengubahnya, dan yang lain menuliskan potongan kode wiring-nya di deskripsi PR.*

*Alur Git-nya: **satu branch per fitur**, **micro-commit** dengan format conventional commit, lalu Pull Request. Saya sebagai Git Master yang mereview dan merge ke main. Semua kode yang masuk sudah lewat review, dan `go build` serta `go vet` bersih.*

*Terakhir, saya ingin jujur menyampaikan **keterbatasan** kami. Yang paling utama: **proyek ini belum punya unit test**. Logika bisnisnya sudah kami pisahkan ke fungsi murni di `registration_rules.go` supaya mudah diuji, tapi test-nya sendiri belum sempat kami tulis karena waktu habis untuk menyelesaikan fitur. Itu prioritas pertama kami kalau proyek ini dilanjutkan, khususnya untuk aturan kuota dan kelayakan ulasan.*

*Catatan kedua, peran Panitia saat ini belum terikat ke event tertentu — panitia mana pun bisa menyetujui pendaftaran event mana pun. Untuk skala kampus yang lebih besar, itu perlu dibatasi per event.*

*Sekian presentasi dari kami. Terima kasih, dan kami persilakan kalau ada pertanyaan."*

💡 **Menyebut keterbatasan sendiri lebih dulu adalah strategi.** Dosen hampir pasti menemukan tidak adanya test; jauh lebih baik kalian yang menyampaikannya dengan rencana perbaikan, daripada ketahuan saat ditanya.

---

# LAMPIRAN A — Antisipasi Pertanyaan Dosen

> Baca bagian ini bersama sebelum maju. Kolom **Dijawab oleh** supaya tidak saling tunggu atau saling potong.

### 1. "Kenapa tidak pakai controller? Bukankah service jadi tahu soal HTTP?" — *Ziyaa*

> Betul, dan itu memang konsekuensinya. Ini mengikuti ketentuan panduan tugas. Trade-off-nya: kami kehilangan kemurnian service yang bebas HTTP, tapi mendapat alur yang jauh lebih pendek — tidak ada file yang kerjanya hanya mengoper data. Kompensasinya, logika bisnis yang murni tetap kami pisahkan ke file tersendiri seperti `registration_rules.go`, yang tidak menyentuh `fiber.Ctx` sama sekali. Jadi bagian yang paling penting untuk diuji tetap bebas dari HTTP.

### 2. "Kenapa butuh tiga database? Tidak berlebihan?" — *Yaqin*

> Kalau dipakai untuk data yang sama, itu memang berlebihan. Tapi ketiganya memegang data dengan karakter berbeda. PostgreSQL untuk data yang wajib konsisten dan butuh transaksi — kuota tidak boleh jebol. Redis untuk data berumur pendek yang butuh TTL otomatis: cache, blacklist token, hitungan rate limit, dan lock. MongoDB untuk dokumen berbentuk bebas seperti activity log yang isi `before`/`after`-nya berbeda tiap aksi. Memaksakan ketiganya ke PostgreSQL bisa saja, tapi blacklist token jadi perlu pembersihan manual dan activity log jadi tabel dengan banyak kolom kosong.

### 3. "Kalau Redis mati, sistemnya mati juga?" — *Ziyaa* ⚠️ **jawab jujur**

> Sebagian, dan kami sudah memetakannya. Cache event dan lock kuota aman — keduanya dirancang untuk tetap jalan tanpa Redis, cache akan langsung ke database dan kuota tetap dijaga transaksi PostgreSQL. Tapi **autentikasi memang bergantung penuh pada Redis**, karena refresh token, blacklist, dan rate limit semuanya disimpan di sana. Jadi kalau Redis mati, login dan refresh akan gagal. Itu keterbatasan yang kami sadari; penanganan yang lebih baik butuh penyimpanan cadangan untuk refresh token.

### 4. "Bagaimana kalau dua orang approve bersamaan dan kuota tinggal satu?" — *Irfan*

> Ada dua lapis. Lapis pertama, `SetNX` di Redis memastikan hanya satu proses yang memegang lock per event, yang satunya langsung dibalas "sedang ada proses lain". Lapis kedua, di dalam transaksi PostgreSQL kuota dihitung ulang sebelum status diubah; kalau sudah penuh, transaksi di-rollback dan dibalas 409. Yang menjamin kebenaran adalah lapis kedua — lapis Redis hanya optimasi supaya database tidak kebanjiran request yang akan ditolak.

### 5. "Kenapa `SetNX` perlu TTL? Kenapa dilepas pakai script Lua?" — *Irfan*

> TTL supaya tidak deadlock. Kalau prosesnya crash sebelum sempat melepas lock, tanpa TTL event itu terkunci selamanya. Script Lua dipakai supaya proses yang lambat tidak menghapus lock milik orang lain: kalau lock saya sudah kedaluwarsa dan diambil proses lain, `DEL` biasa akan menghapus lock orang itu. Lua memeriksa "nilainya masih milik saya?" sebelum menghapus, dan cek-lalu-hapusnya dijalankan atomik.

### 6. "Apa bedanya access token dan refresh token? Kenapa tidak satu saja?" — *Ziyaa*

> Trade-off antara keamanan dan kenyamanan. Access token berumur pendek supaya kalau bocor, kerusakannya terbatas — tapi kalau hanya itu, user harus login ulang terus. Refresh token berumur panjang untuk menukar access token baru, dan dia hanya dikirim ke satu endpoint saja sehingga risikonya lebih kecil. Keduanya juga ditandatangani dengan secret berbeda, jadi tidak bisa saling tukar peran.

### 7. "JWT itu stateless. Bagaimana logout bisa bekerja?" — *Ziyaa*

> Itu memang kelemahan klasik JWT — token yang sudah dikeluarkan tetap sah sampai kedaluwarsa. Kami menambahkan blacklist di Redis: saat logout, jti token dimasukkan ke Redis dengan TTL persis sisa umur token itu, dan middleware `RequireAuth` memeriksanya di setiap request. Jadi logout benar-benar mencabut akses, dan karena TTL-nya pas, Redis membersihkan sendiri tanpa menumpuk.

### 8. "Kenapa notifikasi harus asinkron? Tidak bisa langsung saja?" — *Ziyaa*

> Bisa, tapi peserta jadi menunggu proses yang tidak dia butuhkan hasilnya. Dengan antrean, approve langsung membalas response, dan pengiriman notifikasi ditangani worker terpisah. Keuntungan lain: kalau proses notifikasi gagal, Asynq mencoba ulang sampai 5 kali tanpa membuat approve-nya ikut gagal. Satu catatan desain, pengiriman ke antrean kami letakkan **setelah** transaksi commit — kalau di dalam transaksi, notifikasi bisa terkirim untuk data yang akhirnya di-rollback, atau terkirim berkali-kali saat transaksinya diulang.

### 9. "Kenapa satu peserta bisa mendaftar ulang setelah dibatalkan? Bukankah unique index menghalangi?" — *Irfan*

> Karena unique index kami **partial** — ada klausa `WHERE status IN ('pending','approved')`. Jadi indeksnya hanya berlaku untuk pendaftaran aktif. Baris berstatus `cancelled` dan `rejected` diabaikan indeks, sehingga peserta boleh mendaftar lagi, tapi tetap tidak bisa punya dua pendaftaran aktif sekaligus. Kalau pakai unique biasa, sekali batal berarti terkunci selamanya.

### 10. "Mana unit test-nya?" — *Ziyaa* ⚠️ **jawab jujur, jangan mengarang**

> Belum ada, dan itu kekurangan terbesar proyek kami. Waktu habis untuk menyelesaikan 22 fitur. Yang sudah kami siapkan adalah fondasinya: seluruh aturan bisnis kami pisahkan ke fungsi murni tanpa dependensi di `registration_rules.go`, jadi bisa diuji tanpa database maupun server. Kalau dilanjutkan, prioritas pertama adalah menguji aturan kuota, transisi status, dan kelayakan ulasan.

### 11. "Bagaimana kalian menghindari konflik saat bertiga kerja bersamaan?" — *Ziyaa*

> Tiga kesepakatan di awal, sebelum menulis kode. Pertama, kontrak interface — misalnya `NotificationPublisher`, jadi Irfan bisa memicu notifikasi sebelum implementasinya ada. Kedua, pembagian kepemilikan file, satu file hanya boleh diubah pemiliknya. Ketiga, nomor migrasi dipesan di awal supaya tidak ada dua file `004`. `main.go` jadi pengecualian yang hanya saya ubah. Hasilnya konflik nyaris nol, dan yang sempat terjadi bisa kami selesaikan.

### 12. "Validasi input-nya di mana?" — *Yaqin*

> Di dua tempat. Untuk DTO, lewat tag `validate` dengan library `validator/v10`, termasuk aturan password kuat. Untuk aturan bisnis yang tidak bisa diwakili tag — seperti rating 1–5 atau rentang tanggal — dicek eksplisit di service dan dibalas sebagai error validasi berisi daftar field yang salah. Semua error melewati satu `ErrorHandler` terpusat, jadi bentuk response errornya konsisten di seluruh endpoint.

### 13. "Kenapa activity log pakai goroutine? Tidak takut datanya hilang?" — *Yaqin*

> Ada risikonya, dan itu pilihan sadar. Kami menilai kegagalan mencatat log tidak boleh membuat aksi utamanya gagal — kalau MongoDB lambat, approve pendaftaran harus tetap berhasil. Kalau log-nya gagal ditulis, kegagalan itu tercatat di log aplikasi. Untuk audit yang sifatnya wajib secara hukum, pendekatannya harus diubah: log masuk antrean yang persisten seperti notifikasi, bukan goroutine biasa.

---

# LAMPIRAN B — Urutan Demo (kalau diminta)

Jalankan berurutan — tiap langkah memakai hasil langkah sebelumnya. Siapkan di Postman dengan variabel token.

| # | Endpoint | Sebagai | Yang ditunjukkan |
| --- | --- | --- | --- |
| 1 | `GET /health` | — | Postgres + Mongo tersambung |
| 2 | `POST /api/v1/auth/register` | — | Buat akun peserta |
| 3 | `POST /api/v1/auth/login` | peserta | Dapat **dua** token sekaligus |
| 4 | `POST /api/v1/auth/login` ×4 (password salah) | — | **Rate limit** memblokir |
| 5 | `POST /api/v1/events` | **admin** | Buat event, kuota kecil (misal 1) |
| 6 | `POST /api/v1/events` | peserta | **403** — RBAC bekerja |
| 7 | `GET /api/v1/events?q=...&page=1` | — | Search + pagination |
| 8 | `GET /api/v1/events` (ulangi) | — | **Cache hit** — tunjukkan log/latensi |
| 9 | `POST /api/v1/events/:id/registrations` | peserta | Dapat **kode tiket** |
| 10 | ulangi langkah 9 | peserta | **409** — anti daftar ganda |
| 11 | `PATCH /api/v1/registrations/:id/approve` | **panitia** | Disetujui + notifikasi masuk antrean |
| 12 | approve peserta ke-2 (kuota habis) | panitia | **409 kuota penuh** ⭐ |
| 13 | `GET /api/v1/notifications` | peserta | Notifikasi sudah ditulis **worker** |
| 14 | `POST /api/v1/events/:id/attendances` | panitia | Check-in pakai kode tiket |
| 15 | kirim tiket event lain | panitia | **400** — tiket milik event lain |
| 16 | `POST /api/v1/events/:id/reviews` | peserta | Ulasan (pastikan event sudah selesai) |
| 17 | `GET /api/v1/activity-logs` | **admin** | Semua aksi di atas terekam |
| 18 | `POST /api/v1/auth/logout` lalu panggil endpoint apa pun | peserta | **401** — blacklist bekerja |

> **Jika waktu demo sempit, wajib tampilkan: no. 6 (RBAC), no. 12 (kuota penuh), no. 13 (worker), no. 18 (logout).** Empat ini yang paling membuktikan sistemnya benar-benar berjalan.

---

# LAMPIRAN C — Peta Cepat File & Baris

Tempel di catatan HP masing-masing supaya tidak panik mencari.

| Topik | Lokasi |
| --- | --- |
| Peta seluruh endpoint | `route/route.go:39` |
| RBAC paling lengkap | `route/registration_routes.go` |
| Verifikasi token + blacklist | `middleware/auth.go:14` (cek blacklist baris 26) |
| Rate limit login | `middleware/ratelimit.go:16` |
| Buat sepasang token | `helper/jwt.go:50` |
| Rotasi refresh token | `app/service/auth_service.go:125` |
| Logout + blacklist | `app/service/auth_service.go:173` |
| ⭐ Lock Redis (lapis 1) | `app/service/registration_service.go:120` |
| ⭐ Cek kuota dalam tx (lapis 2) | `app/service/registration_service.go:139` |
| Lepas lock pakai Lua | `app/service/registration_service.go:346` |
| Notifikasi **setelah** commit | `app/service/registration_service.go:179` |
| Transaksi + retry 40001/40P01 | `app/repository/tx.go:56` dan `:93` |
| Aturan bisnis murni | `app/service/registration_rules.go` |
| Partial unique index | `migrations/004_create_registrations.sql` |
| Check-in berlapis | `app/service/attendance_service.go:40` |
| Cache-aside daftar event | `app/service/event_service.go:90` |
| Invalidasi cache | `app/repository/event_cache_repository.go` → `Invalidate` |
| Kunci cache di-hash | `app/repository/event_cache_repository.go` → `EventListCacheKey` |
| Syarat ulasan berlapis | `app/service/review_service.go:40` |
| Activity log asinkron | `app/service/activity_recorder.go` → `Record` |
| Worker antrean | `worker.go:16` |

---

# LAMPIRAN D — Aturan Main Saat Presentasi

1. **Jangan membaca kode baris per baris.** Tunjuk blok, jelaskan *maksudnya*, baru sorot 1–2 baris kunci.
2. **Selalu sebut alasannya, bukan cuma caranya.** "Kami pakai partial index" itu biasa; "kami pakai partial index supaya yang pernah membatalkan masih bisa mendaftar lagi" itu yang dinilai.
3. **Jangan mengarang kalau tidak tahu.** Jawab: *"Itu belum kami tangani, Pak/Bu. Yang sudah kami tangani bagian ini..."* — jauh lebih baik daripada ketahuan mengarang.
4. **Jangan memotong teman.** Catat di kertas, sampaikan saat Q&A.
5. **Kalau laptop/demo bermasalah,** jangan panik memperbaiki di depan. Lanjut ke penjelasan kode, demo ditawarkan di akhir.
6. **Hemat waktu di awal.** Godaan terbesar adalah terlalu lama di pembuka sehingga bagian kuota dan cache jadi terburu-buru — padahal justru di situ nilainya.
