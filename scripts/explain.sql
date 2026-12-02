\echo '=== 1. Unfiltered list ==='
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, author_id, title, body, created_at, updated_at
FROM articles
ORDER BY created_at DESC, id DESC
LIMIT 21;

\echo '=== 2. Author filter: large author (syndication, ~30%) ==='
EXPLAIN (ANALYZE, BUFFERS)
SELECT a.id, a.author_id, a.title, a.body, a.created_at, a.updated_at
FROM unnest(ARRAY['author-syndikasi']::text[]) AS u(uid)
CROSS JOIN LATERAL (
  SELECT id, author_id, title, body, created_at, updated_at
  FROM articles
  WHERE author_id = u.uid
  ORDER BY created_at DESC, id DESC
  LIMIT 21
) a
ORDER BY a.created_at DESC, a.id DESC
LIMIT 21;

\echo '=== 3. Author filter: long-tail author ==='
EXPLAIN (ANALYZE, BUFFERS)
SELECT a.id, a.author_id, a.title, a.body, a.created_at, a.updated_at
FROM unnest(ARRAY['author-42']::text[]) AS u(uid)
CROSS JOIN LATERAL (
  SELECT id, author_id, title, body, created_at, updated_at
  FROM articles
  WHERE author_id = u.uid
  ORDER BY created_at DESC, id DESC
  LIMIT 21
) a
ORDER BY a.created_at DESC, a.id DESC
LIMIT 21;

\echo '=== 4. Keyword query ==='
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, author_id, title, body, created_at, updated_at
FROM articles
WHERE search_vec @@ (
  websearch_to_tsquery('simple', 'central bank') ||
  websearch_to_tsquery('indonesian', 'central bank') ||
  websearch_to_tsquery('english', 'central bank'))
ORDER BY created_at DESC, id DESC
LIMIT 21;