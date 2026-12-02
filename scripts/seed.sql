BEGIN;

-- Bersihkan data seed lama supaya skrip ini aman dijalankan ulang
DELETE FROM articles WHERE author_id LIKE 'author-%';
DELETE FROM authors  WHERE id LIKE 'author-%';
-- Satu akun syndication (pemilik ~30% artikel)
INSERT INTO authors (id, name) VALUES ('author-syndikasi', 'Syndikasi Berita Nasional');

-- 10.000 author long-tail. Nama dipakai ulang sehingga ada id berbeda dengan nama sama.
INSERT INTO authors (id, name)
SELECT 'author-' || i, 'Penulis ' || (i % 8000)
FROM generate_series(1, 10000) AS i;

-- Tiga author dengan nama identik
INSERT INTO authors (id, name) VALUES
  ('author-budi-1', 'Budi Santoso'),
  ('author-budi-2', 'Budi Santoso'),
  ('author-budi-3', 'Budi Santoso');

-- 1.000.000 artikel, teks Indonesia dan Inggris bercampur
WITH src AS (
  SELECT ARRAY[
    'Harga bahan pokok naik menjelang akhir tahun di pasar tradisional',
    'Pemerintah daerah membangun jalan baru di sekitar Danau Toba',
    'Para petani kopi di Samosir mulai panen lebih awal tahun ini',
    'Mahasiswa mengembangkan aplikasi untuk membantu UMKM mencatat penjualan',
    'Cuaca ekstrem diperkirakan berlanjut selama beberapa hari ke depan',
    'Pertandingan malam ini berakhir dengan skor imbang dan penuh drama',
    'The central bank kept interest rates unchanged amid slowing inflation',
    'Engineers released a new database engine focused on read heavy workloads',
    'Tourism around Lake Toba recovers as more flights are added this season',
    'A local startup raised funding to expand its payment platform in Indonesia',
    'Researchers found that full text search scales well with proper indexing',
    'The team shipped the update after weeks of testing and performance tuning'
  ] AS s
)
INSERT INTO articles (id, author_id, title, body, created_at, updated_at)
SELECT
  gen_random_uuid()::text,
  CASE WHEN random() < 0.30 THEN 'author-syndikasi'
       ELSE 'author-' || (1 + floor(random() * 10000))::int END,
  src.s[1 + floor(random() * 12)::int] || ' #' || g.i,
  src.s[1 + floor(random() * 12)::int] || '. ' ||
  src.s[1 + floor(random() * 12)::int] || '. ' ||
  src.s[1 + floor(random() * 12)::int] || '.',
  g.ts,
  g.ts
FROM (
  SELECT i, now() - random() * interval '365 days' AS ts
  FROM generate_series(1, 1000000) AS i
) g
CROSS JOIN src;

COMMIT;
ANALYZE authors;
ANALYZE articles;