-- EventHub - persiapan akun untuk Postman Collection.
--
-- Langkah:
-- 1. Import docs/EventHub.postman_collection.json dan
--    docs/EventHub.postman_environment.json.
-- 2. Jalankan folder "01 - Register Accounts" di Postman.
-- 3. Eksekusi file ini, misalnya:
--
--    psql "postgres://postgres:password@localhost:5432/eventhub?sslmode=disable" -f docs/postman_setup.sql
--
--    atau lewat Docker Compose:
--    docker compose exec -T db psql -U eventhub -d eventhub < docs/postman_setup.sql
--
-- 4. Jalankan folder "02 - Login & Session" sampai "11 - Cleanup".
--
-- Akun dibuat lewat endpoint registrasi publik (role awal selalu peserta).
-- SQL ini hanya menaikkan role admin/panitia dan memastikan akun aktif.
--
-- Prasyarat skema: migrasi 001..006 sudah diterapkan, termasuk
-- migrations/006_create_notifications.sql untuk endpoint notifikasi.

UPDATE users
SET role = 'admin', is_active = TRUE
WHERE email = 'admin@eventhub.test';

UPDATE users
SET role = 'panitia', is_active = TRUE
WHERE email = 'panitia@eventhub.test';

UPDATE users
SET role = 'peserta', is_active = TRUE
WHERE email = 'peserta@eventhub.test';

SELECT id, name, email, role, is_active
FROM users
WHERE email IN (
    'peserta@eventhub.test',
    'panitia@eventhub.test',
    'admin@eventhub.test'
)
ORDER BY email;
