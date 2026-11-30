# KorpDB - API de Filmes, Séries e Classificação Indicativa (Estilo TMDb / IMDb)

API REST de alta performance desenvolvida em **Go (Golang 1.22+)** e **PostgreSQL 16**, modelada com base na arquitetura de catálogo de mídia do **TMDb (The Movie Database)** e **IMDb**.

---

## 1. Agente Go no OpenCode

O OpenCode **já possui um agente nativo especializado em Go**:
- **Nome:** `agente-go`
- **Skill acoplada:** `go-microservices`
- **Filosofia:** Ponytail Mode (Go Standard Library primeiro, roteamento nativo Go 1.22+, `pgxpool`, zero dependências desnecessárias, Dockerfile multi-stage com imagens < 20MB).

Para acioná-lo a qualquer momento em novas sessões ou tarefas, basta mencionar ou selecionar o subagente `agente-go`.

---

## 2. Como Funcionam as APIs do TMDb e IMDb

### TMDb (The Movie Database)
O TMDb adota uma modelagem relacional focada em catálogo e metadados comunitários:
1. **Separação Filmes vs Séries:**
   - Filmes são itens únicos com duração (`runtime`) e data de lançamento (`release_date`).
   - Séries de TV (`tv`) são hierárquicas: **Série -> Temporadas (`seasons`) -> Episódios (`episodes`)**.
2. **Classificação Etária (Content Ratings / Certifications):**
   - O TMDb não tem uma classificação universal única. Em vez disso, mantém uma lista de certificações por país (código ISO 3166-1).
   - Exemplo:
     - `BR`: `L`, `10`, `12`, `14`, `16`, `18`
     - `US`: `G`, `PG`, `PG-13`, `R`, `NC-17` (filmes) e `TV-Y`, `TV-PG`, `TV-14`, `TV-MA` (séries)
     - `GB`: `U`, `PG`, `12A`, `15`, `18`
   - No TMDb, filmes trazem isso no endpoint `/movie/{id}/release_dates`, enquanto séries trazem no endpoint `/tv/{id}/content_ratings`.
3. **Pessoas e Créditos:**
   - Uma entidade `person` é associada a produções através de tabelas relacionais (`cast` com `character` e `crew` com `department` e `job`).

### IMDb
O IMDb organiza dados por identificadores universais alfanuméricos:
- Títulos usam prefixo `tt` (ex: `tt0111161`).
- Pessoas usam prefixo `nm` (ex: `nm0000233`).
- **Parental Guide:** Além da classificação por país, o IMDb detalha severidade por categoria (ex: Sexo e Nudez: Leve; Violência: Moderada; Drogas: Nenhuma).

---

## 3. Arquitetura da Solução KorpDB

### Por que Go?
- **Desempenho e Concorrência:** O `net/http` nativo gerencia milhares de conexões simultâneas com goroutines leves (~2KB por conexão).
- **Sem Frameworks Pesados:** A partir do Go 1.22, o `http.ServeMux` suporta métodos (`GET`, `POST`) e parâmetros na rota (`/titles/{id}`) nativamente.
- **pgx/v5:** Driver PostgreSQL mais rápido do ecossistema Go com pool de conexões robusto (`pgxpool`) e suporte a batching.

### Estrutura de Diretórios
```text
korpdb/
├── cmd/
│   └── api/
│       └── main.go              # Ponto de entrada, configuração e graceful shutdown
├── internal/
│   ├── database/
│   │   └── db.go                # Pool de conexões pgx e migrações
│   ├── handler/
│   │   └── title_handler.go     # Rotas HTTP e respostas JSON
│   ├── model/
│   │   └── model.go             # Structs de domínio (Filmes, Séries, Ratings)
│   └── repository/
│       └── title_repo.go        # Queries SQL otimizadas
├── migrations/
│   └── 001_initial_schema.sql   # DDL completo do PostgreSQL + Dados de teste
├── Dockerfile                   # Build multi-stage enxuto (< 20MB)
├── docker-compose.yml           # Stack completa (Postgres 16 + API Go)
├── go.mod                       # Módulo Go
└── README.md
```

---

## 4. Modelagem do Banco de Dados (PostgreSQL)

O schema implementa:
1. `titles`: Tabela unificada para filmes e séries (`type: 'movie' | 'tv'`).
2. `content_ratings`: Classificação indicativa normalizada por país (Brasil, EUA, etc.) e descritores de conteúdo.
3. `genres` e `title_genres`: N:N de gêneros.
4. `seasons` e `episodes`: Suporte completo a temporadas e episódios de séries.
5. `people`, `title_cast` e `title_crew`: Elenco e equipe técnica.
6. **Índices de Alta Performance:** Extensão `pg_trgm` para busca rápida por aproximação/trigramas em títulos.

---

## 5. Endpoints da API

| Método | Rota | Descrição |
|---|---|---|
| `GET` | `/health` | Health check da API (público) |
| `GET` | `/api/v1/genres` | Lista todos os gêneros disponíveis |
| `GET` | `/api/v1/titles` | Lista títulos com paginação e busca (`?page=1&limit=20&search=termo&type=movie`) |
| `GET` | `/api/v1/movies` | Atalho para listagem de filmes |
| `GET` | `/api/v1/tv` | Atalho para listagem de séries |
| `GET` | `/api/v1/titles/{id}` | Busca título completo por UUID ou Slug (inclui gêneros e classificações) |
| `GET` | `/api/v1/titles/{id}/ratings` | Classificações etárias por país do título |
| `POST` | `/api/v1/titles` | Cadastra novo título com seus gêneros e classificações |
| `POST` | `/api/v1/providers/tmdb/movie/{id}` | Importa filme do TMDb pelo ID com sinopse em PT e censura BR/US |
| `POST` | `/api/v1/providers/tmdb/tv/{id}` | Importa série do TMDb pelo ID com censura e dados completos |
| `POST` | `/api/v1/providers/tmdb/batch?type=movie&category=popular&pages=2` | **Dump em lote** de filmes ou séries populares/top_rated direto do TMDb |
| `POST` | `/api/v1/providers/omdb/{imdb_id}` | Importa título direto pelo ID do IMDb via OMDb (ex: `tt0816692`) |
| `POST` | `/api/v1/providers/imdb/{imdb_id}` | Alias de integração IMDb (via OMDb) |

### Exemplo de Payload para Cadastro (`POST /api/v1/titles`):
```json
{
  "slug": "oppenheimer-2023",
  "type": "movie",
  "original_title": "Oppenheimer",
  "title": "Oppenheimer",
  "tagline": "O mundo mudará para sempre.",
  "overview": "A história do físico americano J. Robert Oppenheimer.",
  "original_language": "en",
  "release_date": "2023-07-20",
  "runtime_minutes": 180,
  "status": "Released",
  "poster_path": "/c05417gE47v8yv1YFkU3Z2F8dDk.jpg",
  "genre_ids": [3],
  "ratings": [
    {
      "country_code": "BR",
      "rating": "16",
      "descriptors": "Violência, Conteúdo Sexual, Nudez"
    },
    {
      "country_code": "US",
      "rating": "R",
      "descriptors": "Some sexuality, nudity and language"
    }
  ]
}
```

---

## 6. Autenticação e Segurança (API Key)

Todas as rotas sob `/api/v1/*` podem ser protegidas com a variável de ambiente `API_KEY`. Se `API_KEY` for configurada, as requisições devem enviar a chave em qualquer um dos seguintes formatos:

1. **Header HTTP (Recomendado):**
   ```http
   X-API-Key: sua_chave_secreta
   ```
2. **Bearer Token:**
   ```http
   Authorization: Bearer sua_chave_secreta
   ```
3. **Query Parameter:**
   ```http
   ?api_key=sua_chave_secreta
   ```

> A rota `/health` é pública para permitir health checks do Docker, Portainer ou orquestradores.

---

## 7. Deploy no Portainer (Stack)

O arquivo `portainer-stack.yml` já está pronto para deploy direto:

1. No **Portainer**, navegue até **Stacks > Add stack**.
2. Selecione **Web editor** e cole o conteúdo de `portainer-stack.yml`.
3. Configure as variáveis de ambiente ou utilize os defaults:
   - `API_KEY`: chave para proteção das rotas.
   - `TMDB_API_KEY`: chave da API do TMDb.
   - `OMDB_API_KEY`: chave da API do OMDb.
4. Clique em **Deploy the stack**.

A imagem da API é baixada automaticamente do GitHub Container Registry:
`ghcr.io/kabaweb/korpdb:latest`

---

## 8. Como Executar

### Opção 1: Via Docker Compose (Ambiente Local)
Certifique-se de que o Docker esteja ativo e execute na raiz do projeto:
```bash
docker compose up -d --build
```
A API estará pronta em `http://localhost:8080` e o PostgreSQL em `localhost:5432`.

### Opção 2: Localmente
Com o PostgreSQL rodando localmente na porta 5432:
```bash
# Definir URL de conexão e chaves
export DATABASE_URL="postgres://korp:korp123@localhost:5432/korpdb?sslmode=disable"
export API_KEY="sua_chave_secreta"
export TMDB_API_KEY="sua_chave_tmdb"
export OMDB_API_KEY="sua_chave_omdb"

# Executar a aplicação
go run ./cmd/api
```
