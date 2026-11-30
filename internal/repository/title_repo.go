package repository

import (
	"context"
	"fmt"
	"korpdb/internal/model"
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
		SELECT id, slug, type, original_title, title, tagline, overview,
		       original_language, TO_CHAR(release_date, 'YYYY-MM-DD'),
		       runtime_minutes, status, poster_path, backdrop_path,
		       vote_average, vote_count, popularity, imdb_id,
		       created_at, updated_at
		FROM titles
		WHERE id::text = $1 OR slug = $1
		LIMIT 1;
	`

	var t model.Title
	var releaseDate *string

	err := r.db.QueryRow(ctx, query, idOrSlug).Scan(
		&t.ID, &t.Slug, &t.Type, &t.OriginalTitle, &t.Title, &t.Tagline, &t.Overview,
		&t.OriginalLanguage, &releaseDate, &t.RuntimeMinutes, &t.Status,
		&t.PosterPath, &t.BackdropPath, &t.VoteAverage, &t.VoteCount, &t.Popularity,
		&t.ImdbID, &t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	t.ReleaseDate = releaseDate

	// Carrega gêneros
	genresQuery := `
		SELECT g.id, g.name
		FROM genres g
		JOIN title_genres tg ON tg.genre_id = g.id
		WHERE tg.title_id = $1
		ORDER BY g.name ASC;
	`
	rows, err := r.db.Query(ctx, genresQuery, t.ID)
	if err == nil {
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
	rRows, err := r.db.Query(ctx, ratingsQuery, t.ID)
	if err == nil {
		defer rRows.Close()
		for rRows.Next() {
			var cr model.ContentRating
			if err := rRows.Scan(&cr.CountryCode, &cr.Rating, &cr.Descriptors); err == nil {
				t.ContentRatings = append(t.ContentRatings, cr)
			}
		}
	}

	return &t, nil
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

	whereSQL := strings.Join(whereClauses, " AND ")

	// Total count
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM titles WHERE %s", whereSQL)
	var total int
	if err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, err
	}

	// Consulta paginada
	query := fmt.Sprintf(`
		SELECT id, slug, type, original_title, title, tagline, overview,
		       original_language, TO_CHAR(release_date, 'YYYY-MM-DD'),
		       runtime_minutes, status, poster_path, backdrop_path,
		       vote_average, vote_count, popularity, imdb_id,
		       created_at, updated_at
		FROM titles
		WHERE %s
		ORDER BY popularity DESC, release_date DESC NULLS LAST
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
			&t.ID, &t.Slug, &t.Type, &t.OriginalTitle, &t.Title, &t.Tagline, &t.Overview,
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
			slug, type, original_title, title, tagline, overview,
			original_language, release_date, runtime_minutes, status,
			poster_path, backdrop_path, imdb_id, vote_average, vote_count, popularity
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, NULLIF($8, '')::date, $9, $10, $11, $12, $13, $14, $15, $16
		)
		ON CONFLICT (slug) DO UPDATE SET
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
			vote_average = EXCLUDED.vote_average,
			vote_count = EXCLUDED.vote_count,
			popularity = EXCLUDED.popularity,
			updated_at = NOW()
		RETURNING id::text;
	`
	err = tx.QueryRow(ctx, upsertQuery,
		input.Slug, input.Type, input.OriginalTitle, input.Title, input.Tagline, input.Overview,
		input.OriginalLanguage, input.ReleaseDate, input.RuntimeMinutes, input.Status,
		input.PosterPath, input.BackdropPath, input.ImdbID,
		input.VoteAverage, input.VoteCount, input.Popularity,
	).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("erro ao inserir/atualizar titulo: %w", err)
	}

	// Insere gêneros desconhecidos e vincula
	if len(input.Genres) > 0 {
		b := &pgx.Batch{}
		for _, g := range input.Genres {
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
