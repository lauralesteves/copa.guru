# Copa.Guru Frontend

Single-page application do Copa.Guru feita com React 19, TypeScript e Vite, com visualizações em D3 e Three.js. Publicada em AWS S3 + CloudFront.

## Pré-requisitos

- [Bun](https://bun.sh/) 1.x (gerenciador de pacotes e runtime dos scripts; o lockfile é o `bun.lock`)
- AWS CLI com credenciais configuradas, apenas para deploy

## Instalação

```bash
bun install
```

O script `prepare` do `package.json` instala o hook `pre-push` do repositório (`scripts/pre-push` na raiz), que roda o build do frontend e/ou do backend antes de cada push quando há mudanças neles.

## Variáveis de ambiente

O Vite lê variáveis com prefixo `VITE_` de arquivos `.env*` em `frontend/` (veja a [documentação do Vite](https://vite.dev/guide/env-and-mode)). Para desenvolvimento local, crie um `.env.local` (ignorado pelo git):

```bash
VITE_API_URL=http://localhost:3000
VITE_GOOGLE_CLIENT_ID=<client-id>.apps.googleusercontent.com
```

| Variável | Descrição |
|-|-|
| `VITE_API_URL` | URL base da API do backend, sem barra no final. Padrão: `http://localhost:3000` (`make run` do backend). Precisa ser definida no build de produção |
| `VITE_GOOGLE_CLIENT_ID` | Client ID OAuth 2.0 (tipo "Aplicativo da Web") do Google Cloud, o mesmo `GOOGLE_CLIENT_ID` do backend. Sem ela, o botão "Entrar com Google" aparece desabilitado. Precisa ser definida no build de produção |

Em produção, o workflow `frontend-deploy.yml` lê as duas das variáveis de repositório do GitHub (Settings > Secrets and variables > Actions > Variables) com os mesmos nomes. Se alguma faltar, o deploy segue, mas registra um aviso no log.

## Comandos

### Make

Execute a partir de `frontend/`:

| Comando | Descrição |
|-|-|
| `make server` | Servidor de desenvolvimento em [http://localhost:5006](http://localhost:5006) |
| `make build` | Build de produção em `dist/` |
| `make deploy` | Faz o build, sincroniza `dist/` com o bucket S3 `copa.guru` e invalida o cache do CloudFront |
| `make clean` | Remove o diretório `dist/` |

No `make deploy`, assets recebem cache de 1 ano (`immutable`) e HTML, `robots.txt`, `site.webmanifest`, `ai.txt` e `humans.txt` recebem cache de 1 hora. O ID da distribuição do CloudFront é descoberto automaticamente via AWS CLI.

A partir da raiz do repositório também existem os atalhos `make frontend-server`, `make frontend-build` e `make frontend-deploy`.

### Scripts do package.json

| Comando | Descrição |
|-|-|
| `bun run dev` | Servidor de desenvolvimento do Vite (porta padrão) |
| `bun run build` | Type check (`tsc -b`), build do Vite e geração dos HTMLs por idioma |
| `bun run preview` | Serve o build de `dist/` localmente |
| `bun run check` | Lint e formatação com Biome (aplica as correções) |
| `bun run test` | Testes com Vitest |

## Estrutura do projeto

```
frontend/
├── public/
│   ├── data/
│   │   └── worldcup2026.json   # Seleções, grupos e partidas (também usado pelo seed do backend)
│   ├── images/
│   │   ├── flags/              # Bandeiras em 48px, 96px e SVG
│   │   └── ...                 # Logo, imagens Open Graph e do easter egg
│   └── ...                     # Favicons, site.webmanifest, browserconfig.xml
├── scripts/
│   └── generate-html.ts        # Gera um index.html por rota/idioma com meta tags traduzidas
├── src/
│   ├── components/
│   │   ├── 3d/                 # Cenas Three.js (estádio, troféu, partículas)
│   │   ├── Auth/               # Sessão do usuário, login com Google e callback OAuth
│   │   ├── Footer/
│   │   ├── GithubCorner/
│   │   ├── Globe/              # Globo 3D com as seleções classificadas
│   │   ├── Groups/             # Fase de grupos: cards, classificação, diagrama de acordes
│   │   ├── Hero/
│   │   ├── Knockout/           # Mata-mata: chave 2D/3D, grafo, pódio
│   │   ├── Legal/              # Política de privacidade e termos de uso
│   │   ├── Navbar/             # Navegação, menu mobile e seletor de idioma
│   │   ├── Predictions/        # Palpites, cards compartilháveis e página /palpites
│   │   ├── Stats/              # Gráficos radar de comparação
│   │   ├── Teams/              # Grade de seleções com filtro por confederação
│   │   ├── ui/                 # Componentes genéricos (Flag, skeleton, contador)
│   │   └── EasterEgg.tsx
│   ├── data/                   # Fetch do JSON e constantes (grupos, partidas, seleções, coordenadas)
│   ├── hooks/                  # Hooks customizados (dados, palpites, classificação, auth, Konami Code)
│   ├── i18n/                   # Traduções, contexto de locale e meta tags
│   ├── lib/                    # API client, tokens de sessão, config do login Google, classificação e mata-mata
│   ├── types/                  # Tipos TypeScript
│   ├── App.tsx                 # Rotas
│   ├── main.tsx                # Entrypoint
│   └── index.css               # Estilos globais (Tailwind CSS 4)
├── biome.json
├── index.html
├── package.json
├── tsconfig.json
├── vite-env.d.ts
├── vite.config.ts
└── Makefile
```

## Rotas e idiomas

| Rota | Conteúdo |
|-|-|
| `/` | Home em português |
| `/en` | Home em inglês |
| `/es` | Home em espanhol |
| `/privacidade` | Política de privacidade |
| `/termos` | Termos de uso |
| `/palpites` | Login com Google para visitantes; para usuários logados, resumo e formulário de palpites |
| `/palpites/callback` | Retorno do login com Google no fluxo por redirecionamento |
| `/palpites/leaderboard` | Ranking dos participantes |
| `/palpites/jogo/:id` | Palpites de todos para um jogo encerrado (`:id` é o número do jogo) |

As rotas de `/palpites` também existem com os prefixos `/en` e `/es`; `/privacidade` e `/termos` só existem em português.

As traduções ficam em `src/i18n/translations.ts`. Após o build do Vite, `scripts/generate-html.ts` gera um HTML para cada rota acima, em cada idioma, com título, descrição e tags Open Graph no idioma correto. A exceção é `/palpites/jogo/:id`, que é dinâmica: em um acesso direto, o CloudFront responde com o `index.html` da raiz (título e descrição em português) e o app abre a rota certa.

Fora da home, os links de seção da navbar levam a `/#secao`; `src/hooks/useRouteScroll.ts` posiciona a página na seção depois que ela carrega e abre as demais páginas no topo.

## API e autenticação

- `src/lib/api.ts`: client HTTP sobre `fetch` nativo. Expõe `apiRequest` e funções por domínio (`authApi`, `leaderboardApi`, `matchesApi`, `predictionsApi`), tipadas com os DTOs do backend em `src/types/api.ts`. Erros viram `ApiError` (com `status` e a mensagem do backend). O `PUT /predictions/batch` aceita ou rejeita cada item separadamente: traduza as rejeições pelo `code`, já que `reason` vem só em inglês.
- Requisições autenticadas enviam `Authorization: Bearer <accessToken>`. Em um 401, a sessão é renovada uma única vez via `POST /auth/refresh` (requisições simultâneas compartilham o mesmo refresh) e a requisição é repetida. Se o próprio refresh falhar com 401, a sessão é encerrada. Um 403 nunca dispara refresh: é uma resposta de negócio (ex.: palpites de um jogo ainda não finalizado). O `logout()` também passa pelo refresh, para revogar o refresh token no backend mesmo com o access token expirado.
- `src/lib/tokenStorage.ts`: o access token fica só em memória; o refresh token fica no `localStorage` (`copa-guru-refresh-token`).
- `src/components/Auth/AuthProvider.tsx` envolve a app em `main.tsx` e restaura a sessão ao carregar a página quando existe refresh token. Nos componentes, use `useAuth()` (`src/hooks/useAuth.ts`): `status`, `user`, `accessToken`, `isAuthenticated`, `login(code, redirectUri?)`, `logout()` e `refresh()`.

### Login com Google

- `GoogleLoginButton` (`src/components/Auth/`) usa `useGoogleLogin` do `@react-oauth/google` com `flow: 'auth-code'`: o clique abre o popup do Google e o `code` retornado é enviado para `POST /auth/google` via `useAuth().login(code)`, com `redirectUri` `postmessage` (valor exigido pelo Google para códigos obtidos no popup).
- Se o navegador bloquear o popup, o botão cai para o fluxo por redirecionamento: o Google volta para `/palpites/callback` com `code` e `state`, o `state` é conferido com o salvo no `sessionStorage` e o código é trocado com `redirectUri` igual a `<origem>/palpites/callback`.
- A URI de redirecionamento é a mesma em todos os idiomas. O idioma em uso fica no `sessionStorage` e é retomado na volta.
- `LoginPage` (logo + botão) redireciona para `/palpites`, no idioma atual, após o login. Com sessão ativa, a navbar mostra a foto e o botão "Sair"; sem sessão, mostra "Entrar".
- No Google Cloud Console, o client OAuth precisa ter em **Origens JavaScript autorizadas** cada origem do frontend (ex.: `http://localhost:5006`, `https://copa.guru`) e em **URIs de redirecionamento autorizados** `<origem>/palpites/callback` de cada uma delas.

### Formulário de palpites

- `PredictionsPage` mostra o login ou o `PredictionsDashboard` (resumo, jogos por data ou por grupo e barra de salvar). Dados, rascunhos e envio ficam em `src/hooks/usePredictionForm.ts`; as regras puras, em `predictionUtils.ts`. É independente do `usePredictions` da home, que é local e não usa a API.
- Um jogo é editável enquanto está `SCHEDULED`, não começou e tem os dois times definidos. O relógio é conferido a cada 10 segundos e ao salvar.
- Só palpites alterados e completos são enviados. Os rascunhos ficam no `sessionStorage` (`copa-guru-prediction-drafts:<userId>`) até serem salvos, então sobrevivem a falhas, a um reload e a um novo login após a sessão expirar.
- Datas e horários aparecem no fuso do navegador.
- Cards de jogos encerrados levam a `MatchPredictionsPage`, com os palpites de todos (`GET /predictions/match/{matchNumber}`, público). O backend responde 403 até o jogo terminar.

## CI/CD

Pull requests que alteram `frontend/` disparam o workflow `frontend-build.yml` (instala dependências e roda `make build`). Merges na `main` com mudanças em `frontend/` disparam o `frontend-deploy.yml`, que executa `make deploy`.
