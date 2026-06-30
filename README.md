# Desafio — Rate Limiter

Desafio do curso **Go Expert**. Rate limiter em Go, como **middleware**, que limita requisições por **IP** ou por **token de acesso**, com persistência em **Redis** e arquitetura baseada no padrão **Strategy** (a persistência é trocável).

- Limite por **IP**: máximo de requisições por segundo de um mesmo IP.
- Limite por **Token** (header `API_KEY: <token>`): tem **precedência** sobre o IP.
- Ao exceder: `429 Too Many Requests` com o corpo exato
  `you have reached the maximum number of requests or actions allowed within a certain time frame`,
  e a chave fica **bloqueada** pelo tempo configurado.

## Executar

```sh
docker compose up --build
```

A aplicação sobe na porta **8080** e o Redis na **6379**.

```sh
# dentro do limite -> 200
curl http://localhost:8080/

# usando token (precedência sobre o IP)
curl -H "API_KEY: abc123" http://localhost:8080/
```

## Rodar os testes (via Docker)

Inclui os testes unitários e os de integração com Redis:

```sh
docker compose run --rm test
```

(ou localmente: `go test ./...` — os testes de integração com Redis exigem a env `REDIS_ADDR`.)

## Configuração (variáveis de ambiente)

Defina via ambiente ou em um arquivo `.env` na raiz (veja [`.env.example`](.env.example)):

| Variável                          | Descrição                                              | Default          |
| --------------------------------- | ------------------------------------------------------ | ---------------- |
| `WEB_SERVER_PORT`                 | Porta do servidor                                      | `8080`           |
| `STORAGE_STRATEGY`                | Estratégia de persistência: `redis` ou `memory`        | `redis`          |
| `RATE_LIMITER_IP_MAX_REQUESTS`    | Máximo de requisições por segundo por **IP**           | `10`             |
| `RATE_LIMITER_TOKEN_MAX_REQUESTS` | Máximo por segundo por **token** (default)             | `100`            |
| `RATE_LIMITER_BLOCK_DURATION`     | Tempo de bloqueio ao exceder (ex: `5m`, `30s`)         | `5m`             |
| `RATE_LIMITER_TOKEN_LIMITS`       | Limites específicos por token: `tok:limite,tok2:limite`| —                |
| `REDIS_ADDR`                      | Endereço do Redis                                      | `localhost:6379` |
| `REDIS_PASSWORD`                  | Senha do Redis                                         | —                |
| `REDIS_DB`                        | Banco do Redis                                         | `0`              |

**Precedência (regra de ouro):** quando há `API_KEY`, vale o limite do token,
mesmo que o limite por IP seja menor. Ex.: IP em `10 req/s`, mas token `abc123`
em `100 req/s` → o token respeita `100 req/s`.

## Como alterar a estratégia de persistência

A persistência é abstraída pela interface `Storage` (Strategy):

```go
type Storage interface {
    Increment(ctx context.Context, key string, window time.Duration) (int64, error)
    IsBlocked(ctx context.Context, key string) (bool, error)
    Block(ctx context.Context, key string, duration time.Duration) error
}
```

Já existem duas implementações: `RedisStorage` (padrão) e `MemoryStorage`.
Para trocar:

- **Via configuração:** `STORAGE_STRATEGY=memory` usa a implementação em memória.
- **Novo backend:** crie um tipo que satisfaça `Storage` (ex.: Postgres, Memcached)
  e selecione-o em `buildStorage` (`cmd/server/main.go`). Nada da lógica de
  negócio (`limiter`) nem do middleware precisa mudar.

## Arquitetura

```
cmd/server            → bootstrap, config e seleção da estratégia (Strategy)
internal/config       → carregamento das variáveis de ambiente
internal/limiter      → lógica de negócio (desacoplada do HTTP e da persistência)
  ├─ Storage          → interface da estratégia de persistência
  ├─ RedisStorage     → estratégia padrão (Redis)
  └─ MemoryStorage    → estratégia alternativa (memória)
internal/middleware   → middleware HTTP (extrai IP/token, responde 429)
```

A **lógica do limiter** é independente do **middleware** e da **persistência**.
