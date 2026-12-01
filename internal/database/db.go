package database

import (
	"context"
	"fmt"
	"log"
	"os"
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

// RunMigrations executa o script SQL inicial se as tabelas ainda não existirem
func RunMigrations(ctx context.Context, pool *pgxpool.Pool, migrationPath string) error {
	data, err := os.ReadFile(migrationPath)
	if err != nil {
		return fmt.Errorf("falha ao ler arquivo de migration (%s): %w", migrationPath, err)
	}

	_, err = pool.Exec(ctx, string(data))
	if err != nil {
		return fmt.Errorf("falha ao executar migration: %w", err)
	}

	log.Println("Migrations executadas com sucesso.")
	return nil
}
