package handler

import (
	"encoding/json"
	"korpdb/internal/importer"
	"korpdb/internal/model"
	"korpdb/internal/repository"
	"net/http"
	"strconv"
)

type TitleHandler struct {
	repo     *repository.TitleRepository
	importer *importer.TMDbImporter
}

func NewTitleHandler(repo *repository.TitleRepository, importer *importer.TMDbImporter) *TitleHandler {
	return &TitleHandler{repo: repo, importer: importer}
}

func (h *TitleHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /health", h.HealthCheck)
	mux.HandleFunc("GET /api/v1/stats", h.GetStats)
	mux.HandleFunc("GET /api/v1/genres", h.ListGenres)
	mux.HandleFunc("GET /api/v1/providers", h.ListProviders)
	mux.HandleFunc("GET /api/v1/titles", h.ListTitles)
	mux.HandleFunc("GET /api/v1/movies", h.ListMovies)
	mux.HandleFunc("GET /api/v1/tv", h.ListTV)
	mux.HandleFunc("GET /api/v1/titles/{id}", h.GetTitle)
	mux.HandleFunc("GET /api/v1/titles/{id}/ratings", h.GetTitleRatings)
	mux.HandleFunc("POST /api/v1/titles", h.CreateTitle)

	// Rotas legadas de importação
	mux.HandleFunc("POST /api/v1/import/tmdb/movie/{id}", h.ImportTMDbMovie)
	mux.HandleFunc("POST /api/v1/import/tmdb/tv/{id}", h.ImportTMDbTV)
	mux.HandleFunc("POST /api/v1/import/tmdb/batch", h.ImportTMDbBatch)
	mux.HandleFunc("POST /api/v1/import/omdb/{imdb_id}", h.ImportOMDb)

	// Rotas unificadas de Provedores (TMDb, OMDb e IMDb)
	mux.HandleFunc("POST /api/v1/providers/tmdb/movie/{id}", h.ImportTMDbMovie)
	mux.HandleFunc("POST /api/v1/providers/tmdb/tv/{id}", h.ImportTMDbTV)
	mux.HandleFunc("POST /api/v1/providers/tmdb/batch", h.ImportTMDbBatch)
	mux.HandleFunc("POST /api/v1/providers/tmdb/discover", h.DiscoverTMDb)
	mux.HandleFunc("POST /api/v1/providers/tmdb/dump", h.ImportTMDbDump)
	mux.HandleFunc("POST /api/v1/providers/tmdb/sync", h.SyncTMDbNew)
	mux.HandleFunc("POST /api/v1/sync", h.SyncTMDbNew)
	mux.HandleFunc("POST /api/v1/providers/omdb/{imdb_id}", h.ImportOMDb)
	mux.HandleFunc("POST /api/v1/providers/imdb/{imdb_id}", h.ImportOMDb)

	// Rotas da interface web interativa
	h.RegisterWebRoutes(mux)
}

func (h *TitleHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	jsonResponse(w, http.StatusOK, map[string]string{"status": "ok", "service": "korpdb-api"})
}

func (h *TitleHandler) GetStats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.repo.GetStats(r.Context())
	if err != nil {
		jsonError(w, http.StatusInternalServerError, "erro ao consultar estatisticas do catalogo: "+err.Error())
		return
	}
	jsonResponse(w, http.StatusOK, stats)
}

func (h *TitleHandler) ListGenres(w http.ResponseWriter, r *http.Request) {
	genres, err := h.repo.ListGenres(r.Context())
	if err != nil {
		jsonError(w, http.StatusInternalServerError, "erro ao listar generos")
		return
	}
	jsonResponse(w, http.StatusOK, genres)
}

func (h *TitleHandler) ListProviders(w http.ResponseWriter, r *http.Request) {
	providers, err := h.repo.ListProviders(r.Context())
	if err != nil {
		jsonError(w, http.StatusInternalServerError, "erro ao listar provedores: "+err.Error())
		return
	}
	jsonResponse(w, http.StatusOK, providers)
}

func (h *TitleHandler) ListTitles(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	limit, _ := strconv.Atoi(q.Get("limit"))

	search := q.Get("search")
	if search == "" {
		search = q.Get("q")
	}

	provider := q.Get("provider")
	if provider == "" {
		provider = q.Get("watch_provider")
	}

	params := model.FilterParams{
		Page:       page,
		Limit:      limit,
		Type:       q.Get("type"),
		Search:     search,
		Country:    q.Get("country"),
		Provider:   provider,
		WithPoster: q.Get("with_poster") == "true" || q.Get("has_poster") == "true",
	}

	res, err := h.repo.List(r.Context(), params)
	if err != nil {
		jsonError(w, http.StatusInternalServerError, "erro ao consultar titulos: "+err.Error())
		return
	}

	jsonResponse(w, http.StatusOK, res)
}

func (h *TitleHandler) ListMovies(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	limit, _ := strconv.Atoi(q.Get("limit"))

	provider := q.Get("provider")
	if provider == "" {
		provider = q.Get("watch_provider")
	}

	params := model.FilterParams{
		Page:       page,
		Limit:      limit,
		Type:       string(model.MediaTypeMovie),
		Search:     q.Get("search"),
		Provider:   provider,
		WithPoster: q.Get("with_poster") == "true" || q.Get("has_poster") == "true",
	}

	res, err := h.repo.List(r.Context(), params)
	if err != nil {
		jsonError(w, http.StatusInternalServerError, err.Error())
		return
	}
	jsonResponse(w, http.StatusOK, res)
}

func (h *TitleHandler) ListTV(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	limit, _ := strconv.Atoi(q.Get("limit"))

	provider := q.Get("provider")
	if provider == "" {
		provider = q.Get("watch_provider")
	}

	params := model.FilterParams{
		Page:       page,
		Limit:      limit,
		Type:       string(model.MediaTypeTV),
		Search:     q.Get("search"),
		Provider:   provider,
		WithPoster: q.Get("with_poster") == "true" || q.Get("has_poster") == "true",
	}

	res, err := h.repo.List(r.Context(), params)
	if err != nil {
		jsonError(w, http.StatusInternalServerError, err.Error())
		return
	}
	jsonResponse(w, http.StatusOK, res)
}

func (h *TitleHandler) GetTitle(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		jsonError(w, http.StatusBadRequest, "parametro id obrigatorio")
		return
	}

	title, err := h.repo.GetByID(r.Context(), id)
	if err != nil {
		jsonError(w, http.StatusNotFound, "titulo nao encontrado")
		return
	}

	jsonResponse(w, http.StatusOK, title)
}

func (h *TitleHandler) GetTitleRatings(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	title, err := h.repo.GetByID(r.Context(), id)
	if err != nil {
		jsonError(w, http.StatusNotFound, "titulo nao encontrado")
		return
	}

	jsonResponse(w, http.StatusOK, map[string]any{
		"id":      title.ID,
		"title":   title.Title,
		"ratings": title.ContentRatings,
	})
}

func (h *TitleHandler) CreateTitle(w http.ResponseWriter, r *http.Request) {
	var input model.CreateTitleInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		jsonError(w, http.StatusBadRequest, "corpo json invalido: "+err.Error())
		return
	}

	if input.Title == "" || input.OriginalTitle == "" || input.Slug == "" {
		jsonError(w, http.StatusBadRequest, "slug, title e original_title sao obrigatorios")
		return
	}

	if input.Type == "" {
		input.Type = model.MediaTypeMovie
	}

	id, err := h.repo.Create(r.Context(), input)
	if err != nil {
		jsonError(w, http.StatusInternalServerError, "falha ao cadastrar: "+err.Error())
		return
	}

	jsonResponse(w, http.StatusCreated, map[string]any{
		"message": "titulo criado com sucesso",
		"id":      id,
	})
}

func (h *TitleHandler) ImportTMDbMovie(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	tmdbID, err := strconv.Atoi(idStr)
	if err != nil || tmdbID <= 0 {
		jsonError(w, http.StatusBadRequest, "id do tmdb invalido")
		return
	}

	id, err := h.importer.ImportMovie(r.Context(), tmdbID)
	if err != nil {
		jsonError(w, http.StatusInternalServerError, "falha ao importar filme do TMDb: "+err.Error())
		return
	}

	jsonResponse(w, http.StatusCreated, map[string]any{
		"message": "filme importado com sucesso do TMDb",
		"id":      id,
		"tmdb_id": tmdbID,
	})
}

func (h *TitleHandler) ImportTMDbTV(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	tmdbID, err := strconv.Atoi(idStr)
	if err != nil || tmdbID <= 0 {
		jsonError(w, http.StatusBadRequest, "id do tmdb invalido")
		return
	}

	id, err := h.importer.ImportTV(r.Context(), tmdbID)
	if err != nil {
		jsonError(w, http.StatusInternalServerError, "falha ao importar serie do TMDb: "+err.Error())
		return
	}

	jsonResponse(w, http.StatusCreated, map[string]any{
		"message": "serie importada com sucesso do TMDb",
		"id":      id,
		"tmdb_id": tmdbID,
	})
}

func (h *TitleHandler) ImportTMDbBatch(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	mediaType := q.Get("type")
	if mediaType == "" {
		mediaType = "movie"
	}
	category := q.Get("category")
	if category == "" {
		category = "popular"
	}
	pages, _ := strconv.Atoi(q.Get("pages"))
	if pages <= 0 {
		pages = 1
	}

	result, err := h.importer.ImportBatch(r.Context(), mediaType, category, pages)
	if err != nil {
		jsonError(w, http.StatusInternalServerError, "falha no dump em lote do TMDb: "+err.Error())
		return
	}

	jsonResponse(w, http.StatusOK, result)
}

func (h *TitleHandler) DiscoverTMDb(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	mediaType := q.Get("type")
	if mediaType == "" {
		mediaType = "tv"
	}

	pages, _ := strconv.Atoi(q.Get("pages"))
	if pages <= 0 {
		pages = 1
	}

	options := map[string]string{
		"provider": q.Get("provider"),
		"category": q.Get("category"),
		"language": q.Get("language"),
		"genre":    q.Get("genre"),
	}

	result, err := h.importer.ImportDiscover(r.Context(), mediaType, options, pages)
	if err != nil {
		jsonError(w, http.StatusInternalServerError, "falha ao descobrir/importar catalogo TMDb: "+err.Error())
		return
	}

	jsonResponse(w, http.StatusOK, result)
}

func (h *TitleHandler) ImportOMDb(w http.ResponseWriter, r *http.Request) {
	imdbID := r.PathValue("imdb_id")
	if imdbID == "" {
		jsonError(w, http.StatusBadRequest, "imdb_id obrigatorio (ex: tt0816692)")
		return
	}

	id, err := h.importer.ImportOMDb(r.Context(), imdbID)
	if err != nil {
		jsonError(w, http.StatusInternalServerError, "falha ao importar do OMDb: "+err.Error())
		return
	}

	jsonResponse(w, http.StatusCreated, map[string]any{
		"message": "titulo importado com sucesso do OMDb",
		"id":      id,
		"imdb_id": imdbID,
	})
}

func (h *TitleHandler) ImportTMDbDump(w http.ResponseWriter, r *http.Request) {
	mediaType := r.URL.Query().Get("type")
	if mediaType == "" {
		mediaType = "both"
	}
	dateStr := r.URL.Query().Get("date")
	minPopularity := 1.0
	if p := r.URL.Query().Get("min_popularity"); p != "" {
		if val, err := strconv.ParseFloat(p, 64); err == nil && val >= 0 {
			minPopularity = val
		}
	}
	includeAdult := r.URL.Query().Get("include_adult") == "true"

	res, err := h.importer.ImportDailyDump(r.Context(), mediaType, dateStr, minPopularity, includeAdult)
	if err != nil {
		jsonError(w, http.StatusInternalServerError, "falha na importacao do dump: "+err.Error())
		return
	}

	jsonResponse(w, http.StatusOK, res)
}

func (h *TitleHandler) SyncTMDbNew(w http.ResponseWriter, r *http.Request) {
	pages := 1
	if p := r.URL.Query().Get("pages"); p != "" {
		if val, err := strconv.Atoi(p); err == nil && val > 0 {
			pages = val
		}
	}

	res, err := h.importer.SyncNewTitles(r.Context(), pages)
	if err != nil {
		jsonError(w, http.StatusInternalServerError, "falha ao sincronizar novidades: "+err.Error())
		return
	}

	jsonResponse(w, http.StatusOK, res)
}

func jsonResponse(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func jsonError(w http.ResponseWriter, status int, message string) {
	jsonResponse(w, status, map[string]string{"error": message})
}
