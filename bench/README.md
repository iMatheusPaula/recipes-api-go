# Benchmark: Laravel for Go x Laravel PHP

Compara este port com o projeto original, [recipes-api](https://github.com/iMatheusPaula/recipes-api), nos mesmos endpoints, com os mesmos dados e os mesmos limites de recursos.

## Como rodar

Precisa só do Docker (o k6 roda em container).

```bash
./run.sh
```

O script sobe o MySQL e as duas apps e roda cada cenário nas duas, alternando entre elas, três vezes. No fim, imprime a mediana das rodadas, e o resultado de cada execução fica em `results/`. Com os valores padrão, leva uns 25 minutos.

Variáveis opcionais:

| Variável    | Padrão                          | O que muda                        |
| ----------- | ------------------------------- | --------------------------------- |
| `APPS`      | `go php`                        | Apps a testar                     |
| `SCENARIOS` | `list show login create review` | Cenários a rodar                  |
| `RUNS`      | `3`                             | Quantas vezes repetir tudo        |
| `VUS`       | `50`                            | Usuários virtuais simultâneos     |
| `DURATION`  | `30s`                           | Duração de cada cenário           |
| `WARMUP`    | `10s`                           | Aquecimento antes de cada cenário |

Exemplo: `APPS=go SCENARIOS=show VUS=100 ./run.sh`.

Para desligar tudo: `docker compose down`. O MySQL roda em memória, então não sobra volume.

## Cenários

| Cenário  | Requisição                       | O que mede                                       |
| -------- | -------------------------------- | ------------------------------------------------ |
| `list`   | `GET /api/recipes`               | Listagem das 100 receitas com autor e avaliações |
| `show`   | `GET /api/recipes/{id}`          | Leitura de uma receita aleatória                 |
| `login`  | `POST /api/login`                | Login, dominado pelo bcrypt                      |
| `create` | `POST /api/recipes`              | Autenticação por token e inserção                |
| `review` | `POST /api/recipes/{id}/reviews` | Validação e inserção de uma avaliação            |

Cada avaliação usa uma receita diferente: o k6 tem um IP só, e cada IP avalia uma receita uma vez. Por isso, o cenário `review` recebe 300 mil receitas sem avaliação (`seed/review-targets.sql`).

Uma requisição conta como falha quando volta com qualquer status diferente do esperado, não só 4xx e 5xx. O script termina com erro se alguma falhar.

## Como ler a tabela

- **Mediana:** `REQ/S` e as latências são a mediana das rodadas, e `RANGE` mostra o menor e o maior req/s.
- **Latência em saturação:** cada usuário virtual manda a próxima requisição assim que a anterior volta, então o servidor fica sempre no limite. A latência mostra quanto tempo as requisições esperam na fila, não quanto o servidor leva com carga leve.
- **CPU e memória:** `APP_CPU` e `MYSQL_CPU` são a média de uso de CPU durante a rodada; 200% são os 2 núcleos cheios. `APP_MEM` é o pico de memória da app. Esses números mostram quem limita cada cenário: a app ou o banco.

## Como fica justo

- **Mesmos recursos:** cada app tem 2 núcleos fixos e 1 GB de memória. O MySQL 9.3, compartilhado, tem outros 2 núcleos, o k6 tem mais 2, e cada app usa um banco próprio.
  - Núcleos fixos (`cpuset`), e não uma cota de CPU (`cpus`). Com cota, os processos do PHP que passam do limite ficam pausados até a próxima janela, o que aumenta a latência dele.
- **Mesmos dados:** antes de cada cenário, o banco da app é recriado pelas migrations da própria app e recebe o mesmo `seed/seed.sql`: 100 usuários, 100 receitas e 500 avaliações. A senha é bcrypt com 12 rounds, o padrão das duas.
- **Mesmo banco, sem disco:** o MySQL roda em memória e sem log binário. As escritas das duas apps ficam sem custo de disco.
- **Mesmas conexões:** o pool do Go tem 16 conexões com o banco, e o PHP-FPM tem 16 processos fixos.
- **Configuração de produção:** `APP_ENV=production` e `APP_DEBUG=false` nas duas.
  - Go: binário compilado.
  - PHP 8.4: Nginx + PHP-FPM, como no Dockerfile do projeto original. Usa o `php.ini` de produção, OPcache sem checagem de arquivos, autoloader otimizado e `php artisan optimize` (cache de config, rotas e eventos). O log de acesso fica só no Nginx.
- **Ordem:** as apps se alternam a cada cenário, para o aquecimento da máquina não cair só em uma delas.
- **Aquecimento:** antes de cada cenário, a app recebe `GET /api/recipes/{id}` por 10 segundos, para aquecer o OPcache e o pool de conexões.
- **Fora da medição:** os tokens do cenário `create` são gerados antes, para o bcrypt do login não entrar na conta.

O PHP é construído direto do GitHub, num commit fixo do projeto original (veja `compose.yaml`). Não depende de um clone local.

## Resultados

Rodada de 3 de dezembro de 2026, num Mac com Apple Silicon (Docker com 8 CPUs), usando os valores padrão do script. Os números são a mediana de 3 rodadas, e nenhuma requisição falhou.

| Cenário  | Go (req/s) | PHP (req/s) | Go p95 | PHP p95 | CPU Go | CPU PHP | MySQL (Go) | MySQL (PHP) |
| -------- | ---------: | ----------: | -----: | ------: | -----: | ------: | ---------: | ----------: |
| `list`   |        554 |          37 | 145 ms | 1.460 ms |   185% |    198% |       125% |         51% |
| `show`   |      4.566 |         531 |  19 ms |  118 ms |   144% |    194% |       157% |         46% |
| `login`  |          7 |           8 |  8,0 s |   6,9 s |   200% |    198% |         2% |          1% |
| `create` |      4.126 |         531 |  20 ms |  116 ms |   151% |    193% |       146% |         48% |
| `review` |      4.272 |         590 |  20 ms |  107 ms |   148% |    195% |       150% |         43% |

- **PHP:** fica no limite da própria CPU em todos os cenários.
- **Go:** em `show`, `create` e `review`, sobra CPU para a app, e o MySQL passa de 140%. O limite está mais no banco e no pool de 16 conexões do que no Go. Com mais recursos para o banco, a diferença provavelmente aumentaria.
- **Login:** o bcrypt domina, e o PHP fica um pouco à frente, porque a implementação dele é em C.
- **Memória:** o Go usou de 24 a 54 MiB, e o PHP de 115 a 142 MiB.

## Diferenças conhecidas

- Na listagem, o original calcula `average_rating` com uma consulta por receita, e o port calcula todas na mesma consulta. Isso faz parte do que o benchmark mede.
- Nas escritas, o Go faz mais trabalho no banco que o PHP: depois de cada insert ou update, o framework Go relê a linha. Ao criar uma receita, o Go também não roda o `AVG` que o PHP roda para o `average_rating`, que volta `null` nas duas.
- O `GET /api/recipes` do original não tem paginação, e o port mantém isso. Por isso, a listagem fica mais cara conforme o número de receitas cresce.
