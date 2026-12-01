# KorpDB - API de Filmes, Séries, Streaming e Classificação Indicativa (Estilo TMDb / IMDb)

API REST de alta performance desenvolvida em **Go (Golang 1.22+)** e **PostgreSQL 16**, modelada com base na arquitetura de catálogo de mídia do **TMDb (The Movie Database)** e **IMDb**.

Oferece um catálogo centralizado com metadados em português (pt-BR), classificações indicativas por país (Brasil, EUA), busca textual rápida por trigramas (`pg_trgm`), ingestão por serviços de streaming (Netflix, Max/HBO, Prime, Paramount, Disney, etc.), doramas, desenhos e emulação transparente de endpoints da **API TMDb v3 (`/3/...`)**.

---

## 1. Endereços do Serviço & Console Interativo

- **URL Pública (Produção):** `https://tmdb.kabaweb.in`
- **URL Homelab (Rede Local):** `http://192.168.1.99:8095`
- **Console Web de Busca e Testes:** `https://tmdb.kabaweb.in/` ou `http://localhost:8080/` (disponível também em `/test` ou abrindo `index.html`)
- **API Key Padrão de Acesso:** `I94J7bDzgn3ccooY7jtH17Kb5viaE1D9`

---

## 2. Características Principais

- **Console Web Integrado:** Interface gráfica Dark Theme responsiva (Bootstrap 5.3) servida diretamente pelo executável em `/` para busca de filmes, séries, doramas e streaming sem precisar de Postman ou Insomnia.
- **Emulação TMDb v3 (`/3/...`):** Suporte drop-in para aplicativos, players (Emby, Jellyfin, Kodi, etc.) e integrações que esperam a API oficial do TMDb com cache local e proxy transparente.
- **Catálogos por Streaming:** Ingestão e filtragem por plataformas como Netflix, Max (HBO), Prime Video, Disney+, Paramount+, Apple TV+ e Globoplay.
- **Coleções Especiais:** Suporte pronto para **Doramas (K-Drama)**, **Desenhos / Animações** e **Animes Japoneses**.
- **Auto-Seed na Inicialização:** Se o banco de dados estiver vazio, baixa automaticamente títulos populares do TMDb em background sem bloquear o startup.
- **Classificação Etária Normalizada:** Censura por país (`BR`: L, 10, 12, 14, 16, 18; `US`: G, PG, PG-13, R, NC-17, TV-MA).
- **Multi-Provedor:** Ingestão pontual ou em lote direto do TMDb e do IMDb/OMDb.
- **Imagem Otimizada:** Publicada no GitHub Container Registry (`ghcr.io/kabaweb/korpdb:latest`) com tamanho menor que 20MB.

---

## 3. Autenticação e Segurança

Todas as rotas sob o prefixo `/api/v1/` exigem autenticação caso a variável `API_KEY` esteja configurada no servidor. A rota `/health` é pública para probes do Docker, Kubernetes e Portainer.

Envie a chave em qualquer uma das três formas:

1. **Header HTTP (Padrão recomendado):**
   ```http
   X-API-Key: sua_chave_secreta
   ```
2. **Bearer Token:**
   ```http
   Authorization: Bearer sua_chave_secreta
   ```
3. **Query Parameter (Útil para testes rápidos via navegador):**
   ```http
   GET /api/v1/titles?api_key=sua_chave_secreta
   ```

Se a chave for omitida ou inválida quando `API_KEY` estiver ativa, a API responderá com status `401 Unauthorized`:
```json
{
  "error": "API Key inválida ou ausente. Forneça via header 'X-API-Key', 'Authorization: Bearer <key>' ou query param 'api_key'."
}
```

---

## 3. Especificação Completa dos Endpoints

### 3.1. Health Check
- **`GET /health`** (Público)
  - **Retorno:** `200 OK`
  - **Payload:** `{"status": "ok", "service": "korpdb"}`

---

### 3.2. Catálogo de Títulos

#### `GET /api/v1/titles`
Lista títulos cadastrados com paginação, filtros e busca textual.

- **Query Parameters:**
  - `page` *(inteiro, padrão `1`)*: Número da página.
  - `limit` *(inteiro, padrão `20`, máx `100`)*: Itens por página.
  - `type` *(string, opcional)*: Filtrar por tipo: `movie` ou `tv`.
  - `genre_id` *(inteiro, opcional)*: Filtrar pelo ID de um gênero (consulte `/api/v1/genres`).
  - `search` *(string, opcional)*: Busca textual no título e título original via índices trigram.
  - `sort` *(string, opcional)*: Campo de ordenação: `popularity` (padrão), `vote_average` ou `release_date`.
  - `order` *(string, opcional)*: Direção: `desc` (padrão) ou `asc`.

- **Exemplo de Resposta (`200 OK`):**
  ```json
  {
    "page": 1,
    "total_pages": 4,
    "total_results": 80,
    "results": [
      {
        "id": "1e7b99c8-04fb-4b53-a1b7-95155df9911e",
        "slug": "interstellar-2014",
        "type": "movie",
        "original_title": "Interstellar",
        "title": "Interestelar",
        "tagline": "O fim da Terra não será o fim da humanidade.",
        "overview": "As reservas naturais da Terra estão chegando ao fim...",
        "original_language": "en",
        "release_date": "2014-11-05",
        "runtime_minutes": 169,
        "status": "Released",
        "poster_path": "/gEU2QniE6E77NI6lCU6MxlNBvIx.jpg",
        "backdrop_path": "/rAiYTgg0kWnCH7qvNMakzP09Nu0.jpg",
        "vote_average": 8.4,
        "vote_count": 34800,
        "popularity": 145.2,
        "imdb_id": "tt0816692",
        "created_at": "2026-03-30T10:00:00Z",
        "updated_at": "2026-03-30T10:00:00Z"
      }
    ]
  }
  ```

#### Atalhos:
- **`GET /api/v1/movies`** — Equivalente a `GET /api/v1/titles?type=movie`.
- **`GET /api/v1/tv`** — Equivalente a `GET /api/v1/titles?type=tv`.

---

#### `GET /api/v1/titles/{idOrSlug}`
Busca os detalhes completos de um título pelo seu **UUID** ou **Slug**. Retorna também os arrays de gêneros e classificações indicativas por país.

- **Exemplo de Resposta (`200 OK`):**
  ```json
  {
    "id": "1e7b99c8-04fb-4b53-a1b7-95155df9911e",
    "slug": "interstellar-2014",
    "type": "movie",
    "original_title": "Interstellar",
    "title": "Interestelar",
    "tagline": "O fim da Terra não será o fim da humanidade.",
    "overview": "As reservas naturais da Terra estão chegando ao fim...",
    "original_language": "en",
    "release_date": "2014-11-05",
    "runtime_minutes": 169,
    "status": "Released",
    "poster_path": "/gEU2QniE6E77NI6lCU6MxlNBvIx.jpg",
    "backdrop_path": "/rAiYTgg0kWnCH7qvNMakzP09Nu0.jpg",
    "vote_average": 8.4,
    "vote_count": 34800,
    "popularity": 145.2,
    "imdb_id": "tt0816692",
    "genres": [
      { "id": 1, "name": "Ação" },
      { "id": 3, "name": "Ficção Científica" }
    ],
    "ratings": [
      {
        "country_code": "BR",
        "rating": "10",
        "descriptors": "Violência leve"
      },
      {
        "country_code": "US",
        "rating": "PG-13",
        "descriptors": "Intense perilous action and brief strong language"
      }
    ]
  }
  ```

---

#### `GET /api/v1/genres`
Retorna a lista de todos os gêneros cadastrados no banco para preenchimento de filtros e selects.

- **Exemplo de Resposta (`200 OK`):**
  ```json
  [
    { "id": 1, "name": "Ação" },
    { "id": 2, "name": "Aventura" },
    { "id": 3, "name": "Ficção Científica" },
    { "id": 4, "name": "Drama" },
    { "id": 5, "name": "Comédia" }
  ]
  ```

---

#### `POST /api/v1/titles`
Cadastra ou atualiza manualmente um título no catálogo com seus gêneros e classificações.

- **Body (JSON):**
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
    "backdrop_path": "/rLb2cw09XaxL23jeJRm7Rzg124i.jpg",
    "vote_average": 8.1,
    "vote_count": 9200,
    "popularity": 98.4,
    "imdb_id": "tt15398776",
    "genre_ids": [4],
    "ratings": [
      {
        "country_code": "BR",
        "rating": "16",
        "descriptors": "Conteúdo sexual, violência"
      }
    ]
  }
  ```
- **Retorno (`201 Created`):**
  ```json
  {
    "id": "f5e1cb24-cf56-4299-9061-0091d33454bf",
    "message": "Título gravado com sucesso"
  }
  ```

---

### 3.3. Ingestão e Sincronização Externa

#### `POST /api/v1/providers/tmdb/movie/{id}`
Importa ou atualiza um filme do TMDb pelo seu ID numérico, buscando sinopse em português, pôster, backdrop e certificações etárias (BR e US).

#### `POST /api/v1/providers/tmdb/tv/{id}`
Importa ou atualiza uma série de TV do TMDb pelo seu ID numérico com detalhes completos.

#### `POST /api/v1/providers/tmdb/batch`
Executa dump em lote de títulos do TMDb.
- **Query Parameters:**
  - `type` *(opcional, padrão `movie`)*: `movie` ou `tv`.
  - `category` *(opcional, padrão `popular`)*: `popular`, `top_rated`, `now_playing` (para filmes) ou `on_the_air` (para séries).
  - `pages` *(inteiro, padrão `1`, máx `10`)*: Quantidade de páginas do TMDb a importar (cada página traz 20 títulos).
- **Exemplo de Resposta (`200 OK`):**
  ```json
  {
    "media_type": "movie",
    "category": "popular",
    "pages": 2,
    "imported": 40,
    "errors": 0,
    "sample_ids": [157336, 693134, 1022789]
  }
  ```

#### `POST /api/v1/sync` ou `POST /api/v1/providers/tmdb/sync`
Sincroniza automaticamente lançamentos e novidades recentes de filmes e séries (`now_playing`, `upcoming`, `on_the_air`, `airing_today`). Executa upsert no banco (inserindo novos e atualizando notas/popularidade dos existentes).
- **Query Parameters:**
  - `pages` *(inteiro, padrão `1`, máx `10`)*: Quantidade de páginas a varrer para cada categoria de novidade.
- **Exemplo de Resposta (`200 OK`):**
  ```json
  {
    "total_imported": 78,
    "total_errors": 2,
    "categories": {
      "movie_now_playing": { "imported": 20, ... },
      "movie_upcoming": { "imported": 20, ... },
      "tv_on_the_air": { "imported": 19, ... },
      "tv_airing_today": { "imported": 19, ... }
    }
  }
  ```

#### `POST /api/v1/providers/omdb/{imdb_id}` (ou `/imdb/{imdb_id}`)
Importa ou enriquece um título informando o ID do IMDb (ex: `tt0816692`).

#### `POST /api/v1/providers/tmdb/discover`
Importa títulos do TMDb por catálogo de streaming, doramas, desenhos ou animes usando a poderosa API Discover do TMDb (com região Brasil `BR` pré-configurada).

- **Query Parameters:**
  - `type` *(opcional, padrão `tv`)*: `tv` (séries) ou `movie` (filmes).
  - `provider` *(opcional)*: Nome ou ID numérico da plataforma de streaming:
    - `netflix` (ID 8)
    - `max` ou `hbo` (ID 1899)
    - `prime` (ID 119)
    - `disney` (ID 337)
    - `paramount` (ID 531)
    - `apple` (ID 350)
    - `globoplay` (ID 307)
    - `crunchyroll` (ID 283)
  - `category` *(opcional)*: Coleção predefinida:
    - `dorama` ou `kdrama`: Séries coreanas (K-Drama)
    - `anime`: Animação japonesa
    - `desenhos` ou `animation`: Filmes ou séries animadas
  - `pages` *(inteiro, padrão `1`, máx `10`)*: Quantidade de páginas a consultar e ingerir.

- **Exemplo de Resposta (`200 OK`):**
  ```json
  {
    "media_type": "tv",
    "provider": "netflix",
    "category": "",
    "pages": 1,
    "imported": 20,
    "errors": 0,
    "sample_ids": [66732, 93405, 119051]
  }
  ```

---

### 3.4. Emulação da API TMDb v3 (`/3/...`)

O KorpDB atua como um servidor substituto (drop-in replacement) da API oficial do TMDb v3. As rotas sob `/3/` respondem com o mesmo formato JSON que bibliotecas e players esperam:

| Endpoint KorpDB | Descrição |
|---|---|
| `GET /3/search/movie?query=...` | Busca de filmes (tenta banco local; se vazio, busca no TMDb oficial) |
| `GET /3/search/tv?query=...` | Busca de séries (tenta banco local; se vazio, busca no TMDb oficial) |
| `GET /3/movie/{id}` | Detalhes do filme (com créditos, vídeos e certificações etárias) |
| `GET /3/tv/{id}` | Detalhes da série (com créditos, vídeos e certificações etárias) |
| `GET /3/genre/movie/list` | Lista de gêneros de filmes do TMDb |
| `GET /3/genre/tv/list` | Lista de gêneros de séries do TMDb |
| `GET /3/configuration` | Configuração de URLs e tamanhos de imagens (`image.tmdb.org`) |
| `GET /3/find/{external_id}` | Busca por ID externo do IMDb |
| `GET /3/{any...}` | Proxy transparente para a API oficial do TMDb com caching sob demanda |

---

### 3.5. Guia de Integração para Aplicações Externas

### 4.1. Exemplos com cURL

#### Listar filmes mais populares:
```bash
curl -X GET "http://localhost:8080/api/v1/titles?type=movie&sort=popularity&limit=10" \
     -H "X-API-Key: minha_chave_secreta"
```

#### Buscar por termo (ex: "Interestelar"):
```bash
curl -X GET "http://localhost:8080/api/v1/titles?search=Interestelar" \
     -H "X-API-Key: minha_chave_secreta"
```

#### Buscar detalhes completos por ID ou Slug:
```bash
curl -X GET "http://localhost:8080/api/v1/titles/interstellar-2014" \
     -H "X-API-Key: minha_chave_secreta"
```

#### Disparar dump de 3 páginas de filmes populares:
```bash
curl -X POST "http://localhost:8080/api/v1/providers/tmdb/batch?type=movie&pages=3" \
     -H "X-API-Key: minha_chave_secreta"
```

---

### 4.2. Integração com JavaScript / TypeScript / Node.js

Exemplo de serviço cliente consumindo a API usando `fetch` nativo:

```typescript
const KORP_API_URL = process.env.KORP_API_URL || 'http://localhost:8080';
const KORP_API_KEY = process.env.KORP_API_KEY || 'minha_chave_secreta';

async function fetchKorp(endpoint: string, options: RequestInit = {}) {
  const url = `${KORP_API_URL}${endpoint}`;
  const response = await fetch(url, {
    ...options,
    headers: {
      'Content-Type': 'application/json',
      'X-API-Key': KORP_API_KEY,
      ...(options.headers || {}),
    },
  });

  if (!response.ok) {
    const errorBody = await response.text();
    throw new Error(`Erro KorpDB (${response.status}): ${errorBody}`);
  }

  return response.json();
}

// 1. Listar títulos com paginação e busca
async function searchTitles(query: string, page = 1) {
  const params = new URLSearchParams({ search: query, page: String(page) });
  return await fetchKorp(`/api/v1/titles?${params}`);
}

// 2. Obter detalhes com gêneros e classificação etária
async function getTitleDetails(idOrSlug: string) {
  return await fetchKorp(`/api/v1/titles/${encodeURIComponent(idOrSlug)}`);
}

// 3. Importar do TMDb pelo ID
async function importMovieFromTMDb(tmdbId: number) {
  return await fetchKorp(`/api/v1/providers/tmdb/movie/${tmdbId}`, {
    method: 'POST',
  });
}
```

---

### 4.3. Integração com Python

Exemplo utilizando `requests`:

```python
import os
import requests

API_URL = os.getenv("KORP_API_URL", "http://localhost:8080")
API_KEY = os.getenv("KORP_API_KEY", "minha_chave_secreta")

headers = {
    "X-API-Key": API_KEY,
    "Content-Type": "application/json"
}

def search_movies(term: str, page: int = 1):
    response = requests.get(
        f"{API_URL}/api/v1/titles",
        params={"search": term, "type": "movie", "page": page},
        headers=headers,
        timeout=10
    )
    response.raise_for_status()
    return response.json()

def get_title(id_or_slug: str):
    response = requests.get(
        f"{API_URL}/api/v1/titles/{id_or_slug}",
        headers=headers,
        timeout=10
    )
    response.raise_for_status()
    return response.json()

# Teste
if __name__ == "__main__":
    results = search_movies("Avatar")
    print(f"Total encontrado: {results['total_results']}")
    for item in results['results']:
        print(f"- {item['title']} ({item['release_date']}) - Nota: {item['vote_average']}")
```

---

## 5. Auto-Seed Automático

O KorpDB possui um mecanismo inteligente de auto-seed para que a aplicação suba com dados prontos para consumo imediato:

1. Ao iniciar, a API conecta ao banco de dados e aplica as migrations.
2. O servidor HTTP é iniciado imediatamente na porta configurada (ficando disponível para healthchecks).
3. Uma rotina em segundo plano verifica se a tabela `titles` possui registros:
   - Se `COUNT(*) == 0` e `TMDB_API_KEY` estiver configurada, ela dispara a ingestão em lote das primeiras páginas de **filmes populares** e **séries populares**.
   - Se o banco já contiver registros, o processo é ignorado para não sobrecarregar ou duplicar chamadas à API do TMDb.
4. **Variáveis de Controle:**
   - `AUTO_SEED`: `true` (padrão) ou `false` para desativar.
   - `AUTO_SEED_PAGES`: Quantidade de páginas a importar no seed inicial (padrão: `2`, resultando em ~40 filmes e ~40 séries).

---

## 6. Variáveis de Ambiente

| Variável | Padrão | Descrição |
|---|---|---|
| `PORT` | `8080` | Porta onde o servidor HTTP escuta |
| `DATABASE_URL` | `postgres://korp:korp123@localhost:5432/korpdb?sslmode=disable` | String de conexão com o PostgreSQL |
| `MIGRATION_FILE` | `migrations/001_initial_schema.sql` | Arquivo SQL de migração executado no startup |
| `API_KEY` | `""` | Chave de segurança para proteção das rotas `/api/v1/*`. Se vazia, rotas ficam abertas |
| `TMDB_API_KEY` | `""` | Chave de API da The Movie Database (v3 auth) |
| `OMDB_API_KEY` | `""` | Chave de API do OMDb (Open Movie Database) |
| `AUTO_SEED` | `true` | Habilita auto-seed quando o banco estiver vazio |
| `AUTO_SEED_PAGES` | `2` | Páginas de filmes e séries populares importadas no seed |

---

## 7. Deploy no Portainer (Docker Swarm / Compose)

Utilize o arquivo `portainer-stack.yml` para criar a stack em poucos cliques:

1. No **Portainer**, vá em **Stacks > Add stack**.
2. Cole o conteúdo de `portainer-stack.yml`.
3. Ajuste as variáveis de ambiente `API_KEY`, `TMDB_API_KEY` e `OMDB_API_KEY`.
4. Clique em **Deploy the stack**.

A imagem da API é baixada automaticamente do GHCR:
```text
ghcr.io/kabaweb/korpdb:latest
```

---

## 8. Execução Local

```bash
# Clone e suba com Docker Compose
docker compose up -d --build

# Verifique os logs
docker compose logs -f api
```

Acesse: `http://localhost:8080/health` e `http://localhost:8080/api/v1/titles`.
