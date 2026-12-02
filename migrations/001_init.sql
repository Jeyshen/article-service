CREATE TABLE authors (
  id   text PRIMARY KEY,
  name text NOT NULL
);
CREATE INDEX authors_name_idx ON authors (name);

CREATE TABLE articles (
  id         text PRIMARY KEY,
  author_id  text NOT NULL REFERENCES authors(id),
  title      text NOT NULL,
  body       text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  search_vec tsvector GENERATED ALWAYS AS (
    to_tsvector('simple',     coalesce(title,'') || ' ' || coalesce(body,'')) ||
    to_tsvector('indonesian', coalesce(title,'') || ' ' || coalesce(body,'')) ||
    to_tsvector('english',    coalesce(title,'') || ' ' || coalesce(body,''))
  ) STORED
);

CREATE INDEX articles_created_idx        ON articles (created_at DESC, id DESC);
CREATE INDEX articles_author_created_idx ON articles (author_id, created_at DESC, id DESC);
CREATE INDEX articles_search_gin         ON articles USING GIN (search_vec);