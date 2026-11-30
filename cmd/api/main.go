package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"korpdb/internal/database"
	"korpdb/internal/handler"
	"korpdb/internal/importer"
	"korpdb/internal/repository"
)

func main() {
	port := getEnv("PORT", "8080")
	dbURL := getEnv("DATABASE_URL", "postgres://korp:korp123@localhost:5432/korpdb?sslmode=disable")
	migrationFile := getEnv("MIGRATION_FILE", "migrations/001_initial_schema.sql")
	tmdbApiKey := getEnv("TMDB_API_KEY", "")
	omdbApiKey := getEnv("OMDB_API_KEY", "")
	serverApiKey := getEnv("API_KEY", "")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	log.Println("[INFO] Conectando ao PostgreSQL...")
	pool, err := database.NewPool(ctx, dbURL)
	if err != nil {
		log.Fatalf("[FATAL] Erro ao conectar ao banco: %v", err)
	}
	defer pool.Close()
	log.Println("[INFO] Conexão com PostgreSQL estabelecida com sucesso.")

	// Executa migration inicial se arquivo existir
	if _, err := os.Stat(migrationFile); err == nil {
		log.Printf("[INFO] Aplicando migrations de %s...", migrationFile)
		if err := database.RunMigrations(context.Background(), pool, migrationFile); err != nil {
			log.Printf("[WARN] Aviso nas migrations: %v", err)
		}
	}

	titleRepo := repository.NewTitleRepository(pool)
	tmdbImporter := importer.NewTMDbImporter(tmdbApiKey, omdbApiKey, titleRepo)
	titleHandler := handler.NewTitleHandler(titleRepo, tmdbImporter)

	mux := http.NewServeMux()
	titleHandler.RegisterRoutes(mux)

	// Middleware de proteção por API Key (rotas /api/v1/...)
	authedHandler := handler.APIKeyMiddleware(serverApiKey, mux)

	// Middleware simples de log
	loggedMux := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		authedHandler.ServeHTTP(w, r)
		log.Printf("[%s] %s %s - %v", r.Method, r.URL.Path, r.RemoteAddr, time.Since(start))
	})

	server := &http.Server{
		Addr:         ":" + port,
		Handler:      loggedMux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	go func() {
		log.Printf("[INFO] Servidor KorpDB rodando na porta :%s", port)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("[FATAL] Erro no servidor HTTP: %v", err)
		}
	}()

	<-stop
	log.Println("[INFO] Desligando servidor...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("[FATAL] Forçando encerramento: %v", err)
	}
	log.Println("[INFO] Servidor finalizado com sucesso.")
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
