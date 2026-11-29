CREATE TABLE IF NOT EXISTS amostras (
    id                      BIGSERIAL PRIMARY KEY,
    id_agente               TEXT             NOT NULL,
    nome_host               TEXT             NOT NULL,
    data_hora               TIMESTAMPTZ      NOT NULL,
    cpu_percentual          DOUBLE PRECISION NOT NULL,
    mem_total_kb            BIGINT           NOT NULL,
    mem_disponivel_kb       BIGINT           NOT NULL,
    mem_usada_kb            BIGINT           NOT NULL,
    mem_usada_percentual    DOUBLE PRECISION NOT NULL,
    disco_total_bytes       BIGINT           NOT NULL,
    disco_usado_bytes       BIGINT           NOT NULL,
    disco_usado_percentual  DOUBLE PRECISION NOT NULL,
    tempo_ativo_segundos    BIGINT           NOT NULL,
    processos               JSONB            NOT NULL DEFAULT '[]',
    recebido_em             TIMESTAMPTZ      NOT NULL DEFAULT now(),
    UNIQUE (id_agente, data_hora)
    );

CREATE INDEX IF NOT EXISTS idx_amostras_agente_data
    ON amostras (id_agente, data_hora DESC);