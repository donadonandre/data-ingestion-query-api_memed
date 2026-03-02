-- SEGMENTATIONS: Tabela para armazenar cada linha vinda do CSV após processamento
CREATE TABLE IF NOT EXISTS segmentations (
    id BIGSERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL,
    segmentation_type VARCHAR(100) NOT NULL,
    segmentation_name VARCHAR(255) NOT NULL,
    data JSONB NOT NULL
);

ALTER TABLE segmentations 
ADD CONSTRAINT unique_user_segmentation UNIQUE (user_id, segmentation_type, segmentation_name);

CREATE INDEX IF NOT EXISTS idx_segmentations_user_id ON segmentations (user_id);

-- Princípio do Menor Privilégio
CREATE ROLE app_writer WITH LOGIN PASSWORD 'writer_pass_123';
CREATE ROLE app_reader WITH LOGIN PASSWORD 'reader_pass_123';

GRANT USAGE ON SCHEMA public TO app_writer, app_reader;

GRANT INSERT, UPDATE ON TABLE segmentations TO app_writer;
GRANT USAGE, SELECT ON SEQUENCE segmentations_id_seq TO app_writer;

GRANT SELECT ON TABLE segmentations TO app_reader;

GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO app_writer;

GRANT ALL PRIVILEGES ON TABLE segmentations TO app_writer;

-- INGESTION_ERRORS: Tabela para coletar erros que ocorrerão durante o processo
CREATE TABLE IF NOT EXISTS ingestion_errors (
    id BIGSERIAL PRIMARY KEY,
    user_id TEXT,
    error_message TEXT,
    raw_row TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

GRANT INSERT ON TABLE ingestion_errors TO app_writer;
GRANT USAGE, SELECT ON SEQUENCE ingestion_errors_id_seq TO app_writer;