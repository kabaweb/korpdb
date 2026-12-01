# 🎬 Korp TV — Guia Completo de Metadados e Classificação Etária

Este documento detalha o funcionamento, as fontes de dados, o algoritmo de identificação, as regras de classificação indicativa (ClassInd) e o passo a passo de configuração de metadados para filmes e séries no ecossistema **Korp TV** (Aplicativo Android, Web Player e Portal de Gerenciamento).

---

## 1. Visão Geral da Arquitetura

O ecossistema adota uma estratégia de metadados em **dois níveis (Two-Tier Architecture)** para garantir velocidade imediata e enriquecimento visual gradual:

```
┌─────────────────────────────────────────────────────────────┐
│                   Provedor IPTV (Xtream Codes)              │
│       • Títulos, URLs de vídeo, categorias, IDs brutos      │
└──────────────────────────────┬──────────────────────────────┘
                               │
                               ▼
 ┌───────────────────────────────────────────────────────────┐
 │ Nível 1: Metadados Nativos (Zero Configuração Externa)    │
 │ • Sinopse e capa fornecidas diretamente pelo servidor     │
 │ • Nota média e duração vindas do Xtream                   │
 └─────────────────────────────┬─────────────────────────────┘
                               │ (Se TMDB / OMDb configurados)
                               ▼
 ┌───────────────────────────────────────────────────────────┐
 │ Nível 2: Metadados Enriquecidos (TMDB + OMDb)             │
 │ • Pôsteres oficiais e Backdrops 16:9 em alta definição    │
 │ • Sinopses em Português do Brasil (pt-BR)                 │
 │ • Classificação Indicativa oficial do Brasil (L, 10..18)  │
 │ • Avaliações IMDb e Rotten Tomatoes (%)                   │
 │ • Elenco com fotos, diretores e trailers do YouTube       │
 └───────────────────────────────────────────────────────────┘
```

---

## 2. De Onde Vêm os Dados (Fontes)

### 2.1. Xtream Codes API (Provedor IPTV)
Utilizado para listar os canais, filmes (VOD) e séries.
* **Endpoints consumidos:**
  * `player_api.php?action=get_vod_info&vod_id={id}`
  * `player_api.php?action=get_series_info&series_id={id}`
* **Informações obtidas nativamente:**
  * Nome do título, ano bruto, duração (em minutos ou segundos).
  * Capa original (`cover_big` ou `stream_icon`).
  * Sinopse básica (`plot`), elenco bruto (`cast`), diretor e gênero do provedor.
  * `rating_5based` ou `rating` (0 a 10).
  * Código do trailer no YouTube (`youtube_trailer`).

---

### 2.2. The Movie Database (TMDB)
Principal serviço de metadados ricos e identificação oficial de conteúdo.
* **Endpoints consumidos:**
  * Busca de Filmes: `/3/search/movie?query={titulo}&year={ano}&language=pt-BR`
  * Busca de Séries: `/3/search/tv?query={titulo}&first_air_date_year={ano}&language=pt-BR`
  * Detalhes de Filme: `/3/movie/{id}?language=pt-BR&append_to_response=release_dates,videos,credits`
  * Detalhes de Série: `/3/tv/{id}?language=pt-BR&append_to_response=content_ratings,videos,credits`
* **Informações obtidas:**
  * Pôsteres verticais (`/t/p/w500/...`) e backdrops horizontais 16:9 (`/t/p/w780/...`).
  * Sinopse oficial traduzida para Português do Brasil.
  * Gêneros estruturados (IDs oficiais do TMDB).
  * Elenco completo com fotos e personagens, além de diretores.
  * Chave do trailer oficial no YouTube (`trailerKey`).
  * **Classificação Indicativa oficial brasileira** (veja a Seção 3).
* **Algoritmo de Correspondência Inteligente (`MatchLogic` & `Meta.kt`):**
  * Limpeza de ruídos no título (remoção de tags como `[FHD]`, `4K`, `LEG`, `DUBLADO`, `(2024)`).
  * Comparação aproximada entre título brasileiro e título original.
  * Filtro pelo ano de lançamento informado pelo provedor.
  * Desempate por quantidade de votos (`votes` no TMDB), garantindo que grandes produções tenham prioridade sobre filmes homônimos desconhecidos.

---

### 2.3. OMDb API (Open Movie Database)
Serviço complementar para notas de avaliação internacionais.
* **Endpoints consumidos:**
  * `https://www.omdbapi.com/?i={imdb_id}&apikey={key}`
* **Informações obtidas:**
  * Nota numérica oficial do IMDb (ex: `8.4/10`) e contagem de votos.
  * Nota do Rotten Tomatoes (Tomatometer em percentual, ex: `94%`).
  * Classificação etária dos Estados Unidos (`Rated`: ex. `PG-13`, `R`) usada como fallback secundário caso o TMDB não possua a classificação brasileira.

---

## 3. Classificação Etária (ClassInd Brasil)

O sistema segue as diretrizes do Ministério da Justiça do Brasil (**ClassInd**), reconhecendo e padronizando as certificações oficiais.

### 3.1. Como o Sistema Descobre a Idade
1. **Para Séries:** Inspeciona o bloco `content_ratings` do TMDB:
   * Procura o registro cujo código de país seja `BR` (`iso_3166_1 == "BR"`).
   * Se não encontrar o Brasil, captura a classificação norte-americana (`US`).
2. **Para Filmes:** Inspeciona o array `release_dates` do TMDB:
   * Procura a entrada onde `iso_3166_1 == "BR"`.
   * Extrai o campo `certification`. Se vazio, faz fallback para `US`.
3. **Fallback OMDb:** Caso o TMDB não forneça certificação, o campo `Rated` do OMDb é avaliado e convertido.

---

### 3.2. Badges Visuais e Cores Oficiais
No aplicativo Android e na interface, as etiquetas de classificação indicativa são renderizadas automaticamente com suas cores e siglas padronizadas:

| Sigla | Faixa Etária | Cor Hex | Equivalências Mapeadas |
| :---: | :--- | :---: | :--- |
| **L** | Livre para todos os públicos | `#00A859` (Verde) | `L`, `LIVRE`, `AL`, `G`, `TV-G`, `TV-Y`, `ALL`, `0` |
| **10** | Não recomendado para menores de 10 anos | `#0099FF` (Azul claro) | `10`, `10+`, `PG`, `TV-PG`, `TV-Y7` |
| **12** | Não recomendado para menores de 12 anos | `#FFCC00` (Amarelo) | `12`, `12+`, `12A` |
| **14** | Não recomendado para menores de 14 anos | `#FF6600` (Laranja) | `14`, `14+`, `PG-13`, `TV-14` |
| **16** | Não recomendado para menores de 16 anos | `#FF0000` (Vermelho) | `16`, `16+`, `M` |
| **18** | Não recomendado para menores de 18 anos | `#000000` (Preto c/ borda) | `18`, `18+`, `R`, `NC-17`, `TV-MA`, `XXX`, `A` |

* **Ativar/Desativar Exibição:** A exibição dos selos de classificação etária pode ser ligada ou desligada globalmente pelo Portal ou localmente no aparelho (`Config.showAgeRating`).

---

## 4. Controle Parental e Proteção por Senha (PIN)

O ecossistema implementa proteção contra conteúdos adultos e restrição de acesso por meio de regras combinadas no backend e no cliente.

### 4.1. Detecção Automática de Conteúdo Adulto (`ParentalLogic.kt`)
Mesmo que o provedor IPTV não classifique adequadamente seus grupos, o sistema analisa os nomes de categorias e títulos utilizando regex estrito:
* **Palavras-chave de Grupo:** `xxx`, `porn`, `adult`, `erotic`, `erotik`, `sex`, `nsfw`, `hentai`, `erwachsene`, `fsk 18`, `ab 18`, `for adults`, `18+`.
* **Palavras-chave no Título:** `xxx`, `porn*`, `hentai`, `nsfw`, `18+`, `[adult]`, `(adult)`.

### 4.2. Modos de Ocultação
* **Ocultar da Tela Inicial (`homeHide = true`):**
  * Conteúdos adultos nunca aparecem nas trilhas em destaque, carrosséis de novidades ou recomendações da Home.
  * Continuam acessíveis apenas navegando manualmente até a respectiva categoria no menu de canais/filmes.
* **Ocultar de Todo o Aplicativo (`hideAdult = true`):**
  * Canais, categorias, filmes e séries adultas são removidos completamente de todas as telas e da busca global.
* **Proteção por PIN de 4 Dígitos:**
  * O PIN é protegido por hash `SHA-256` combinado com um `salt` criptográfico gerado individualmente no dispositivo.
  * O sistema possui proteção contra tentativas repetidas (brute force), aplicando atrasos progressivos após erros consecutivos.

### 4.3. Restrição Centralizada no Portal Korp TV
No Portal de Gerenciamento, cada dispositivo cadastrado possui a chave `allowAdult` (`0` ou `1`):
* Se desmarcada no Portal, o aparelho recebe a diretiva `allowAdult: false`, desabilitando a exibição e o desbloqueio de conteúdo adulto naquele dispositivo específico.

---

## 5. Como Configurar Filmes e Séries (Passo a Passo)

Você tem 4 maneiras de configurar as chaves de metadados:

### Método 1: Centralizado pelo Portal Korp TV (Recomendado)
Esta é a maneira mais prática, pois você configura as chaves **uma única vez** no servidor e todos os aparelhos Android e instâncias do Web Player recebem as configurações automaticamente sem precisar digitar nada no controle remoto.

1. Acesse o **Portal Korp TV** no navegador: `http://<ip-do-servidor>:3000` (ex: `http://192.168.1.99:3000`).
2. Faça login e vá até a aba **Configurações Gerais**.
3. Localize a seção **Provedores de Metadados**:
   * **TMDB API Key:** Insira sua chave da API do The Movie Database.
   * **OMDb API Key:** Insira sua chave da API do Open Movie Database.
   * **Exibir Classificação Etária:** Marque a opção para exibir os selos coloridos (L, 10, 12, 14, 16, 18).
4. Clique no botão **Testar Chave** para validar a conexão diretamente pelo servidor.
5. Clique em **Salvar Configurações**.
6. **Resultado:** Na próxima vez que o aplicativo abrir (ou durante a checagem periódica em `/api/v1/device/config`), ele receberá as chaves e começará a enriquecer os filmes e séries imediatamente.

---

### Método 2: Diretamente no Aplicativo Android
Ideal para usuários individuais ou testes locais sem o Portal:

1. Abra o aplicativo **Korp TV** na TV Box ou Android TV.
2. Abra a barra lateral de navegação e selecione **Configurações**.
3. Entre em **Chaves de API (API Keys)**.
4. Digite a sua chave do **TMDB** e/ou **OMDb**.
   * *Dica:* Você pode usar o recurso de **Controle Remoto Web** exibido no menu de configurações para abrir a tela no celular e colar as chaves facilmente sem sofrer digitando pelo controle remoto físico.
5. Salve. As chaves serão gravadas localmente em `SharedPreferences` do aparelho.

---

### Método 3: No Momento da Compilação (Build Time / Secrets)
Para gerar APKs que já venham de fábrica com suas chaves embutidas como fallback permanente:

1. Na raiz do projeto, crie ou edite o arquivo `secrets.properties` (este arquivo é ignorado pelo Git):
   ```properties
   TMDB_KEY=cole_aqui_sua_chave_tmdb
   OMDB_KEY=cole_aqui_sua_chave_omdb
   APP_NAME=Korp TV
   PORTAL_URL=http://192.168.1.99:3000
   ```
2. Compile a nova versão:
   ```bash
   ./gradlew assembleRelease
   ```
3. O Gradle injetará as chaves no `BuildConfig.TMDB_KEY` e `BuildConfig.OMDB_KEY`. Se o usuário ou o Portal não fornecerem chaves, o app usará estas por padrão.

---

### Método 4: No Web Player (Navegador)
Para clientes que utilizam a interface Web/Desktop:

1. Acesse o Web Player Korp TV (`http://<ip-do-servidor>:8080`).
2. Clique no ícone de engrenagem no canto superior direito (**Configurações**).
3. Vá até a seção **Metadados / TMDB**:
   * Habilite a opção **Ativar TMDB**.
   * Defina o idioma padrão como `pt-BR`.
   * Insira a chave de API (caso queira sobrescrever a padrão).
   * Escolha o país de classificação etária (`BR` ou `auto`).
4. Salve as alterações. O Dashboard ativará os trilhos dinâmicos *TMDB Em Alta* e *Recomendações*.

---

## 6. Como Obter as Chaves Gratuitas de API

### 6.1. The Movie Database (TMDB) — Gratuito
1. Acesse: [https://www.themoviedb.org/signup](https://www.themoviedb.org/signup) e crie uma conta gratuita.
2. Valide seu e-mail e faça login.
3. Clique na sua foto de perfil no topo direito e acesse **Configurações** > **API** (ou acesse diretamente [https://www.themoviedb.org/settings/api](https://www.themoviedb.org/settings/api)).
4. Em "Solicitar Chave de API", selecione **Developer** (Desenvolvedor).
5. Aceite os termos de serviço e preencha as informações básicas do seu aplicativo:
   * *Tipo de Aplicação:* Mobile / TV
   * *Nome da Aplicação:* Korp TV
   * *Descrição:* Central de mídia doméstica e IPTV
6. Copie a **Chave da API (v3 auth)** gerada (uma sequência alfanumérica de 32 caracteres).

---

### 6.2. Open Movie Database (OMDb) — Gratuito
1. Acesse: [https://www.omdbapi.com/apikey.aspx](https://www.omdbapi.com/apikey.aspx).
2. Selecione a opção **FREE (1,000 daily limit)**.
3. Preencha seu e-mail e nome.
4. Você receberá um e-mail com a chave da API e um link para ativá-la.
5. Clique no link de ativação recebido no e-mail para habilitar sua chave.

---

## 7. Desempenho e Armazenamento em Cache

Para não sobrecarregar as APIs externas nem consumir a CPU de aparelhos de TV Box modestos:

1. **Controle de Concorrência (`Semaphore`):** O app limita o número de requisições de metadados simultâneas em segundo plano, evitando travamentos na rolagem de catálogos extensos.
2. **Cache em Dois Níveis no Android:**
   * **Memória RAM (`ConcurrentHashMap`):** Itens recentemente visualizados ficam na memória para renderização instantânea a 60 FPS.
   * **Armazenamento Interno (`context.filesDir/meta3/`):** Cada filme/série com match confirmado é salvo em formato JSON compacto. Um arquivo de índice `_slim.tmp` mantém as propriedades essenciais (capa, nota, ano, gêneros e classificação etária) para carregamento instantâneo mesmo após reiniciar o aparelho.
3. **Cache Centralizado no Portal:**
   * O servidor armazena em tabela própria os metadados já consultados, reduzindo o consumo de cotas de API caso múltiplos aparelhos na casa acessem os mesmos títulos.
