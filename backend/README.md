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
| `HOSTED_ZONE_ID` | Não é lida pelo código; referência do parâmetro `HostedZoneId` do deploy (veja [Domínio customizado](#domínio-customizado-apicopaguru)) |
| `CORS_ALLOWED_ORIGINS` | Origens liberadas no CORS, separadas por vírgula. Vazia usa `https://copa.guru`, `https://www.copa.guru` e `http://localhost:5006` |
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

Ao rodar com `sam local`, as Lambdas **não** leem o `.env`. Elas recebem as variáveis pelos parâmetros do `template.yml` (`MongoDBDSN`, `MongoDBDatabaseName`, `JWTSecret`, `GoogleClientID`, `GoogleClientSecret`, `FootballDataAPIKey`, `CorsAllowedOrigins`). O `samconfig.toml`, na seção `[default.local_start_api]`, sobrescreve apenas `MongoDBDSN` (`mongodb://host.docker.internal:27017`) e `MongoDBDatabaseName` (`copa-guru`); os demais usam os valores padrão do próprio `template.yml`.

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
│   ├── api/              # Um entrypoint por endpoint (health, auth/*, leaderboard/*) e o cors_preflight (OPTIONS)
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

Toda rota também responde `OPTIONS` (preflight de CORS) pela `CorsPreflightFunction`. Ao criar uma rota nova, adicione o evento `OPTIONS` correspondente nessa função.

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

### Deploy automático (GitHub Actions)

O workflow `.github/workflows/backend-deploy.yml` roda a cada push na `main` que altere `backend/**` (ou o próprio workflow), e também pode ser disparado manualmente em **Actions > Backend Deploy > Run workflow** (`workflow_dispatch`). O fluxo é:

1. **Backend Test**: reutiliza o job do `backend-build.yml` (via `workflow_call`): `go mod verify`, `gofmt`, `go vet`, `go build` e os testes com MongoDB. Se falhar, o deploy não roda.
2. **Backend Deploy**: Go 1.25 + SAM CLI, credenciais AWS a partir dos secrets, `sam build` e `sam deploy --config-env default --no-confirm-changeset --no-fail-on-empty-changeset`, passando os parâmetros do `template.yml` via `--parameter-overrides`.

Detalhes:

- Usa a seção `[default]` do `samconfig.toml` (stack `copa-guru`, região `us-east-1`), a mesma usada por `make deploy` e pelo workflow anterior. Para apontar para a stack `copa-guru-prod`, troque `SAM_CONFIG_ENV` no workflow para `prod`.
- Os deploys são serializados (`concurrency: backend-deploy`, sem `cancel-in-progress`), para nunca interromper uma atualização do CloudFormation no meio.
- O job usa o environment `production` do GitHub. Os secrets podem ficar no repositório ou nesse environment (que também permite exigir aprovação manual antes do deploy).
- Os valores dos secrets são lidos de variáveis de ambiente, nunca são impressos, e o GitHub os mascara nos logs. Parâmetros `NoEcho` do template também aparecem ocultos na saída do `sam deploy`. O deploy falha logo no início, listando apenas os **nomes** dos secrets obrigatórios que estiverem faltando.

#### Secrets necessários

Configure em **Settings > Secrets and variables > Actions** (ou no environment `production`):

| Secret | Parâmetro do template | Descrição | Exemplo de formato |
|-|-|-|-|
| `AWS_ACCESS_KEY_ID` | (credencial AWS) | Access key de um usuário IAM com permissão para CloudFormation, Lambda, API Gateway, IAM (roles das funções), S3 (bucket do `resolve_s3`) e EventBridge. Mesmo secret usado pelo deploy do frontend | `AKIAXXXXXXXXXXXXXXXX` |
| `AWS_SECRET_ACCESS_KEY` | (credencial AWS) | Secret da access key acima | `xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx` |
| `MONGODB_DSN` | `MongoDBDSN` | Connection string do MongoDB de produção | `mongodb+srv://<usuario>:<senha>@<cluster>.mongodb.net/?retryWrites=true&w=majority` |
| `MONGODB_DATABASE_NAME` | `MongoDBDatabaseName` | Nome do database | `copa-guru` |
| `AUTH_JWT_SECRET` | `JWTSecret` | Segredo para assinar os JWTs (string aleatória longa, ex.: `openssl rand -hex 32`) | `<64 caracteres hex>` |
| `GOOGLE_CLIENT_ID` | `GoogleClientID` | Client ID do Google OAuth2 | `<id>.apps.googleusercontent.com` |
| `GOOGLE_CLIENT_SECRET` | `GoogleClientSecret` | Client secret do Google OAuth2 | `GOCSPX-xxxxxxxxxxxxxxxxxxxx` |
| `FOOTBALL_DATA_API_KEY` | `FootballDataAPIKey` | Token da API football-data.org | `<32 caracteres hex>` |
| `ADMIN_USER` | `AdminUser` | Usuário do Basic Auth das rotas de admin | `admin` |
| `ADMIN_PASSWORD` | `AdminPassword` | Senha do Basic Auth das rotas de admin | `<senha forte>` |

Os valores não podem conter barra invertida (`\`), que o parser de `--parameter-overrides` do SAM não transporta com segurança; o workflow falha com uma mensagem clara nesse caso.

#### Variáveis opcionais

Em **Settings > Secrets and variables > Actions > Variables**:

| Variável | Parâmetro do template | Descrição |
|-|-|-|
| `REBUILD_LEADERBOARD_FUNCTION_NAME` | `RebuildLeaderboardFunctionName` | Nome da Lambda de rebuild do leaderboard. Só é enviada quando a variável está definida e não vazia |
| `API_DOMAIN_NAME` | `ApiDomainName` | Domínio customizado da API (veja [Domínio customizado](#domínio-customizado-apicopaguru)) |
| `API_CERTIFICATE_ARN` | `ApiCertificateArn` | ARN do certificado ACM em `us-east-1` para o domínio |
| `HOSTED_ZONE_ID` | `HostedZoneId` | Hosted zone do Route 53, quando o DNS estiver lá |
| `CORS_ALLOWED_ORIGINS` | `CorsAllowedOrigins` | Origens liberadas no CORS (veja [CORS](#cors)) |

Atenção: um parâmetro omitido em `--parameter-overrides` **não** volta ao padrão do template numa stack existente. O `sam deploy` envia `UsePreviousValue=True` para parâmetros omitidos, então eles mantêm o valor atual da stack; o `Default` do template só vale na criação da stack ou para parâmetros novos. Para limpar um parâmetro opcional que já tem valor, é preciso enviá-lo explicitamente vazio (ex.: um deploy manual com `--parameter-overrides RebuildLeaderboardFunctionName=""`).

Ao adicionar um parâmetro novo ao `template.yml` sem valor padrão seguro, inclua o secret correspondente no passo **Deploy** do workflow e nesta tabela.

### Deploy manual

Para um deploy manual, use `make deploy` (ou `make deploy ENV=prod`) a partir de `backend/`, ou `make backend-deploy` a partir da raiz. Pull requests que alteram `backend/` disparam o workflow `backend-build.yml`, que roda `go build` e os testes.

## CORS

O CORS é tratado nas Lambdas, não no API Gateway: a integração mock de `OPTIONS` do API Gateway só devolve um `Access-Control-Allow-Origin` fixo, e a API atende mais de uma origem.

- A lista de origens vem do parâmetro `CorsAllowedOrigins` do template (padrão `https://copa.guru,https://www.copa.guru,http://localhost:5006`), repassado às Lambdas como `CORS_ALLOWED_ORIGINS`.
- `middlewares.WithCors` envolve cada handler e devolve `Access-Control-Allow-Origin` com a origem da requisição apenas se ela estiver na lista (sempre com `Vary: Origin`). Origens fora da lista não recebem o header e o navegador bloqueia a resposta.
- A `CorsPreflightFunction` responde o `OPTIONS` de todas as rotas com a mesma regra (`Access-Control-Max-Age: 600`).
- Erros gerados pelo próprio API Gateway (`DEFAULT_4XX`/`DEFAULT_5XX`, por exemplo um 401 do authorizer) ecoam o header `Origin` da requisição, para o frontend conseguir ler o erro. Essas respostas não carregam dados.

## Domínio customizado (`api.copa.guru`)

O domínio customizado é opcional e controlado por parâmetros do template. Com `ApiDomainName` vazio (padrão, e no `sam local`) nada é criado.

| Parâmetro | Descrição |
|-|-|
| `ApiDomainName` | Domínio da API, por exemplo `api.copa.guru` |
| `ApiCertificateArn` | ARN de um certificado ACM já emitido (`ISSUED`) em `us-east-1` para o domínio. Use quando o DNS não está no Route 53 |
| `HostedZoneId` | Hosted zone pública do Route 53. Quando informada, o stack cria e valida o certificado e cria os registros `A`/`AAAA` alias sozinho |
| `CorsAllowedOrigins` | Origens liberadas no CORS (veja [CORS](#cors)) |

Com `ApiDomainName` preenchido, é obrigatório informar `ApiCertificateArn` ou `HostedZoneId` (uma regra do template bloqueia o deploy caso contrário). O domínio é edge-optimized, igual à API, por isso o certificado precisa estar em `us-east-1`. O stack cria o `AWS::ApiGateway::DomainName` e o base path mapping para o stage `Prod`.

No GitHub Actions, o `backend-deploy.yml` lê as variáveis de repositório (Settings > Secrets and variables > Actions > Variables) `API_DOMAIN_NAME`, `API_CERTIFICATE_ARN`, `HOSTED_ZONE_ID` e `CORS_ALLOWED_ORIGINS` e passa só as que estiverem preenchidas. Parâmetros não passados mantêm o valor do deploy anterior, então apagar uma variável não limpa o parâmetro no stack.

### DNS fora do Route 53 (situação atual: Cloudflare)

1. No ACM em `us-east-1`, solicite um certificado público para `api.copa.guru` com validação por DNS e crie no Cloudflare o CNAME de validação indicado pelo ACM (proxy desligado). Aguarde o status `ISSUED`.
2. Crie as variáveis `API_DOMAIN_NAME=api.copa.guru` e `API_CERTIFICATE_ARN=<ARN do certificado>`.
3. Rode o deploy (merge na `main` ou `workflow_dispatch` do Backend Deploy).
4. Copie o output `ApiDomainTarget` do stack (`aws cloudformation describe-stacks --stack-name copa-guru --query "Stacks[0].Outputs"`) e crie no Cloudflare um CNAME `api` apontando para ele, com proxy desligado (DNS only).

### DNS no Route 53

1. Crie as variáveis `API_DOMAIN_NAME=api.copa.guru` e `HOSTED_ZONE_ID=<id da hosted zone>`.
2. Rode o deploy. O stack cria o certificado, os registros de validação e o alias `api.copa.guru`. A criação do domínio edge pode levar alguns minutos.

### Verificação

Depois do deploy e da propagação do DNS:

```bash
curl -i https://api.copa.guru/health
# HTTP/2 200 e {"status":"ok"}

curl -i -X OPTIONS https://api.copa.guru/auth/me \
  -H "Origin: https://copa.guru" \
  -H "Access-Control-Request-Method: GET" \
  -H "Access-Control-Request-Headers: Authorization"
# HTTP/2 204 com Access-Control-Allow-Origin: https://copa.guru
```

O output `ApiUrl` continua apontando para a URL padrão do `execute-api`, que segue funcionando; `ApiDomainUrl` mostra a URL no domínio customizado.
