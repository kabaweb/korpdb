-- ==============================================================================
-- KorpDB Schema: TMDb / IMDb Alternative Core
-- ==============================================================================

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pg_trgm";

-- Tipos de títulos: movie (filme) ou tv (série)
CREATE TYPE media_type AS ENUM ('movie', 'tv');

-- Status de produção
CREATE TYPE media_status AS ENUM (
    'Rumored',
    'Planned',
    'In Production',
    'Post Production',
    'Released',
    'Canceled',
    'Ended',
    'Returning Series'
);

-- Tabela principal de Títulos (Filmes e Séries)
CREATE TABLE IF NOT EXISTS titles (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    slug VARCHAR(255) NOT NULL UNIQUE,
    type media_type NOT NULL,
    original_title VARCHAR(255) NOT NULL,
    title VARCHAR(255) NOT NULL,
    tagline TEXT,
    overview TEXT,
    original_language VARCHAR(10) DEFAULT 'en',
    release_date DATE,
    runtime_minutes INT DEFAULT 0,
    status media_status DEFAULT 'Released',
    poster_path TEXT,
    backdrop_path TEXT,
    vote_average NUMERIC(3, 1) DEFAULT 0.0 CHECK (vote_average >= 0.0 AND vote_average <= 10.0),
    vote_count INT DEFAULT 0,
    popularity NUMERIC(8, 2) DEFAULT 0.0,
    imdb_id VARCHAR(30),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- Gêneros
CREATE TABLE IF NOT EXISTS genres (
    id SERIAL PRIMARY KEY,
    name VARCHAR(50) NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS title_genres (
    title_id UUID REFERENCES titles(id) ON DELETE CASCADE,
    genre_id INT REFERENCES genres(id) ON DELETE CASCADE,
    PRIMARY KEY (title_id, genre_id)
);

-- Classificação Etária / Indicativa (Parental Guidance / Certifications)
-- Baseado no sistema do TMDb (country_code ISO 3166-1 + certification)
CREATE TABLE IF NOT EXISTS content_ratings (
    id SERIAL PRIMARY KEY,
    title_id UUID NOT NULL REFERENCES titles(id) ON DELETE CASCADE,
    country_code VARCHAR(2) NOT NULL, -- Ex: 'BR', 'US', 'GB', 'DE'
    rating VARCHAR(10) NOT NULL,      -- Ex: 'L', '10', '12', '14', '16', '18' (BR) ou 'G', 'PG-13', 'R' (US)
    descriptors TEXT,                 -- Ex: 'Violência, Conteúdo Sexual, Drogas Lícitas'
    created_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE (title_id, country_code)
);

-- Séries: Temporadas e Episódios
CREATE TABLE IF NOT EXISTS seasons (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    title_id UUID NOT NULL REFERENCES titles(id) ON DELETE CASCADE,
    season_number INT NOT NULL,
    name VARCHAR(255),
    overview TEXT,
    poster_path TEXT,
    air_date DATE,
    episode_count INT DEFAULT 0,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE (title_id, season_number)
);

CREATE TABLE IF NOT EXISTS episodes (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    season_id UUID NOT NULL REFERENCES seasons(id) ON DELETE CASCADE,
    episode_number INT NOT NULL,
    name VARCHAR(255) NOT NULL,
    overview TEXT,
    air_date DATE,
    runtime_minutes INT DEFAULT 0,
    vote_average NUMERIC(3, 1) DEFAULT 0.0,
    vote_count INT DEFAULT 0,
    still_path TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE (season_id, episode_number)
);

-- Pessoas (Atores, Diretores, Roteiristas)
CREATE TABLE IF NOT EXISTS people (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    imdb_id VARCHAR(30),
    name VARCHAR(255) NOT NULL,
    biography TEXT,
    birthday DATE,
    deathday DATE,
    profile_path TEXT,
    known_for_department VARCHAR(100),
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- Elenco (Cast)
CREATE TABLE IF NOT EXISTS title_cast (
    id SERIAL PRIMARY KEY,
    title_id UUID NOT NULL REFERENCES titles(id) ON DELETE CASCADE,
    person_id UUID NOT NULL REFERENCES people(id) ON DELETE CASCADE,
    character_name VARCHAR(255) NOT NULL,
    order_index INT DEFAULT 0,
    UNIQUE (title_id, person_id, character_name)
);

-- Equipe Técnica (Crew: Diretor, Produtor, Roteirista)
CREATE TABLE IF NOT EXISTS title_crew (
    id SERIAL PRIMARY KEY,
    title_id UUID NOT NULL REFERENCES titles(id) ON DELETE CASCADE,
    person_id UUID NOT NULL REFERENCES people(id) ON DELETE CASCADE,
    department VARCHAR(100) NOT NULL, -- Ex: 'Directing', 'Writing', 'Production'
    job VARCHAR(100) NOT NULL,        -- Ex: 'Director', 'Screenplay', 'Producer'
    UNIQUE (title_id, person_id, job)
);

-- ==============================================================================
-- Índices para Performance de Consulta e Busca
-- ==============================================================================
CREATE INDEX IF NOT EXISTS idx_titles_type ON titles(type);
CREATE INDEX IF NOT EXISTS idx_titles_release_date ON titles(release_date DESC);
CREATE INDEX IF NOT EXISTS idx_titles_popularity ON titles(popularity DESC);
CREATE INDEX IF NOT EXISTS idx_titles_slug ON titles(slug);
CREATE INDEX IF NOT EXISTS idx_content_ratings_country ON content_ratings(country_code, rating);

-- Busca rápida de texto (Trigram) no título
CREATE INDEX IF NOT EXISTS idx_titles_title_trgm ON titles USING gin (title gin_trgm_ops);
CREATE INDEX IF NOT EXISTS idx_titles_original_title_trgm ON titles USING gin (original_title gin_trgm_ops);

-- ==============================================================================
-- Dados de Exemplo (Seed Inicial)
-- ==============================================================================
INSERT INTO genres (id, name) VALUES
(1, 'Ação'),
(2, 'Ficção Científica'),
(3, 'Drama'),
(4, 'Crime'),
(5, 'Aventura')
ON CONFLICT (id) DO NOTHING;

-- Filme Exemplo: Interestelar
INSERT INTO titles (
    id, slug, type, original_title, title, tagline, overview, original_language,
    release_date, runtime_minutes, status, poster_path, backdrop_path,
    vote_average, vote_count, popularity, imdb_id
) VALUES (
    'a0000000-0000-0000-0000-000000000001',
    'interestelar-2014',
    'movie',
    'Interstellar',
    'Interestelar',
    'O fim da Terra não será o nosso fim.',
    'As reservas naturais da Terra estão chegando ao fim e um grupo de astronautas é enviado para verificar possíveis planetas habitáveis.',
    'en',
    '2014-11-07',
    169,
    'Released',
    '/gEU2QniE6E77NI6lCU6MxlNBvIx.jpg',
    '/xJHokMbljvjADYdit5fK5VQsXEG.jpg',
    8.4,
    35000,
    95.5,
    'tt0816692'
) ON CONFLICT (id) DO NOTHING;

-- Gêneros do Filme
INSERT INTO title_genres (title_id, genre_id) VALUES
('a0000000-0000-0000-0000-000000000001', 2),
('a0000000-0000-0000-0000-000000000001', 3)
ON CONFLICT DO NOTHING;

-- Classificação Etária do Filme
INSERT INTO content_ratings (title_id, country_code, rating, descriptors) VALUES
('a0000000-0000-0000-0000-000000000001', 'BR', '10', 'Violência leve, Tensão'),
('a0000000-0000-0000-0000-000000000001', 'US', 'PG-13', 'Some intense perilous action and brief strong language')
ON CONFLICT DO NOTHING;

-- Série Exemplo: Breaking Bad
INSERT INTO titles (
    id, slug, type, original_title, title, tagline, overview, original_language,
    release_date, runtime_minutes, status, poster_path, backdrop_path,
    vote_average, vote_count, popularity, imdb_id
) VALUES (
    'b0000000-0000-0000-0000-000000000002',
    'breaking-bad',
    'tv',
    'Breaking Bad',
    'Breaking Bad: A Química do Mal',
    'Mude a fórmula.',
    'Um professor de química do ensino médio com câncer terminal se junta a um ex-aluno para fabricar e vender metanfetamina.',
    'en',
    '2008-01-20',
    47,
    'Ended',
    '/ggFHVNu6YYI5L9pCfOacjizRGt.jpg',
    '/tsRy63Mu5cu8etL1X7ZLyf7UP1M.jpg',
    8.9,
    14000,
    110.0,
    'tt0903747'
) ON CONFLICT (id) DO NOTHING;

INSERT INTO title_genres (title_id, genre_id) VALUES
('b0000000-0000-0000-0000-000000000002', 3),
('b0000000-0000-0000-0000-000000000002', 4)
ON CONFLICT DO NOTHING;

INSERT INTO content_ratings (title_id, country_code, rating, descriptors) VALUES
('b0000000-0000-0000-0000-000000000002', 'BR', '16', 'Drogas, Violência, Conteúdo Sexual'),
('b0000000-0000-0000-0000-000000000002', 'US', 'TV-MA', 'Intense violence, drug use, explicit language')
ON CONFLICT DO NOTHING;
