# recipes-api-go

Port em [Laravel for Go](https://laravel.com/go/docs) da API de receitas [recipes-api](https://github.com/iMatheusPaula/recipes-api), feita originalmente em Laravel PHP.

O projeto mantém o mesmo contrato de rotas, mensagens de validação, regras de autorização e autenticação por bearer token no formato do Sanctum (`{id}|{token}`), usando Go 1.27 e MySQL 9.3. Também traz uma suíte de benchmark comparando esta versão com o original em PHP.

## Como rodar

Você precisa de Go 1.27+ e Docker (para o MySQL).

```bash
cp .env.example .env
docker compose up -d
go run . key:generate
go run . migrate
go run . serve
```

A API sobe em `http://localhost:8000` (o healthcheck fica em `/up`). Se tiver a CLI `laravel` instalada, pode usá-la no lugar de `go run .`.

## Endpoints

| Método   | Rota                        | Auth | Descrição                                    |
| -------- | --------------------------- | ---- | -------------------------------------------- |
| `GET`    | `/api/version`              | Não  | Versão do Laravel for Go                     |
| `POST`   | `/api/register`             | Não  | Cadastro de usuário                          |
| `POST`   | `/api/login`                | Não  | Login e emissão de bearer token              |
| `POST`   | `/api/logout`               | Sim  | Revoga o token atual                         |
| `GET`    | `/api/recipes`              | Não  | Lista receitas com autor, avaliações e média |
| `GET`    | `/api/recipes/{id}`         | Não  | Detalhes de uma receita                      |
| `POST`   | `/api/recipes`              | Sim  | Cria uma receita                             |
| `PUT`    | `/api/recipes/{id}`         | Sim  | Atualiza uma receita (apenas o autor)        |
| `DELETE` | `/api/recipes/{id}`         | Sim  | Remove uma receita (apenas o autor)          |
| `POST`   | `/api/recipes/{id}/reviews` | Não  | Avalia uma receita (nota de 1 a 5, 1 por IP) |

As rotas autenticadas esperam o cabeçalho `Authorization: Bearer <token>`.

## Testes

Os testes de integração usam o MySQL configurado em `DATABASE_URL` no `.env` (com `docker compose up -d` rodando):

```bash
go test -race ./...
go vet ./...
```

## Benchmark

A pasta [`bench/`](bench/README.md) compara este port com o [`recipes-api`](https://github.com/iMatheusPaula/recipes-api) em PHP nos mesmos endpoints, dados e limites de container (2 núcleos fixos, 1 GB de RAM, MySQL 9.3 em memória e 50 VUs no k6).

Resumo da mediana de 3 rodadas (Apple Silicon):

| Cenário  | Go (req/s) | PHP (req/s) | Go p95 | PHP p95 |
| -------- | ---------: | ----------: | -----: | ------: |
| `list`   |        554 |          37 | 145 ms | 1.460 ms |
| `show`   |      4.566 |         531 |  19 ms |  118 ms |
| `login`  |          7 |           8 |  8,0 s |   6,9 s |
| `create` |      4.126 |         531 |  20 ms |  116 ms |
| `review` |      4.272 |         590 |  20 ms |  107 ms |

Nos endpoints de leitura e escrita, o Go ficou entre 7× e 15× acima em throughput, usando menos memória (24–54 MiB contra 115–142 MiB do PHP). No `login`, os dois ficam praticamente empatados porque o bcrypt (12 rounds) domina a CPU.

Para metodologia, consumo de CPU/banco, diferenças conhecidas e como reproduzir, veja [bench/README.md](bench/README.md).
