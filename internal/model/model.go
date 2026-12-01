package model

import (
	"encoding/json"
	"time"
)

type MediaType string

const (
	MediaTypeMovie MediaType = "movie"
	MediaTypeTV    MediaType = "tv"
)

// Title representa um filme ou série no catálogo
type Title struct {
	ID               string          `json:"id"`
	Slug             string          `json:"slug"`
	TmdbID           *int            `json:"tmdb_id,omitempty"`
	Type             MediaType       `json:"type"`
	OriginalTitle    string          `json:"original_title"`
	Title            string          `json:"title"`
	Tagline          *string         `json:"tagline,omitempty"`
	Overview         *string         `json:"overview,omitempty"`
	OriginalLanguage string          `json:"original_language"`
	ReleaseDate      *string         `json:"release_date,omitempty"`
	RuntimeMinutes   int             `json:"runtime_minutes"`
	Status           string          `json:"status"`
	PosterPath       *string         `json:"poster_path,omitempty"`
	BackdropPath     *string         `json:"backdrop_path,omitempty"`
	VoteAverage      float64         `json:"vote_average"`
	VoteCount        int             `json:"vote_count"`
	Popularity       float64         `json:"popularity"`
	ImdbID           *string         `json:"imdb_id,omitempty"`
	RawData          json.RawMessage `json:"raw_data,omitempty"`
	Genres           []Genre         `json:"genres,omitempty"`
	ContentRatings   []ContentRating `json:"content_ratings,omitempty"`
	Providers        []Provider      `json:"providers,omitempty"`
	CreatedAt        time.Time       `json:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at"`
}

type Genre struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// ContentRating detalha a classificação indicativa por país
type ContentRating struct {
	CountryCode string  `json:"country_code"` // Ex: "BR", "US"
	Rating      string  `json:"rating"`       // Ex: "16", "PG-13"
	Descriptors *string `json:"descriptors,omitempty"`
}

// CreateTitleInput payload de criação ou importação de título
type CreateTitleInput struct {
	Slug             string          `json:"slug"`
	TmdbID           *int            `json:"tmdb_id"`
	Type             MediaType       `json:"type"`
	OriginalTitle    string          `json:"original_title"`
	Title            string          `json:"title"`
	Tagline          *string         `json:"tagline"`
	Overview         *string         `json:"overview"`
	OriginalLanguage string          `json:"original_language"`
	ReleaseDate      *string         `json:"release_date"`
	RuntimeMinutes   int             `json:"runtime_minutes"`
	Status           string          `json:"status"`
	PosterPath       *string         `json:"poster_path"`
	BackdropPath     *string         `json:"backdrop_path"`
	VoteAverage      float64         `json:"vote_average"`
	VoteCount        int             `json:"vote_count"`
	Popularity       float64         `json:"popularity"`
	ImdbID           *string         `json:"imdb_id"`
	RawData          json.RawMessage `json:"raw_data"`
	Genres           []Genre         `json:"genres"`
	Ratings          []ContentRating `json:"ratings"`
	Providers        []Provider      `json:"providers,omitempty"`
}

// Provider dados de plataforma de streaming
type Provider struct {
	ID       int    `json:"id"`
	Slug     string `json:"slug"`
	Name     string `json:"name"`
	LogoPath string `json:"logo_path,omitempty"`
}

// FilterParams parâmetros de consulta e paginação
type FilterParams struct {
	Page       int
	Limit      int
	Type       string
	Search     string
	Country    string
	Provider   string
	WithPoster bool
}

// PaginatedResult resposta paginada padrão TMDb
type PaginatedResult struct {
	Page         int     `json:"page"`
	TotalPages   int     `json:"total_pages"`
	TotalResults int     `json:"total_results"`
	Results      []Title `json:"results"`
}

// DumpTitle registro condensado extraído de dumps diários do TMDb
type DumpTitle struct {
	Slug          string    `json:"slug"`
	TmdbID        int       `json:"tmdb_id"`
	Type          MediaType `json:"type"`
	OriginalTitle string    `json:"original_title"`
	Title         string    `json:"title"`
	Popularity    float64   `json:"popularity"`
}

// DumpResult estatísticas do processamento de dump diário
type DumpResult struct {
	Status        string         `json:"status"`
	MediaType     string         `json:"media_type"`
	Date          string         `json:"date"`
	ProcessedRows int            `json:"processed_rows"`
	ImportedRows  int            `json:"imported_rows"`
	Duration      string         `json:"duration"`
	Details       map[string]any `json:"details,omitempty"`
}

// CatalogStats agrega contagens de títulos por formato e categoria no catálogo
type CatalogStats struct {
	Total     int `json:"total"`
	Movies    int `json:"movies"`
	TVShows   int `json:"tv_shows"`
	Animation int `json:"animation"`
	Anime     int `json:"anime"`
	Dorama    int `json:"dorama"`
}
