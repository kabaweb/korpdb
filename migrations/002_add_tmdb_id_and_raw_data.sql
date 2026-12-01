-- ==============================================================================
-- KorpDB Schema: Migration 002 - Suporte a Emulação TMDb v3
-- ==============================================================================

ALTER TABLE titles ADD COLUMN IF NOT EXISTS tmdb_id INT;
ALTER TABLE titles ADD COLUMN IF NOT EXISTS raw_data JSONB;

CREATE INDEX IF NOT EXISTS idx_titles_tmdb_id ON titles(tmdb_id);

-- Preenchimento retroativo a partir dos slugs gerados pelo importer
UPDATE titles
SET tmdb_id = (regexp_match(slug, '-([0-9]+)$'))[1]::INT
WHERE tmdb_id IS NULL AND slug ~ '-[0-9]+$';

-- Ajuste dos registros de seed iniciais conhecidos
UPDATE titles SET tmdb_id = 157336 WHERE slug = 'interestelar-2014' AND (tmdb_id IS NULL OR tmdb_id = 2014);
UPDATE titles SET tmdb_id = 1396 WHERE slug = 'breaking-bad' AND tmdb_id IS NULL;
