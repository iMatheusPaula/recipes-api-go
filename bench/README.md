# Benchmark: Laravel for Go x Laravel PHP

Compara este port com o projeto original, [recipes-api](https://github.com/iMatheusPaula/recipes-api), nos mesmos endpoints, com os mesmos dados e os mesmos limites de recursos.

## Como rodar

Precisa só do Docker (o k6 roda em container).

```bash
./run.sh
```

O script sobe o MySQL e as duas apps e roda cada cenário em cada app, uma de cada vez. No fim, imprime uma tabela comparando as duas, e o resultado de cada execução fica em `results/`.

Variáveis opcionais:

| Variável    | Padrão                            | O que muda                              |
| ----------- | --------------------------------- | --------------------------------------- |
| `APPS`      | `go php`                          | Apps a testar                           |
| `SCENARIOS` | `list show login create review`   | Cenários a rodar                        |
| `VUS`       | `50`                              | Usuários virtuais simultâneos           |
| `DURATION`  | `30s`                             | Duração de cada cenário (menos `review`) |
| `WARMUP`    | `10s`                             | Aquecimento antes de cada cenário       |

Exemplo: `APPS=go SCENARIOS=show VUS=100 ./run.sh`.

Para desligar tudo: `docker compose down`.

## Cenários

| Cenário  | Requisição                          | O que mede                                         |
| -------- | ----------------------------------- | -------------------------------------------------- |
| `list`   | `GET /api/recipes`                  | Listagem das 100 receitas com autor e avaliações   |
| `show`   | `GET /api/recipes/{id}`             | Leitura de uma receita aleatória                   |
| `login`  | `POST /api/login`                   | Login, dominado pelo bcrypt                        |
| `create` | `POST /api/recipes`                 | Autenticação por token e inserção                  |
| `review` | `POST /api/recipes/{id}/reviews`    | Validação e inserção de 20.000 avaliações          |

`review` faz um número fixo de requisições em vez de rodar por tempo: o k6 tem um IP só, e cada IP avalia uma receita uma vez, então cada requisição usa uma receita diferente.

## Como fica justo

- **Mesmos recursos:** cada app tem 2 CPUs e 1 GB de memória. O MySQL 9.3, compartilhado, tem outras 2 CPUs, e cada app usa um banco próprio.
- **Mesmos dados:** antes de cada cenário, o banco da app é recriado pelas migrations da própria app e recebe o mesmo `seed/seed.sql`: 100 usuários, 100 receitas e 500 avaliações. A senha é bcrypt com 12 rounds, o padrão das duas.
- **Mesmas conexões:** o pool do Go tem 16 conexões com o banco, e o PHP-FPM tem 16 processos fixos.
- **Configuração de produção:** `APP_ENV=production` e `APP_DEBUG=false` nas duas.
  - Go: binário compilado.
  - PHP 8.4: Nginx + PHP-FPM, como no Dockerfile do projeto original. Usa OPcache sem checagem de arquivos, autoloader otimizado e `php artisan optimize` (cache de config, rotas e eventos).
- **Aquecimento:** antes de cada cenário, a app recebe `GET /api/recipes/{id}` por 10 segundos, para aquecer o OPcache e o pool de conexões.
- **Fora da medição:** os tokens do cenário `create` são gerados antes, para o bcrypt do login não entrar na conta.

O PHP é construído direto do GitHub, num commit fixo do projeto original (veja `compose.yaml`). Não depende de um clone local.

## Resultados

Rodada de 3 de dezembro de 2026, num Mac com Apple Silicon (Docker com 8 CPUs), usando os valores padrão do script:

| Cenário  | Go (req/s) | PHP (req/s) | Go p95 | PHP p95  |
| -------- | ---------: | ----------: | -----: | -------: |
| `list`   |        438 |          24 | 253 ms | 2.791 ms |
| `show`   |      3.873 |         419 |  39 ms |   186 ms |
| `login`  |          7 |           6 | 8,2 s  |   9,5 s  |
| `create` |      1.801 |         435 |  43 ms |   172 ms |
| `review` |      3.031 |         529 |  29 ms |   113 ms |

Nenhuma requisição falhou. O `login` empata porque quase todo o tempo vai para o bcrypt, que custa o mesmo nas duas.

## Diferenças conhecidas

- Na listagem, o original calcula `average_rating` com uma consulta por receita, e o port faz uma consulta só para todas. Isso faz parte do que o benchmark mede.
- O `GET /api/recipes` do original não tem paginação, e o port mantém isso. Por isso, a listagem fica mais cara conforme o número de receitas cresce.
