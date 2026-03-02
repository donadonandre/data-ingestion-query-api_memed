package processor

import (
	"context"
	"encoding/csv"
	"io"
	"log"
	"os"
	"strconv"
	"sync"
	"worker/internal/config"
	"worker/internal/domain"
	"worker/internal/postgres"
)

type Pipeline struct {
	cfg  *config.AppConfig
	repo *postgres.Repository
}

func NewPipeline(cfg *config.AppConfig, repo *postgres.Repository) *Pipeline {
	return &Pipeline{
		cfg:  cfg,
		repo: repo,
	}
}

func (p *Pipeline) Run(ctx context.Context) error {
	jobs := make(chan []string, p.cfg.BatchSize)
	var wg sync.WaitGroup

	for w := 1; w <= p.cfg.WorkerPoolSize; w++ {
		wg.Add(1)
		go p.worker(ctx, w, jobs, &wg)
	}

	file, err := os.Open(p.cfg.CSVFilePath)
	if err != nil {
		return err
	}
	defer file.Close()

	reader := csv.NewReader(file)

	if _, err := reader.Read(); err != nil {
		return err
	}

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Printf("Erro ao ler linha: %v", err)
			continue
		}
		jobs <- record
	}

	close(jobs)
	wg.Wait()

	return nil
}

func (p *Pipeline) worker(ctx context.Context, id int, jobs <-chan []string, wg *sync.WaitGroup) {
	defer wg.Done()

	batch := make([]domain.Segmentation, 0, p.cfg.BatchSize)

	for record := range jobs {
		if len(record) < 4 {
			log.Printf("Worker %d: Registo inválido (colunas insuficientes): %v", id, record)
			continue
		}

		userID, err := strconv.Atoi(record[0])
		if err != nil {
			log.Printf("Worker %d: Erro ao converter user_id '%s': %v", id, record[0], err)
			continue
		}

		seg := domain.Segmentation{
			UserID:           userID,
			SegmentationType: record[1],
			SegmentationName: record[2],
			Data:             record[3],
		}

		batch = append(batch, seg)

		if len(batch) >= p.cfg.BatchSize {
			if err := p.repo.SaveBatch(ctx, batch); err != nil {
				log.Printf("Worker %d: Erro ao guardar o lote: %v", id, err)
			}
			batch = batch[:0]
		}
	}

	if len(batch) > 0 {
		if err := p.repo.SaveBatch(ctx, batch); err != nil {
			log.Printf("Worker %d: Erro ao guardar o lote final: %v", id, err)
		}
	}
}
