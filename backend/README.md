# Copa.Guru Backend

API do Copa.Guru escrita em Go, executada em AWS Lambda atrás do API Gateway e provisionada com AWS SAM. Os dados ficam no MongoDB.

## Pré-requisitos

- [Go](https://go.dev/) 1.25+ (versão declarada no `go.mod`)
- [AWS SAM CLI](https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/install-sam-cli.html)
- [Docker](https://www.docker.com/) (MongoDB local via Docker Compose e `sam local`)
- [mongosh](https://www.mongodb.com/docs/mongodb-shell/) (usado pelos comandos `make db:*`)
- [mockgen](https://github.com/uber-go/mock) (`go install go.uber.org/mock/mockgen@latest`), apenas para regenerar mocks
- AWS CLI com credenciais configuradas, apenas para deploy

## Configuração

Os comandos que acessam o banco (`db:*`, `seed`, `local-user`) leem as variáveis de um arquivo `.env` na raiz do `backend/`. Crie o seu a partir do exemplo:

```bash
cp .env.example .env
```

Variáveis presentes no `.env.example`:

| Variável | Descrição |
|-|-|
| `MONGODB_DSN` | String de conexão do MongoDB |
| `MONGODB_DATABASE_NAME` | Nome do banco (padrão `copa-guru`) |
| `AUTH_JWT_SECRET` | Segredo usado para assinar os JWTs |
| `AWS_REGION` | Região AWS |
| `HOSTED_ZONE_ID` | Reservada; ainda não é lida pelo código |
| `S3_STATIC_BUCKET` | Reservada; ainda não é lida pelo código |
| `CLOUDFRONT_STATIC_URL` | Reservada; ainda não é lida pelo código |

Variáveis lidas pelo código que não estão no `.env.example` (adicione ao `.env` se precisar delas):

| Variável | Descrição |
|-|-|
| `GOOGLE_CLIENT_ID` | Client ID do Google OAuth2 |
| `GOOGLE_CLIENT_SECRET` | Client secret do Google OAuth2 |
| `FOOTBALL_DATA_API_KEY` | Chave da API football-data.org |

Nunca versione o `.env` nem coloque credenciais reais em exemplos.

O padrão do projeto é um MongoDB nativo em `localhost:27017` (valor usado no `.env.example`, no `samconfig.toml` e nos testes). Como alternativa, o `docker-compose.yml` sobe um MongoDB em container publicado na porta `27018` do host (`27017` dentro do container), de propósito, para não conflitar com um `mongod` nativo. Se for usar o container, ajuste `MONGODB_DSN` para `mongodb://localhost:27018`.

### Variáveis no `sam local`

Ao rodar com `sam local`, as Lambdas **não** leem o `.env`. Elas recebem as variáveis pelos parâmetros do `template.yml` (`MongoDBDSN`, `MongoDBDatabaseName`, `JWTSecret`, `GoogleClientID`, `GoogleClientSecret`, `FootballDataAPIKey`). O `samconfig.toml`, na seção `[default.local_start_api]`, sobrescreve apenas `MongoDBDSN` (`mongodb://host.docker.internal:27017`) e `MongoDBDatabaseName` (`copa-guru`); os demais usam os valores padrão do próprio `template.yml`.

Cada Lambda roda em um container Docker, onde `localhost` é o próprio container e não a sua máquina. Por isso o `samconfig.toml` usa `host.docker.internal`, que aponta para o host. Com o MongoDB nativo em `27017`, `make run` funciona sem nenhum override.

Se estiver usando o MongoDB do Docker Compose (porta `27018` do host), passe o DSN na linha de comando:

```bash
make build
sam local start-api --parameter-overrides MongoDBDSN=mongodb://host.docker.internal:27018
```

## Comandos

Execute a partir de `backend/`:

| Comando | Descrição |
|-|-|
| `make up` | Sobe o MongoDB 7 local com Docker Compose |
| `make down` | Para o MongoDB local |
| `make build` | Limpa `.aws-sam/` e executa `sam build` |
| `make deploy` | Executa `sam build && sam deploy` com a config `default` do `samconfig.toml` (pede confirmação do changeset) |
| `make deploy ENV=prod` | Mesmo fluxo, usando a config `prod` (`--config-env prod`) |
| `make run` | Faz o build e sobe a API com `sam local start-api` (porta 3000) |
| `make test` | Roda `go test -race -cover ./...` |
| `make test-ci` | Roda os testes sem cache, com `-failfast` e `-parallel=4` |
| `make mocks` | Regenera os mocks (`go generate ./...` com mockgen) |
| `make clean` | Remove o diretório `.aws-sam/` |
| `make db:init` | Cria as collections (`docs/mongodb/init.mongodb.js`) |
| `make db:indexes` | Cria os índices (`docs/mongodb/indexes.mongodb.js`) |
| `make db:seed` | Popula o banco com dados de teste (`docs/mongodb/seeds.mongodb.js`) |
| `make seed` | Importa as partidas de `frontend/public/data/worldcup2026.json` como `SCHEDULED` |
| `make seed RESULTS=1` | Importa as partidas com os placares do JSON e as marca como `FINISHED` |
| `make local-user CREDS=email:senha` | Cria um usuário local com senha (hash bcrypt) |

A partir da raiz do repositório também existem atalhos com prefixo `backend-` (`make backend-up`, `make backend-run`, `make backend-test`, `make backend-db-init` etc.). Veja o `Makefile` da raiz.

### Fluxo local típico

```bash
cp .env.example .env    # MongoDB nativo em localhost:27017
make db:init
make db:indexes
make seed
make local-user CREDS=usuario@example.com:senha-local
make run
```

Com o MongoDB do Docker Compose, ajuste `MONGODB_DSN` para `mongodb://localhost:27018` no `.env`, rode `make up` antes de `make db:init` e troque `make run` por:

```bash
make build
sam local start-api --parameter-overrides MongoDBDSN=mongodb://host.docker.internal:27018
```

A API fica disponível em [http://localhost:3000](http://localhost:3000). Health check: `GET /health`.

## Estrutura do projeto

```
backend/
├── docs/
│   ├── mongodb/          # Scripts mongosh: init, indexes e seeds
│   └── postman/          # Coleção Postman e ambientes Local e Prod
├── internal/
│   ├── config/           # Configuração via variáveis de ambiente e conexão MongoDB
│   ├── controllers/      # Handlers HTTP, validação de entrada e documentação dos endpoints
│   ├── middlewares/      # Helpers HTTP, erros de serviço e helpers do bearer authorizer
│   ├── models/           # Modelos de domínio e DTOs
│   ├── repositories/     # Interfaces e implementações dos repositórios MongoDB (com mocks)
│   └── services/         # Regras de negócio: auth, scoring e leaderboard
│       └── external/
│           └── google_oauth/  # Adapter e service do Google OAuth2
├── lambdas/
│   ├── api/              # Um entrypoint por endpoint (health, auth/*, leaderboard/*)
│   ├── auth/
│   │   └── bearer_authorizer/  # Lambda authorizer do API Gateway (JWT)
│   └── workers/          # Reservado para workers assíncronos (ainda vazio)
├── scripts/
│   ├── create-local-user/  # Cria usuário local (make local-user)
│   └── seed/               # Importa partidas do JSON do frontend (make seed)
├── .env.example
├── docker-compose.yml    # MongoDB local
├── samconfig.toml        # Configuração do SAM (default e prod)
├── template.yml          # Template SAM: funções, API e parâmetros
├── Makefile
└── go.mod
```

Os services retornam objetos de domínio. O mapeamento para DTOs acontece nos controllers.

## Endpoints

| Método | Rota | Autenticação |
|-|-|-|
| `GET` | `/health` | Pública |
| `POST` | `/auth/google` | Pública |
| `POST` | `/auth/refresh` | Pública |
| `POST` | `/auth/logout` | Bearer token |
| `GET` | `/auth/me` | Bearer token |
| `GET` | `/leaderboard` | Pública |
| `GET` | `/leaderboard/{userId}` | Pública |

A fonte de verdade é o `template.yml`. Exemplos de requisição estão na coleção em `docs/postman/`.

## Testes e mocks

Os testes ficam ao lado do código (`*_test.go`). Os mocks (`*_mock.go`) são gerados pelo mockgen a partir das diretivas `//go:generate` no topo de cada arquivo de interface. Depois de alterar uma interface, rode `make mocks`.

Os testes de integração dos repositórios (`internal/repositories`) usam um MongoDB real e são pulados quando ele não está acessível (é o caso do CI). A conexão pode ser ajustada por variáveis de ambiente:

| Variável | Descrição |
|-|-|
| `MONGODB_TEST_DSN` | String de conexão usada nos testes (padrão `mongodb://localhost:27017`) |
| `MONGODB_TEST_DATABASE_NAME` | Banco usado nos testes, apagado ao fim de cada teste (padrão `copa_guru_test`) |

Ao rodar testes em paralelo (por exemplo, em vários worktrees), use um banco diferente em cada execução:

```bash
MONGODB_TEST_DATABASE_NAME=copa_guru_test_meu_branch go test -race ./...
```

## Deploy

O deploy é feito pelo GitHub Actions (`.github/workflows/backend-deploy.yml`): merges na `main` executam `sam build && sam deploy`. Para um deploy manual, use `make deploy` (ou `make deploy ENV=prod`) a partir de `backend/`, ou `make backend-deploy` a partir da raiz. Pull requests que alteram `backend/` disparam o workflow `backend-build.yml`, que roda `go build` e os testes.
