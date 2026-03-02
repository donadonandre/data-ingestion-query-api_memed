package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"sort"
	"strings"
	"worker/internal/config"
	"worker/internal/domain"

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

func (r *Repository) SaveBatch(ctx context.Context, batch []domain.Segmentation) error {
	if len(batch) == 0 {
		return nil
	}

	uniqueBatchMap := make(map[string]domain.Segmentation)
	for _, seg := range batch {
		key := fmt.Sprintf("%d-%s-%s", seg.UserID, seg.SegmentationType, seg.SegmentationName)
		uniqueBatchMap[key] = seg
	}

	uniqueBatch := make([]domain.Segmentation, 0, len(uniqueBatchMap))
	for _, seg := range uniqueBatchMap {
		uniqueBatch = append(uniqueBatch, seg)
	}

	sort.Slice(uniqueBatch, func(i, j int) bool {
		return uniqueBatch[i].UserID < uniqueBatch[j].UserID
	})

	valueStrings := make([]string, 0, len(uniqueBatch))
	valueArgs := make([]interface{}, 0, len(uniqueBatch)*4)
	i := 1

	for _, seg := range uniqueBatch {
		valueStrings = append(valueStrings, fmt.Sprintf("($%d, $%d, $%d, $%d)", i, i+1, i+2, i+3))
		valueArgs = append(valueArgs, seg.UserID, seg.SegmentationType, seg.SegmentationName, seg.Data)
		i += 4
	}

	stmt := fmt.Sprintf(`
		INSERT INTO segmentations (user_id, segmentation_type, segmentation_name, data) 
		VALUES %s 
		ON CONFLICT (user_id, segmentation_type, segmentation_name) 
		DO UPDATE SET data = EXCLUDED.data;
	`, strings.Join(valueStrings, ","))

	_, err := r.db.ExecContext(ctx, stmt, valueArgs...)
	if err != nil {
		log.Printf("[BATCH ERROR] Falha ao salvar lote: %v", err)

		for _, seg := range uniqueBatch {
			r.LogError(ctx, seg.UserID, err.Error(), fmt.Sprintf("%+v", seg))
		}
		return fmt.Errorf("erro no bulk upsert: %w", err)
	}

	return nil
}

func (r *Repository) LogError(ctx context.Context, userID int, errMsg string, rawRow string) {
	query := `INSERT INTO ingestion_errors (user_id, error_message, raw_row) VALUES ($1, $2, $3)`
	_, _ = r.db.ExecContext(ctx, query, userID, errMsg, rawRow)
}

func (r *Repository) Close() error {
	return r.db.Close()
}
