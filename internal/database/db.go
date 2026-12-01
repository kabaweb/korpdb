package database

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// NewPool cria o pool de conexões com PostgreSQL
func NewPool(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	// Normaliza se faltar o prefixo postgres:// ou postgresql://
	if strings.HasPrefix(databaseURL, "postgres:") && !strings.HasPrefix(databaseURL, "postgres://") {
		databaseURL = "postgres://" + strings.TrimPrefix(databaseURL, "postgres:")
	} else if strings.HasPrefix(databaseURL, "postgresql:") && !strings.HasPrefix(databaseURL, "postgresql://") {
		databaseURL = "postgresql://" + strings.TrimPrefix(databaseURL, "postgresql:")
	}

	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("erro ao analisar databaseURL: %w", err)
	}

	config.MaxConns = 25
	config.MinConns = 5
	config.MaxConnLifetime = 30 * time.Minute
	config.MaxConnIdleTime = 5 * time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("erro ao conectar no postgres: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("ping no banco falhou: %w", err)
	}

	return pool, nil
}

// RunMigrations executa os scripts SQL das migrations em ordem alfabética
func RunMigrations(ctx context.Context, pool *pgxpool.Pool, migrationPath string) error {
	fi, err := os.Stat(migrationPath)
	if err != nil {
		return fmt.Errorf("caminho de migrations inexistente (%s): %w", migrationPath, err)
	}

	var files []string
	if fi.IsDir() {
		entries, err := os.ReadDir(migrationPath)
		if err != nil {
			return err
		}
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
				files = append(files, filepath.Join(migrationPath, e.Name()))
			}
		}
	} else {
		// Se passou um arquivo (ex: migrations/001_initial_schema.sql), busca todos os .sql no diretório
		dir := filepath.Dir(migrationPath)
		entries, err := os.ReadDir(dir)
		if err == nil {
			for _, e := range entries {
				if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
					files = append(files, filepath.Join(dir, e.Name()))
				}
			}
		}
		if len(files) == 0 {
			files = []string{migrationPath}
		}
	}

	sort.Strings(files)
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			return fmt.Errorf("falha ao ler migration (%s): %w", f, err)
		}
		if _, err := pool.Exec(ctx, string(data)); err != nil {
			return fmt.Errorf("falha ao executar migration (%s): %w", f, err)
		}
		log.Printf("[INFO] Migration aplicada: %s", filepath.Base(f))
	}

	return nil
}
