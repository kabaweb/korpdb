package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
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
	autoSeed := getEnv("AUTO_SEED", "true") == "true"
	autoDumpSeed := getEnv("AUTO_DUMP_SEED", "false") == "true"
	dumpMinPop := 1.0
	if p, err := strconv.ParseFloat(getEnv("DUMP_MIN_POPULARITY", "1.0"), 64); err == nil && p >= 0 {
		dumpMinPop = p
	}
	seedPages := 2
	if p, err := strconv.Atoi(getEnv("AUTO_SEED_PAGES", "2")); err == nil && p > 0 {
		seedPages = p
	}
	syncHours := 12
	if h, err := strconv.Atoi(getEnv("SYNC_INTERVAL_HOURS", "12")); err == nil {
		syncHours = h
	}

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
	tmdbHandler := handler.NewTMDbHandler(titleRepo, tmdbImporter)

	mux := http.NewServeMux()
	titleHandler.RegisterRoutes(mux)
	tmdbHandler.RegisterRoutes(mux)
	handler.RegisterDocsRoute(mux)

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
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 5 * time.Minute,
		IdleTimeout:  120 * time.Second,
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

	// Auto-seed em background caso o banco esteja vazio ou apenas com os mock iniciais (<= 2)
	if autoSeed || autoDumpSeed {
		go func() {
			time.Sleep(2 * time.Second)
			seedCtx, seedCancel := context.WithTimeout(context.Background(), 20*time.Minute)
			defer seedCancel()

			count, err := titleRepo.Count(seedCtx)
			if err != nil {
				log.Printf("[WARN] Falha ao verificar contagem de títulos para auto-seed: %v", err)
				return
			}
			if count <= 2 {
				if autoDumpSeed {
					log.Printf("[INFO] Disparando auto-seed via Dumps Diários Oficiais TMDb (min_pop=%.1f)...", dumpMinPop)
					if dumpRes, err := tmdbImporter.ImportDailyDump(seedCtx, "both", "", dumpMinPop, false); err != nil {
						log.Printf("[WARN] Auto-seed via dump diário falhou: %v", err)
					} else {
						log.Printf("[INFO] Auto-seed dump concluído: %d linhas processadas, %d títulos inseridos (%s)",
							dumpRes.ProcessedRows, dumpRes.ImportedRows, dumpRes.Duration)
					}
				}

				if autoSeed && tmdbApiKey != "" {
					log.Printf("[INFO] Disparando auto-seed de catálogo popular (%d páginas)...", seedPages)
					// Importa filmes populares
					if resM, err := tmdbImporter.ImportBatch(seedCtx, "movie", "popular", seedPages); err != nil {
						log.Printf("[WARN] Auto-seed filmes falhou: %v", err)
					} else {
						log.Printf("[INFO] Auto-seed filmes concluído: %v títulos importados", resM["imported"])
					}
					// Importa séries populares
					if resT, err := tmdbImporter.ImportBatch(seedCtx, "tv", "popular", seedPages); err != nil {
						log.Printf("[WARN] Auto-seed séries falhou: %v", err)
					} else {
						log.Printf("[INFO] Auto-seed séries concluído: %v títulos importados", resT["imported"])
					}
				}
				log.Println("[INFO] Rotina de auto-seed finalizada.")
			} else {
				log.Printf("[INFO] Banco de dados já possui %d títulos cadastrados. Auto-seed ignorado.", count)
			}
		}()
	}

	// Sincronização periódica em background de lançamentos e novidades do TMDb
	syncDailyDump := getEnv("SYNC_DAILY_DUMP", "false") == "true"
	if syncHours > 0 && (tmdbApiKey != "" || syncDailyDump) {
		ticker := time.NewTicker(time.Duration(syncHours) * time.Hour)
		defer ticker.Stop()
		log.Printf("[INFO] Agendador de sincronização ativo: intervalo de %d hora(s).", syncHours)

		go func() {
			for range ticker.C {
				syncCtx, syncCancel := context.WithTimeout(context.Background(), 20*time.Minute)
				if tmdbApiKey != "" {
					log.Println("[INFO] Disparando sincronização periódica de novidades TMDb...")
					if res, err := tmdbImporter.SyncNewTitles(syncCtx, 1); err != nil {
						log.Printf("[WARN] Falha na sincronização periódica de novidades: %v", err)
					} else {
						log.Printf("[INFO] Sincronização periódica de novidades concluída: %v novos/atualizados", res["total_imported"])
					}
				}

				if syncDailyDump {
					log.Println("[INFO] Disparando sincronização periódica de Dump Diário TMDb...")
					if dumpRes, err := tmdbImporter.ImportDailyDump(syncCtx, "both", "", dumpMinPop, false); err != nil {
						log.Printf("[WARN] Falha na sincronização periódica de dump: %v", err)
					} else {
						log.Printf("[INFO] Sincronização de dump diário concluída: %d inseridos (%s)", dumpRes.ImportedRows, dumpRes.Duration)
					}
				}
				syncCancel()
			}
		}()
	}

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
