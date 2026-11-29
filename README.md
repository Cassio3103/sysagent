# sysagent

Agente em Go que coleta métricas do sistema (CPU, memória, disco e uptime) em intervalos regulares e imprime cada amostra em JSON.

> Sistemas distribuídos e observabilidade.

## Bibliotecas

- [`gopsutil/v4`](https://github.com/shirou/gopsutil) (`cpu`, `disk`, `host`): lê as métricas do sistema operacional.
- Biblioteca padrão do Go: `context`, `os/signal`, `time`, `encoding/json`, entre outras.

A memória é lida diretamente de `/proc/meminfo`, sem biblioteca.

## Como executar

Requisitos: Linux, Go 1.21+ e Git.

```bash
git clone https://github.com/Cassio3103/sysagent.git
cd sysagent
go mod tidy
go run ./cmd/agente
```

Pressione `Ctrl+C` para encerrar.

## Configuração

Variáveis de ambiente opcionais:

| Variável | Padrão | Descrição |
|---|---|---|
| `AGENTE_ID` | hostname da máquina | Identificador do agente |
| `AGENTE_INTERVALO_SEGUNDOS` | `5` | Intervalo entre coletas, em segundos |
Podemos mudar para:
```bash
AGENTE_ID=meu-notebook AGENTE_INTERVALO_SEGUNDOS=2 go run ./cmd/agente
```

## Exemplo de saída

```json
{
  "id_agente": "meu-notebook",
  "nome_host": "maquina-exemplo",
  "data_hora": "2026-11-29T00:48:44Z",
  "cpu_percentual": 3.88,
  "mem_total_kb": 15553228,
  "mem_disponivel_kb": 7700688,
  "mem_usada_kb": 7852540,
  "mem_usada_percentual": 50.49,
  "disco_total_bytes": 222005723136,
  "disco_usado_bytes": 41939050496,
  "disco_usado_percentual": 19.91,
  "tempo_ativo_segundos": 22867
}
```

`data_hora` está em UTC.

## Próximos passos

- [ ] Coleta dos processos que mais consomem recursos (PID, nome, CPU e memória)
- [ ] Servidor em Go que recebe as amostras por `POST` e grava em PostgreSQL
- [ ] Envio com *retry* e buffer local, para não perder amostras se o servidor cair
- [ ] Execução como serviço `systemd`, com reinício automático
- [ ] Endpoint `/metrics` no formato do Prometheus, com painéis no Grafana
- [ ] Testes unitários e integração contínua (GitHub Actions)
- [ ] `Dockerfile` e `docker-compose.yml`
- [ ] Opção de envio por MQTT
- [ ] Suporte a Windows

## Autor

Cássio Ferreira, https://github.com/Cassio3103