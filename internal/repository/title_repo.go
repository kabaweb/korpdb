package repository

import (
	"context"
	"fmt"
	"korpdb/internal/model"
	"sort"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TitleRepository struct {
	db *pgxpool.Pool
}

func NewTitleRepository(db *pgxpool.Pool) *TitleRepository {
	return &TitleRepository{db: db}
}

// GetByID busca um título completo com gêneros e classificação indicativa
func (r *TitleRepository) GetByID(ctx context.Context, idOrSlug string) (*model.Title, error) {
	query := `
		SELECT id, slug, tmdb_id, type, original_title, title, tagline, overview,
		       original_language, TO_CHAR(release_date, 'YYYY-MM-DD'),
		       runtime_minutes, status, poster_path, backdrop_path,
		       vote_average, vote_count, popularity, imdb_id, raw_data,
		       created_at, updated_at
		FROM titles
		WHERE id::text = $1 OR slug = $1
		LIMIT 1;
	`

	var t model.Title
	var releaseDate *string

	err := r.db.QueryRow(ctx, query, idOrSlug).Scan(
		&t.ID, &t.Slug, &t.TmdbID, &t.Type, &t.OriginalTitle, &t.Title, &t.Tagline, &t.Overview,
		&t.OriginalLanguage, &releaseDate, &t.RuntimeMinutes, &t.Status,
		&t.PosterPath, &t.BackdropPath, &t.VoteAverage, &t.VoteCount, &t.Popularity,
		&t.ImdbID, &t.RawData, &t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	t.ReleaseDate = releaseDate

	r.loadRelations(ctx, &t)
	return &t, nil
}

// GetByTmdbID busca um título pelo ID numérico do TMDb
func (r *TitleRepository) GetByTmdbID(ctx context.Context, tmdbID int, mediaType ...string) (*model.Title, error) {
	query := `
		SELECT id, slug, tmdb_id, type, original_title, title, tagline, overview,
		       original_language, TO_CHAR(release_date, 'YYYY-MM-DD'),
		       runtime_minutes, status, poster_path, backdrop_path,
		       vote_average, vote_count, popularity, imdb_id, raw_data,
		       created_at, updated_at
		FROM titles
		WHERE tmdb_id = $1
	`
	args := []any{tmdbID}
	if len(mediaType) > 0 && mediaType[0] != "" {
		query += " AND type = $2"
		args = append(args, mediaType[0])
	}
	query += " LIMIT 1;"

	var t model.Title
	var releaseDate *string

	err := r.db.QueryRow(ctx, query, args...).Scan(
		&t.ID, &t.Slug, &t.TmdbID, &t.Type, &t.OriginalTitle, &t.Title, &t.Tagline, &t.Overview,
		&t.OriginalLanguage, &releaseDate, &t.RuntimeMinutes, &t.Status,
		&t.PosterPath, &t.BackdropPath, &t.VoteAverage, &t.VoteCount, &t.Popularity,
		&t.ImdbID, &t.RawData, &t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	t.ReleaseDate = releaseDate

	r.loadRelations(ctx, &t)
	return &t, nil
}

// GetByImdbID busca um título pelo código IMDb (ex: tt0816692)
func (r *TitleRepository) GetByImdbID(ctx context.Context, imdbID string) (*model.Title, error) {
	query := `
		SELECT id, slug, tmdb_id, type, original_title, title, tagline, overview,
		       original_language, TO_CHAR(release_date, 'YYYY-MM-DD'),
		       runtime_minutes, status, poster_path, backdrop_path,
		       vote_average, vote_count, popularity, imdb_id, raw_data,
		       created_at, updated_at
		FROM titles
		WHERE imdb_id = $1
		LIMIT 1;
	`
	var t model.Title
	var releaseDate *string

	err := r.db.QueryRow(ctx, query, imdbID).Scan(
		&t.ID, &t.Slug, &t.TmdbID, &t.Type, &t.OriginalTitle, &t.Title, &t.Tagline, &t.Overview,
		&t.OriginalLanguage, &releaseDate, &t.RuntimeMinutes, &t.Status,
		&t.PosterPath, &t.BackdropPath, &t.VoteAverage, &t.VoteCount, &t.Popularity,
		&t.ImdbID, &t.RawData, &t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	t.ReleaseDate = releaseDate

	r.loadRelations(ctx, &t)
	return &t, nil
}

func (r *TitleRepository) loadRelations(ctx context.Context, t *model.Title) {
	// Carrega gêneros
	genresQuery := `
		SELECT g.id, g.name
		FROM genres g
		JOIN title_genres tg ON tg.genre_id = g.id
		WHERE tg.title_id = $1
		ORDER BY g.name ASC;
	`
	if rows, err := r.db.Query(ctx, genresQuery, t.ID); err == nil {
		defer rows.Close()
		for rows.Next() {
			var g model.Genre
			if err := rows.Scan(&g.ID, &g.Name); err == nil {
				t.Genres = append(t.Genres, g)
			}
		}
	}

	// Carrega classificações etárias
	ratingsQuery := `
		SELECT country_code, rating, descriptors
		FROM content_ratings
		WHERE title_id = $1
		ORDER BY country_code ASC;
	`
	if rRows, err := r.db.Query(ctx, ratingsQuery, t.ID); err == nil {
		defer rRows.Close()
		for rRows.Next() {
			var cr model.ContentRating
			if err := rRows.Scan(&cr.CountryCode, &cr.Rating, &cr.Descriptors); err == nil {
				t.ContentRatings = append(t.ContentRatings, cr)
			}
		}
	}

	// Carrega provedores de streaming (watch providers)
	providersQuery := `
		SELECT p.id, p.slug, p.name, COALESCE(p.logo_path, '')
		FROM providers p
		JOIN title_providers tp ON tp.provider_id = p.id
		WHERE tp.title_id = $1
		ORDER BY p.id ASC;
	`
	if pRows, err := r.db.Query(ctx, providersQuery, t.ID); err == nil {
		defer pRows.Close()
		for pRows.Next() {
			var p model.Provider
			if err := pRows.Scan(&p.ID, &p.Slug, &p.Name, &p.LogoPath); err == nil {
				t.Providers = append(t.Providers, p)
			}
		}
	}
}

// List retorna lista paginada e filtrada
func (r *TitleRepository) List(ctx context.Context, params model.FilterParams) (*model.PaginatedResult, error) {
	if params.Page < 1 {
		params.Page = 1
	}
	if params.Limit < 1 || params.Limit > 100 {
		params.Limit = 20
	}
	offset := (params.Page - 1) * params.Limit

	whereClauses := []string{"1=1"}
	args := []any{}
	argIdx := 1

	if params.Type != "" {
		whereClauses = append(whereClauses, fmt.Sprintf("type = $%d", argIdx))
		args = append(args, params.Type)
		argIdx++
	}

	if params.Search != "" {
		whereClauses = append(whereClauses, fmt.Sprintf("(title ILIKE $%d OR original_title ILIKE $%d)", argIdx, argIdx))
		args = append(args, "%"+params.Search+"%")
		argIdx++
	}

	if params.Provider != "" {
		if pid, err := strconv.Atoi(params.Provider); err == nil {
			whereClauses = append(whereClauses, fmt.Sprintf("id IN (SELECT title_id FROM title_providers WHERE provider_id = $%d)", argIdx))
			args = append(args, pid)
		} else {
			whereClauses = append(whereClauses, fmt.Sprintf("id IN (SELECT tp.title_id FROM title_providers tp JOIN providers p ON tp.provider_id = p.id WHERE p.slug = $%d OR p.name ILIKE $%d)", argIdx, argIdx))
			args = append(args, strings.ToLower(params.Provider))
		}
		argIdx++
	}

	if params.WithPoster {
		whereClauses = append(whereClauses, "(poster_path IS NOT NULL AND poster_path != '')")
	}

	whereSQL := strings.Join(whereClauses, " AND ")

	// Total count
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM titles WHERE %s", whereSQL)
	var total int
	if err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, err
	}

	// Consulta paginada (prioriza títulos com poster no topo)
	query := fmt.Sprintf(`
		SELECT id, slug, tmdb_id, type, original_title, title, tagline, overview,
		       original_language, TO_CHAR(release_date, 'YYYY-MM-DD'),
		       runtime_minutes, status, poster_path, backdrop_path,
		       vote_average, vote_count, popularity, imdb_id,
		       created_at, updated_at
		FROM titles
		WHERE %s
		ORDER BY (CASE WHEN poster_path IS NOT NULL AND poster_path != '' THEN 1 ELSE 0 END) DESC, popularity DESC, release_date DESC NULLS LAST
		LIMIT $%d OFFSET $%d;
	`, whereSQL, argIdx, argIdx+1)

	args = append(args, params.Limit, offset)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []model.Title
	for rows.Next() {
		var t model.Title
		var releaseDate *string
		if err := rows.Scan(
			&t.ID, &t.Slug, &t.TmdbID, &t.Type, &t.OriginalTitle, &t.Title, &t.Tagline, &t.Overview,
			&t.OriginalLanguage, &releaseDate, &t.RuntimeMinutes, &t.Status,
			&t.PosterPath, &t.BackdropPath, &t.VoteAverage, &t.VoteCount, &t.Popularity,
			&t.ImdbID, &t.CreatedAt, &t.UpdatedAt,
		); err == nil {
			t.ReleaseDate = releaseDate
			results = append(results, t)
		}
	}

	totalPages := (total + params.Limit - 1) / params.Limit
	if totalPages == 0 {
		totalPages = 1
	}

	if len(results) > 0 {
		ids := make([]string, len(results))
		for i, res := range results {
			ids[i] = res.ID
		}
		pQuery := `
			SELECT tp.title_id, p.id, p.slug, p.name, COALESCE(p.logo_path, '')
			FROM providers p
			JOIN title_providers tp ON tp.provider_id = p.id
			WHERE tp.title_id = ANY($1)
			ORDER BY p.id ASC;
		`
		if pRows, err := r.db.Query(ctx, pQuery, ids); err == nil {
			defer pRows.Close()
			provMap := make(map[string][]model.Provider)
			for pRows.Next() {
				var tid string
				var p model.Provider
				if err := pRows.Scan(&tid, &p.ID, &p.Slug, &p.Name, &p.LogoPath); err == nil {
					provMap[tid] = append(provMap[tid], p)
				}
			}
			for i := range results {
				results[i].Providers = provMap[results[i].ID]
			}
		}
	}

	return &model.PaginatedResult{
		Page:         params.Page,
		TotalPages:   totalPages,
		TotalResults: total,
		Results:      results,
	}, nil
}

// Create insere ou atualiza um título com gêneros e classificações em transação (Upsert)
func (r *TitleRepository) Create(ctx context.Context, input model.CreateTitleInput) (string, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)

	var id string
	upsertQuery := `
		INSERT INTO titles (
			slug, tmdb_id, type, original_title, title, tagline, overview,
			original_language, release_date, runtime_minutes, status,
			poster_path, backdrop_path, imdb_id, raw_data, vote_average, vote_count, popularity
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7,
			$8, NULLIF($9, '')::date, $10, $11,
			$12, $13, $14, $15, $16, $17, $18
		)
		ON CONFLICT (slug) DO UPDATE SET
			tmdb_id = COALESCE(EXCLUDED.tmdb_id, titles.tmdb_id),
			title = EXCLUDED.title,
			original_title = EXCLUDED.original_title,
			tagline = EXCLUDED.tagline,
			overview = EXCLUDED.overview,
			release_date = EXCLUDED.release_date,
			runtime_minutes = EXCLUDED.runtime_minutes,
			status = EXCLUDED.status,
			poster_path = EXCLUDED.poster_path,
			backdrop_path = EXCLUDED.backdrop_path,
			imdb_id = COALESCE(EXCLUDED.imdb_id, titles.imdb_id),
			raw_data = COALESCE(EXCLUDED.raw_data, titles.raw_data),
			vote_average = EXCLUDED.vote_average,
			vote_count = EXCLUDED.vote_count,
			popularity = EXCLUDED.popularity,
			updated_at = NOW()
		RETURNING id::text;
	`
	err = tx.QueryRow(ctx, upsertQuery,
		input.Slug, input.TmdbID, input.Type, input.OriginalTitle, input.Title, input.Tagline, input.Overview,
		input.OriginalLanguage, input.ReleaseDate, input.RuntimeMinutes, input.Status,
		input.PosterPath, input.BackdropPath, input.ImdbID, input.RawData,
		input.VoteAverage, input.VoteCount, input.Popularity,
	).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("erro ao inserir/atualizar titulo: %w", err)
	}

	// Insere gêneros desconhecidos e vincula
	if len(input.Genres) > 0 {
		genres := append([]model.Genre(nil), input.Genres...)
		// Ordena os locks por ID para reduzir deadlocks entre criações concorrentes.
		sort.SliceStable(genres, func(i, j int) bool { return genres[i].ID < genres[j].ID })
		b := &pgx.Batch{}
		for _, g := range genres {
			b.Queue(`INSERT INTO genres (id, name) VALUES ($1, $2) ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name`, g.ID, g.Name)
			b.Queue(`INSERT INTO title_genres (title_id, genre_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, id, g.ID)
		}
		br := tx.SendBatch(ctx, b)
		if err := br.Close(); err != nil {
			return "", fmt.Errorf("erro ao vincular generos: %w", err)
		}
	}

	// Vincula classificações indicativas
	if len(input.Ratings) > 0 {
		b := &pgx.Batch{}
		for _, rat := range input.Ratings {
			b.Queue(`
				INSERT INTO content_ratings (title_id, country_code, rating, descriptors)
				VALUES ($1, $2, $3, $4)
				ON CONFLICT (title_id, country_code) DO UPDATE
				SET rating = EXCLUDED.rating, descriptors = EXCLUDED.descriptors
			`, id, rat.CountryCode, rat.Rating, rat.Descriptors)
		}
		br := tx.SendBatch(ctx, b)
		if err := br.Close(); err != nil {
			return "", fmt.Errorf("erro ao vincular classificacoes: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return "", err
	}

	return id, nil
}

// UpdateRawData atualiza o JSON bruto armazenado para um título
func (r *TitleRepository) UpdateRawData(ctx context.Context, id string, rawData []byte) error {
	_, err := r.db.Exec(ctx, `UPDATE titles SET raw_data = $1, updated_at = NOW() WHERE id::text = $2`, rawData, id)
	return err
}

// UpdateRawDataByTmdbID atualiza o JSON bruto e dados do TMDb
func (r *TitleRepository) UpdateRawDataByTmdbID(ctx context.Context, tmdbID int, mediaType string, rawData []byte) error {
	query := `UPDATE titles SET raw_data = $1, updated_at = NOW() WHERE tmdb_id = $2`
	args := []any{rawData, tmdbID}
	if mediaType != "" {
		query += ` AND type = $3`
		args = append(args, mediaType)
	}
	_, err := r.db.Exec(ctx, query, args...)
	return err
}

// BatchUpsertDumpTitles insere ou atualiza um lote de títulos oriundos dos dumps diários do TMDb
func (r *TitleRepository) BatchUpsertDumpTitles(ctx context.Context, titles []model.DumpTitle) (int, error) {
	if len(titles) == 0 {
		return 0, nil
	}

	b := &pgx.Batch{}
	query := `
		INSERT INTO titles (
			slug, tmdb_id, type, original_title, title, original_language, status, popularity
		) VALUES (
			$1, $2, $3, $4, $5, 'en', 'Released', $6
		)
		ON CONFLICT (slug) DO UPDATE SET
			tmdb_id = COALESCE(titles.tmdb_id, EXCLUDED.tmdb_id),
			popularity = EXCLUDED.popularity,
			updated_at = NOW();
	`

	for _, t := range titles {
		b.Queue(query, t.Slug, t.TmdbID, string(t.Type), t.OriginalTitle, t.Title, t.Popularity)
	}

	br := r.db.SendBatch(ctx, b)
	defer br.Close()

	count := 0
	for i := 0; i < len(titles); i++ {
		_, err := br.Exec()
		if err != nil {
			return count, fmt.Errorf("erro no batch dump posicao %d: %w", i, err)
		}
		count++
	}

	return count, nil
}

// SearchTitles busca títulos por texto com pontuação por similaridade/trigram e filtro opcional por ano e tipo
func (r *TitleRepository) SearchTitles(ctx context.Context, queryStr string, mediaType string, year int, limit int) ([]model.Title, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}

	whereClauses := []string{"1=1"}
	args := []any{}
	argIdx := 1

	if mediaType != "" {
		whereClauses = append(whereClauses, fmt.Sprintf("type = $%d", argIdx))
		args = append(args, mediaType)
		argIdx++
	}

	if year > 0 {
		whereClauses = append(whereClauses, fmt.Sprintf("EXTRACT(YEAR FROM release_date) = $%d", argIdx))
		args = append(args, year)
		argIdx++
	}

	if queryStr != "" {
		whereClauses = append(whereClauses, fmt.Sprintf("(title ILIKE $%d OR original_title ILIKE $%d OR slug ILIKE $%d)", argIdx, argIdx, argIdx))
		args = append(args, "%"+queryStr+"%")
		argIdx++
	}

	whereSQL := strings.Join(whereClauses, " AND ")
	query := fmt.Sprintf(`
		SELECT id, slug, tmdb_id, type, original_title, title, tagline, overview,
		       original_language, TO_CHAR(release_date, 'YYYY-MM-DD'),
		       runtime_minutes, status, poster_path, backdrop_path,
		       vote_average, vote_count, popularity, imdb_id, raw_data,
		       created_at, updated_at
		FROM titles
		WHERE %s
		ORDER BY popularity DESC, release_date DESC NULLS LAST
		LIMIT $%d;
	`, whereSQL, argIdx)
	args = append(args, limit)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []model.Title
	for rows.Next() {
		var t model.Title
		var releaseDate *string
		if err := rows.Scan(
			&t.ID, &t.Slug, &t.TmdbID, &t.Type, &t.OriginalTitle, &t.Title, &t.Tagline, &t.Overview,
			&t.OriginalLanguage, &releaseDate, &t.RuntimeMinutes, &t.Status,
			&t.PosterPath, &t.BackdropPath, &t.VoteAverage, &t.VoteCount, &t.Popularity,
			&t.ImdbID, &t.RawData, &t.CreatedAt, &t.UpdatedAt,
		); err == nil {
			t.ReleaseDate = releaseDate
			results = append(results, t)
		}
	}

	return results, nil
}

// ListGenres lista todos os gêneros disponíveis
func (r *TitleRepository) ListGenres(ctx context.Context) ([]model.Genre, error) {
	rows, err := r.db.Query(ctx, "SELECT id, name FROM genres ORDER BY id ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var genres []model.Genre
	for rows.Next() {
		var g model.Genre
		if err := rows.Scan(&g.ID, &g.Name); err == nil {
			genres = append(genres, g)
		}
	}
	return genres, nil
}

// Count retorna a quantidade total de títulos cadastrados
func (r *TitleRepository) Count(ctx context.Context) (int, error) {
	var count int
	err := r.db.QueryRow(ctx, "SELECT COUNT(*) FROM titles;").Scan(&count)
	return count, err
}

// GetStats retorna agregações e contagens de filmes, séries, animações, animes e doramas
func (r *TitleRepository) GetStats(ctx context.Context) (model.CatalogStats, error) {
	var s model.CatalogStats
	query := `
		WITH anim_titles AS (
			SELECT DISTINCT tg.title_id
			FROM title_genres tg
			JOIN genres g ON g.id = tg.genre_id
			WHERE g.id = 16 OR g.name ILIKE '%anim%'
		)
		SELECT
			COUNT(*),
			COUNT(*) FILTER (WHERE t.type = 'movie'),
			COUNT(*) FILTER (WHERE t.type = 'tv'),
			COUNT(*) FILTER (WHERE a.title_id IS NOT NULL),
			COUNT(*) FILTER (WHERE a.title_id IS NOT NULL AND t.original_language = 'ja'),
			COUNT(*) FILTER (WHERE t.type = 'tv' AND t.original_language = 'ko')
		FROM titles t
		LEFT JOIN anim_titles a ON a.title_id = t.id;
	`
	err := r.db.QueryRow(ctx, query).Scan(
		&s.Total,
		&s.Movies,
		&s.TVShows,
		&s.Animation,
		&s.Anime,
		&s.Dorama,
	)
	return s, err
}

// LinkProviderByTmdbID vincula um título a um provedor usando tmdb_id e mediaType
func (r *TitleRepository) LinkProviderByTmdbID(ctx context.Context, tmdbID int, mediaType string, providerID int, countryCode string) error {
	if countryCode == "" {
		countryCode = "BR"
	}
	query := `
		INSERT INTO title_providers (title_id, provider_id, country_code)
		SELECT id, $1, $2 FROM titles WHERE tmdb_id = $3 AND type = $4
		ON CONFLICT DO NOTHING;
	`
	_, err := r.db.Exec(ctx, query, providerID, countryCode, tmdbID, mediaType)
	return err
}

// LinkProvider vincula um título a um provedor usando UUID
func (r *TitleRepository) LinkProvider(ctx context.Context, titleID string, providerID int, countryCode string) error {
	if countryCode == "" {
		countryCode = "BR"
	}
	query := `
		INSERT INTO title_providers (title_id, provider_id, country_code)
		VALUES ($1, $2, $3)
		ON CONFLICT DO NOTHING;
	`
	_, err := r.db.Exec(ctx, query, titleID, providerID, countryCode)
	return err
}

// ListProviders lista todas as plataformas de streaming cadastradas
func (r *TitleRepository) ListProviders(ctx context.Context) ([]model.Provider, error) {
	query := `SELECT id, slug, name, COALESCE(logo_path, '') FROM providers ORDER BY id ASC;`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var provs []model.Provider
	for rows.Next() {
		var p model.Provider
		if err := rows.Scan(&p.ID, &p.Slug, &p.Name, &p.LogoPath); err == nil {
			provs = append(provs, p)
		}
	}
	return provs, nil
}
