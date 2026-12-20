# Ruang AI

Ruang AI runs local models through Ollama on Windows. You can switch between a small model for everyday questions and a larger one for code reviews or a folder of documents. Each project keeps its own chats, notes, and sources.

**The Windows download is still [0.2.2](dist/RuangAI-Windows-0.2.2.zip).** The compatibility preview, skill catalog, and research commands described below are on `main`. Build from source to try them. Most of the interface is in Indonesian.

## Getting started

1. On Windows 11 x64, extract the ZIP and run the unsigned installer. Quit any older instance from Settings first.
2. Leave setup checked to install Ollama via WinGet if needed and download five models. Allow 25–30 GB of free space. Uncheck it if you want to look around first.
3. Open Ruang AI and type `/help`. Help works without a model. Once a model is ready, attach a document to the project and ask a question about it.

The app opens in Edge or your default browser at `127.0.0.1:17843`. Closing the window leaves the server running. Choose **Pengaturan → Keluar dari Ruang AI** to stop it. See [Panduan.txt](Panduan.txt) for the Indonesian guide.

## Choosing a model

Open **Model AI → Router**. Check the available memory while the other apps you normally use are open. If a model is already loaded, release it before checking a cold start. Try Eco when you need room for a video call or an editor.

The preview estimates one text request at 4K context. The profiles change the estimate only. The existing router and your manual assignments still control model selection. Windows currently reads the first NVIDIA GPU through `nvidia-smi` and falls back to a CPU estimate if those readings are missing. See the [data and assumptions](compatibility/README.md) for other hardware, including shared memory.

## Research

Open **Skills → Katalog lokal**, choose **Tinjau** to read the instructions, then **Simpan skill**. Try one of these in a new chat.

| Command | Where it looks |
| --- | --- |
| `/grounded-citations battery recycling in Europe` | DuckDuckGo, Wikipedia and Crossref |
| `/papers multilingual retrieval evaluation` | Crossref records and available abstracts |
| `/arxiv Attention Is All You Need` | arXiv preprints |

Each command shows the outbound query before sending it. Results are snippets or metadata. Open the links before relying on a claim. A warning flags missing or out-of-range citation numbers, but cannot tell whether a paper supports the answer.

The **Hermes** tab links to [upstream skills](https://github.com/NousResearch/hermes-agent/tree/02b8f3353462c1c459ea987b9c665aba91518ca3/skills). Look for **Tinjau versi lokal** to review an available local adaptation. Importing a `SKILL.md` reads text only. Scripts and external tools need separate setup. See [credits](HERMES-LICENSE.txt).

## Data and connections

- Chats, document excerpts, skills, and memory live in your browser profile without extra encryption. Export important chats before clearing site data. Global memory is shared across projects.
- On `main`, questions about current events, weather, prices, or similar topics can trigger a web search even when the Web button is off. Up to 200 characters of the question may leave the device. Keep private data out of search queries and scheduled prompts.
- Scheduled prompts run while the window is open. A missed run can fire when you reopen it.
- MCP, Gmail read-only access, and ElevenLabs are optional. Bring your own credentials. The VS Code integration opens a separate profile and uses a local Anthropic-compatible endpoint.

## Development

Use Go 1.24.4 or later. For the installer, put NSIS 3 on your Windows PATH.

```powershell
go test ./...
go vet ./...
go build -trimpath -ldflags="-s -w -H=windowsgui" -o RuangAI.exe .
makensis installer.nsi
```

On Linux, run `go test ./...` or use `RUANG_SIM=yes go run . --setup` to exercise the UI with simulated model responses. External search can still make real requests. The [roadmap](ROADMAP.md) tracks ongoing work.
