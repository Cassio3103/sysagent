package armazenamento

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Cassio3103/sysagent/internal/coletor"
)

type Banco struct {
	pool *pgxpool.Pool
}

const sqlInserirAmostra = `
INSERT INTO amostras (
    id_agente, nome_host, data_hora, cpu_percentual,
    mem_total_kb, mem_disponivel_kb, mem_usada_kb, mem_usada_percentual,
    disco_total_bytes, disco_usado_bytes, disco_usado_percentual,
    tempo_ativo_segundos, processos
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
ON CONFLICT (id_agente, data_hora) DO NOTHING`

func Conectar(contexto context.Context, url string) (*Banco, error) {
	pool, err := pgxpool.New(contexto, url)
	if err != nil {
		return nil, fmt.Errorf("criando pool de conexões: %w", err)
	}
	if erro := pool.Ping(contexto); erro != nil {
		pool.Close()
		return nil, fmt.Errorf("conectando ao banco: %w", erro)
	}
	return &Banco{pool: pool}, nil
}

func (b *Banco) Fechar() {
	b.pool.Close()
}

func (b *Banco) Verificar(contexto context.Context) error {
	return b.pool.Ping(contexto)
}

func (b *Banco) Salvar(contexto context.Context, a coletor.Amostra) (bool, error) {
	processos := []byte("[]")
	if len(a.Processos) > 0 {
		var err error
		processos, err = json.Marshal(a.Processos)
		if err != nil {
			return false, fmt.Errorf("serializando processos: %w", err)
		}
	}

	resultado, err := b.pool.Exec(contexto, sqlInserirAmostra,
		a.IDAgente, a.NomeHost, a.DataHora, a.CPUPercentual,
		int64(a.MemTotalKB), int64(a.MemDisponivelKB), int64(a.MemUsadaKB), a.MemUsadaPercentual,
		int64(a.DiscoTotalBytes), int64(a.DiscoUsadoBytes), a.DiscoUsadoPercentual,
		int64(a.TempoAtivoSegundos), processos,
	)
	if err != nil {
		return false, fmt.Errorf("inserindo amostra: %w", err)
	}
	return resultado.RowsAffected() == 1, nil
}
