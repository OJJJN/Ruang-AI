# Ruang AI 0.4.0 beta 5

The Windows executable serves the UI on `127.0.0.1:17843`. With `--mcp` it runs a separate stdio server for an external client. The desktop process must stay open.

The desktop composer calls /tools/search before plugins and /chat when Web is enabled. A single bounded worker uses Hermes 1.0.8’s DDGS adapter. The app ranks sources and passes results to /chat without a second search. The automatic lookup is separate from the optional Hermes agent. Eco, Balanced and Performance return up to 3, 5 and 8 sources. Custom SearXNG requests never fall back to a different provider.

## Model requests

```mermaid
flowchart TD
 UI["Chat and project context"] --> Pick["Local router"]
 Skills["Reviewed SKILL.md"] --> UI
 Pick --> Gate["One generation at a time"]
 IDE["Coding client"] --> Gateway["Local API gateway"]
 Gateway -->|Local model| Gate
 Gateway -->|Other Claude models| Provider["Configured upstream"]
 Gate --> Chat["Chat or built-in agent"]
 Gate --> Hermes["Optional Hermes process"]
 Chat --> Ollama["Local Ollama"]
 Hermes --> Ollama
 Hermes -->|Web mode only| Search["Web provider"]
 Ollama -->|Chat stream| View["Thinking panel and answer"]
```

- Run the PC check with your usual applications open. Estimates use a 4K text context. Long skills, documents, images and tool descriptions can use more memory. The agent checks the device budget before starting. Select Eco to limit its work.
- Native chat forwards the optional thinking field from Ollama only when Think is on. The timer measures the interval between the first thinking event and the answer or stream completion. A model may omit this field. The panel is transient and excluded from chat history and Markdown export.
- The built-in agent runs local procedures. The optional Python runner creates a temporary Hermes home per request, uses the local model endpoint, and limits Eco, Balanced and Performance to 2, 4 and 6 iterations. The runner times out after four minutes. It returns a final answer. Web mode exposes only web_search and web_extract and asks for consent for the whole task.
- Coding tools and MCP are independent. Choose a model in Coding tools to configure inference. Claude Code can use an approved local proxy for other model requests to your existing gateway. Restore your previous gateway before uninstalling.

## Tool requests

```mermaid
flowchart TD
 Client["Codex or another MCP client"] --> Stdio["RuangAI.exe --mcp"]
 Stdio -->|ruang_status| Check["Desktop handshake"]
 Stdio -->|Tool request| Relay["Authenticated loopback relay"]
 Relay --> Confirm["Review in foreground window"]
 Confirm -->|Decline| Error["Return error"]
 Confirm -->|Approve once| Run["Run selected tool"]
 Run --> Read["Figma frame or search"]
 Run --> Plugin["Selected MCP connection"]
 Plugin --> Remote["Remote server"]
 Plugin --> Helper["One local helper"]
```

1. Plugins detects Codex from the executable or configuration. Review the proposed entry before connecting. A backup is written before editing an existing file. Restart the client, call ruang_status, then click Check again. The handshake confirms contact from a bridge this session. It cannot identify a particular client.
2. Another client can use Copy MCP JSON. Merge the entry into its own settings. The desktop relay uses the gateway key in your user configuration directory. The copied entry contains only a command and arguments.
3. Keep the window visible. Each external tool request has a 90-second response window, including execution. A timeout after approval cannot undo an action. Check the service before retrying a write.
4. Use ruang_tools to inspect the selected plugin and ruang_call to invoke it. The separate figma_get_design tool reads a frame through the Figma REST API with a session token. It returns up to 120 layers from a depth-limited request. Editing the canvas is unsupported.
5. One managed helper stays active at a time. Switching tools or four minutes of inactivity closes its connection. An isolated Edge session can lose its tabs. Local helpers run with your account permissions and can access files. Review package sources, project paths and arguments before connecting.

## Storage and network access

Chats and imported instructions live in the browser profile. Treat imported instructions and retrieved text as untrusted. Review long instructions against your model context. Import reads the Markdown instructions only. No project scripts or private repositories are included.

The Windows setup checks free space in the temporary directory and the user profile. Required space includes compressed and expanded runtime files plus a reserve. A staged runtime replaces the previous managed copy only after extraction succeeds. The app loads Python, uv, Node.js, MarkItDown, Serena and the browser and OAuth helpers from the runtime directory beside the executable. The build checks the Hermes source archive and each guide. Only the selected guide is loaded for a request. Platform-specific apps, additional scripts, third-party accounts and browser installations may still be required. Uninstall removes the managed runtime. Files from earlier manual installs, OAuth caches and models remain.

Search queries, plugin arguments and authorized results can leave your PC. A connected agent may send returned data to its own model provider. Only use a trusted SearXNG instance with JSON support. An external service can require separate login, quotas or payment.

## First use of a skill

The fixed adapter map in assets/audit.mjs selects a renderer. Only three additional wheels are allowed by skills.go. A setup request holds both the installation and generation locks. It rejects active model downloads, requires 2 GiB plus 256 MiB of headroom on the cache drive, and waits up to 30 seconds for CPU below 85%, RAM usage below 88% and at least 1 GiB available RAM. This is an admission check. It does not suspend a transfer already in progress.

The bundled uv installs one hash-checked wheel without source builds or dependency resolution. Its other dependencies come from the bundled helper libraries. A temporary directory is promoted after rendering a sample successfully. Failed attempts are cleaned up. These optional files are in the per-user cache under RuangAI/skill-packs/py314 and may survive uninstall. The renderer accepts plain text and a fixed format. Keep notebooks unexecuted until you have reviewed the code.
