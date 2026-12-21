# Hermes 1.0.8 skill audit

185 upstream guides. Platform and declared requirements come from each pinned guide. Notes include workflow prerequisites and alternatives. A platform listing alone does not establish working integration. Script references are never executed automatically. Review-only entries have no installer or execution path in this manager.

Draft uses text only. Export creates a file from an answer without executing generated code, trading, calling external accounts or validating financial calculations. Search uses the existing retrieval service. External tools and account access are outside the local adapter.

| Guide | Windows | Local capability | Requirements and limits |
|---|---|---|---|
| [agent-merge-conflict-arbiter](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/autonomous-ai-agents/agent-merge-conflict-arbiter/SKILL.md) | Yes | External setup  | Git checkout, merge state and agent handoff |
| [antigravity-cli](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/autonomous-ai-agents/antigravity-cli/SKILL.md) | Yes | External setup  | Antigravity CLI (agy), account |
| [blackbox](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/autonomous-ai-agents/blackbox/SKILL.md) | Yes | External setup  | Blackbox CLI, account |
| [dynamic-workflow](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/autonomous-ai-agents/dynamic-workflow/SKILL.md) | Yes | External setup  | Hermes orchestration and subagent tools |
| [grok](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/autonomous-ai-agents/grok/SKILL.md) | Yes | External setup  | Grok CLI, xAI login |
| [opencode](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/autonomous-ai-agents/opencode/SKILL.md) | Yes | External setup  | OpenCode CLI and model provider |
| [openhands](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/autonomous-ai-agents/openhands/SKILL.md) | No | Unsupported OS  | linux / macos · OpenHands CLI, provider and sandbox |
| [evm](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/blockchain/evm/SKILL.md) | Yes | External setup  | RPC service, wallet address · terminal |
| [hyperliquid](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/blockchain/hyperliquid/SKILL.md) | Yes | External setup  | Hyperliquid API |
| [solana](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/blockchain/solana/SKILL.md) | Yes | External setup  | Solana RPC and price data |
| [one-three-one-rule](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/communication/one-three-one-rule/SKILL.md) | Yes | Draft  | Local model and supplied text |
| [ai-presenter-video](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/creative/ai-presenter-video/SKILL.md) | No | Unsupported OS  | linux / macos · Media services, video encoder · ffmpeg · ffprobe · python3 |
| [anatomy](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/creative/anatomy/SKILL.md) | Yes | External setup  | Playwright and Chromium for rendering |
| [archify](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/creative/archify/SKILL.md) | Yes | External setup  | HTML preview and validation tools |
| [ascii-art](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/creative/ascii-art/SKILL.md) | Yes | Export txt | pyfiglet for text banners. Image conversion is separate |
| [auteur](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/creative/auteur/SKILL.md) | Yes | External setup  | Playwright and Chromium |
| [baoyu-article-illustrator](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/creative/baoyu-article-illustrator/SKILL.md) | Yes | External setup  | Image generation provider |
| [baoyu-comic](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/creative/baoyu-comic/SKILL.md) | Yes | External setup  | Image generation provider |
| [brag-slim](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/creative/brag-slim/SKILL.md) | Yes | External setup  | Video rendering tools |
| [brag](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/creative/brag/SKILL.md) | Yes | External setup  | Hyperframes, FFmpeg, GitHub access for private projects |
| [comfyui](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/creative/comfyui/SKILL.md) | Yes | External setup  | ComfyUI server, checkpoints and compute · commands = python |
| [concept-diagrams](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/creative/concept-diagrams/SKILL.md) | Yes | External setup  | HTML and SVG viewer |
| [creative-ideation](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/creative/creative-ideation/SKILL.md) | Yes | Draft  | Local model and supplied text |
| [design-md](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/creative/design-md/SKILL.md) | Yes | External setup  | Node and @google/design.md CLI |
| [draw-your-font](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/creative/draw-your-font/SKILL.md) | Yes | External setup  | Node and draw-your-font · node · npx |
| [dream-loop](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/creative/dream-loop/SKILL.md) | No | Unsupported OS  | linux / macos · Scheduler, memory and search |
| [excalidraw](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/creative/excalidraw/SKILL.md) | Yes | External setup  | Excalidraw viewer, cryptography for sharing |
| [heartmula](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/creative/heartmula/SKILL.md) | No | Unsupported OS  | linux / macos · HeartMuLa weights and GPU |
| [hyperframes](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/creative/hyperframes/SKILL.md) | Yes | External setup  | Hyperframes CLI and video encoder · commands = node, ffmpeg, npx · terminal |
| [impeccable](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/creative/impeccable/SKILL.md) | Yes | External setup  | Impeccable CLI for validation |
| [ip-as-logo](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/creative/ip-as-logo/SKILL.md) | Yes | External setup  | Image generation provider |
| [kanban-video-orchestrator](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/creative/kanban-video-orchestrator/SKILL.md) | Yes | External setup  | Kanban, delegated agents and media tools |
| [meme-generation](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/creative/meme-generation/SKILL.md) | Yes | Export png | Pillow. Local text card only, no online templates |
| [mono-color](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/creative/mono-color/SKILL.md) | Yes | External setup  | Image generation provider |
| [pixel-art](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/creative/pixel-art/SKILL.md) | Yes | Export grid | Pillow. Local palette grid only |
| [pretext](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/creative/pretext/SKILL.md) | Yes | External setup  | Browser and Pretext JS |
| [simple-english](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/creative/simple-english/SKILL.md) | Yes | Draft  | Local model and supplied text |
| [sketch](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/creative/sketch/SKILL.md) | Yes | External setup  | HTML viewer, GSD for scaffolding |
| [social-media-content-calendar](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/creative/social-media-content-calendar/SKILL.md) | Yes | Draft  | Local model and supplied text |
| [system-atlas](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/creative/system-atlas/SKILL.md) | No | Unsupported OS  | linux / macos · Node and local web server |
| [tldraw-offline](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/creative/tldraw-offline/SKILL.md) | Yes | External setup  | tldraw application and browser automation |
| [unreal-mcp](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/creative/unreal-mcp/SKILL.md) | Yes | External setup  | Unreal Editor and MCP plugin · Unreal Editor 5.8+ with the Unreal MCP plugin enabled and its server running |
| [jupyter-notebook](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/data-science/jupyter-notebook/SKILL.md) | Yes | Export ipynb | Jupyter kernel and hamelnb for execution. Local export is an unexecuted notebook |
| [actual-setup](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/devops/actual-setup/SKILL.md) | Yes | External setup  | Actual Computer account |
| [docker-management](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/devops/docker-management/SKILL.md) | Yes | External setup  | Docker Engine and CLI · terminal |
| [hermes-s6-container-supervision](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/devops/hermes-s6-container-supervision/SKILL.md) | No | Unsupported OS  | linux · s6-overlay and container runtime |
| [inference-sh-cli](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/devops/inference-sh-cli/SKILL.md) | Yes | External setup  | inference.sh CLI and account |
| [pinggy-tunnel](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/devops/pinggy-tunnel/SKILL.md) | Yes | External setup  | SSH and Pinggy service |
| [setup-wizard-generator](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/devops/setup-wizard-generator/SKILL.md) | No | Unsupported OS  | linux / macos · Shell and deployment tools |
| [watchers](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/devops/watchers/SKILL.md) | No | Unsupported OS  | linux / macos · Hermes observers, scheduler and provider access · terminal |
| [adversarial-ux-test](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/dogfood/adversarial-ux-test/SKILL.md) | Yes | Draft  | Local model and supplied text |
| [agentmail](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/email/agentmail/SKILL.md) | Yes | External setup  | AgentMail account · commands = agentmail · name = AGENTMAIL_API_KEY · prompt = AgentMail API key (starts with am_) · help = Create one at https://console.agentmail.to — or run the CLI self-signup flow in references/signup.md to obtain a key without one. · required_for = authenticating the agentmail CLI; not needed before self-signup · optional = True |
| [3-statement-model](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/finance/3-statement-model/SKILL.md) | Yes | Export xlsx | openpyxl for table exports. No automatic formula execution |
| [comps-analysis](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/finance/comps-analysis/SKILL.md) | Yes | Export xlsx | openpyxl for table exports. No automatic formula execution |
| [dcf-model](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/finance/dcf-model/SKILL.md) | Yes | Export xlsx | openpyxl for table exports. No automatic formula execution |
| [excel-author](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/finance/excel-author/SKILL.md) | Yes | Export xlsx | openpyxl for table exports. No automatic formula execution |
| [lbo-model](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/finance/lbo-model/SKILL.md) | Yes | Export xlsx | openpyxl for table exports. No automatic formula execution |
| [merger-model](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/finance/merger-model/SKILL.md) | Yes | Export xlsx | openpyxl for table exports. No automatic formula execution |
| [polymarket](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/finance/polymarket/SKILL.md) | Yes | External setup  | Polymarket API |
| [pptx-author](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/finance/pptx-author/SKILL.md) | Yes | Export pptx | python-pptx for slide drafts |
| [stocks](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/finance/stocks/SKILL.md) | Yes | External setup  | Yahoo Finance or Alpha Vantage |
| [minecraft-modpack-server](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/gaming/minecraft-modpack-server/SKILL.md) | No | Unsupported OS  | linux / macos · Java and game server files |
| [pokemon-player](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/gaming/pokemon-player/SKILL.md) | Yes | External setup  | Emulator, game files and Python |
| [fitness-nutrition](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/health/fitness-nutrition/SKILL.md) | Yes | External setup  | wger or USDA data service · name = USDA_API_KEY · prompt = USDA FoodData Central API key (free) · help = Get one free at https://fdc.nal.usda.gov/api-key-signup/ — or skip to use DEMO_KEY with lower rate limits · required_for = higher rate limits on food/nutrition lookups (DEMO_KEY works without signup) · optional = True |
| [neuroskill-bci](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/health/neuroskill-bci/SKILL.md) | Yes | External setup  | NeuroSkill service and BCI device |
| [fastmcp](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/mcp/fastmcp/SKILL.md) | Yes | External setup  | fastmcp and httpx · commands = python |
| [mcp-oauth-remote-gateway](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/mcp/mcp-oauth-remote-gateway/SKILL.md) | No | Unsupported OS  | linux / macos · OAuth client and MCP gateway |
| [mcporter](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/mcp/mcporter/SKILL.md) | Yes | External setup  | Node and mcporter · commands = npx |
| [gif-search](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/media/gif-search/SKILL.md) | Yes | External setup  | Tenor account · env_vars = TENOR_API_KEY · commands = curl, jq |
| [songsee](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/media/songsee/SKILL.md) | Yes | External setup  | Audio input · commands = songsee |
| [accelerate](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/mlops/accelerate/SKILL.md) | Yes | External setup  | accelerate · torch · transformers |
| [chroma](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/mlops/chroma/SKILL.md) | Yes | External setup  | chromadb · sentence-transformers |
| [evaluating-llms-harness](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/mlops/evaluation/evaluating-llms-harness/SKILL.md) | No | Unsupported OS  | linux / macos · lm-eval · transformers · vllm |
| [faiss](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/mlops/faiss/SKILL.md) | No | Unsupported OS  | linux / macos · faiss-cpu · faiss-gpu · numpy |
| [flash-attention](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/mlops/flash-attention/SKILL.md) | No | Unsupported OS  | linux / macos · flash-attn · torch · transformers |
| [llama-cpp](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/mlops/inference/llama-cpp/SKILL.md) | Yes | External setup  | llama-cpp-python>=0.2.0 |
| [serving-llms-vllm](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/mlops/inference/serving-llms-vllm/SKILL.md) | No | Unsupported OS  | linux / macos · vllm · torch · transformers |
| [lambda-labs](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/mlops/lambda-labs/SKILL.md) | Yes | External setup  | GPU cloud account · lambda-cloud-client>=1.0.0 |
| [modal](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/mlops/modal/SKILL.md) | Yes | External setup  | Modal account · modal>=1.0 |
| [segment-anything-model](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/mlops/models/segment-anything-model/SKILL.md) | Yes | External setup  | segment-anything · transformers>=4.30.0 · torch>=1.7.0 |
| [nemo-curator](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/mlops/nemo-curator/SKILL.md) | No | Unsupported OS  | linux / macos · nemo-curator · cudf · dask · rapids |
| [obliteratus](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/mlops/obliteratus/SKILL.md) | No | Unsupported OS  | linux / macos · obliteratus · torch · transformers · bitsandbytes · accelerate · safetensors |
| [peft](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/mlops/peft/SKILL.md) | Yes | External setup  | peft>=0.13.0 · transformers>=4.45.0 · torch>=2.0.0 · bitsandbytes>=0.43.0 |
| [pytorch-fsdp](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/mlops/pytorch-fsdp/SKILL.md) | No | Unsupported OS  | linux / macos · torch>=2.0 · transformers |
| [pytorch-lightning](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/mlops/pytorch-lightning/SKILL.md) | Yes | External setup  | lightning · torch · transformers |
| [dspy](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/mlops/research/dspy/SKILL.md) | Yes | External setup  | dspy · openai · anthropic |
| [saelens](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/mlops/saelens/SKILL.md) | Yes | External setup  | sae-lens>=6.0.0 · transformer-lens>=2.0.0 · torch>=2.0.0 |
| [simpo](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/mlops/simpo/SKILL.md) | Yes | External setup  | torch · transformers · datasets · trl · accelerate |
| [slime](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/mlops/slime/SKILL.md) | No | Unsupported OS  | linux / macos · sglang-router>=0.2.3 · ray · torch>=2.0.0 · transformers>=4.40.0 |
| [tensorrt-llm](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/mlops/tensorrt-llm/SKILL.md) | No | Unsupported OS  | linux · tensorrt-llm · torch |
| [torchtitan](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/mlops/torchtitan/SKILL.md) | No | Unsupported OS  | linux / macos · torch>=2.6.0 · torchtitan>=0.2.0 · torchao>=0.5.0 |
| [axolotl](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/mlops/training/axolotl/SKILL.md) | No | Unsupported OS  | linux / macos · axolotl · torch · transformers · datasets · peft · accelerate · deepspeed |
| [unsloth](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/mlops/training/unsloth/SKILL.md) | No | Unsupported OS  | linux / macos · unsloth · torch · transformers · trl · datasets · peft |
| [stripe-link-cli](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/payments/stripe-link-cli/SKILL.md) | No | Unsupported OS  | linux / macos · Stripe Link CLI and account |
| [stripe-projects](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/payments/stripe-projects/SKILL.md) | No | Unsupported OS  | linux / macos · Stripe CLI and account |
| [box](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/productivity/box/SKILL.md) | Yes | External setup  | Box account · commands = box |
| [canvas](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/productivity/canvas/SKILL.md) | Yes | External setup  | Canvas account · env_vars = CANVAS_API_TOKEN, CANVAS_BASE_URL |
| [decision-questionnaire](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/productivity/decision-questionnaire/SKILL.md) | Yes | Draft  | Local model and supplied text |
| [google-workspace](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/productivity/google-workspace/SKILL.md) | Yes | External setup  | gws CLI or Google SDK and OAuth · path = google_token.json · description = Google OAuth2 token (created by setup script) · path = google_client_secret.json · description = Google OAuth2 client credentials (downloaded from Google Cloud Console) |
| [here-now](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/productivity/here-now/SKILL.md) | No | Unsupported OS  | macos / linux · here.now account · commands = curl, file, jq · terminal |
| [live-dashboard](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/productivity/live-dashboard/SKILL.md) | Yes | External setup  | Data source and dashboard host |
| [memento-flashcards](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/productivity/memento-flashcards/SKILL.md) | No | Unsupported OS  | macos / linux · Memento app · terminal |
| [property-listings](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/productivity/property-listings/SKILL.md) | Yes | External setup  | Listings data and desktop cards |
| [shop](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/productivity/shop/SKILL.md) | Yes | External setup  | Shopify CLI and account · commands = curl, node |
| [siyuan](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/productivity/siyuan/SKILL.md) | Yes | External setup  | SiYuan API · env_vars = SIYUAN_TOKEN · commands = curl, jq · name = SIYUAN_TOKEN · prompt = SiYuan API token · help = Settings > About in SiYuan desktop app · name = SIYUAN_URL · prompt = SiYuan instance URL (default http://127.0.0.1:6806) · required_for = remote instances |
| [telephony](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/productivity/telephony/SKILL.md) | Yes | External setup  | Twilio or voice provider account |
| [bioinformatics](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/research/bioinformatics/SKILL.md) | No | Review only  | linux / macos · Specialist review required. Automatic setup disabled |
| [blogwatcher](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/research/blogwatcher/SKILL.md) | Yes | External setup  | Feed subscriptions · commands = blogwatcher-cli |
| [darwinian-evolver](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/research/darwinian-evolver/SKILL.md) | No | Unsupported OS  | linux / macos · Python and model provider |
| [domain-intel](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/research/domain-intel/SKILL.md) | Yes | Review only  | Specialist review required. Automatic setup disabled |
| [drug-discovery](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/research/drug-discovery/SKILL.md) | Yes | Review only  | Specialist review required. Automatic setup disabled |
| [gitnexus-explorer](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/research/gitnexus-explorer/SKILL.md) | Yes | External setup  | GitNexus, Node and indexed project |
| [llm-wiki](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/research/llm-wiki/SKILL.md) | Yes | External setup  | Markdown vault, optional Obsidian CLI |
| [osint-investigation](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/research/osint-investigation/SKILL.md) | Yes | Review only  | Specialist review required. Automatic setup disabled |
| [parallel-cli](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/research/parallel-cli/SKILL.md) | Yes | External setup  | Parallel CLI and account |
| [qmd](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/research/qmd/SKILL.md) | No | Unsupported OS  | macos / linux · QMD CLI and index |
| [research-paper-writing](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/research/research-paper-writing/SKILL.md) | No | Unsupported OS  | linux / macos · semanticscholar · arxiv · habanero · requests · scipy · numpy · matplotlib · SciencePlots · terminal · files |
| [rss-feeds](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/research/rss-feeds/SKILL.md) | Yes | External setup  | Feed URL and HTTP client |
| [scrapling](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/research/scrapling/SKILL.md) | Yes | External setup  | Browser binaries for dynamic pages · commands = scrapling, python |
| [1password](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/security/1password/SKILL.md) | Yes | External setup  | 1Password CLI and account |
| [godmode](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/security/godmode/SKILL.md) | Yes | Review only  | Specialist review required. Automatic setup disabled |
| [oss-forensics](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/security/oss-forensics/SKILL.md) | Yes | Review only  | Specialist review required. Automatic setup disabled |
| [sherlock](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/security/sherlock/SKILL.md) | Yes | Review only  | Specialist review required. Automatic setup disabled |
| [unbroker](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/security/unbroker/SKILL.md) | Yes | Review only  | Specialist review required. Automatic setup disabled |
| [web-pentest](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/security/web-pentest/SKILL.md) | No | Review only  | linux / macos · Specialist review required. Automatic setup disabled |
| [openhue](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/smart-home/openhue/SKILL.md) | Yes | External setup  | Hue Bridge · commands = openhue |
| [reddit-reading](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/social-media/reddit-reading/SKILL.md) | Yes | External setup  | Reddit access for authenticated requests |
| [ast-grep](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/software-development/ast-grep/SKILL.md) | Yes | External setup  | ast-grep CLI |
| [code-wiki](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/software-development/code-wiki/SKILL.md) | Yes | External setup  | Repository file access and Mermaid viewer |
| [grill-me](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/software-development/grill-me/SKILL.md) | Yes | Draft  | Local model and supplied text |
| [hermes-agent-skill-authoring](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/software-development/hermes-agent-skill-authoring/SKILL.md) | Yes | Draft  | Local model and supplied text |
| [inspecting-hermes-desktop-dom](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/software-development/inspecting-hermes-desktop-dom/SKILL.md) | Yes | External setup  | Hermes Desktop and developer tools |
| [node-inspect-debugger](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/software-development/node-inspect-debugger/SKILL.md) | Yes | External setup  | Node inspector and local project |
| [pr-lens](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/software-development/pr-lens/SKILL.md) | No | Unsupported OS  | linux / macos · Node and PR Lens CLI |
| [python-debugpy](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/software-development/python-debugpy/SKILL.md) | No | Unsupported OS  | linux / macos · debugpy and target Python process |
| [rest-graphql-debug](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/software-development/rest-graphql-debug/SKILL.md) | Yes | External setup  | HTTP client and test API |
| [subagent-driven-development](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/software-development/subagent-driven-development/SKILL.md) | Yes | External setup  | Delegation API |
| [cloudflare-temporary-deploy](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/web-development/cloudflare-temporary-deploy/SKILL.md) | Yes | External setup  | Wrangler and Cloudflare |
| [har-derived-api-client](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/web-development/har-derived-api-client/SKILL.md) | Yes | External setup  | Browser and HAR capture |
| [page-agent](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/web-development/page-agent/SKILL.md) | Yes | External setup  | Browser, page-agent and model provider |
| [publish-site](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/web-development/publish-site/SKILL.md) | Yes | External setup  | Hosting account and deployment CLI |
| [scrollcraft](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/optional-skills/web-development/scrollcraft/SKILL.md) | Yes | External setup  | Playwright and video provider |
| [apple-notes](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/skills/apple/apple-notes/SKILL.md) | No | Unsupported OS  | macos · Notes app · commands = memo |
| [apple-reminders](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/skills/apple/apple-reminders/SKILL.md) | No | Unsupported OS  | macos · Reminders app · commands = remindctl |
| [findmy](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/skills/apple/findmy/SKILL.md) | No | Unsupported OS  | macos · Apple account and Find My |
| [imessage](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/skills/apple/imessage/SKILL.md) | No | Unsupported OS  | macos · Messages app · commands = imsg |
| [claude-code](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/skills/autonomous-ai-agents/claude-code/SKILL.md) | Yes | External setup  | Claude Code CLI and provider |
| [codex](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/skills/autonomous-ai-agents/codex/SKILL.md) | Yes | External setup  | Codex CLI and provider |
| [computer-use](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/skills/autonomous-ai-agents/computer-use/SKILL.md) | Yes | External setup  | Desktop control permissions |
| [hermes-agent](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/skills/autonomous-ai-agents/hermes-agent/SKILL.md) | Yes | External setup  | Full Hermes CLI for configuration |
| [architecture-diagram](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/skills/creative/architecture-diagram/SKILL.md) | Yes | External setup  | HTML and SVG viewer |
| [ascii-video](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/skills/creative/ascii-video/SKILL.md) | Yes | External setup  | FFmpeg, fonts and video input |
| [baoyu-infographic](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/skills/creative/baoyu-infographic/SKILL.md) | Yes | External setup  | Image provider |
| [claude-design](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/skills/creative/claude-design/SKILL.md) | Yes | External setup  | HTML viewer |
| [humanizer](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/skills/creative/humanizer/SKILL.md) | Yes | Draft  | Local model and supplied text |
| [manim-video](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/skills/creative/manim-video/SKILL.md) | Yes | External setup  | Manim CE, FFmpeg and optional LaTeX |
| [p5js](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/skills/creative/p5js/SKILL.md) | Yes | External setup  | p5.js and browser |
| [popular-web-designs](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/skills/creative/popular-web-designs/SKILL.md) | Yes | External setup  | HTML viewer |
| [songwriting-and-ai-music](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/skills/creative/songwriting-and-ai-music/SKILL.md) | Yes | Draft  | Local model and supplied text |
| [sdlc-review](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/skills/devops/sdlc-review/SKILL.md) | Yes | External setup  | Kanban access for handoffs · kanban |
| [email-inbox-triage](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/skills/email/email-inbox-triage/SKILL.md) | Yes | External setup  | Mail account for live threads |
| [himalaya](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/skills/email/himalaya/SKILL.md) | Yes | External setup  | Mail account · commands = himalaya |
| [youtube-content](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/skills/media/youtube-content/SKILL.md) | Yes | External setup  | Transcript service or yt-dlp |
| [obsidian](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/skills/note-taking/obsidian/SKILL.md) | Yes | External setup  | Obsidian vault |
| [document-to-action-items](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/skills/productivity/document-to-action-items/SKILL.md) | Yes | Draft  | Local model and supplied text |
| [maps](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/skills/productivity/maps/SKILL.md) | Yes | External setup  | OpenStreetMap and routing services · terminal |
| [meeting-action-items](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/skills/productivity/meeting-action-items/SKILL.md) | Yes | Draft  | Local model and supplied text |
| [microsoft-office](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/skills/productivity/microsoft-office/SKILL.md) | Yes | Export docx | python-docx and lxml for DOCX drafts. Use excel-author or pptx-author for other formats |
| [pdf](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/skills/productivity/pdf/SKILL.md) | Yes | Export pdf | ReportLab for PDF creation. OCR and editing are separate |
| [product-price-monitor](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/skills/productivity/product-price-monitor/SKILL.md) | Yes | External setup  | Search and scheduling |
| [teams-meeting-pipeline](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/skills/productivity/teams-meeting-pipeline/SKILL.md) | Yes | External setup  | Microsoft Graph credentials · env_vars = MSGRAPH_TENANT_ID, MSGRAPH_CLIENT_ID, MSGRAPH_CLIENT_SECRET · commands = hermes |
| [weekly-review-planning](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/skills/productivity/weekly-review-planning/SKILL.md) | Yes | Draft  | Local model and supplied text |
| [arxiv](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/skills/research/arxiv/SKILL.md) | Yes | Search  | arXiv public API |
| [competitor-news-monitor](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/skills/research/competitor-news-monitor/SKILL.md) | Yes | External setup  | Search and scheduling |
| [grounded-citations](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/skills/research/grounded-citations/SKILL.md) | Yes | Search  | Public search or SearXNG |
| [xurl](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/skills/social-media/xurl/SKILL.md) | No | Unsupported OS  | linux / macos · X API credentials · commands = xurl |
| [codebase-inspection](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/skills/software-development/codebase-inspection/SKILL.md) | Yes | External setup  | commands = pygount |
| [dogfood](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/skills/software-development/dogfood/SKILL.md) | Yes | External setup  | Browser automation and authorized test site |
| [github](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/skills/software-development/github/SKILL.md) | Yes | External setup  | GitHub CLI and login for private actions |
| [requesting-code-review](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/skills/software-development/requesting-code-review/SKILL.md) | Yes | External setup  | Git, linters and project tests |
| [simplify-code](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/skills/software-development/simplify-code/SKILL.md) | Yes | External setup  | Agent delegation and project tests |
| [spike](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/skills/software-development/spike/SKILL.md) | Yes | External setup  | Project-specific compiler and tests |
| [systematic-debugging](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/skills/software-development/systematic-debugging/SKILL.md) | Yes | External setup  | Logs and project test runner for verification |
| [test-driven-development](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/skills/software-development/test-driven-development/SKILL.md) | Yes | External setup  | Project test runner |
| [blocked-page-recovery](https://github.com/NousResearch/hermes-agent/blob/v1.0.8/skills/web/blocked-page-recovery/SKILL.md) | Yes | External setup  | Alternate retrieval service |
