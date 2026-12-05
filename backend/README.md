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

O `docker-compose.yml` expõe o MongoDB na porta `27018` do host (`27017` dentro do container). Se for usar o container local, ajuste `MONGODB_DSN` para `mongodb://localhost:27018`.

### Variáveis no `sam local`

Ao rodar com `sam local`, as Lambdas **não** leem o `.env`. Elas recebem as variáveis pelos parâmetros do `template.yml` (`MongoDBDSN`, `MongoDBDatabaseName`, `JWTSecret`, `GoogleClientID`, `GoogleClientSecret`, `FootballDataAPIKey`). O `samconfig.toml`, na seção `[default.local_start_api]`, sobrescreve apenas `MongoDBDSN` (`mongodb://localhost:27017`) e `MongoDBDatabaseName` (`copa-guru`); os demais usam os valores padrão do próprio `template.yml`.

Cada Lambda roda em um container Docker, onde `localhost` é o próprio container e não a sua máquina. Para que a API local alcance o MongoDB do Docker Compose (porta `27018` do host), passe o DSN apontando para o host:

```bash
make build
sam local start-api --parameter-overrides MongoDBDSN=mongodb://host.docker.internal:27018
```

Outra opção é editar `parameter_overrides` em `[default.local_start_api]` no `samconfig.toml` localmente, sem versionar a mudança. Com o valor atual do `samconfig.toml`, `make run` sobe a API, mas os endpoints que acessam o banco falham.

## Comandos

Execute a partir de `backend/`:

| Comando | Descrição |
|-|-|
| `make up` | Sobe o MongoDB 7 local com Docker Compose |
| `make down` | Para o MongoDB local |
| `make build` | Limpa `.aws-sam/` e executa `sam build` |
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
cp .env.example .env    # ajuste MONGODB_DSN para mongodb://localhost:27018
make up
make db:init
make db:indexes
make seed
make local-user CREDS=usuario@example.com:senha-local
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

## Deploy

O deploy é feito pelo GitHub Actions (`.github/workflows/backend-deploy.yml`): merges na `main` executam `sam build && sam deploy`. Pull requests que alteram `backend/` disparam o workflow `backend-build.yml`, que roda `go build` e os testes.

## Inconsistências conhecidas

- O `docker-compose.yml` publica o MongoDB na porta `27018` do host, mas `.env.example` e `samconfig.toml` usam `27017`.
- O `samconfig.toml` aponta o `sam local` para `mongodb://localhost:27017`, que dentro do container da Lambda não alcança o MongoDB do host. Use o override descrito em [Variáveis no `sam local`](#variáveis-no-sam-local).
- O `docker-compose.yml` monta `./scripts/init-mongo.js`, arquivo que não existe. Use `make db:init` e `make db:indexes`.
- `make backend-deploy` (raiz) chama um target `deploy` que não existe no `backend/Makefile`. O deploy é feito pelo GitHub Actions.
