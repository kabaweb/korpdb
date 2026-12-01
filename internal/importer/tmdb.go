package importer

import (
	"context"
	"encoding/json"
	"fmt"
	"korpdb/internal/model"
	"korpdb/internal/repository"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

type TMDbImporter struct {
	tmdbApiKey string
	omdbApiKey string
	repo       *repository.TitleRepository
	client     *http.Client
}

func NewTMDbImporter(tmdbApiKey, omdbApiKey string, repo *repository.TitleRepository) *TMDbImporter {
	return &TMDbImporter{
		tmdbApiKey: tmdbApiKey,
		omdbApiKey: omdbApiKey,
		repo:       repo,
		client:     &http.Client{Timeout: 12 * time.Second},
	}
}

type tmdbMovieResponse struct {
	ID               int     `json:"id"`
	ImdbID           string  `json:"imdb_id"`
	OriginalTitle    string  `json:"original_title"`
	Title            string  `json:"title"`
	Tagline          string  `json:"tagline"`
	Overview         string  `json:"overview"`
	OriginalLanguage string  `json:"original_language"`
	ReleaseDate      string  `json:"release_date"`
	Runtime          int     `json:"runtime"`
	Status           string  `json:"status"`
	PosterPath       string  `json:"poster_path"`
	BackdropPath     string  `json:"backdrop_path"`
	VoteAverage      float64 `json:"vote_average"`
	VoteCount        int     `json:"vote_count"`
	Popularity       float64 `json:"popularity"`
	Genres           []struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	} `json:"genres"`
	ReleaseDates struct {
		Results []struct {
			Iso3166_1    string `json:"iso_3166_1"`
			ReleaseDates []struct {
				Certification string `json:"certification"`
				Note          string `json:"note"`
			} `json:"release_dates"`
		} `json:"results"`
	} `json:"release_dates"`
}

type tmdbTVResponse struct {
	ID               int     `json:"id"`
	OriginalName     string  `json:"original_name"`
	Name             string  `json:"name"`
	Tagline          string  `json:"tagline"`
	Overview         string  `json:"overview"`
	OriginalLanguage string  `json:"original_language"`
	FirstAirDate     string  `json:"first_air_date"`
	EpisodeRunTime   []int   `json:"episode_run_time"`
	Status           string  `json:"status"`
	PosterPath       string  `json:"poster_path"`
	BackdropPath     string  `json:"backdrop_path"`
	VoteAverage      float64 `json:"vote_average"`
	VoteCount        int     `json:"vote_count"`
	Popularity       float64 `json:"popularity"`
	Genres           []struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	} `json:"genres"`
	ContentRatings struct {
		Results []struct {
			Iso3166_1 string `json:"iso_3166_1"`
			Rating    string `json:"rating"`
		} `json:"results"`
	} `json:"content_ratings"`
}

type tmdbPagedResponse struct {
	Page         int `json:"page"`
	TotalPages   int `json:"total_pages"`
	TotalResults int `json:"total_results"`
	Results      []struct {
		ID int `json:"id"`
	} `json:"results"`
}

type omdbResponse struct {
	Title      string `json:"Title"`
	Year       string `json:"Year"`
	Rated      string `json:"Rated"`
	Released   string `json:"Released"`
	Runtime    string `json:"Runtime"`
	Genre      string `json:"Genre"`
	Plot       string `json:"Plot"`
	Language   string `json:"Language"`
	Poster     string `json:"Poster"`
	ImdbRating string `json:"imdbRating"`
	ImdbVotes  string `json:"imdbVotes"`
	ImdbID     string `json:"imdbID"`
	Type       string `json:"Type"`
	Response   string `json:"Response"`
	Error      string `json:"Error"`
}

// ImportMovie importa um filme do TMDb
func (imp *TMDbImporter) ImportMovie(ctx context.Context, tmdbID int) (string, error) {
	if imp.tmdbApiKey == "" {
		return "", fmt.Errorf("TMDB_API_KEY nao configurada")
	}

	endpoint := fmt.Sprintf("https://api.themoviedb.org/3/movie/%d?api_key=%s&language=pt-BR&append_to_response=release_dates", tmdbID, imp.tmdbApiKey)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return "", err
	}

	resp, err := imp.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("falha ao consultar TMDb: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("TMDb retornou status %d", resp.StatusCode)
	}

	var data tmdbMovieResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return "", fmt.Errorf("falha ao decodificar JSON do TMDb: %w", err)
	}

	var genres []model.Genre
	for _, g := range data.Genres {
		genres = append(genres, model.Genre{ID: g.ID, Name: g.Name})
	}

	var ratings []model.ContentRating
	for _, r := range data.ReleaseDates.Results {
		iso := strings.ToUpper(r.Iso3166_1)
		for _, rd := range r.ReleaseDates {
			cert := strings.TrimSpace(rd.Certification)
			if cert != "" {
				var descPtr *string
				if rd.Note != "" {
					note := rd.Note
					descPtr = &note
				}
				ratings = append(ratings, model.ContentRating{
					CountryCode: iso,
					Rating:      cert,
					Descriptors: descPtr,
				})
				break
			}
		}
	}

	slug := slugify(fmt.Sprintf("%s-%d", data.OriginalTitle, tmdbID))
	var imdbPtr *string
	if data.ImdbID != "" {
		imdbPtr = &data.ImdbID
	}

	var relDate *string
	if data.ReleaseDate != "" {
		relDate = &data.ReleaseDate
	}

	input := model.CreateTitleInput{
		Slug:             slug,
		Type:             model.MediaTypeMovie,
		OriginalTitle:    data.OriginalTitle,
		Title:            data.Title,
		Tagline:          &data.Tagline,
		Overview:         &data.Overview,
		OriginalLanguage: data.OriginalLanguage,
		ReleaseDate:      relDate,
		RuntimeMinutes:   data.Runtime,
		Status:           data.Status,
		PosterPath:       &data.PosterPath,
		BackdropPath:     &data.BackdropPath,
		VoteAverage:      data.VoteAverage,
		VoteCount:        data.VoteCount,
		Popularity:       data.Popularity,
		ImdbID:           imdbPtr,
		Genres:           genres,
		Ratings:          ratings,
	}

	return imp.repo.Create(ctx, input)
}

// ImportTV importa uma série do TMDb
func (imp *TMDbImporter) ImportTV(ctx context.Context, tmdbID int) (string, error) {
	if imp.tmdbApiKey == "" {
		return "", fmt.Errorf("TMDB_API_KEY nao configurada")
	}

	endpoint := fmt.Sprintf("https://api.themoviedb.org/3/tv/%d?api_key=%s&language=pt-BR&append_to_response=content_ratings", tmdbID, imp.tmdbApiKey)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return "", err
	}

	resp, err := imp.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("falha ao consultar TMDb: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("TMDb retornou status %d", resp.StatusCode)
	}

	var data tmdbTVResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return "", fmt.Errorf("falha ao decodificar JSON do TMDb: %w", err)
	}

	var genres []model.Genre
	for _, g := range data.Genres {
		genres = append(genres, model.Genre{ID: g.ID, Name: g.Name})
	}

	var ratings []model.ContentRating
	for _, cr := range data.ContentRatings.Results {
		cert := strings.TrimSpace(cr.Rating)
		if cert != "" {
			ratings = append(ratings, model.ContentRating{
				CountryCode: strings.ToUpper(cr.Iso3166_1),
				Rating:      cert,
			})
		}
	}

	runtime := 0
	if len(data.EpisodeRunTime) > 0 {
		runtime = data.EpisodeRunTime[0]
	}

	slug := slugify(fmt.Sprintf("%s-%d", data.OriginalName, tmdbID))
	var relDate *string
	if data.FirstAirDate != "" {
		relDate = &data.FirstAirDate
	}

	input := model.CreateTitleInput{
		Slug:             slug,
		Type:             model.MediaTypeTV,
		OriginalTitle:    data.OriginalName,
		Title:            data.Name,
		Tagline:          &data.Tagline,
		Overview:         &data.Overview,
		OriginalLanguage: data.OriginalLanguage,
		ReleaseDate:      relDate,
		RuntimeMinutes:   runtime,
		Status:           data.Status,
		PosterPath:       &data.PosterPath,
		BackdropPath:     &data.BackdropPath,
		VoteAverage:      data.VoteAverage,
		VoteCount:        data.VoteCount,
		Popularity:       data.Popularity,
		Genres:           genres,
		Ratings:          ratings,
	}

	return imp.repo.Create(ctx, input)
}

// ImportBatch executa dump em lote do TMDb (filmes ou séries populares / melhores avaliados)
func (imp *TMDbImporter) ImportBatch(ctx context.Context, mediaType, category string, pages int) (map[string]any, error) {
	if pages < 1 {
		pages = 1
	}
	if pages > 10 {
		pages = 10 // Limite de segurança por requisição
	}

	if category == "" {
		category = "popular"
	}

	var (
		mu           sync.Mutex
		wg           sync.WaitGroup
		successCount int
		errorCount   int
		importedIDs  []int
	)

	// Semáforo para limitar a 5 requisições simultâneas ao TMDb
	sem := make(chan struct{}, 5)

	for p := 1; p <= pages; p++ {
		url := fmt.Sprintf("https://api.themoviedb.org/3/%s/%s?api_key=%s&language=pt-BR&page=%d", mediaType, category, imp.tmdbApiKey, p)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return nil, err
		}

		resp, err := imp.client.Do(req)
		if err != nil {
			mu.Lock()
			errorCount++
			mu.Unlock()
			continue
		}

		var pageData tmdbPagedResponse
		_ = json.NewDecoder(resp.Body).Decode(&pageData)
		resp.Body.Close()

		for _, item := range pageData.Results {
			wg.Add(1)
			sem <- struct{}{}
			go func(itemID int) {
				defer wg.Done()
				defer func() { <-sem }()

				var err error
				if mediaType == "tv" {
					_, err = imp.ImportTV(ctx, itemID)
				} else {
					_, err = imp.ImportMovie(ctx, itemID)
				}

				mu.Lock()
				if err != nil {
					errorCount++
				} else {
					successCount++
					importedIDs = append(importedIDs, itemID)
				}
				mu.Unlock()
			}(item.ID)
		}
	}
	wg.Wait()

	return map[string]any{
		"media_type": mediaType,
		"category":   category,
		"pages":      pages,
		"imported":   successCount,
		"errors":     errorCount,
		"sample_ids": importedIDs,
	}, nil
}

// SyncNewTitles busca lançamentos e novidades recentes no TMDb (now_playing, upcoming, on_the_air, airing_today)
func (imp *TMDbImporter) SyncNewTitles(ctx context.Context, pages int) (map[string]any, error) {
	if pages < 1 {
		pages = 1
	}
	tasks := []struct {
		mediaType string
		category  string
	}{
		{"movie", "now_playing"},
		{"movie", "upcoming"},
		{"tv", "on_the_air"},
		{"tv", "airing_today"},
	}

	totalImported := 0
	totalErrors := 0
	details := make(map[string]any)

	for _, t := range tasks {
		res, err := imp.ImportBatch(ctx, t.mediaType, t.category, pages)
		key := t.mediaType + "_" + t.category
		if err != nil {
			details[key] = map[string]any{"error": err.Error()}
			continue
		}
		if n, ok := res["imported"].(int); ok {
			totalImported += n
		}
		if e, ok := res["errors"].(int); ok {
			totalErrors += e
		}
		details[key] = res
	}

	return map[string]any{
		"total_imported": totalImported,
		"total_errors":   totalErrors,
		"categories":     details,
	}, nil
}

// ImportOMDb importa ou enriquece um título a partir do OMDb pelo IMDb ID (tt...)
func (imp *TMDbImporter) ImportOMDb(ctx context.Context, imdbID string) (string, error) {
	if imp.omdbApiKey == "" {
		return "", fmt.Errorf("OMDB_API_KEY nao configurada")
	}

	url := fmt.Sprintf("http://www.omdbapi.com/?apikey=%s&i=%s&plot=full", imp.omdbApiKey, imdbID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}

	resp, err := imp.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("falha ao consultar OMDb: %w", err)
	}
	defer resp.Body.Close()

	var data omdbResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return "", fmt.Errorf("falha ao decodificar JSON do OMDb: %w", err)
	}

	if data.Response == "False" {
		return "", fmt.Errorf("OMDb erro: %s", data.Error)
	}

	mType := model.MediaTypeMovie
	if data.Type == "series" {
		mType = model.MediaTypeTV
	}

	slug := slugify(fmt.Sprintf("%s-%s", data.Title, imdbID))
	voteAvg, _ := strconv.ParseFloat(data.ImdbRating, 64)
	cleanVotes := strings.ReplaceAll(data.ImdbVotes, ",", "")
	voteCount, _ := strconv.Atoi(cleanVotes)

	// Classificação indicativa padrão US do OMDb
	var ratings []model.ContentRating
	if data.Rated != "" && data.Rated != "N/A" {
		ratings = append(ratings, model.ContentRating{
			CountryCode: "US",
			Rating:      data.Rated,
		})
	}

	runtimeMinutes := 0
	runtimeDigits := regexp.MustCompile(`\d+`).FindString(data.Runtime)
	if runtimeDigits != "" {
		runtimeMinutes, _ = strconv.Atoi(runtimeDigits)
	}

	input := model.CreateTitleInput{
		Slug:             slug,
		Type:             mType,
		OriginalTitle:    data.Title,
		Title:            data.Title,
		Overview:         &data.Plot,
		OriginalLanguage: data.Language,
		ReleaseDate:      nil,
		RuntimeMinutes:   runtimeMinutes,
		Status:           "Released",
		PosterPath:       &data.Poster,
		VoteAverage:      voteAvg,
		VoteCount:        voteCount,
		ImdbID:           &data.ImdbID,
		Ratings:          ratings,
	}

	return imp.repo.Create(ctx, input)
}

var nonAlphaRegex = regexp.MustCompile(`[^a-z0-9\-]+`)

func slugify(s string) string {
	s = strings.ToLower(s)
	s = strings.ReplaceAll(s, " ", "-")
	s = nonAlphaRegex.ReplaceAllString(s, "")
	if s == "" {
		return fmt.Sprintf("title-%d", time.Now().Unix())
	}
	return url.PathEscape(s)
}
