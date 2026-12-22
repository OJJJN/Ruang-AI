# The 112 external guides from beta 3

This list tracks the same 112 names across releases. An adapter provides only the action described. It does not run upstream scripts or automatically grant permissions. A local draft is a new file created from a model response. A local service needs its host application. Login and API limits still apply.

| Route | Count |
|---|---:|
| Public API | 8 |
| API key | 19 |
| Sign in | 2 |
| Local file | 20 |
| Web lookup | 3 |
| Local draft | 14 |
| Local service | 4 |
| Built in | 5 |
| Needs host | 37 |

## Public API

| Command | Action or remaining requirement |
|---|---|
| `/evm` | Read Ethereum mainnet balance in hex wei. Enter a public address only. |
| `/fitness-nutrition` | Search USDA foods by name. Uses the demo quota or your USDA key. |
| `/github` | Read a public repository by owner/repo. Optional GitHub token for a private repo. |
| `/hyperliquid` | Read a mid price. Enter a symbol such as ETH. |
| `/maps` | Look up coordinates with Open-Meteo. Enter a place name. |
| `/polymarket` | Find public market listings by keyword. Read only. |
| `/reddit-reading` | Read public hot posts. Enter a subreddit name. Reddit may restrict access. |
| `/solana` | Read mainnet SOL balance in lamports. Enter a public address only. |

## API key

| Command | Action or remaining requirement |
|---|---|
| `/agentmail` | List AgentMail inboxes. Ask a question about your inbox list. |
| `/baoyu-article-illustrator` | Generate one PNG with the OpenAI Image API. Credits required. |
| `/baoyu-comic` | Generate one PNG with the OpenAI Image API. Credits required. |
| `/baoyu-infographic` | Generate one PNG with the OpenAI Image API. Credits required. |
| `/box` | List folder contents. Use 0 for the root folder. |
| `/canvas` | List active courses at your school. Ask a question about the list. |
| `/claude-code` | Anthropic API second opinion on your prompt only. No CLI, local files or terminal access. |
| `/codex` | OpenAI API second opinion on your prompt only. No CLI, local files or terminal access. |
| `/gif-search` | Search GIFs with an GIPHY API key. |
| `/grok` | xAI API second opinion on your prompt only. No CLI, local files or terminal access. |
| `/ip-as-logo` | Generate one PNG with the OpenAI Image API. Credits required. |
| `/mono-color` | Generate one PNG with the OpenAI Image API. Credits required. |
| `/opencode` | OpenRouter API second opinion on your prompt only. No CLI, local files or terminal access. |
| `/parallel-cli` | Search Parallel for a short keyword query. |
| `/shop` | Search products by keyword using the Shopify Admin API. |
| `/stocks` | Read a quote using Alpha Vantage. Enter a ticker. |
| `/teams-meeting-pipeline` | List Teams meetings in your Outlook calendar over the next 7 days. No transcript download. |
| `/telephony` | List Twilio phone numbers only. No messages or outbound calls. |
| `/youtube-content` | Search video titles and descriptions by keyword. Does not fetch transcripts. |

## Sign in

| Command | Action or remaining requirement |
|---|---|
| `/email-inbox-triage` | Read up to five Gmail inbox snippets by query. Google desktop OAuth setup or access token required. |
| `/google-workspace` | Read up to five Gmail inbox snippets by query. Google desktop OAuth setup or access token required. |

## Local file

| Command | Action or remaining requirement |
|---|---|
| `/agent-merge-conflict-arbiter` | Choose source files or notes for a local review with line counts and excerpts. No writes or test execution. |
| `/ascii-video` | Convert a short browser-decodable video to a local animated ASCII preview. No audio export. |
| `/blogwatcher` | Read an RSS, Atom or JSON Feed file. One-time import only. |
| `/code-wiki` | Choose source files or notes for a local review with line counts and excerpts. No writes or test execution. |
| `/codebase-inspection` | Choose source files or notes for a local review with line counts and excerpts. No writes or test execution. |
| `/dogfood` | Check labels, image alt text and duplicate IDs in a saved HTML page. Does not automate the live site. |
| `/gitnexus-explorer` | Extract imports and dependency edges from selected JS, TS, Python or Go files. No GitNexus server. |
| `/har-derived-api-client` | Summarize origins, HTTP methods and status codes in a local HAR. Does not import secrets or replay traffic. |
| `/himalaya` | Read a local plain-text EML file. No IMAP setup or sending. |
| `/llm-wiki` | Choose source files or notes for a local review with line counts and excerpts. No writes or test execution. |
| `/obsidian` | Choose source files or notes for a local review with line counts and excerpts. No writes or test execution. |
| `/requesting-code-review` | Choose source files or notes for a local review with line counts and excerpts. No writes or test execution. |
| `/rest-graphql-debug` | Group errors in a supplied HAR by host, method and response status. No request replay. |
| `/rss-feeds` | Read an RSS, Atom or JSON Feed file. One-time import only. |
| `/scrapling` | Extract text and headings from a saved HTML page. No live crawler. |
| `/sdlc-review` | Choose source files or notes for a local review with line counts and excerpts. No writes or test execution. |
| `/simplify-code` | Choose source files or notes for a local review with line counts and excerpts. No writes or test execution. |
| `/spike` | Choose source files or notes for a local review with line counts and excerpts. No writes or test execution. |
| `/systematic-debugging` | Choose source files or notes for a local review with line counts and excerpts. No writes or test execution. |
| `/test-driven-development` | Choose source files or notes for a local review with line counts and excerpts. No writes or test execution. |

## Web lookup

| Command | Action or remaining requirement |
|---|---|
| `/competitor-news-monitor` | Search once using the configured provider. No monitoring, alerts or purchases. |
| `/product-price-monitor` | Search once using the configured provider. No monitoring, alerts or purchases. |
| `/property-listings` | Search once using the configured provider. No monitoring, alerts or purchases. |

## Local draft

| Command | Action or remaining requirement |
|---|---|
| `/anatomy` | Create and preview a static HTML draft. No scripts, network, deployment or live refresh. |
| `/archify` | Create and preview a static HTML draft. No scripts, network, deployment or live refresh. |
| `/architecture-diagram` | Create and preview a static HTML draft. No scripts, network, deployment or live refresh. |
| `/auteur` | Create and preview a static HTML draft. No scripts, network, deployment or live refresh. |
| `/claude-design` | Create and preview a static HTML draft. No scripts, network, deployment or live refresh. |
| `/concept-diagrams` | Create and preview a static HTML draft. No scripts, network, deployment or live refresh. |
| `/design-md` | Save a DESIGN.md draft locally. No CLI validation. |
| `/excalidraw` | Build a local Excalidraw flow from one label per line. |
| `/impeccable` | Create and preview a static HTML draft. No scripts, network, deployment or live refresh. |
| `/live-dashboard` | Create and preview a static HTML draft. No scripts, network, deployment or live refresh. |
| `/p5js` | Save a sketch.js draft. Review before running with p5.js. |
| `/popular-web-designs` | Create and preview a static HTML draft. No scripts, network, deployment or live refresh. |
| `/pretext` | Create and preview a static HTML draft. No scripts, network, deployment or live refresh. |
| `/sketch` | Create and preview a static HTML draft. No scripts, network, deployment or live refresh. |

## Local service

| Command | Action or remaining requirement |
|---|---|
| `/comfyui` | Check the local ComfyUI queue and runtime. Requires an existing loopback server on port 8188. |
| `/docker-management` | List running containers using your local Docker CLI. No container changes. |
| `/modal` | List deployed apps using the locally authenticated Modal CLI. |
| `/siyuan` | Search local SiYuan blocks through port 6806. Local API token required. |

## Built in

| Command | Action or remaining requirement |
|---|---|
| `/dynamic-workflow` | Run the built-in sequential planner and review. No parallel workers. |
| `/fastmcp` | Discover tools and schemas for the active MCP connection. No server creation. |
| `/hermes-agent` | Run a task through the bundled Hermes runtime without shell access. |
| `/mcporter` | Discover tools and schemas for the active MCP connection. No server creation. |
| `/subagent-driven-development` | Run the built-in sequential planner and review. No parallel workers. |

## Needs host

| Command | Action or remaining requirement |
|---|---|
| `/1password` | 1Password CLI and account |
| `/accelerate` | accelerate · torch · transformers |
| `/actual-setup` | Actual Computer account |
| `/antigravity-cli` | Antigravity CLI (agy), account |
| `/ast-grep` | ast-grep CLI |
| `/blackbox` | Blackbox CLI, account |
| `/blocked-page-recovery` | Alternate retrieval service |
| `/brag` | Hyperframes, FFmpeg, GitHub access for private projects |
| `/brag-slim` | Video rendering tools |
| `/chroma` | chromadb · sentence-transformers |
| `/cloudflare-temporary-deploy` | Wrangler and Cloudflare |
| `/computer-use` | Desktop control permissions |
| `/draw-your-font` | Node and draw-your-font · node · npx |
| `/dspy` | dspy · openai · anthropic |
| `/hyperframes` | Hyperframes CLI and video encoder · commands = node, ffmpeg, npx · terminal |
| `/inference-sh-cli` | inference.sh CLI and account |
| `/inspecting-hermes-desktop-dom` | Hermes Desktop and developer tools |
| `/kanban-video-orchestrator` | Kanban, delegated agents and media tools |
| `/lambda-labs` | GPU cloud account · lambda-cloud-client>=1.0.0 |
| `/llama-cpp` | llama-cpp-python>=0.2.0 |
| `/manim-video` | Manim CE, FFmpeg and optional LaTeX |
| `/neuroskill-bci` | NeuroSkill service and BCI device |
| `/node-inspect-debugger` | Node inspector and local project |
| `/openhue` | Hue Bridge · commands = openhue |
| `/page-agent` | Browser, page-agent and model provider |
| `/peft` | peft>=0.13.0 · transformers>=4.45.0 · torch>=2.0.0 · bitsandbytes>=0.43.0 |
| `/pinggy-tunnel` | SSH and Pinggy service |
| `/pokemon-player` | Emulator, game files and Python |
| `/publish-site` | Hosting account and deployment CLI |
| `/pytorch-lightning` | lightning · torch · transformers |
| `/saelens` | sae-lens>=6.0.0 · transformer-lens>=2.0.0 · torch>=2.0.0 |
| `/scrollcraft` | Playwright and video provider |
| `/segment-anything-model` | segment-anything · transformers>=4.30.0 · torch>=1.7.0 |
| `/simpo` | torch · transformers · datasets · trl · accelerate |
| `/songsee` | Audio input · commands = songsee |
| `/tldraw-offline` | tldraw application and browser automation |
| `/unreal-mcp` | Unreal Editor and MCP plugin · Unreal Editor 5.8+ with the Unreal MCP plugin enabled and its server running |
