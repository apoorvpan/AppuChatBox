# Appu(RAG) Chat demo script

This is a five-minute walkthrough for a technical audience. Use the [setup steps](../README.md#run-locally-with-ollama-and-docker) before presenting. The sample archive entry is fictional; the goal is to show that the answer follows the uploaded document.

## Slide cues

1. **Appu(RAG) Chat:** introduce the document-grounded chat goal.
2. **How a document becomes an answer:** explain add, index, retrieve, and respond.
3. **System architecture:** point out the Go process, model endpoints, and pgvector.
4. **Live demo:** upload the sample document and ask the two questions below.
5. **Engineering choices and next work:** close with the design decisions and current boundaries.

## Before the audience joins

1. Confirm the chat and embedding models are available and PostgreSQL is running.
2. Start the app from the repository root with `go run ./cmd/rag` and keep that terminal open.
3. Confirm the startup log says `vector store ready`, then open `http://localhost:8081/chat`.
4. Keep [`examples/river-griffin.md`](../examples/river-griffin.md) ready to upload. Do not put it in `documents/` before the demo; that directory is watched automatically.

## Live sequence

| Time | Action | What to say |
| --- | --- | --- |
| 0:00 | Show the chat page and terminal | “One Go process runs the CLI, web server, document watcher, and retrieval pipeline.” |
| 0:45 | Upload `river-griffin.md` in the web UI | “The app splits the text, calls an embedding model, and writes vectors to pgvector. The model does not need retraining when a document is added.” |
| 1:30 | Ask “What does the river griffin guard, according to the demo archive?” | “The query is embedded, pgvector returns nearby text, and the retrieved excerpt is included in the chat prompt.” |
| 2:15 | Point out the streamed reply and source filename | “The expected answer is the western bridge. The citation should be `river-griffin.md`.” |
| 3:00 | Ask “When does it appear?” | “The query rewriter uses chat history to turn this follow-up into a standalone search query.” |
| 4:00 | Show the component diagram in the README | “Chat and embeddings can use different OpenAI-compatible endpoints. PostgreSQL stores the searchable vectors.” |

## If the live model is unavailable

Show the [component diagram](../README.md#components), [application flow](../README.md#application-flow), and the sample file. Explain the expected path without claiming a live request succeeded. Run `go test -mod=readonly ./...` to show the local package checks. If `:8081` is already in use, set `HTTP_ADDR` to a free port and update the URL in your narration.

## Engineering discussion

- **Separation of concerns:** `config` reads settings; `app` wires services; `ingest` builds embeddings; `rag` retrieves context; `web` and `chat` present the answer.
- **Failure behavior:** the CLI remains available if the vector store cannot connect, but retrieval and uploads require a working store.
- **Current boundaries:** web routes have no login layer, and the existing watcher can process the same file concurrently after closely spaced file events. The project has package tests but no automated end-to-end test against a live model and database.
