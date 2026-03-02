package main

import (
	"context"
	"log"

	"worker/internal/config"
	"worker/internal/postgres"
	"worker/internal/processor"
)

func main() {
	log.Println("A inicializar o Memed Worker...")

	cfg := config.Load()
	log.Printf("Configurações Carregadas: PoolSize=%d, BatchSize=%d, CSV=%s",
		cfg.WorkerPoolSize, cfg.BatchSize, cfg.CSVFilePath)

	repo, err := postgres.NewRepository(cfg)
	if err != nil {
		log.Fatalf("Falha crítica ao ligar à base de dados: %v", err)
	}
	defer repo.Close()
	log.Println("Ligação à base de dados estabelecida com sucesso.")

	pipe := processor.NewPipeline(cfg, repo)

	ctx := context.Background()
	if err := pipe.Run(ctx); err != nil {
		log.Fatalf("Falha na execução do pipeline: %v", err)
	}

	log.Println("Worker finalizado com sucesso. A sair...")
}
