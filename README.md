# sysagent

Agente em Go que coleta métricas do sistema (CPU, memória, disco, uptime e os processos que mais consomem CPU) em intervalos regulares, envia as amostras a um servidor que as grava em PostgreSQL e expõe as métricas no formato Prometheus, com dashboard no Grafana.

> Sistemas distribuídos e observabilidade.

## Como funciona

- **Agente:** coleta a cada N segundos. Memória e processos são lidos direto de `/proc/meminfo` e `/proc/<pid>/stat`; CPU e disco, via `gopsutil`. Roda também como serviço `systemd`, com reinício automático.
- **Envio resiliente:** as amostras entram em uma fila limitada; se o servidor cair, o agente tenta de novo com espera crescente (*backoff* exponencial) e descarta a amostra mais antiga se a fila encher. Reenviar é seguro, porque o servidor ignora duplicatas por `(id_agente, data_hora)`.
- **Servidor:** recebe `POST /amostras`, valida e grava no PostgreSQL (`201` para amostra nova, `200` para duplicata). `GET /saude` verifica o banco.
- **Observabilidade:** o agente expõe `GET /metrics` no formato Prometheus; o Prometheus coleta e o Grafana exibe o dashboard.

```text
agente (Go)  ── POST /amostras ──▶  servidor (Go)  ──▶  PostgreSQL
serviço systemd                     API REST            (docker compose)
     │
     └── GET /metrics ◀── Prometheus ──▶ Grafana
```

## Bibliotecas

- [`gopsutil/v4`](https://github.com/shirou/gopsutil) (`cpu`, `disk`, `host`): lê as métricas do sistema operacional.
- [`pgx/v5`](https://github.com/jackc/pgx): acesso ao PostgreSQL, com pool de conexões.
- [`prometheus/client_golang`](https://github.com/prometheus/client_golang): exposição das métricas no formato Prometheus.
- [`godotenv`](https://github.com/joho/godotenv): leitura do arquivo `.env`.
- Biblioteca padrão do Go: `context`, `os/signal`, `net/http`, `time`, `encoding/json`, entre outras.

A memória é lida diretamente de `/proc/meminfo`, sem biblioteca.

## Como executar

Requisitos: Linux, Go 1.22+, Docker e Git.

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

## Observabilidade (Prometheus e Grafana)

O agente expõe suas métricas em `GET /metrics` no formato Prometheus. O Prometheus coleta direto do agente (*scrape* a cada 5 s) e o Grafana lê do Prometheus, com datasource e dashboard provisionados por arquivo em `observabilidade/`.

1. Suba o agente com as métricas ligadas:

   ```bash
   AGENTE_METRICAS_ENDERECO=:9101 go run ./cmd/agente
   ```

2. Suba Prometheus e Grafana:

   ```bash
   docker compose up -d
   ```

3. Acesse:
   - Prometheus: http://localhost:9090/targets (o alvo `sysagent` deve estar `UP`)
   - Grafana: http://localhost:3000 (usuário `admin`, senha definida em `GRAFANA_SENHA`), pasta `sysagent`, dashboard "sysagent - Máquina"

Para conferir as métricas direto no agente:

```bash
curl -s localhost:9101/metrics | grep '^sysagent_'
```

Se o alvo ficar `DOWN`, o Prometheus (no Docker) não está alcançando o agente no host. Verifique se o agente está rodando com `AGENTE_METRICAS_ENDERECO` definida e se o firewall libera a porta 9101 para a rede do Docker.

O dashboard deve ficar parecido com a captura abaixo:

![Visão geral do dashboard sysagent](docs/dashboards.png)

Observações sobre a captura:

1. **Tempo ativo:** a máquina estava ligada havia 10 h 58 min 5 s no momento da captura.
2. **Spotify entre os maiores consumidores:** o Spotify aparece com frequência entre os processos que mais usam CPU e memória. O aplicativo para desktop é construído sobre o Chromium, o mesmo motor dos navegadores, e por isso se comporta como um navegador rodando em segundo plano, com vários processos e uso de memória elevado. É um bom exemplo do que o agente permite perceber: o consumo agregado por nome de processo mostra o peso real de um aplicativo.

### Detalhe: consumo de CPU

O gráfico de CPU permite identificar três momentos:

1. **Queda de utilização:** a máquina ficou ociosa (em suspensão), então quase não houve carga.
2. **Retomada:** ao voltar do repouso, a utilização sobe de novo conforme os processos voltam a trabalhar.
3. **Pico do `yes`:** a carga foi gerada de propósito com `timeout 10 yes > /dev/null`. O `yes` repete uma saída sem parar e ocupa um núcleo inteiro, então o agente o registra entre os maiores consumidores.

![Dashboard do sysagent com o pico do comando yes](docs/dashboard-com-yes.png)

## Configuração

Variáveis de ambiente (ou arquivo `.env`, veja `.env.example`):

| Variável | Padrão | Descrição |
|---|---|---|
| `AGENTE_ID` | hostname | Identificador do agente |
| `AGENTE_INTERVALO_SEGUNDOS` | `5` | Intervalo entre coletas |
| `AGENTE_URL_SERVIDOR` | vazio | URL do servidor; se vazia, só imprime no terminal |
| `AGENTE_METRICAS_ENDERECO` | vazio | Endereço do `GET /metrics` do agente (ex.: `:9101`); se vazio, o endpoint fica desligado |
| `SERVIDOR_ENDERECO` | `:8080` | Endereço do servidor HTTP |
| `SERVIDOR_URL_BANCO` | `localhost:5433` | Conexão com o PostgreSQL |
| `GRAFANA_SENHA` | `sysagent` | Senha do usuário `admin` do Grafana |

> **Atenção:** na minha máquina, a porta padrão 5432 já estava ocupada por outro PostgreSQL e, por isso, o sysagent usa a porta 5433.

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

## Próximos passos

- [x] Coleta dos processos que mais consomem recursos (PID, nome, CPU e memória)
- [x] Servidor em Go que recebe as amostras por `POST` e grava em PostgreSQL
- [x] Envio com *retry* e buffer local, para não perder amostras se o servidor cair
- [x] Execução como serviço `systemd`, com reinício automático
- [x] Endpoint `/metrics` no formato do Prometheus
- [x] Prometheus e Grafana no `docker-compose`, com dashboard provisionado
- [x] Testes unitários e integração contínua (GitHub Actions)
- [ ] Métricas do envio (tamanho da fila, envios por resultado) e do servidor (requisições, duração, amostras novas e duplicadas)
- [ ] Testes do servidor com `httptest` e armazenamento falso
- [ ] Opção de envio por MQTT
- [ ] Suporte a Windows

## Autor

Cássio Ferreira, https://github.com/Cassio3103