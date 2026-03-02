package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"api/internal/config"
	"api/internal/domain"

	_ "github.com/lib/pq"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(cfg *config.AppConfig) (*Repository, error) {
	db, err := sql.Open("postgres", cfg.DBDSN)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(cfg.DBMaxOpenConns)
	db.SetMaxIdleConns(cfg.DBMaxIdleConns)
	db.SetConnMaxLifetime(cfg.DBConnMaxLifetime)

	return &Repository{db: db}, nil
}

func (r *Repository) GetUserSegmentations(ctx context.Context, userID int) ([]domain.SegmentationRow, error) {
	query := `
		SELECT segmentation_type, segmentation_name, data 
		FROM segmentations 
		WHERE user_id = $1
	`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar segmentações: %w", err)
	}

	defer rows.Close()

	var segmentations []domain.SegmentationRow

	for rows.Next() {
		var row domain.SegmentationRow

		if err := rows.Scan(&row.Type, &row.Name, &row.Data); err != nil {
			return nil, fmt.Errorf("erro ao ler linha da segmentação: %w", err)
		}

		segmentations = append(segmentations, row)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("erro durante a iteração das linhas: %w", err)
	}

	return segmentations, nil
}

func (r *Repository) Close() error {
	return r.db.Close()
}
