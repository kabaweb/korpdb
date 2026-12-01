package handler

import (
	"korpdb/internal/importer"
	"korpdb/internal/model"
	"korpdb/internal/repository"
	"net/http"
	"strconv"
	"strings"
)

type TMDbHandler struct {
	repo     *repository.TitleRepository
	importer *importer.TMDbImporter
}

func NewTMDbHandler(repo *repository.TitleRepository, imp *importer.TMDbImporter) *TMDbHandler {
	return &TMDbHandler{
		repo:     repo,
		importer: imp,
	}
}

func (h *TMDbHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /3/search/movie", h.SearchMovie)
	mux.HandleFunc("GET /3/search/tv", h.SearchTV)
	mux.HandleFunc("GET /3/movie/{id}", h.GetMovie)
	mux.HandleFunc("GET /3/tv/{id}", h.GetTV)
	mux.HandleFunc("GET /3/configuration", h.GetConfiguration)
	mux.HandleFunc("GET /3/genre/movie/list", h.GetGenreMovieList)
	mux.HandleFunc("GET /3/genre/tv/list", h.GetGenreTVList)
	mux.HandleFunc("GET /3/find/{id}", h.FindByExternalID)
	mux.HandleFunc("/3/", h.ProxyFallback)
}

// SearchMovie emula /3/search/movie
func (h *TMDbHandler) SearchMovie(w http.ResponseWriter, r *http.Request) {
	query := strings.TrimSpace(r.URL.Query().Get("query"))
	year, _ := strconv.Atoi(r.URL.Query().Get("year"))

	if query == "" {
		h.proxyUpstream(w, r)
		return
	}

	// 1. Tenta buscar no catálogo local do KorpDB
	localTitles, err := h.repo.SearchTitles(r.Context(), query, string(model.MediaTypeMovie), year, 20)
	if err == nil && len(localTitles) > 0 {
		results := make([]map[string]any, 0, len(localTitles))
		for _, t := range localTitles {
			tmdbID := 0
			if t.TmdbID != nil {
				tmdbID = *t.TmdbID
			}

			genreIDs := make([]int, 0, len(t.Genres))
			for _, g := range t.Genres {
				genreIDs = append(genreIDs, g.ID)
			}

			relDate := ""
			if t.ReleaseDate != nil {
				relDate = *t.ReleaseDate
			}

			results = append(results, map[string]any{
				"id":                tmdbID,
				"title":             t.Title,
				"original_title":    t.OriginalTitle,
				"overview":          derefString(t.Overview),
				"poster_path":       derefString(t.PosterPath),
				"backdrop_path":     derefString(t.BackdropPath),
				"release_date":      relDate,
				"vote_average":      t.VoteAverage,
				"vote_count":        t.VoteCount,
				"popularity":        t.Popularity,
				"original_language": t.OriginalLanguage,
				"genre_ids":         genreIDs,
				"adult":             false,
				"video":             false,
			})
		}

		jsonResponse(w, http.StatusOK, map[string]any{
			"page":          1,
			"results":       results,
			"total_pages":   1,
			"total_results": len(results),
		})
		return
	}

	// 2. Se não encontrou localmente, busca no TMDb oficial
	h.proxyUpstream(w, r)
}

// SearchTV emula /3/search/tv
func (h *TMDbHandler) SearchTV(w http.ResponseWriter, r *http.Request) {
	query := strings.TrimSpace(r.URL.Query().Get("query"))
	year, _ := strconv.Atoi(r.URL.Query().Get("first_air_date_year"))

	if query == "" {
		h.proxyUpstream(w, r)
		return
	}

	// 1. Tenta buscar no catálogo local do KorpDB
	localTitles, err := h.repo.SearchTitles(r.Context(), query, string(model.MediaTypeTV), year, 20)
	if err == nil && len(localTitles) > 0 {
		results := make([]map[string]any, 0, len(localTitles))
		for _, t := range localTitles {
			tmdbID := 0
			if t.TmdbID != nil {
				tmdbID = *t.TmdbID
			}

			genreIDs := make([]int, 0, len(t.Genres))
			for _, g := range t.Genres {
				genreIDs = append(genreIDs, g.ID)
			}

			firstAirDate := ""
			if t.ReleaseDate != nil {
				firstAirDate = *t.ReleaseDate
			}

			results = append(results, map[string]any{
				"id":                tmdbID,
				"name":              t.Title,
				"original_name":     t.OriginalTitle,
				"overview":          derefString(t.Overview),
				"poster_path":       derefString(t.PosterPath),
				"backdrop_path":     derefString(t.BackdropPath),
				"first_air_date":    firstAirDate,
				"vote_average":      t.VoteAverage,
				"vote_count":        t.VoteCount,
				"popularity":        t.Popularity,
				"original_language": t.OriginalLanguage,
				"genre_ids":         genreIDs,
				"origin_country":    []string{strings.ToUpper(t.OriginalLanguage)},
			})
		}

		jsonResponse(w, http.StatusOK, map[string]any{
			"page":          1,
			"results":       results,
			"total_pages":   1,
			"total_results": len(results),
		})
		return
	}

	// 2. Se não encontrou localmente, busca no TMDb oficial
	h.proxyUpstream(w, r)
}

// GetMovie emula /3/movie/{id}
func (h *TMDbHandler) GetMovie(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	tmdbID, err := strconv.Atoi(idStr)
	if err != nil {
		jsonError(w, http.StatusBadRequest, "ID invalido do filme")
		return
	}

	// Obtém via cache local ou baixa sob demanda do upstream TMDb
	title, err := h.importer.EnsureMovie(r.Context(), tmdbID)
	if err == nil && title != nil && len(title.RawData) > 0 {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("X-KorpDB-Cache", "HIT")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(title.RawData)
		return
	}

	// Fallback direto upstream se não conseguir importar/obter do banco
	h.proxyUpstream(w, r)
}

// GetTV emula /3/tv/{id}
func (h *TMDbHandler) GetTV(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	tmdbID, err := strconv.Atoi(idStr)
	if err != nil {
		jsonError(w, http.StatusBadRequest, "ID invalido da serie")
		return
	}

	// Obtém via cache local ou baixa sob demanda do upstream TMDb
	title, err := h.importer.EnsureTV(r.Context(), tmdbID)
	if err == nil && title != nil && len(title.RawData) > 0 {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("X-KorpDB-Cache", "HIT")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(title.RawData)
		return
	}

	// Fallback direto upstream se não conseguir importar/obter do banco
	h.proxyUpstream(w, r)
}

// GetConfiguration emula /3/configuration
func (h *TMDbHandler) GetConfiguration(w http.ResponseWriter, r *http.Request) {
	body, code, err := h.importer.FetchRaw(r.Context(), r.URL.Path, r.URL.Query())
	if err == nil && code == http.StatusOK {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(body)
		return
	}

	// Fallback estático caso o upstream TMDb esteja offline
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{
		"images": {
			"base_url": "http://image.tmdb.org/t/p/",
			"secure_base_url": "https://image.tmdb.org/t/p/",
			"backdrop_sizes": ["w300", "w780", "w1280", "original"],
			"logo_sizes": ["w45", "w92", "w154", "w185", "w300", "w500", "original"],
			"poster_sizes": ["w92", "w154", "w185", "w342", "w500", "w780", "original"],
			"profile_sizes": ["w45", "w185", "h632", "original"],
			"still_sizes": ["w92", "w185", "w300", "original"]
		},
		"change_keys": ["adult", "air_date", "also_known_as", "alternative_titles", "biography", "birthday", "deathday", "general", "genres", "homepage", "images", "imdb_id", "name", "network", "origin_country", "overview", "parts", "place_of_birth", "plot_keywords", "production_code", "production_companies", "production_countries", "releases", "revenue", "runtime", "season", "season_number", "season_regular", "spoken_languages", "status", "tagline", "title", "translations", "tvdb_id", "tvrage_id", "type", "video", "videos"]
	}`))
}

// GetGenreMovieList emula /3/genre/movie/list
func (h *TMDbHandler) GetGenreMovieList(w http.ResponseWriter, r *http.Request) {
	h.proxyUpstream(w, r)
}

// GetGenreTVList emula /3/genre/tv/list
func (h *TMDbHandler) GetGenreTVList(w http.ResponseWriter, r *http.Request) {
	h.proxyUpstream(w, r)
}

// FindByExternalID emula /3/find/{id}
func (h *TMDbHandler) FindByExternalID(w http.ResponseWriter, r *http.Request) {
	externalID := r.PathValue("id")
	source := r.URL.Query().Get("external_source")

	// Se for busca por IMDb ID e temos localmente
	if source == "imdb_id" || strings.HasPrefix(externalID, "tt") {
		title, err := h.repo.GetByImdbID(r.Context(), externalID)
		if err == nil && title != nil {
			var movieResults []any
			var tvResults []any

			tmdbID := 0
			if title.TmdbID != nil {
				tmdbID = *title.TmdbID
			}

			if title.Type == model.MediaTypeMovie {
				movieResults = append(movieResults, map[string]any{
					"id":                tmdbID,
					"title":             title.Title,
					"original_title":    title.OriginalTitle,
					"overview":          derefString(title.Overview),
					"poster_path":       derefString(title.PosterPath),
					"backdrop_path":     derefString(title.BackdropPath),
					"release_date":      derefString(title.ReleaseDate),
					"vote_average":      title.VoteAverage,
					"vote_count":        title.VoteCount,
					"original_language": title.OriginalLanguage,
				})
			} else {
				tvResults = append(tvResults, map[string]any{
					"id":                tmdbID,
					"name":              title.Title,
					"original_name":     title.OriginalTitle,
					"overview":          derefString(title.Overview),
					"poster_path":       derefString(title.PosterPath),
					"backdrop_path":     derefString(title.BackdropPath),
					"first_air_date":    derefString(title.ReleaseDate),
					"vote_average":      title.VoteAverage,
					"vote_count":        title.VoteCount,
					"original_language": title.OriginalLanguage,
				})
			}

			jsonResponse(w, http.StatusOK, map[string]any{
				"movie_results":     movieResults,
				"person_results":    []any{},
				"tv_results":        tvResults,
				"tv_episode_results": []any{},
				"tv_season_results":  []any{},
			})
			return
		}
	}

	// Fallback upstream
	h.proxyUpstream(w, r)
}

// ProxyFallback repassa qualquer outra requisição /3/* diretamente ao TMDb upstream
func (h *TMDbHandler) ProxyFallback(w http.ResponseWriter, r *http.Request) {
	h.proxyUpstream(w, r)
}

func (h *TMDbHandler) proxyUpstream(w http.ResponseWriter, r *http.Request) {
	body, statusCode, err := h.importer.FetchRaw(r.Context(), r.URL.Path, r.URL.Query())
	if err != nil {
		jsonError(w, statusCode, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)
	_, _ = w.Write(body)
}

func derefString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
