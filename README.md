# Ruang AI

<img src="assets/ruang.svg" alt="Ruang AI" width="64">

Ruang AI runs local models through Ollama on Windows. You can switch between a small model for everyday questions and a larger one for code reviews or a folder of documents. Each project keeps its own chats, notes, and sources.

[Windows releases](https://github.com/OJJJN/Ruang-AI/releases) · [Latest beta](https://github.com/OJJJN/Ruang-AI/releases/tag/v0.4.0-beta.5) · [Hermes credits](HERMES.md)

Choose the **RuangAI-Windows** ZIP under Assets. The two source archives contain code. The app and installer use English. Verify the ZIP against the attached `.sha256` file; `SHA256.txt` inside the ZIP covers the installer.

## 0.4.0 beta 5

**Web on** searches before each chat task, including writing, coding and Agent Mode. On first use, choose Continue to allow automatic queries or Cancel to work offline. Your preference survives new chats and restarts in this browser profile. No slash command or API key is needed. The bundled Hermes DDGS provider runs before plugins and model generation. If it cannot find a match, Ruang AI tries its built-in search. Custom SearXNG queries stay on that route. Paper searches use Crossref or arXiv.

When search finds no relevant evidence, regular chat can still answer locally. Follow source links to verify important claims.

[All 112 external guides](EXTERNAL.md) now list their exact scope. 75 have a specific action such as reading a file, drafting a document or querying an API. 37 still require another host. A draft does not change your account or run the original workflow.

Try `/maps Jakarta` or `/github OJJJN/Ruang-AI`. For `/stocks IBM`, enter an Alpha Vantage key when prompted. Manage session keys under **Plugins → Skill connections**. Reloading clears these keys. Some services also require a model ID, domain, account ID or OAuth setup. Review the query before sending it. Responses can become part of local chat history. Paid services may charge your account.

See the [185-skill audit](SKILLS.md) for platform support, dependencies and limits. In Skills → Hermes, choose **Setup on use** to view supported downloads. **Ready** identifies a local file adapter. **Draft** and **Search** use the model and existing search services. **Unsupported OS** and **Review only** have no automatic setup.

Try `/excel-author Make a table of next week's milestones`. Click **Download XLSX** below the answer. Other local adapters create Word, PDF, slide, image, notebook and text drafts. These adapters format model answers. They do not execute upstream scripts, run notebook cells, activate spreadsheet formulas or certify calculations.

On the first use of `/pdf`, `/microsoft-office` or `/ascii-art`, uv fetches a pinned wheel from PyPI and verifies its SHA-256. Use **Remove package** to clear that skill's cache. Imported or customized instructions never install software and can override built-in commands of the same name.

The full installer includes Python, uv, Node.js, Hermes Agent, the 185 indexed guides and the MCP helpers. Setup checks free space before closing the current app and includes room for unpacking. On first launch, choose your models. Ollama is installed on confirmation if needed. The model drive is checked again with 2 GiB reserved.

**Upgrading from beta 1 or earlier?** Download and run the installer directly. The old updater cannot handle packages over 64 MiB. Quit any active helpers first.

- Turn on **Think** to see a collapsible, timed panel when a local model streams thinking events.
- In **Plugins**, connect Codex, read a Figma frame, configure SearXNG or start a browser, document or code helper. Select **Copy MCP JSON** for another compatible client. Plugin actions require confirmation.
- Try the bundled Hermes runtime with `/hermes Summarize these notes`. For additional agent-directed searches use `/hermes web` followed by your question. Choose a model that handles tool calls.
- Open **Skills → Hermes → Use skill** or type the slash command directly. **Review & customize** saves a personal version. You can also import a private SKILL.md from disk. Long instructions may exceed your model's context.

See [Architecture and permissions](ARCHITECTURE.md) for setup details, memory limits, supported tools and data flows.

## Getting started

1. On Windows 11 x64, extract the ZIP and run the unsigned installer. Any running older instance is closed by the installer.
2. Open Ruang AI with your usual apps running. On a fresh setup, **Check your PC** estimates which starter models fit. Choose one or more and review the size. **Confirm and install** downloads only your selection and installs Ollama via WinGet if needed. You can also skip setup and return from **Models**. Existing models are reused and reported as skipped during setup, which shows each stage (checking, installing or starting Ollama, then downloading model X of Y) with overall progress from real download bytes.
3. Open Ruang AI and type `/help`. Help works without a model. Once a model is ready, attach a document or photo and ask a question about it. When a newer release exists, Settings offers a checksum-verified in-app update.

The app opens in Edge or your default browser at `127.0.0.1:17843`. Closing the window leaves the server running. Choose **Settings → Quit Ruang AI** to stop it. See [the Windows guide](Guide.txt).

## Choosing a model

Open **Models → Router**. Check the available memory while the other apps you normally use are open. If a model is already loaded, release it before checking a cold start. Try Eco when you need room for a video call or an editor.

The preview estimates one text request at 4K context. Agent Mode uses the selected profile to check load and limit work. Ordinary chats keep the existing routing rules. Windows currently reads the first NVIDIA GPU through `nvidia-smi` and falls back to a CPU estimate if those readings are missing. See the [data and assumptions](compatibility/README.md) for other hardware, including shared memory.

## Agent Mode

Click **Agent** in the composer or type `/agent` before one request. For a meeting transcript, try attaching the notes and asking for two steps.

```text
/agent /meeting-action-items /weekly-review-planning Turn these notes into a plan for next week.
```

Without named steps the local model selects from 31 text procedures. The agent runs one at a time and reviews the draft before displaying the final answer. Click Stop to cancel. Five workflows are adapted from [Hermes Agent](HERMES.md). In **Skills → Hermes**, choose **Use in Agent Mode** to run one. The other upstream links are references.

Eco allows one skill pass. Balanced and Performance allow two. Planning and final review add separate inference calls, so agent requests can take longer than a single chat. The runner checks memory before starting and load between stages. It can wait up to 15 seconds between stages. These are estimates, not hard limits. Use a smaller model if other apps need the GPU.

Agent Mode uses the current chat and document excerpts. It asks before a search and does not automatically run shell commands or MCP actions. Ordinary chat retains its own search and plugin settings.

## Research

Open **Skills → Local catalog**, choose **Review** to read the instructions, then **Save skill**. Try one of these in a new chat.

| Command | Where it looks |
| --- | --- |
| `/grounded-citations battery recycling in Europe` | DuckDuckGo, Wikipedia and Crossref |
| `/papers multilingual retrieval evaluation` | Crossref records and available abstracts |
| `/arxiv Attention Is All You Need` | arXiv preprints |

Each command shows the outbound query before sending it. Results are snippets or metadata. Open the links before relying on a claim. A warning flags missing or out-of-range citation numbers, but cannot tell whether a paper supports the answer.

The Hermes index covers 185 guides. Saving a guide imports text instructions. Tools, accounts and scripts described in a guide may need separate setup.

## Data and connections

- Chats, document excerpts, skills, and memory live in your browser profile without extra encryption. Export important chats before clearing site data. Global memory is shared across projects.
- Automatic queries can include up to 200 characters of the first line of the current task, including scheduled prompts. Search providers and pages can receive requests. History, memory, attachment contents and plugin outputs are excluded from automatic queries. Filters cannot detect all private data. Turn Web off before entering sensitive information. Local controls like /help never search. Explicit agent and plugin requests have separate permissions.
- Scheduled prompts run while the window is open. A missed run can fire when you reopen it.
- MCP, Gmail read-only access, and ElevenLabs are optional. Bring your own credentials.

## Coding tools

Choose an installed model and a target in **Coding tools**. Ruang AI offers setup for Claude Code, Codex, Copilot Chat, OpenCode and Continue, with manual instructions for other clients. Review your existing gateway before approving changes. Backups are made before editing existing files.

The local API supports Anthropic Messages and OpenAI-compatible Chat Completions and Responses. The access token lives in the user configuration directory under `RuangAI/gateway.key`. Keep Ruang AI running while using it. MCP registration is a separate option under Plugins. It does not change your default inference provider.

## Development

The checked-in Windows x64 icon resource comes from `assets/ruang.ico`. To regenerate it, run `go run github.com/akavel/rsrc@v0.10.2 -arch amd64 -ico assets/ruang.ico -o icon_windows_amd64.syso`.

Use Go 1.24.4 or later. For the full installer, use Windows x64 with Python 3.13, uv 0.13.15, Node 24 and NSIS 3 on PATH. Run the packaging script from a clean checkout. It downloads the release dependencies.

```powershell
go test ./...
go vet ./...
go build -trimpath -ldflags="-s -w -H=windowsgui" -o RuangAI.exe .
python runtime/bundle.py
makensis installer.nsi
```

On Linux, run `go test ./...` or use `RUANG_SIM=yes go run .` to exercise the UI with simulated model responses. External search can still make real requests. The [roadmap](ROADMAP.md) tracks ongoing work.
