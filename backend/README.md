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
| `make load-check URL=<url>` | Dispara `N` requisições (`C` concorrentes) contra a URL e conta os status (veja [Rate limiting](#rate-limiting)) |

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
│   ├── api/              # Um entrypoint por endpoint (health, auth/*, leaderboard/*, matches/*, predictions/*) e o cors_preflight (OPTIONS)
│   ├── auth/
│   │   └── bearer_authorizer/  # Lambda authorizer do API Gateway (JWT)
│   └── workers/          # Workers assíncronos (veja Workers)
├── scripts/
│   ├── create-local-user/  # Cria usuário local (make local-user)
│   ├── load-check/         # Teste de carga pós-deploy do throttling (make load-check)
│   └── seed/               # Importa partidas do JSON do frontend (make seed)
├── .env.example
├── docker-compose.yml    # MongoDB local
├── samconfig.toml        # Configuração do SAM (default e prod)
├── template.yml          # Template SAM: funções, API e parâmetros
├── template_test.go      # Invariantes do template: OPTIONS, auth das rotas, throttling e CORS
├── Makefile
└── go.mod
```

Os services retornam objetos de domínio. O mapeamento para DTOs acontece nos controllers.

## Endpoints

| Método | Rota | Autenticação | Throttling (rps / burst) |
|-|-|-|-|
| `GET` | `/health` | Pública (`NONE`) | 100 / 200 (padrão) |
| `POST` | `/auth/google` | Pública (`NONE`) | 20 / 40 (`AuthThrottling*`) |
| `POST` | `/auth/refresh` | Pública (`NONE`) | 20 / 40 (`AuthThrottling*`) |
| `POST` | `/auth/logout` | Bearer token | 100 / 200 (padrão) |
| `GET` | `/auth/me` | Bearer token | 100 / 200 (padrão) |
| `GET` | `/leaderboard` | Pública (`NONE`) | 100 / 200 (padrão) |
| `GET` | `/leaderboard/{userId}` | Pública (`NONE`) | 100 / 200 (padrão) |
| `GET` | `/matches` | Pública (`NONE`) | 100 / 200 (padrão) |
| `GET` | `/matches/{matchNumber}` | Pública (`NONE`) | 100 / 200 (padrão) |
| `PUT` | `/predictions/batch` | Bearer token | 20 / 40 (`PredictionsThrottling*`) |
| `GET` | `/predictions/me` | Bearer token | 100 / 200 (padrão) |
| `GET` | `/predictions/match/{matchNumber}` | Pública (`NONE`), só partidas encerradas | 100 / 200 (padrão) |
| `PUT` | `/admin/matches/{matchNumber}/result` | Basic (`BasicAuthorizer`) | 2 / 5 (`AdminThrottling*`) |
| `OPTIONS` | todas as rotas acima | Pública (`NONE`), preflight de CORS | 100 / 200 (padrão) |

O authorizer padrão da API é o `BearerTokenAuthorizer`: uma rota só é pública se declarar `Auth.Authorizer: NONE`. As rotas públicas expõem apenas dados de leitura do bolão (partidas, ranking e palpites de partidas encerradas, com nome e foto) ou são o próprio login (`/auth/google`, `/auth/refresh`, que recebem a credencial no corpo).

Toda rota também responde `OPTIONS` (preflight de CORS) pela `CorsPreflightFunction`. Ao criar uma rota nova, adicione o evento `OPTIONS` correspondente nessa função. Uma única rota `OPTIONS /{proxy+}` não funciona: o API Gateway escolhe o recurso mais específico (por exemplo `/auth/me`) e não volta para o `/{proxy+}` quando o método não existe nele.

### Palpites

- `PUT /predictions/batch` recebe `{"predictions": [{"matchNumber": 1, "goals1": 2, "goals2": 0}]}` (até 104 itens). Cada item é validado separadamente: os válidos são salvos e os demais voltam em `rejected`, com `index`, `matchNumber`, `code` e `reason`. A resposta é `200` mesmo que todos sejam rejeitados. Os códigos são `GOALS_REQUIRED`, `INVALID_SCORE`, `MATCH_NOT_FOUND`, `PREDICTION_CLOSED` e `DUPLICATED_MATCH`.
- `GET /predictions/me` aceita os filtros `stage` e `group`, com os mesmos valores de `GET /matches`. O `summary` considera apenas os palpites filtrados.
- `GET /predictions/match/{matchNumber}` responde `403` enquanto a partida não estiver `FINISHED`.

### Validação do template

O `template_test.go` (roda no `go test ./...` e no CI) lê o `template.yml` e falha se:

- alguma rota não tiver o `OPTIONS` correspondente na `CorsPreflightFunction` (ou sobrar `OPTIONS` sem rota);
- uma rota for criada, removida ou mudar de authorizer sem atualizar a tabela revisada `expectedRouteAuth` (e esta tabela);
- um override de throttling apontar para uma rota inexistente, ou uma rota sensível (`/auth/google`, `/auth/refresh`, `/admin/*`, `PUT /predictions/batch`) ficar sem limite mais restrito que o padrão;
- as gateway responses perderem os headers de CORS ou passarem a enviar `Access-Control-Allow-Credentials`.

A fonte de verdade é o `template.yml`. Exemplos de requisição estão na coleção em `docs/postman/`.

## Workers

Lambdas sem rota HTTP, em `lambdas/workers/`:

| Worker | Disparo | O que faz |
|-|-|-|
| `sync_matches` | Diário às 06:00 UTC | Importa as partidas da football-data.org |
| `sync_results` | A cada 5 minutos | Atualiza os resultados e invoca `calculate_scores` para cada partida encerrada |
| `calculate_scores` | Invocado por `sync_results` (async) | Pontua os palpites da partida e invoca `rebuild_leaderboard` |
| `rebuild_leaderboard` | Invocado por `calculate_scores` (async) e diário às 04:00 UTC | Recalcula o ranking inteiro a partir dos palpites pontuados |

O `rebuild_leaderboard` é idempotente e pode ser invocado manualmente com `{}`. O ranking novo é montado em uma collection temporária (`leaderboard_staging_<id>`) e renomeado sobre a `leaderboard`, então a API nunca lê um ranking vazio ou parcial, mesmo com execuções simultâneas.

## Rate limiting

O throttling é configurado nos method settings do stage `Prod` do API Gateway (`MethodSettings` do `CopaGuruApi`), com valores vindos de parâmetros do template:

| Parâmetro | Padrão | Aplica-se a |
|-|-|-|
| `ApiThrottlingRateLimit` / `ApiThrottlingBurstLimit` | 100 / 200 | Cada rota+método, separadamente (`/*`, `*`) |
| `AuthThrottlingRateLimit` / `AuthThrottlingBurstLimit` | 20 / 40 | `POST /auth/google`, `POST /auth/refresh` |
| `AdminThrottlingRateLimit` / `AdminThrottlingBurstLimit` | 2 / 5 | `PUT /admin/matches/{matchNumber}/result` |
| `PredictionsThrottlingRateLimit` / `PredictionsThrottlingBurstLimit` | 20 / 40 | `PUT /predictions/batch` |

- A entrada `/*` `*` é um padrão por método: cada rota+método tem o seu próprio token bucket (100 rps / 200 de burst em `GET /matches`, outros 100/200 em `GET /leaderboard` etc.), e os overrides substituem esse padrão nas rotas listadas. Cada bucket é **compartilhado por todos os clientes** daquela rota. Ele protege as Lambdas e o MongoDB de picos, mas não é um limite por IP ou por usuário: um único cliente abusivo pode consumir a cota dos demais. Limite por IP exigiria AWS WAF (regra rate-based), que tem custo próprio.
- Acima do limite o API Gateway responde `429 Too Many Requests` sem invocar a Lambda. A gateway response `THROTTLED` devolve `{"message":"Too Many Requests"}`, `Retry-After: 1` e os headers de CORS, para o frontend conseguir ler o 429.
- Os overrides usam o `ResourcePath` com `/` codificado como `~1` (por exemplo `/auth~1google`) e precisam apontar para rotas existentes, senão a atualização do stage falha.
- Os limites por método não podem passar do limite da conta na região (padrão de 10.000 rps com burst de 5.000), e a soma do tráfego de todas as rotas e de todas as APIs da conta também fica sujeita a esse limite. O limite da conta só muda pedindo aumento de quota à AWS.
- Para mudar os valores sem alterar código, passe os parâmetros no deploy (`--parameter-overrides ApiThrottlingRateLimit=...`).

### Teste de carga pós-deploy

O `scripts/load-check` dispara `N` requisições com `C` workers concorrentes contra uma URL e mostra a contagem por status, além de quantos `429` vieram com `Access-Control-Allow-Origin`:

```bash
make load-check URL=https://<api-id>.execute-api.us-east-1.amazonaws.com/Prod/health N=600 C=100
# ou: go run ./scripts/load-check -url <url> -n 600 -c 100 -origin https://copa.guru
```

Saída esperada com os limites padrão: a maior parte `200` e uma parcela de `429`, todos com CORS. Para ver o limite restrito do auth, use `-method POST -body '{}'` contra `/auth/refresh` com `N` acima de 40 (as requisições aceitas devolvem `400`/`401`, as excedentes `429`).

Cuidados: toda requisição é cobrada e consome a mesma cota dos usuários reais. Use uma rota barata (`GET /health`), em horário sem jogos, e nunca rode o script no CI nem em loop.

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
| `API_DOMAIN_NAME` | `ApiDomainName` | Domínio customizado da API (veja [Domínio customizado](#domínio-customizado-apicopaguru)) |
| `API_CERTIFICATE_ARN` | `ApiCertificateArn` | ARN do certificado ACM em `us-east-1` para o domínio |
| `HOSTED_ZONE_ID` | `HostedZoneId` | Hosted zone do Route 53, quando o DNS estiver lá |
| `CORS_ALLOWED_ORIGINS` | `CorsAllowedOrigins` | Origens liberadas no CORS (veja [CORS](#cors)) |

Atenção: um parâmetro omitido em `--parameter-overrides` **não** volta ao padrão do template numa stack existente. O `sam deploy` envia `UsePreviousValue=True` para parâmetros omitidos, então eles mantêm o valor atual da stack; o `Default` do template só vale na criação da stack ou para parâmetros novos. Para limpar um parâmetro opcional que já tem valor, é preciso enviá-lo explicitamente vazio (ex.: um deploy manual com `--parameter-overrides ApiDomainName=""`).

Ao adicionar um parâmetro novo ao `template.yml` sem valor padrão seguro, inclua o secret correspondente no passo **Deploy** do workflow e nesta tabela.

### Deploy manual

Para um deploy manual, use `make deploy` (ou `make deploy ENV=prod`) a partir de `backend/`, ou `make backend-deploy` a partir da raiz. Pull requests que alteram `backend/` disparam o workflow `backend-build.yml`, que roda `go build` e os testes.

## CORS

O CORS é tratado nas Lambdas, não no API Gateway: a integração mock de `OPTIONS` do API Gateway só devolve um `Access-Control-Allow-Origin` fixo, e a API atende mais de uma origem.

- A lista de origens vem do parâmetro `CorsAllowedOrigins` do template (padrão `https://copa.guru,https://www.copa.guru,http://localhost:5006`), repassado às Lambdas como `CORS_ALLOWED_ORIGINS`.
- `middlewares.WithCors` envolve cada handler e devolve `Access-Control-Allow-Origin` com a origem da requisição apenas se ela estiver na lista (sempre com `Vary: Origin`). Origens fora da lista não recebem o header e o navegador bloqueia a resposta.
- A `CorsPreflightFunction` responde o `OPTIONS` de todas as rotas com a mesma regra (`Access-Control-Max-Age: 600`).
- Erros gerados pelo próprio API Gateway (`DEFAULT_4XX`, `DEFAULT_5XX` e `THROTTLED`, por exemplo um 401 do authorizer ou um 429 do throttling) ecoam o header `Origin` da requisição, para o frontend conseguir ler o erro (o 401 dispara o refresh do token, o 429 o retry). Isso contorna a allowlist apenas para essas respostas, de propósito: o API Gateway não consegue condicionar o header à lista, os corpos são mensagens genéricas sem dados de usuário, `Access-Control-Allow-Credentials` nunca é enviado e a autenticação é por header `Authorization` (sem cookies). Uma origem não autorizada só lê o que já conseguiria com `curl`. Fixar uma única origem quebraria `www.copa.guru` e o `localhost`.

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

curl -i https://api.copa.guru/matches -H "Origin: https://evil.example"
# HTTP/2 200 sem Access-Control-Allow-Origin (o navegador bloqueia a leitura)

aws apigateway get-stage --rest-api-id <api-id> --stage-name Prod --query methodSettings
# */* com 100/200, auth/google, auth/refresh e predictions/batch com 20/40, admin com 2/5
```

O output `ApiUrl` continua apontando para a URL padrão do `execute-api`, que segue funcionando; `ApiDomainUrl` mostra a URL no domínio customizado.
