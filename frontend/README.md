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
│   │   ├── Footer/
│   │   ├── GithubCorner/
│   │   ├── Globe/              # Globo 3D com as seleções classificadas
│   │   ├── Groups/             # Fase de grupos: cards, classificação, diagrama de acordes
│   │   ├── Hero/
│   │   ├── Knockout/           # Mata-mata: chave 2D/3D, grafo, pódio
│   │   ├── Legal/              # Política de privacidade e termos de uso
│   │   ├── Navbar/             # Navegação, menu mobile e seletor de idioma
│   │   ├── Predictions/        # Palpites e cards compartilháveis
│   │   ├── Stats/              # Gráficos radar de comparação
│   │   ├── Teams/              # Grade de seleções com filtro por confederação
│   │   ├── ui/                 # Componentes genéricos (Flag, skeleton, contador)
│   │   └── EasterEgg.tsx
│   ├── data/                   # Fetch do JSON e constantes (grupos, partidas, seleções, coordenadas)
│   ├── hooks/                  # Hooks customizados (dados, palpites, classificação, Konami Code)
│   ├── i18n/                   # Traduções, contexto de locale e meta tags
│   ├── lib/                    # Cálculos de classificação e chaveamento do mata-mata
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

As traduções ficam em `src/i18n/translations.ts`. Após o build do Vite, `scripts/generate-html.ts` gera um HTML para cada rota acima com título, descrição e tags Open Graph no idioma correto.

## CI/CD

Pull requests que alteram `frontend/` disparam o workflow `frontend-build.yml` (instala dependências e roda `make build`). Merges na `main` com mudanças em `frontend/` disparam o `frontend-deploy.yml`, que executa `make deploy`.
