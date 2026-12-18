# Appu(RAG) Chat

[Install on Windows](#install-prerequisites-on-windows) · [Run locally](#run-locally-with-ollama-and-docker) · [Try the demo](#three-minute-demo)

A Go chat application that answers questions using documents you add. It offers a terminal REPL and a streaming web UI, stores embeddings in PostgreSQL with pgvector, and works with OpenAI-compatible model endpoints.

## What it demonstrates

- **Grounded answers:** text documents are chunked, embedded, and retrieved for each question. The prompt asks the model to cite source filenames.
- **Two interfaces:** a terminal REPL and a web chat that streams the answer as it arrives.
- **Multiple input paths:** watch a directory for text files, upload text in the browser, or upload an image with a searchable description.
- **Flexible model setup:** chat and embeddings can use the same endpoint or separate OpenAI-compatible endpoints. An optional vision model can draft image descriptions.

This is a local project showcase. The web routes have no account or login layer, and startup logs database or web-server failures while the terminal chat can continue.

## Components

```mermaid
flowchart LR
    Terminal[Terminal user] --> REPL[chat: REPL]
    Browser[Browser] --> Web[web: chat, uploads, images]
    Config[.env and environment] --> App[app: startup and shutdown]
    App --> REPL
    App --> Web
    App --> Watcher[ingest: directory watcher]
    App --> Store[vector/pgvector: vector store]

    REPL --> Retriever[rag: query rewrite and retrieval]
    Web --> Retriever
    REPL --> Chat[llm: chat client]
    Web --> Chat
    Retriever --> Chat
    Retriever --> Embedder[llm: embedding client]
    Retriever --> Store

    Watcher --> Ingest[ingest: chunk and index]
    Web -->|document or image upload| Ingest
    Ingest --> Embedder
    Ingest --> Store
    Web -->|optional auto-caption| Chat
    Web --> Images[(documents/images)]

    Chat --> ChatAPI[OpenAI-compatible chat endpoint]
    Embedder --> EmbedAPI[OpenAI-compatible embeddings endpoint]
    Store --> Database[(PostgreSQL + pgvector)]
```

The directory watcher ingests `.txt`, `.md`, and `.markdown` files from `INGEST_DIR`, then moves successfully processed originals to `PROCESSED_DIR`. The web UI can upload those text formats and `.png`, `.jpg`, `.jpeg`, `.webp`, or `.gif` images. An image needs a description because the description is what gets embedded. Setting `VISION_MODEL` enables an optional auto-caption button.

At query time, the retriever rewrites a follow-up question when needed, embeds the resulting query, asks pgvector for the five closest chunks, and adds them to the chat prompt. Without a working vector store, chat still runs without retrieval or uploads.

## Application flow

```mermaid
flowchart TD
    Start([Run go run ./cmd/rag]) --> Load[Load .env and environment settings]
    Load --> Clients[Create chat and embedding clients]
    Clients --> DB{Vector store available?}
    DB -->|Yes| Ready[Start document watcher and retriever]
    DB -->|No| ChatOnly[Continue with chat only]
    Ready --> Action{Next action}
    ChatOnly --> Action

    Action -->|File detected or upload requested| IngestReady{Vector store available?}
    IngestReady -->|No| Unavailable[Ingestion unavailable]
    Unavailable --> Action
    IngestReady -->|Yes| FileType{Input type?}
    FileType -->|Text| Text[Read supported text file]
    FileType -->|Image| Image[Get description and save image]
    Text --> Chunk[Split text into chunks]
    Image --> Chunk
    Chunk --> Embed[Create embeddings]
    Embed --> Upsert[Replace source chunks in pgvector]
    Upsert --> ArchiveNeeded{Text file with archive configured?}
    ArchiveNeeded -->|Yes| Archive[Move or copy text to processed directory]
    ArchiveNeeded -->|No| Action
    Archive --> Action

    Action -->|Terminal or web chat| Retrieve{Retriever available?}
    Retrieve -->|Yes| Rewrite[Rewrite follow-up query if needed]
    Rewrite --> QueryEmbed[Embed query]
    QueryEmbed --> Search[Fetch five nearest chunks]
    Search --> Prompt[Build chat prompt with available excerpts]
    Retrieve -->|No| Prompt
    Prompt --> Model[Stream response from chat model]
    Model --> Reply[Display answer and retain chat history]
    Reply --> Action
```

The web server starts only when `HTTP_ADDR` is set. The terminal REPL runs in the foreground and keeps the application alive. Image auto-captioning, when configured, supplies the description before image ingestion.

## Three-minute demo

After completing the setup below and starting the app:

1. Open [http://localhost:8081/chat](http://localhost:8081/chat).
2. Upload [`examples/river-griffin.md`](examples/river-griffin.md) with the paperclip button. The web uploader indexes it in pgvector.
3. Ask: **“What does the river griffin guard, according to the demo archive?”**
4. Watch the answer stream in. It should say **the western bridge** and cite `river-griffin.md` when retrieval is working.
5. Ask a follow-up: **“When does it appear?”** The rewriter can turn that into a standalone search query using the conversation history.

The text in the example file is fictional, so this demo checks whether the answer comes from the uploaded source. If the app reports `Vector store disabled`, fix the database or embeddings connection before testing retrieval. See [the presenter script](docs/DEMO.md) for a complete walkthrough and talking points.

## Requirements

- Go **1.27.1** or a compatible newer version, as specified by `go.mod`.
- A reachable OpenAI-compatible chat endpoint and a chat model available on it.
- For retrieval and uploads: a reachable embeddings endpoint, an embedding model, and PostgreSQL with pgvector. The included Docker Compose file supplies PostgreSQL and pgvector.
- For the web UI: a browser with access to the CDN assets used by the page (Tailwind CSS, Marked, and DOMPurify).

Run commands from the repository root so `.env`, `prompts/`, and the default `documents/` paths resolve correctly.

## Install prerequisites on Windows

1. Install [Git for Windows](https://git-scm.com/downloads/win) if you need to clone the repository.
2. Install [Go](https://go.dev/doc/install) using the Windows installer. Use Go 1.27.1 or a compatible newer version, then open a new PowerShell window.
3. Install [Docker Desktop](https://docs.docker.com/desktop/setup/install/windows-install/) and start it with the Linux containers backend. The included Compose service runs PostgreSQL with pgvector.
4. Install [Ollama for Windows](https://ollama.com/download/windows) and open the app. It should be running before Appu(RAG) Chat starts.

Check the tools in PowerShell:

```powershell
git --version
go version
docker compose version
ollama --version
```

Download the embedding model and a chat model supported by your computer. Replace `MODEL_NAME` with the exact chat model name you choose from the [Ollama library](https://ollama.com/library):

```powershell
ollama pull nomic-embed-text
ollama pull MODEL_NAME
ollama list
```

## Run locally with Ollama and Docker

1. Clone the source (skip this step if you are already in the repository):

   ```powershell
   git clone https://github.com/apoorvpan/AppuChatBox.git
   Set-Location AppuChatBox
   ```

2. Check that Ollama is running with `ollama list`. Use the installed chat model name in your `.env` file. The application expects Ollama's OpenAI-compatible endpoint at `http://localhost:11434/v1`.
3. Start the database:

   ```powershell
   docker compose up -d postgres
   docker compose ps
   ```

   Wait until `docker compose ps` shows `healthy` for PostgreSQL. The Compose service maps container port `5432` to **host port `15432`**. You can find the database name, user and password in [docker-compose.yml](docker-compose.yml).

4. Create a `.env` file in the repository root and fill in the settings for your chat model, embeddings model, database, and web address:

   ```dotenv
   OPENAI_BASE_URL=
   OPENAI_API_KEY=
   OPENAI_MODEL=

   EMBEDDING_BASE_URL=
   EMBEDDING_API_KEY=
   EMBEDDING_MODEL=
   EMBEDDING_DIM=

   DATABASE_URL=
   HTTP_ADDR=
   SYSTEM_PROMPT_FILE=
   ```

   - **Chat** — Set `OPENAI_BASE_URL` to the endpoint in step 2 and `OPENAI_MODEL` to your installed chat model. Local Ollama accepts blank API keys.
   - **Embeddings** — Leave `EMBEDDING_BASE_URL` blank to reuse Ollama. The defaults are `nomic-embed-text` and `768` dimensions.
   - **Retrieval** — Set `DATABASE_URL` using the format `postgres://USER:PASSWORD@localhost:15432/DATABASE?sslmode=disable`. Replace the three uppercase placeholders with the Compose settings. Leaving this field blank disables retrieval and uploads.
   - **Browser** — Use `127.0.0.1:8081` for `HTTP_ADDR` to listen only on this computer. Leave it blank for terminal chat only.

   Keep `.env` private. `prompts/system-custom.md` limits the assistant to mythology and folklore; omit `SYSTEM_PROMPT_FILE` to run without that prompt. `VISION_MODEL` is optional and must name a vision-capable model on the **chat** endpoint.

5. Download Go dependencies and start the application:

   ```powershell
   go mod download
   go run ./cmd/rag
   ```

6. Look for `vector store ready` to confirm the database connection. Type a question in the terminal or open [the web chat](http://127.0.0.1:8081/chat). Keep the terminal open while using the browser. Try the [three-minute demo](#three-minute-demo) to check retrieval.

7. Type `Q` at the terminal prompt to stop the app. Run `docker compose stop postgres` to stop the database and keep its data. For the next session, start Docker Desktop and Ollama, then repeat steps 3 and 5.

To index a text file, put it in `documents/` while the app is running, or upload it in the web UI. Successfully watched files move to `documents/processed/`. Uploaded images are stored in `documents/images/` and served under `/images/`.

To build a local Windows executable instead of using `go run`:

```powershell
go build -o appu-rag-chat.exe ./cmd/rag
.\appu-rag-chat.exe
```

Run the executable from the repository root so it finds `.env` and the prompt file.

## Other configurations

For a hosted chat provider, set `OPENAI_BASE_URL`, `OPENAI_API_KEY`, and `OPENAI_MODEL` to that provider's values. Set `EMBEDDING_BASE_URL` and `EMBEDDING_API_KEY` only when embeddings use a different server. If `EMBEDDING_BASE_URL` is empty, embeddings reuse the chat endpoint and API key.

For example, when using OpenAI for both chat and embeddings, use `EMBEDDING_MODEL=text-embedding-3-small` and `EMBEDDING_DIM=1536`. The embedding dimension must match the selected model **before** the `documents` table is first created. Changing the dimension later requires a database migration and reindexing.

The app creates the pgvector extension, `documents` table, and vector index at startup. You do not need to run `create-table.sql` for normal operation; that file hardcodes a 768-dimensional vector column.

| Variable | Purpose | Default when unset |
| --- | --- | --- |
| `OPENAI_BASE_URL` | Chat API base URL | `https://api.openai.com/v1` |
| `OPENAI_API_KEY` | Chat API key | None |
| `OPENAI_MODEL` | Chat model | `gpt-4o-mini` |
| `EMBEDDING_BASE_URL` | Embeddings API base URL | Same as chat base URL |
| `EMBEDDING_API_KEY` | Embeddings API key | Chat key when using the same endpoint |
| `EMBEDDING_MODEL` | Embedding model | `nomic-embed-text` |
| `EMBEDDING_DIM` | pgvector column dimension | `768` |
| `DATABASE_URL` | PostgreSQL connection string | Empty; vector store disabled |
| `HTTP_ADDR` | Web listen address | Empty; web server disabled |
| `SYSTEM_PROMPT_FILE` | System prompt path | Empty |
| `VISION_MODEL` | Model for image auto-caption | Empty; auto-caption disabled |
| `INGEST_DIR` | Watched text document directory | `./documents` |
| `PROCESSED_DIR` | Archive for watched documents | `./documents/processed` |
| `IMAGES_DIR` | Uploaded image directory | `./documents/images` |

Environment variables already set in the shell take precedence over values in `.env`.

## Troubleshooting

| Symptom | Check |
| --- | --- |
| `401 Unauthorized` | The API key must belong to the server in `OPENAI_BASE_URL`. Check the separate embedding key if embeddings use another endpoint. |
| `Post "http://localhost://11434/..."` | Correct the URL to `http://localhost:11434/v1` (one colon before the port), and start Ollama. |
| `password authentication failed for user "rag"` | Match `DATABASE_URL` to the running database credentials and host port `15432`. An existing Docker volume can retain older credentials. |
| `Vector store disabled` | The database connection or pgvector setup failed; check the preceding log line. Chat continues without retrieval. |
| `listen tcp :8081: bind` | Another process has port `8081`. Stop it or change `HTTP_ADDR` to a free port. The REPL may still start even if the web server does not. |
| Web UI has no uploads | Uploads require a working vector store. Check `DATABASE_URL` and the startup logs. |

## Checks

```powershell
go test -mod=readonly ./...
```

This runs the Go package tests. It does not start Ollama or PostgreSQL or exercise an end-to-end chat request.
