-- ==============================================================================
-- KorpDB Schema: Migration 003 - Plataformas de Streaming (Watch Providers)
-- ==============================================================================

-- Tabela de Provedores de Streaming
CREATE TABLE IF NOT EXISTS providers (
    id INT PRIMARY KEY,
    slug VARCHAR(50) NOT NULL UNIQUE,
    name VARCHAR(100) NOT NULL,
    logo_path TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- Relação Título <-> Provedores
CREATE TABLE IF NOT EXISTS title_providers (
    title_id UUID NOT NULL REFERENCES titles(id) ON DELETE CASCADE,
    provider_id INT NOT NULL REFERENCES providers(id) ON DELETE CASCADE,
    country_code VARCHAR(2) NOT NULL DEFAULT 'BR',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    PRIMARY KEY (title_id, provider_id, country_code)
);

CREATE INDEX IF NOT EXISTS idx_title_providers_provider ON title_providers(provider_id, country_code);
CREATE INDEX IF NOT EXISTS idx_title_providers_title ON title_providers(title_id);

-- Catálogo oficial de provedores TMDb (Brasil / Global)
INSERT INTO genres (id, name) VALUES
(12, 'Aventura'), (14, 'Fantasia'), (16, 'Animação'), (18, 'Drama'),
(27, 'Terror'), (28, 'Ação'), (35, 'Comédia'), (36, 'História'),
(37, 'Faroeste'), (53, 'Suspense'), (80, 'Crime'), (878, 'Ficção científica'),
(9648, 'Mistério'), (10402, 'Música'), (10749, 'Romance'),
(10751, 'Família'), (10752, 'Guerra'), (10759, 'Action & Adventure'),
(10762, 'Kids'), (10765, 'Sci-Fi & Fantasy'), (10768, 'War & Politics')
ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name;

INSERT INTO providers (id, slug, name, logo_path) VALUES
(8, 'netflix', 'Netflix', '/pbpMk2JmcoNnQwx5JGpXngfoWtp.jpg'),
(1899, 'max', 'Max', '/fptnZJ8xDwbTuOP57C1v5479Kh.jpg'),
(119, 'prime', 'Amazon Prime Video', '/pvsGgQf4kZcK12zXk2t4t0.jpg'),
(337, 'disney', 'Disney Plus', '/7rwgQI5a5Y20YDsR16V3o.jpg'),
(531, 'paramount', 'Paramount Plus', '/fi83B1oztoS47x.jpg'),
(350, 'apple', 'Apple TV Plus', '/peURlLlr8jggOwK53fJ5wd90584.jpg'),
(307, 'globoplay', 'Globoplay', '/x9f0sRslVqg.jpg'),
(283, 'crunchyroll', 'Crunchyroll', '/8z7rC8uIDaegMo9emC3amt5x.jpg')
ON CONFLICT (id) DO UPDATE SET
    slug = EXCLUDED.slug,
    name = EXCLUDED.name,
    logo_path = EXCLUDED.logo_path;

-- Vincular títulos do seed original
INSERT INTO title_providers (title_id, provider_id, country_code)
SELECT 'a0000000-0000-0000-0000-000000000001', 1899, 'BR' -- Interestelar -> Max
WHERE EXISTS (SELECT 1 FROM titles WHERE id = 'a0000000-0000-0000-0000-000000000001')
ON CONFLICT DO NOTHING;

INSERT INTO title_providers (title_id, provider_id, country_code)
SELECT 'a0000000-0000-0000-0000-000000000001', 119, 'BR' -- Interestelar -> Prime Video
WHERE EXISTS (SELECT 1 FROM titles WHERE id = 'a0000000-0000-0000-0000-000000000001')
ON CONFLICT DO NOTHING;

INSERT INTO title_providers (title_id, provider_id, country_code)
SELECT 'b0000000-0000-0000-0000-000000000002', 8, 'BR' -- Breaking Bad -> Netflix
WHERE EXISTS (SELECT 1 FROM titles WHERE id = 'b0000000-0000-0000-0000-000000000002')
ON CONFLICT DO NOTHING;

-- Seed enriquecido: Títulos consagrados de cada plataforma para catálogo imediato
-- 1. NETFLIX
INSERT INTO titles (
    id, tmdb_id, slug, type, original_title, title, tagline, overview, original_language,
    release_date, runtime_minutes, status, poster_path, backdrop_path, vote_average, vote_count, popularity
) VALUES
('c0000000-0000-0000-0000-000000000001', 66732, 'stranger-things-66732', 'tv', 'Stranger Things', 'Stranger Things', 'Um portal se abriu.', 'Quando um jovem garoto desaparece, uma pequena cidade descobre um mistério envolvendo experimentos secretos, forças sobrenaturais aterrorizantes e uma estranha garota.', 'en', '2016-07-15', 50, 'Returning Series', '/49WJfeN0moxb9IPfGn8AIqMGskD.jpg', '/56v2KjBlU4XaOv9rVYEQypROD7P.jpg', 8.6, 17500, 240.5),
('c0000000-0000-0000-0000-000000000002', 119051, 'wandinha-119051', 'tv', 'Wednesday', 'Wandinha', 'Esperta, sarcástica e um pouco morta por dentro.', 'Uma série sobre os anos de Wandinha Addams como estudante na Escola Nunca Mais.', 'en', '2022-11-23', 45, 'Returning Series', '/9PFonQ9Zq0RdDcPtYBzTioBk395.jpg', '/iHSwvRVsRyxpX7FE7GbviaDvgGZ.jpg', 8.5, 12800, 210.0),
('c0000000-0000-0000-0000-000000000003', 93405, 'round-6-93405', 'tv', 'Squid Game', 'Round 6', '45,6 bilhões de wons é moleza.', 'Centenas de jogadores falidos aceitam um estranho convite para competir em jogos infantis por um prêmio tentador, mas os riscos são mortais.', 'ko', '2021-09-17', 55, 'Returning Series', '/6Z4lX2o6Y7JqL952Jk10K5V0o64.jpg', '/79pEZ7rRoo835J67p4jV7bW5J0.jpg', 8.4, 14200, 195.0),
('c0000000-0000-0000-0000-000000000004', 94605, 'arcane-94605', 'tv', 'Arcane', 'Arcane', 'Toda lenda tem um começo.', 'Em meio ao conflito entre as cidades-gêmeas de Piltover e Zaun, duas irmãs lutam em lados opostos de uma guerra entre tecnologias mágicas e convicções incompatíveis.', 'en', '2021-11-06', 40, 'Ended', '/fqldf2t8ztc9aiwn396nl32wcvd.jpg', '/rkB4LyZHo1NHXSTXYuhTGIIQHPL.jpg', 9.0, 19800, 280.0)
ON CONFLICT (slug) DO NOTHING;

INSERT INTO title_genres (title_id, genre_id)
SELECT id, 16 FROM titles WHERE slug = 'arcane-94605'
ON CONFLICT DO NOTHING;

INSERT INTO title_providers (title_id, provider_id, country_code)
SELECT id, 8, 'BR' FROM titles WHERE slug IN ('stranger-things-66732', 'wandinha-119051', 'round-6-93405', 'arcane-94605')
ON CONFLICT DO NOTHING;

-- 2. MAX / HBO
INSERT INTO titles (
    id, tmdb_id, slug, type, original_title, title, tagline, overview, original_language,
    release_date, runtime_minutes, status, poster_path, backdrop_path, vote_average, vote_count, popularity
) VALUES
('c0000000-0000-0000-0000-000000000005', 1399, 'game-of-thrones-1399', 'tv', 'Game of Thrones', 'Game of Thrones', 'O inverno está chegando.', 'Nove nobres famílias lutam pelo controle das terras míticas de Westeros, enquanto um antigo inimigo retorna após estar adormecido por milhares de anos.', 'en', '2011-04-17', 55, 'Ended', '/1XS1oqL89opfnbLl8WnZY1O1uJx.jpg', '/2OMB0ynKlyIenMJWI2Dy9IWT4c.jpg', 8.5, 23000, 310.0),
('c0000000-0000-0000-0000-000000000006', 100088, 'the-last-of-us-100088', 'tv', 'The Last of Us', 'The Last of Us', 'Quando estiver perdido na escuridão, procure a luz.', 'Joel e Ellie, conectados pela dureza do mundo em que vivem, são forçados a suportar circunstâncias brutais em uma jornada pela América pós-pandêmica.', 'en', '2023-01-15', 58, 'Returning Series', '/uKvVjHNqB5VmOrdxqAt2V7JMrne.jpg', '/9z25McwV5p8fI9Y6aI3VzFm09r.jpg', 8.7, 11500, 220.0),
('c0000000-0000-0000-0000-000000000007', 94997, 'a-casa-do-dragao-94997', 'tv', 'House of the Dragon', 'A Casa do Dragão', 'O fogo reinará.', 'A história da família Targaryen ambientada 200 anos antes dos eventos de Game of Thrones.', 'en', '2022-08-21', 60, 'Returning Series', '/t9Xke5724fqBYPye04YfWCTwRfk.jpg', '/etj5CuHaB2v6UvM8PuhwT3pT3z3.jpg', 8.4, 9800, 205.0)
ON CONFLICT (slug) DO NOTHING;

INSERT INTO title_providers (title_id, provider_id, country_code)
SELECT id, 1899, 'BR' FROM titles WHERE slug IN ('game-of-thrones-1399', 'the-last-of-us-100088', 'a-casa-do-dragao-94997')
ON CONFLICT DO NOTHING;

-- 3. AMAZON PRIME VIDEO
INSERT INTO titles (
    id, tmdb_id, slug, type, original_title, title, tagline, overview, original_language,
    release_date, runtime_minutes, status, poster_path, backdrop_path, vote_average, vote_count, popularity
) VALUES
('c0000000-0000-0000-0000-000000000008', 76479, 'the-boys-76479', 'tv', 'The Boys', 'The Boys', 'Nunca conheça seus heróis.', 'Um grupo de vigilantes parte para derrubar super-heróis corruptos que abusam de seus superpoderes em vez de usá-los para o bem.', 'en', '2019-07-26', 60, 'Returning Series', '/mY7SeH4Mr5ylgg0pTB8qylZkoOi.jpg', '/n6bUvigpRFqSwmPp1m2Y597ny4n.jpg', 8.5, 12000, 250.0),
('c0000000-0000-0000-0000-000000000009', 106379, 'fallout-106379', 'tv', 'Fallout', 'Fallout', 'O fim do mundo é só o começo.', 'Em um futuro pós-apocalíptico de Los Angeles, cidadãos devem viver em bunkers subterrâneos para se proteger de radiação, mutantes e bandidos.', 'en', '2024-04-10', 55, 'Returning Series', '/83wIeW8yKsr2s2f87o2BwI23YyF.jpg', '/mo0pLh67zC16Uo7d3YjWp1T063O.jpg', 8.4, 8500, 230.0)
ON CONFLICT (slug) DO NOTHING;

INSERT INTO title_providers (title_id, provider_id, country_code)
SELECT id, 119, 'BR' FROM titles WHERE slug IN ('the-boys-76479', 'fallout-106379')
ON CONFLICT DO NOTHING;

-- 4. DISNEY+
INSERT INTO titles (
    id, tmdb_id, slug, type, original_title, title, tagline, overview, original_language,
    release_date, runtime_minutes, status, poster_path, backdrop_path, vote_average, vote_count, popularity
) VALUES
('c0000000-0000-0000-0000-000000000010', 82856, 'the-mandalorian-82856', 'tv', 'The Mandalorian', 'The Mandalorian', 'Este é o caminho.', 'Após a queda do Império Galáctico, um pistoleiro solitário abre caminho através das fronteiras exteriores da galáxia.', 'en', '2019-11-12', 40, 'Returning Series', '/eU1i6eHXlzMOlEq0ku1R07Y87Ni.jpg', '/oKt4J3gCs5rRSTiLL1utU98929y.jpg', 8.5, 9900, 190.0),
('c0000000-0000-0000-0000-000000000011', 84958, 'loki-84958', 'tv', 'Loki', 'Loki', 'O tempo de Loki chegou.', 'O volátil vilão Loki retoma seu papel como o Deus da Mentira após os eventos de Vingadores: Ultimato.', 'en', '2021-06-09', 52, 'Ended', '/kEl2t3OhXc3Zb9FBh1AuYzRTgZp.jpg', '/bZGAXrTKAzURznvKiWDIrM88fn8.jpg', 8.2, 11000, 180.0)
ON CONFLICT (slug) DO NOTHING;

INSERT INTO title_providers (title_id, provider_id, country_code)
SELECT id, 337, 'BR' FROM titles WHERE slug IN ('the-mandalorian-82856', 'loki-84958')
ON CONFLICT DO NOTHING;

-- 5. CRUNCHYROLL / ANIME
INSERT INTO titles (
    id, tmdb_id, slug, type, original_title, title, tagline, overview, original_language,
    release_date, runtime_minutes, status, poster_path, backdrop_path, vote_average, vote_count, popularity
) VALUES
('c0000000-0000-0000-0000-000000000012', 85937, 'demon-slayer-85937', 'tv', 'Kimetsu no Yaiba', 'Demon Slayer: Kimetsu no Yaiba', 'A lâmina da compaixão.', 'Tanjiro Kamado parte em uma jornada para curar sua irmã amaldiçoada e vingar sua família contra os demônios.', 'ja', '2019-04-06', 24, 'Returning Series', '/wrCVHknDaBW23YGAYujY9cuCWR7.jpg', '/nTvM4mhqZlHIURHGXW5EuNW2v7t.jpg', 8.7, 8900, 215.0)
ON CONFLICT (slug) DO NOTHING;

INSERT INTO title_genres (title_id, genre_id)
SELECT id, 16 FROM titles WHERE slug = 'demon-slayer-85937'
ON CONFLICT DO NOTHING;

INSERT INTO title_providers (title_id, provider_id, country_code)
SELECT id, 283, 'BR' FROM titles WHERE slug = 'demon-slayer-85937'
ON CONFLICT DO NOTHING;

INSERT INTO title_providers (title_id, provider_id, country_code)
SELECT id, 8, 'BR' FROM titles WHERE slug = 'demon-slayer-85937'
ON CONFLICT DO NOTHING;
