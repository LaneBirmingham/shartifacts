# Agents and MCP

shartifacts speaks MCP over Streamable HTTP at `/mcp` on the workspace address, such as `http://192.168.1.20:8080/mcp`, or `https://myserver.tailnet-name.ts.net/mcp` behind `tailscale serve`. **Connect an agent** in the web UI shows the address of your server and the commands below, ready to copy.

The agent has to reach the workspace the way a browser does: from the same machine, your network or your tailnet. Hosted agents that connect from a provider's cloud, such as claude.ai custom connectors, cannot reach a private server.

## Client setup

Replace the URL with your server's.

**Claude Code**

```sh
claude mcp add --transport http --scope user shartifacts http://192.168.1.20:8080/mcp
```

**Codex CLI**

```sh
codex mcp add shartifacts --url http://192.168.1.20:8080/mcp
```

or in `~/.codex/config.toml`:

```toml
[mcp_servers.shartifacts]
url = "http://192.168.1.20:8080/mcp"
```

**Cursor**: `~/.cursor/mcp.json` (or `.cursor/mcp.json` in a project)

```json
{ "mcpServers": { "shartifacts": { "url": "http://192.168.1.20:8080/mcp" } } }
```

**VS Code (Copilot agent mode)**: `.vscode/mcp.json`

```json
{ "servers": { "shartifacts": { "type": "http", "url": "http://192.168.1.20:8080/mcp" } } }
```

**Gemini CLI**: `~/.gemini/settings.json`

```json
{ "mcpServers": { "shartifacts": { "httpUrl": "http://192.168.1.20:8080/mcp" } } }
```

**Claude Desktop and other clients that run only local (stdio) servers** can bridge with [`mcp-remote`](https://www.npmjs.com/package/mcp-remote):

```json
{ "mcpServers": { "shartifacts": { "command": "npx", "args": ["-y", "mcp-remote", "http://192.168.1.20:8080/mcp", "--allow-http"] } } }
```

**Anything else**: give the client a remote MCP server, transport **Streamable HTTP** (sometimes called just "HTTP"), with the URL above. Most `mcpServers` files accept `{"type": "http", "url": "…"}`.

### With sign-in on

Once the workspace has an owner password ([security.md](security.md#sign-in)), agents need a token too, sent as `Authorization: Bearer shx_…`. Without one, `/mcp` answers `401` with a message saying how to get one. Make a token per agent, so you can revoke one without touching the others:

- **Connect an agent** asks for a name, makes the token and fills it into the commands, or
- **Sign-in** in the workspace lists, makes and revokes tokens, or
- on the server: `shartifacts auth token "Codex on my laptop"` (with Docker, `docker compose exec shartifacts shartifacts auth token NAME`) prints one.

A token is shown only once. Then add it to the client:

```sh
claude mcp add --transport http --scope user shartifacts http://192.168.1.20:8080/mcp \
  --header "Authorization: Bearer shx_…"                                   # Claude Code

export SHARTIFACTS_TOKEN=shx_…        # in your shell profile too, so Codex always has it
codex mcp add shartifacts --url http://192.168.1.20:8080/mcp --bearer-token-env-var SHARTIFACTS_TOKEN
```

In configuration files, add the header next to the URL: `"headers": {"Authorization": "Bearer shx_…"}` for Cursor, VS Code and Gemini CLI, and `bearer_token_env_var = "SHARTIFACTS_TOKEN"` in Codex's `config.toml`. With `mcp-remote`, add `"--header", "Authorization:${AUTH_HEADER}"` to `args` and `"env": {"AUTH_HEADER": "Bearer shx_…"}`.

Tokens can do everything in the workspace except manage the password and tokens. Media upload URLs that tools hand out to an agent's shell carry a signed grant instead of the token, which lasts an hour, or until the token is revoked; `list_media` gives a fresh one. When an agent calls an app's backend with its token (`curl …/run/ID/live/api/…`), shartifacts removes the token before the backend sees the request.

The server uses the official Go MCP SDK in stateless JSON-response mode. No SSE subscription or session ID is needed (only a token, once sign-in is on), and it accepts the current protocol and older SDK-negotiated initializations. When it starts, an agent receives short instructions: the tools of [code mode](#code-mode), the artifact kinds, that updates need `base_version`, what sandboxed previews refuse, where the design system and the media upload URL are, how to archive, and where links point. The full guide (libraries and the capability runtime, supporting files, search, comments, tidying up, media, apps and design) is `spec.guide` in `search`, and the MCP resource `shartifacts://guide`, which an agent reads with `resources/read` when it needs more. A prompt such as *"make me a packing checklist in shartifacts"* is still enough.

Links that tools hand out for people use `SHARTIFACTS_PUBLIC_ORIGIN` when it is set, so an agent connected by LAN address still gives you `https://…` links you can open anywhere on your tailnet. `create_artifact`, `update_artifact`, `get_artifact`, `list_artifacts` and `search_artifacts` return each artifact's link as `url`, and agents are told to copy it verbatim: some clients rewrite a link the model put together itself into a search redirect. The exception is `update_artifact` with `ids`, which answers with IDs only.

## Code mode

By default an agent gets two tools for everything, `search` and `execute`, rather than one per operation, and [one more](#the-design-system) for the design system: the design Cloudflare calls [Code Mode](https://blog.cloudflare.com/code-mode-mcp/). Each takes `code`, a JavaScript async arrow function. `search` runs it against a spec of every operation; `execute` runs it against the operations themselves, as methods of `shartifacts`. One `execute` can chain calls, loop over results and filter them, and returns only what the function returns, so neither the operations' descriptions nor their intermediate results pass through the agent's context. Connecting costs an agent about 1,200 tokens (the three tools and the instructions), where the 18 tools of tools mode cost about 5,500.

**search** sees `spec`:

- `spec.operations`: each operation by name (the table below), with `description`, `signature` (a TypeScript declaration of its input, field descriptions as doc comments), `input` (its JSON Schema, with nothing left to resolve) and `destructive` (on `delete_artifact` and `manage_app`).
- `spec.guide`: the full guide, as an array of paragraphs.

```js
async () => spec.operations.update_artifact.signature
async () => spec.guide.filter((p) => /upload/i.test(p))
```

**execute** sees `shartifacts`, whose methods are the operations. Each takes one object of arguments and resolves to the operation's JSON result, or to a string for the ones that answer in text (`get_design_system`, `get_app` with `guide`), and throws an `Error` with the tool's message, and the operation's name as `operation`, when it fails:

```js
async () => {
  const a = await shartifacts.get_artifact({ id: "e0a8ac16adfe58c789c35461" });
  const r = a.revisions[0];
  return shartifacts.update_artifact({ id: a.id, base_version: r.version, edits: [{ old_str: "socks", new_str: "socks, hat" }] });
}
```

An operation is the tool of the same name: `execute` calls it on the connection's own tools-mode server, through an in-process MCP session, so it is validated, signed in and answered exactly as that tool would be.

<a id="the-design-system"></a>**get_design_system** is the one operation that is a tool in code mode as well. Its description tells the agent to call it before making a new visual artifact, unless the person asks for another look, and to keep the design of an artifact it edits. The server's instructions say so too, but some clients never show those to their model, and agents that saw only the name in `execute`'s list made up styles of their own. It is still a method in `execute`, where code can put the stylesheet into a page without the agent retyping it:

```js
async () => {
  const style = (await shartifacts.get_design_system()).match(/<style>[\s\S]*?<\/style>/)[0];
  return shartifacts.create_artifact({ title: "Trip plan", kind: "html", content: `<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Trip plan</title>${style}</head><body><main class="artifact-page"><h1>Trip plan</h1></main></body></html>` });
}
```

**Results.** The function's return value comes back as the tool's text (a string as itself, anything else as JSON), followed by what it wrote with `console` as a second text block. When the code throws, does not parse, or runs out of time or memory, the result is an error with the message and stack lines that point at the agent's own code, and lists the operations it had called by then, so the agent knows what it already changed. Code may be statements instead of a function (they run as an async function's body) and may carry TypeScript annotations, which are stripped.

**The sandbox.** Code runs in a child process, the shartifacts binary started again, holding a [goja](https://github.com/dop251/goja) JavaScript runtime. It has no network, files, environment or Node APIs, and source maps are read only from `data:` URLs, never from a path a `sourceMappingURL` comment names (in `eval` and `new Function` they are not read at all); `setTimeout`, `clearTimeout`, `atob` and `btoa` work. Operations are sent back to the server to run. A separate process makes the limits hard and keeps a crash away from the server:

| Limit | Value |
| --- | --- |
| JavaScript time per run | 30 s, not counting time spent waiting on operations and timers, so a run can deploy an app or wait on `watch_artifacts` |
| Whole run | 10 minutes; `/mcp` holds the answer open that long, past the server's usual 5-minute write timeout |
| Memory | 256 MiB of heap |
| Operations per run | 1,000; past that, each call throws at once |
| Runs at once | 4 for `execute` and 4 for `search`, so executes waiting on changes do not hold up a search. A run that waits more than 30 s for its turn is refused as busy |
| `search` | 1 minute per run |
| Sizes | An operation's arguments up to 12 MiB (what `/mcp` takes in one request); its result, and the value the code returns, up to 32 MiB |
| Result | 1 MiB of text; past that it is cut, with a note to return less. Console output: 64 KiB, each line counting its newline |

**Confirmations.** Deleting an artifact still in the library, or an app, takes two calls with the person's say-so in between ([below](#how-agents-work-with-artifacts)). Code cannot answer for them: a confirmation token is refused in the same run that was handed it, and so is deleting an artifact the same run archived (an archived artifact is deleted without a token, because archiving was meant to be the step the person sees). The agent returns what it has, asks, and confirms or deletes in a new `execute`.

**Tools mode.** `SHARTIFACTS_MCP_MODE=tools` offers one tool per operation instead, and a single connection can ask for either by adding `?mode=tools` or `?mode=code` to the URL (`http://192.168.1.20:8080/mcp?mode=tools`). Tools mode suits clients or models that do not write code reliably, and people who want their client to ask before each operation: a client's permission prompt is per tool, so in code mode, approving `execute` approves every operation the code calls.

## Operations

In code mode these are methods of `shartifacts` in `execute` (and `get_design_system` is a tool too); in tools mode, tools of the same names.


| Operation            | Input                                                                                              | Result                                                               |
| -------------------- | -------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------- |
| `list_artifacts`     | optional `limit` (default 50, max 200), `cursor`, `archived` (`exclude`/`include`/`only`)          | The library, most recently updated first: titles, types, IDs, `url`s, versions, descriptions, tags, pins, open comment count, `archived_at` on archived ones; `total`, `archived` (how many are in the archive, when it is left out), and `next_cursor` for the next page |
| `search_artifacts`   | `query`, optional `sort` (`relevance`/`updated`/`oldest`/`created`/`title`), `limit`, `archived`   | Ranked matches with a `url` and an excerpt each, and `did_you_mean` for typos; the archive only when `archived` (or `is:archived`) asks |
| `get_artifact`       | `id`, optional `version` or `history:true`                                                         | `url`, source of one revision (latest by default) + `runtime_errors` |
| `create_artifact`    | `title`, `kind`, `content`, optional `files`, `description`, `icon`, `tags`, `note`, `share`       | `id`, `url`, `version`, `title`, `kind`, `warnings` (no source echo); with `share`, `share_url` (and `download_url` for a file) or `share_error` |
| `update_artifact`    | `id`, `base_version`, and `edits` or `content`; optional `files`, `title`, `kind`, `description`, `icon`, `tags`, `note`, `archived`, `share`. Or `archived` or `share` alone, which add no version; `archived` also takes `ids` (up to 200) | `id`, `url`, `version`, `title`, `kind`, `warnings` (no source echo); with `share`, as `create_artifact`; with `ids`, `done` and `failed` (with why) by ID |
| `artifact_storage`   | `id`, `op` (`get`/`set`/`delete`/`list`), `key`, `value`, `prefix`, `shared`                       | The artifact's `window.storage` data                                 |
| `artifact_comments`  | `id`, `op` (`list`/`add`/`resolve`/`reopen`), `body`, `parent`, `comment_id`, `all`                | Comment threads with replies (`to_claude` marks ones sent to you)    |
| `artifact_db`        | `id`, `op` (`get`/`list`/`query`/`set`/`update`/`str_replace`/`delete`/`batch`) and its fields      | The artifact's `claude.use("db")` documents (as Claude's ArtifactData) |
| `watch_artifacts`    | optional `ids`, `after` (cursor), `kinds`, `wait_seconds` (≤ 50)                                   | New versions, comments, data, asset, archive (`archived`, detail `true`/`false`) and deletion events since the cursor |
| `delete_artifact`    | `ids` (up to 200) or `id` of archived artifacts; or, for one in the library, `id`, `base_version`, then `confirm` | Archived: deletes at once, `done` and `failed` by ID. In the library: first call returns a confirmation token to show the person; the second deletes |
| `get_design_system`  | `{}`                                                                                               | Plain text: design rules + HTML starter (embeds CSS)                 |
| `get_app`            | optional `id`, `guide`, `version`, `files` (paths to read), `list_files`, `logs`, `tail`, `all_versions` | No `id`: apps + runtime. `guide:true`: the apps build contract with this server's facts. With `id`: the newest 10 versions plus the live and linked ones (`all_versions` for every one), `oldest_rollback`, URLs, env names, links, and optionally files, contents and logs |
| `deploy_app`         | No `id`: `name`, `files` and/or `template` (`"notes"`: React + Go, `"notes-rust"`: React + Rust), `description`, `icon`. With `id`: `base_version`, `files`/`binary_files` or `merge` with `edits`/`remove`; `note`, `promote` | Creates the app with its first version, or ships a new one: status, error and build log on failure, URLs |
| `manage_app`         | `id`, `op`: `promote` (`version`), `update` (`name`, `description`, `icon`, `pinned`, `env`), `restart`, `call` (`method`, `path`, `body`, `headers`), `share` (`version`, `read_only`), `unshare` (`token`), `delete` (then `confirm`) | Rollback, metadata and secrets, restarts, a backend request's status/headers/body, public links, two-step deletion |
| `ports`              | `op`: `list` (optional `host`), `claim` (`host`, `service`, `port` or `from`, `protocol`, `owner`, `note`), `release` (`host`, `port`, `protocol`) | The network's port registry: claims by machine and the host names in use; a claim, or a refusal naming the holder and the next free port ([ports.md](ports.md)) |
| `list_media`         | optional `name` (contains), `type` (`video`, `image/png`…), `limit` (default 50, max 200), `cursor` | The newest first: media URLs, names, MIME types, sizes; `total`, `next_cursor` + upload URL and curl |
| `begin_media_upload` | `mime_type`                                                                                        | Upload ID, starting offset, chunk limit                              |
| `upload_media_chunk` | `upload_id`, `offset`, `data_base64`, `final`                                                      | Next offset, or committed media URL                                  |

## How agents work with artifacts

**Edits.** For small changes an agent sends `edits`, a list of `{old_str, new_str}` pairs, instead of the whole source — the same shape as Claude's artifact `update` command. Each `old_str` must appear exactly once in the latest source (as changed by the edits before it); they apply in order, all or none, and a failure names the edit and why. Omitting `title`, `kind`, `description` or `icon` keeps them. Omitting both `content` and `edits` keeps the source, so a rename is one small call. An edit with `file` changes that supporting file instead of the main source.

**Files.** Like Claude's artifacts, an artifact can have supporting text files — stylesheets, JS modules, React components, JSON data, SVGs, more HTML pages — by relative path (`css/site.css`, `components/Chart.tsx`). The source references them relatively: `<link href="css/site.css">`, `<script type="module" src="js/app.js">`, `fetch("data.json")` (relative to the page), `<a href="about.html">` (other pages open in the same frame), or in React `import Chart from './components/Chart'` (`.tsx`, `.ts`, `.jsx`, `.js`, `.json` and `.css` imports are bundled; CSS is applied). `update_artifact`'s `files` adds or replaces files, `null` removes one, and files it does not name are kept. Up to 100 files of 2 MiB, 8 MiB per version with the source; binary assets such as photos belong in the Media library.

**Checks.** Every save returns `warnings` for problems the agent cannot see without a browser: React that does not compile (for example an unavailable package) and external URLs the sandbox will block. When someone opens a saved version, uncaught errors, failed loads and blocked requests from their browser are reported back and listed under `runtime_errors` in `get_artifact` (in memory, latest 20 per artifact). Draft previews are not reported.

Example agent prompt:

> Use shartifacts to create an interactive HTML packing checklist. Make it self-contained with inline styles and JavaScript, and give me its link. When I request changes, read the latest source and save a new version of the same artifact.

Every update requires the latest `base_version` from `get_artifact`. A stale save fails instead of overwriting someone else's changes. The browser refreshes agent updates within about three seconds; an unsaved browser draft stays intact and displays a conflict notice.

**Tidying up.** The library grows with every artifact, so agents are expected to keep it short. `update_artifact` with `archived: true` moves an artifact, or any number of them with `ids`, out of the library into the archive, and `archived: false` brings them back. Sent alone, it adds no revision and needs no `base_version`. Nothing is lost: an archived artifact keeps its versions, data, comments and share links, still opens by its link, and can still be read and updated. `list_artifacts` and `search_artifacts` leave the archive out unless `archived` is `include` or `only` (or the query says `is:archived`); `list_artifacts` says how many artifacts are archived. To find what is stale, search with `sort:"oldest"` or `before:90d`. Emptying the archive is `delete_artifact` with `ids`: archived artifacts are deleted without a confirmation round, because archiving them was the first, reversible step. One still in the library is refused in bulk, and alone needs the person's confirmation as before. A prompt such as *"tidy up my shartifacts: archive the test pages and anything untouched since June"* is enough; the server's guide tells agents to report what they archived.

**Comments.** Point at part of an artifact and comment on it (**Comment**, then click it, or select its text; see [artifacts.md](artifacts.md#commenting)), or leave a note about the whole artifact under **Comments**. A thread made by pointing carries what it points at: `quote` (its text), `element` (its opening tag, such as `<button class="primary">`, to find in the source), `anchor` (a CSS path) and the `version` it was made on. Agents see the open-thread count in `list_artifacts`, read threads with `artifact_comments`, reply, and resolve them once addressed. A typical loop: browse on your phone, comment on what should change, then ask your agent to "address the comments on the packing checklist".

Media uploads for agents (the curl upload, and base64 chunks for clients without a shell) are described in [media.md](media.md). Apps have their own three tools, described in [apps.md](apps.md). Before an agent publishes a port anywhere on the network, it claims it with `ports`, so agents deploying things side by side stop colliding ([ports.md](ports.md)).
