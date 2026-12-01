# sysagent

Agente em Go que coleta métricas do sistema (CPU, memória, disco, uptime e os processos que mais consomem CPU) em intervalos regulares e mostra um resumo no terminal. Cada amostra também é modelada em JSON, formato que será enviado ao servidor.

> Sistemas distribuídos e observabilidade.

## Como funciona

- **Agente:** coleta a cada N segundos. Memória e processos são lidos direto de `/proc/meminfo` e `/proc/<pid>/stat`; CPU e disco, via `gopsutil`. Roda também como serviço `systemd`, com reinício automático.
- **Envio resiliente:** as amostras entram em uma fila limitada; se o servidor cair, o agente tenta de novo com espera crescente (*backoff* exponencial) e descarta a amostra mais antiga se a fila encher. Reenviar é seguro, porque o servidor ignora duplicatas por `(id_agente, data_hora)`.
- **Servidor:** recebe `POST /amostras`, valida e grava no PostgreSQL (`201` para amostra nova, `200` para duplicata). `GET /saude` verifica o banco.


```text
agente (Go)  ── POST /amostras ──▶  servidor (Go)  ──▶  PostgreSQL
serviço systemd                     API REST            (docker compose)
```

## Bibliotecas

- [`gopsutil/v4`](https://github.com/shirou/gopsutil) (`cpu`, `disk`, `host`): lê as métricas do sistema operacional.
- Biblioteca padrão do Go: `context`, `os/signal`, `time`, `encoding/json`, entre outras.

A memória é lida diretamente de `/proc/meminfo`, sem biblioteca.

## Como executar

Requisitos: Linux, Go 1.21+ e Git.

```bash
git clone https://github.com/Cassio3103/sysagent.git
cd sysagent
cp .env.example .env
docker compose up -d --wait
go run ./cmd/servidor      # terminal 1
go run ./cmd/agente        # terminal 2
```
Sem `AGENTE_URL_SERVIDOR`, o agente roda só no terminal, sem enviar nada.

Pressione `Ctrl+C` para encerrar.

Para conferir o que foi gravado:

```bash
docker compose exec banco psql -U sysagent -d sysagent -c \
  "SELECT id_agente, count(*), max(data_hora) FROM amostras GROUP BY id_agente;"
```

### Como serviço systemd

```bash
go build -o bin/agente ./cmd/agente
sudo install -m 0755 bin/agente /usr/local/bin/sysagent-agente
sudo mkdir -p /etc/sysagent
sudo cp deploy/agente.env.example /etc/sysagent/agente.env
sudo cp deploy/sysagent-agente.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now sysagent-agente
journalctl -u sysagent-agente -f
```

### Testes

```bash
go test ./...
```

## Configuração

Variáveis de ambiente (ou arquivo `.env`, veja `.env.example`):

| Variável | Padrão | Descrição |
|---|---|---|
| `AGENTE_ID` | hostname | Identificador do agente |
| `AGENTE_INTERVALO_SEGUNDOS` | `5` | Intervalo entre coletas |
| `AGENTE_URL_SERVIDOR` | vazio | URL do servidor; se vazia, só imprime no terminal |
| `SERVIDOR_ENDERECO` | `:8080` | Endereço do servidor HTTP |
| `SERVIDOR_URL_BANCO` | `localhost:5433` | Conexão com o PostgreSQL |

>Atenção: Na minha máquina, a porta padrão 5432 estava sendo usada por outra aplicação Postgres e, por isso, foi trocada para a porta 5433 na aplicação sysagent.

## Exemplo de saída

```text
2026/11/28 23:45:05 CPU  11.8% | Mem  52.8% | Disco  20.2% | ativo 29559s
  PID 5744    spotify          CPU   32.4%  RSS   450160 KB  threads  15
  PID 4072    gnome-shell      CPU   17.7%  RSS   462180 KB  threads  21
  PID 17086   java             CPU    5.9%  RSS  3617920 KB  threads 179
  PID 15029   ptyxis           CPU    4.9%  RSS   225528 KB  threads  13
  PID 14502   chrome           CPU    2.9%  RSS   594840 KB  threads  18
------------------------------------------------------------
```

Cada amostra é representada em JSON pela struct `Amostra`, com os campos `id_agente`, `nome_host`, `data_hora` (UTC), `cpu_percentual`, `mem_*`, `disco_*`, `tempo_ativo_segundos` e a lista `processos` (`pid`, `nome`, `cpu_percentual`, `mem_rss_kb`, `threads`).
`data_hora` está em UTC.

## Próximos passos

- [x] Coleta dos processos que mais consomem recursos (PID, nome, CPU e memória)
- [x] Servidor em Go que recebe as amostras por `POST` e grava em PostgreSQL
- [x] Envio com *retry* e buffer local, para não perder amostras se o servidor cair
- [x] Execução como serviço `systemd`, com reinício automático
- [ ] Endpoint `/metrics` no formato do Prometheus, com painéis no Grafana
- [x] Testes unitários e integração contínua (GitHub Actions)
- [x] `Dockerfile` e `docker-compose.yml`
- [ ] Opção de envio por MQTT
- [ ] Suporte a Windows

## Autor

Cássio Ferreira, https://github.com/Cassio3103