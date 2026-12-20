# Ruang AI

<img src="assets/ruang.svg" alt="Ruang AI" width="64">

Ruang AI runs local models through Ollama on Windows. You can switch between a small model for everyday questions and a larger one for code reviews or a folder of documents. Each project keeps its own chats, notes, and sources.

[Windows releases](https://github.com/OJJJN/Ruang-AI/releases) · [Latest beta](https://github.com/OJJJN/Ruang-AI/releases/tag/v0.3.0-beta.8) · [Hermes credits](HERMES.md)

Choose the **RuangAI-Windows** ZIP under Assets. The two source archives contain code. The app and installer use English. Verify the ZIP against the attached `.sha256` file; `SHA256.txt` inside the ZIP covers the installer.

## What's new in 0.3.0 beta 8

- **The Ruang AI row in Claude Code actually runs locally.** Claude Code sends every model to one gateway, so when you already route through your own gateway the local model tag used to fail there with "model may not exist". Now, with your approval in **Coding tools → Claude Code (VS Code)**, Claude Code goes through the Ruang AI local proxy: the **Ruang AI · Qwen 3.5 4B (local)** row is served on this PC, and every other model is forwarded to your gateway unchanged with your original token. Your custom slot, aliases and default model stay exactly as they are, the previous setup is snapshotted first, and **Coding tools → Claude Code: restore my gateway** undoes it exactly. Keep Ruang AI running while you use Claude Code.

## What's new in 0.3.0 beta 7

- **Composer buttons are no longer clipped.** The **Attach** button used a fixed icon-button width while carrying a text label, so it rendered cut off next to **Plugins**. Composer buttons now size to their labels and never shrink or overlap at any window width, and the selected model name stays visible on narrow windows instead of collapsing to a bare chevron.

## What's new in 0.3.0 beta 6

- **Updates actually take over.** Closing the window leaves the server running, and before beta 6 a freshly installed version could end up opening the older server's UI, so old behaviour (such as the pre-`modelPicker` Coding tools banner) kept showing after updating. The installer now closes a running instance before replacing files, a newly launched version asks an older server on port 17843 to exit and takes over, and **Settings** shows the version that is actually running.
- **Clearer Coding tools banner.** When the Ruang AI row is already in the Claude Code model picker, the summary says so plainly instead of implying nothing was added, and a kept custom-model slot is reported as kept with the row added separately via `modelPicker`.

## What's new in 0.3.0 beta 5

- **Search that stays on topic.** Person and name questions are searched as exact phrases with profile variants, results must actually cover the question to be used as evidence, Crossref only joins academic searches, and the top relevant pages are read for context. If nothing relevant is found, Ruang AI says so instead of summarising unrelated results.
- **Agent Mode shows its plan.** The goal and each step appear as a checklist with pending, running and done states, including the source-filtering and final review steps.
- **Attach documents and photos.** Use **Attach**, drag and drop, or paste. Documents (PDF, DOCX, XLSX, TXT, CSV, Markdown, JSON) show as chips with excerpt counts and are used as context. Photos show a preview and are sent to a vision model (Qwen 3.5 or Gemma 4); if the selected model cannot see images, Ruang AI switches to one that can or tells you to download one.
- **Update in the app.** Ruang AI checks GitHub releases on launch and notifies you in Settings. **Download & install update** verifies the ZIP and installer checksums before launching the installer, which updates in place. Chats, documents and downloaded models are not touched.
- **Claude Code picker row that actually shows.** Even when the single custom-model slot is already used (for example by a gateway model), Ruang AI adds a `modelPicker` row so **Ruang AI · Qwen 3.5 4B (local)** appears in the picker after reloading the VS Code window. **Claude Code: switch to Ruang AI** temporarily points Claude Code at the local gateway so the row runs on your PC, snapshotting your current gateway and slot; **restore my gateway** puts them back exactly.
- **Extension installs only with your approval.** If a coding tool's VS Code extension is missing, Ruang AI asks first, naming the official Marketplace ID and publisher, and installs only allowlisted extensions through the VS Code CLI (`code --install-extension`). Nothing is installed silently.
- **Coding tools** adds the local Qwen 3.5 4B model to Claude Code, Codex, GitHub Copilot chat in VS Code, OpenCode or Continue by merging only missing entries into your existing configuration. Your default model and custom gateway stay untouched, changed files get a timestamped backup first, and running it again changes nothing. Cline/Roo Code, Aider and other OpenAI-compatible tools get exact manual steps instead of an unsafe automatic edit.
- The local gateway now also serves OpenAI-compatible Chat Completions, Responses and Models, alongside Anthropic Messages.
- Setup shows honest progress: checking, installing or starting Ollama, then downloading model X of Y with overall progress from real download bytes. Models that are already installed are reported as skipped.
- Sidebar spacing is fixed, so hover states no longer touch each other.

## Getting started

1. On Windows 11 x64, extract the ZIP and run the unsigned installer. Any running older instance is closed by the installer.
2. Open Ruang AI with your usual apps running. On a fresh setup, **Check your PC** estimates which starter models fit. Choose one or more and review the size. **Confirm and install** downloads only your selection and installs Ollama via WinGet if needed. You can also skip setup and return from **Models**. Existing models are reused and reported as skipped during setup, which shows each stage (checking, installing or starting Ollama, then downloading model X of Y) with overall progress from real download bytes. Coding-tool integrations and automatic plugin selection require Qwen 3.5 4B.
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

The **Hermes** tab links to [upstream skills](https://github.com/NousResearch/hermes-agent/tree/02b8f3353462c1c459ea987b9c665aba91518ca3/skills). Look for **Review local version** to review an available local adaptation. Importing a `SKILL.md` reads text only. Scripts and external tools need separate setup. See [credits](HERMES.md).

## Data and connections

- Chats, document excerpts, skills, and memory live in your browser profile without extra encryption. Export important chats before clearing site data. Global memory is shared across projects.
- Questions about current events, weather, prices, or similar topics can trigger a web search even when the Web button is off. Up to 200 characters of the question may leave the device. Keep private data out of search queries and scheduled prompts.
- Scheduled prompts run while the window is open. A missed run can fire when you reopen it.
- MCP, Gmail read-only access, and ElevenLabs are optional. Bring your own credentials.

## Coding tools

**Coding tools** in the sidebar adds the local Qwen 3.5 4B model to a tool you already use: Claude Code, Codex, GitHub Copilot chat in VS Code, OpenCode or Continue. Your existing configuration and default model are never overwritten: only missing Ruang AI entries are added, any file that changes gets a timestamped backup first, running it again changes nothing, and a config format that cannot be edited safely (for example VS Code settings with comments) is left alone with manual steps instead. If you already route Claude Code through your own gateway, Ruang AI asks to sit in front of it as a local proxy: the Ruang AI row runs on this PC and every other model is forwarded to your gateway unchanged, with restore putting your exact previous setup back. Cline/Roo Code, Aider and other OpenAI-compatible tools get exact manual values, because their settings live in secret storage or would replace your default endpoint.

The local gateway at `127.0.0.1:17843` speaks Anthropic Messages and OpenAI-compatible Chat Completions/Responses, requires a token stored in your user config folder (`RuangAI/gateway.key`), and always serves requests with the local Qwen 3.5 4B model. A 4B local model is much weaker at tool use than hosted coding models.

## Development

The checked-in Windows x64 icon resource comes from `assets/ruang.ico`. To regenerate it, run `go run github.com/akavel/rsrc@v0.10.2 -arch amd64 -ico assets/ruang.ico -o icon_windows_amd64.syso`.

Use Go 1.24.4 or later. For the installer, put NSIS 3 on your Windows PATH.

```powershell
go test ./...
go vet ./...
go build -trimpath -ldflags="-s -w -H=windowsgui" -o RuangAI.exe .
makensis installer.nsi
```

On Linux, run `go test ./...` or use `RUANG_SIM=yes go run .` to exercise the UI with simulated model responses. External search can still make real requests. The [roadmap](ROADMAP.md) tracks ongoing work.
