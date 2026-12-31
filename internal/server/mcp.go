package server

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"reflect"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/LaneBirmingham/shartifacts/internal/store"
	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// appVersion is the release this build is from, in CalVer: the date the release shipped,
// plus a .2, .3 suffix when more than one ships in a day. It is what an agent sees in the
// MCP handshake, so it moves only with the CHANGELOG heading and the git tag of the same
// name — never ahead of them.
const appVersion = "2026.12.31"

// designRules is get_design_system's guide to the warm editorial design system (the
// Terracotta palette); the html_starter after it carries the same tokens as CSS.
const designRules = `shartifacts design system: warm editorial, in light and dark. A warm greige paper canvas (warm charcoal at night), regular-weight serif headlines with negative tracking over a humanist sans, one terracotta accent used scarcely, stone feature cards and dark product surfaces. It should read like a literary publication, not a SaaS template. Copy the style element from html_starter into HTML artifacts (a rendered style element for React) and use its variables and classes; never inline hex.

Colors (CSS variables, light / dark)
- Every color token is written light-dark(light, dark), so one stylesheet serves both modes: style with the tokens and the dark side comes free. Values below are light / dark.
- Brand: --primary #b5523b in both modes (primary CTAs, terracotta callouts), --primary-active #9c4330 (pressed), --primary-disabled #e6e0d9 / #3c3734, --primary-text #b5523b / #e8917a (links and terracotta emphasis as text; never --primary for text), --accent-slate #5b7fa6 / #86a7cc (status dots, live indicators, sparingly), --accent-olive #9a9a4a / #b8b86a (category badges, inline highlights).
- Surfaces: --canvas #f9f8f6 / #1c1a19 (page floor; never pure white, pure black or cool gray), --surface-soft #f2efeb / #232120 (soft bands, dividers), --surface-card #ebe6e0 / #2b2826 (feature cards), --surface-cream-strong #e3dcd4 / #36322f (selected tabs, emphasized bands), --surface-dark #1c1a19 / #141211 (code, product mockups, featured cards, footer), --surface-dark-elevated #2b2826 (cards and buttons inside dark bands), --surface-dark-soft #232120 / #1a1817 (code blocks inside dark cards), --surface-dark-edge transparent / #3c3734 (the inset hairline that keeps dark bands visible on a dark canvas), --hairline #e6e0d9 / #3c3734 (1px borders), --hairline-soft #ece8e3 / #2f2b29 (faint dividers).
- Text: --ink #1a1716 / #f5f1ee (headlines, primary text), --body-strong #2a2624 / #e9e3df (lead text), --body #403b38 / #cec6c1 (running text), --muted #6e6863 / #a69e98 (sub-heads, breadcrumbs), --muted-soft #8f8882 (captions, fine print), --on-primary #ffffff, --on-dark #f9f8f6, --on-dark-soft #a69e98.
- Status: fills --success #5db872, --warning #d4a017, --error #c64545 (dots, bars, badges with white or ink text); as text use --success-text #2f7d43 / #7fcf92, --warning-text #8a6400 / #e3b341, --error-text #b23b3b / #e88080.
- Depth: --shadow-sm, --focus-ring (both adjust per mode).

Dark mode
- The page follows the viewer: the system's preference by default, and inside shartifacts the workspace's light/dark switch, which it passes to the artifact as data-scheme on <html>. Nothing to wire up; the starter's color-scheme rules do it.
- Pin a mode only when the content demands it (a print proof, a photo light table): <html data-theme="light"> or "dark". Printing is always light.
- Dark is the same warm system at night, not an inversion: warm near-blacks, never #000 or cool grays; ink is warm off-white, never #fff for text.
- Elevation goes lighter as it rises: canvas, then --surface-soft, --surface-card, --surface-cream-strong. Use those steps, not shadows, to separate layers; --shadow-sm only sharpens an edge.
- Dark bands (pre, .card-dark, footer) sink below the canvas in dark mode and carry --surface-dark-edge as an inset 1px ring (box-shadow: inset 0 0 0 1px var(--surface-dark-edge)), as the starter's pre and .card-dark do.
- Terracotta fills (button.primary, .callout, .badge-primary) stay the same hue with white text in both modes. Terracotta as text, links, icons or strokes uses --primary-text, which lightens in dark.
- Status colors as text use the *-text tokens; the fills fail contrast as text in one mode or the other.
- Keep text at WCAG AA in both modes: 4.5:1 for body text, 3:1 for display type. On --canvas every text token passes in both modes except --muted-soft, which is for non-essential fine print only. On --surface-card and --surface-cream-strong, small text uses --body or --ink. Any new color needs a light-dark() pair that passes in both.
- Images and media: photos stay as they are. Line art, icons, SVG and chart strokes use currentColor or tokens so they flip; never bake a light background into an SVG or a chart (chart.js, recharts and plotly need their grid, tick and text colors read from the tokens, via getComputedStyle when the library takes literal colors, and redrawn on the document's shartifacts:scheme event).
- Code that must draw colors itself reads the tokens rather than guessing the mode, and listens for shartifacts:scheme on document to redraw when the viewer switches.
- Check both: anything inline-styled with hex will be wrong in one mode, which is why hex is never inlined.

Typography
- Display (h1-h3): --font-display, Cormorant Garamond. Always weight 400 with negative tracking; never bold. When in doubt, go bigger, not bolder.
- Body, navigation, buttons, labels: --font-body, Inter, 400 for text and 500 for labels. Code and terminal text: --font-code, JetBrains Mono.
- The fonts load from this server (/vendor/fonts) via the starter's @font-face rules, with fallback stacks elsewhere.
- Scale as size/line-height/tracking:
  - display-xl 64/1.05/-1.5px (hero h1), display-lg 48/1.1/-1px (section heads), display-md 36/1.15/-0.5px, display-sm 28/1.2/-0.3px (callout headlines, prices).
  - title-lg 22/1.3 500, title-md 18/1.4 500 (card titles), title-sm 16/1.4 500 (tile titles, list labels).
  - body-md 16/1.55, body-sm 14/1.55.
  - caption 13/1.4 500 (badges), caption-uppercase 12/1.4 500 with 1.5px tracking (.eyebrow, category tags).
  - code 14/1.6, button and nav-link 14 500.

Layout
- 4px base; spacing tokens --space-xxs 4, xs 8, sm 12, md 16, lg 24, xl 32, xxl 48, section 96.
- 96px between major bands. Cards take 32px padding (24px for code windows and tiles), terracotta callouts 48px, and large CTA bands 64px.
- Content is at most 1200px wide and centered (.artifact-page). Heroes split 6/6, with the headline, sub-line and buttons left and the illustration or code card right.
- Grids collapse rather than shrink: feature cards go 3 to 2 to 1, tiles 4-6 to 3 to 2.
- Breakpoints: mobile under 768px (stack everything, h1 down to 32px), tablet 768-1024, desktop above.
- Compact tools may tighten the spacing, but keep the type scale.

Shape and depth
- Radii: --radius-xs 4 (tiny accents), sm 6 (small inline buttons), md 8 (buttons, inputs, tabs), lg 12 (cards), xl 16 (hero containers), pill 9999 (badges, avatars, circular icon buttons).
- Depth is color-block first: paper against stone card against dark. Shadows are rare, and at most --shadow-sm.
- Avatars are 40px circles. Illustrations are simple line art in terracotta and dark strokes on paper, never photoreal. Prefer showing real code or product UI on dark cards.

Components (classes in the starter)
- button.primary: terracotta, white 14px/500 text, 40px tall, 12px 20px padding, 8px radius; darkens to --primary-active when pressed.
- Plain button (secondary): canvas with a hairline border, same size.
- On dark surfaces (.card-dark button) buttons stay dark elevated with --on-dark text; never invert them to light.
- Circular icon buttons: 36px pill, canvas with a hairline border.
- Text links are terracotta (--primary-text).
- Inputs: canvas, 40px, 10px 14px padding, hairline border, 8px radius. On focus the border turns terracotta with a 3px terracotta ring at 15% alpha (--focus-ring).
- .card: feature card in --surface-card, 12px radius, 32px padding, holding an icon, a title-md heading and body text.
- .card-outline: canvas with a hairline border, for comparison, pricing and connector tiles.
- .card-dark: product mockup or featured tier, --surface-dark with --on-dark text.
- pre: the code window, dark with JetBrains Mono, scrolling horizontally rather than wrapping. Muted syntax colors (warm terracottas, soft blues, grays), with line numbers in --muted-soft.
- .callout: full-bleed terracotta card, white text, 48px padding, with a canvas button inside.
- Badges: .badge is a pill in --surface-card with 13px/500 ink text, 4px 12px padding. .badge-primary is terracotta with 12px uppercase text tracked 1.5px, for NEW and BETA.
- .category-tab: muted text on transparent, 8px 14px padding, 8px radius. Active is --surface-card with ink text.
- Top nav: 64px, canvas, 14px/500 links, with a terracotta primary CTA at the right.
- Toasts and consent cards: dark, 12px radius, 24px padding.
- Footer: dark (--surface-dark), --on-dark-soft text, 64px vertical padding.
- A small radial asterisk glyph (✳) may prefix a wordmark or mark a list. Never use Claude or Anthropic names or logos.

Rules
- Use terracotta scarcely on individual elements and generously only on full-bleed callouts.
- Alternate surface modes between bands: paper, stone card, dark, paper, terracotta callout, dark footer.
- There are three surface tones (paper, terracotta, dark), in either mode. Add no fourth: no purple, blue or green sections, no gradients.
- No hover treatments. Only the primary button changes, darkening on press.
- Never use a sans for display headlines, and never use cool gray, white or black canvases.

Explicit user instructions take priority. Preserve existing designs when editing. Source is never styled automatically.`

// guideURI names the resource holding the full guide that the initialize instructions
// summarise. It is a resource rather than a tool so the tool list stays as short as it is.
const guideURI = "shartifacts://guide"

type uploadInfo struct {
	BaseURL      string `json:"base_url"`
	UploadURL    string `json:"upload_url"`
	Method       string `json:"method"`
	ContentType  string `json:"content_type"`
	MaxFileBytes int64  `json:"max_file_bytes"`
	CurlExample  string `json:"curl_example"`
	Instructions string `json:"instructions"`
}

func rawJSON(v map[string]any) json.RawMessage {
	if v == nil {
		return nil
	}
	b, _ := json.Marshal(v)
	return b
}

// toolset is the tools one connection is built with. They are always registered on a server
// of their own, which is the classic tool list; code mode keeps that server out of sight,
// calls its operations directly in-process, and describes them in search's spec from the
// schemas kept here.
type toolset struct {
	server *mcp.Server
	ops    []operation
	byName map[string]operation
}

type operation struct {
	tool   *mcp.Tool
	input  *jsonschema.Schema
	invoke func(ctx context.Context, args json.RawMessage) (*mcp.CallToolResult, any, error)
}

type cachedSchema struct {
	schema   *jsonschema.Schema
	resolved *jsonschema.Resolved
}

var toolSchemaCache sync.Map // reflect.Type -> cachedSchema

func schemaFor[In any]() cachedSchema {
	t := reflect.TypeFor[In]()
	if v, ok := toolSchemaCache.Load(t); ok {
		return v.(cachedSchema)
	}
	schema, err := jsonschema.For[In](&jsonschema.ForOptions{})
	if err != nil {
		panic(fmt.Sprintf("schema %v: %v", t, err))
	}
	resolved, err := schema.Resolve(nil)
	if err != nil {
		panic(fmt.Sprintf("resolve schema %v: %v", t, err))
	}
	cs := cachedSchema{schema: schema, resolved: resolved}
	actual, _ := toolSchemaCache.LoadOrStore(t, cs)
	return actual.(cachedSchema)
}

// addTool registers a tool as mcp.AddTool does, caching its reflected JSON schema across
// requests, and keeps a direct in-process invoker for code mode so execute avoids pipe and
// JSON-RPC round trips while keeping identical schema validation.
func addTool[In any](ts *toolset, t *mcp.Tool, h mcp.ToolHandlerFor[In, any]) {
	cs := schemaFor[In]()
	t.InputSchema = cs.schema
	if ts.server != nil {
		mcp.AddTool(ts.server, t, h)
	}
	op := operation{
		tool:  t,
		input: cs.schema,
		invoke: func(ctx context.Context, raw json.RawMessage) (*mcp.CallToolResult, any, error) {
			if len(raw) == 0 {
				raw = json.RawMessage(`{}`)
			}
			var rawAny any
			if err := json.Unmarshal(raw, &rawAny); err != nil {
				return nil, nil, fmt.Errorf("validating %s: %w", t.Name, err)
			}
			if err := cs.resolved.Validate(rawAny); err != nil {
				return nil, nil, fmt.Errorf("validating %s: %w", t.Name, err)
			}
			var in In
			if err := json.Unmarshal(raw, &in); err != nil {
				return nil, nil, fmt.Errorf("validating %s: %w", t.Name, err)
			}
			return h(ctx, &mcp.CallToolRequest{}, in)
		},
	}
	ts.ops = append(ts.ops, op)
	if ts.byName == nil {
		ts.byName = make(map[string]operation, 20)
	}
	ts.byName[t.Name] = op
}

type mcpCacheKey struct {
	baseURL          string
	uploadPath       string
	agent            string
	mode             string
	publicOrigin     string
	shareOrigin      string
	appOrigin        string
	privateAppOrigin string
	noChunkUpload    bool
	hasClaude        bool
}

// mcpServer returns a cached MCP server for this connection's parameters, building it once
// rather than re-registering every tool and schema on every HTTP request.
func (s *Server) mcpServer(baseURL, uploadPath, agent, mode string) *mcp.Server {
	key := mcpCacheKey{
		baseURL:          baseURL,
		uploadPath:       uploadPath,
		agent:            agent,
		mode:             mode,
		publicOrigin:     s.PublicOrigin,
		shareOrigin:      s.ShareOrigin,
		appOrigin:        s.AppOrigin,
		privateAppOrigin: s.PrivateAppOrigin,
		noChunkUpload:    s.NoChunkUpload,
		hasClaude:        s.Claude != nil,
	}
	if v, ok := s.mcpCache.Load(key); ok {
		return v.(*mcp.Server)
	}
	srv := s.buildMCPServer(baseURL, uploadPath, agent, mode)
	// Bound the cache when rotating signed upload grants create distinct uploadPaths.
	if s.mcpCacheCount.Load() >= 64 {
		s.mcpCache.Clear()
		s.mcpCacheCount.Store(0)
	}
	if actual, loaded := s.mcpCache.LoadOrStore(key, srv); loaded {
		return actual.(*mcp.Server)
	}
	s.mcpCacheCount.Add(1)
	return srv
}

func (s *Server) buildMCPServer(baseURL, uploadPath, agent, mode string) *mcp.Server {
	claudeNote := ""
	if s.Claude != nil {
		claudeNote = "\nArtifacts can call Claude with await window.claude.complete(prompt) (or an array of {role, content} messages); it resolves to the reply text.\n"
	}
	links := s.linkBase(baseURL)
	info := uploadInfo{
		BaseURL: baseURL, UploadURL: baseURL + uploadPath, Method: "POST",
		ContentType:  "The file's MIME type, e.g. video/mp4",
		MaxFileBytes: store.MaxMedia,
		CurlExample:  "curl --fail-with-body --silent --show-error -H 'Content-Type: video/mp4' --data-binary '@./clip.mp4' --url '" + strings.ReplaceAll(baseURL+uploadPath, "'", "'\"'\"'") + "'",
		Instructions: "Run curl in the agent's shell with the local file and its MIME type; send raw bytes, not JSON or multipart. Embed the returned url literally. Same host/port as this MCP request; the shell must reach it. Never transcribe base64.",
	}
	uploadNote := ""
	if uploadPath != "/api/media" {
		// With sign-in on, the shell has no token: the URL carries an hour's grant instead.
		uploadNote = "\nThe upload URL works for an hour without a token; list_media returns a fresh one."
	}
	// The upload lines differ per connection and per deployment, so both the summary and
	// the guide carry them as they are.
	uploadLines := "\nUpload URL: " + info.UploadURL + "\nShell example (replace ./clip.mp4 with the file on the agent machine): " + info.CurlExample + uploadNote
	// The guide is everything an agent may need, and it costs context only when an agent
	// reads it; the instructions every connection receives are the summary below.
	guide := `Create and iterate on artifacts on this local network. Kinds: html, react, markdown, slides (Markdown slides separated by --- lines; "Note:" starts speaker notes), svg, mermaid, code (name the title with a file extension for highlighting), file (an uploaded file to download: content is its /media/ URL). Markdown and slides render $TeX$ math and fenced mermaid. Larger artifacts can add text files (CSS, JS modules, components, JSON, more pages) with files; reference them by relative path, and React imports them relatively (./Chart). React must default-export a component and may import react, react-dom, recharts, lucide-react, d3, lodash, papaparse, mathjs, three, chart.js, xlsx, tone, plotly and shadcn/ui (@/components/ui/*); Tailwind classes work. HTML may load those libraries with their usual cdnjs/jsdelivr/unpkg script tags or cdn.tailwindcss.com (served locally); no other external URLs, iframes or fetches. Artifacts get Claude's capability runtime: await claude.use(name) for user, db (realtime documents; agents use artifact_db), assets, artifact (publish itself), comments, room (presence and messages), downloads, permissions, files (the Media library), mcp (this server's connectors and artifacts_data) and sample (Claude, when enabled); no manifest is needed, and capabilities.db.rules declare db access. The older window.storage API (artifact_storage), window.fs.readFile and window.claude.complete work too. Forms, alert/confirm, downloads and links (new tab) work. search_artifacts finds artifacts by their words (typos are fine) and filters; give new artifacts a description and a few tags so people can find them (project-<name> files one under that project in the library). Users leave comment threads, often on an element they pointed at in the preview (quote, element and anchor say which), some marked to_claude (open_comments in list_artifacts; search_artifacts has:open finds them); answer and resolve them with artifact_comments. watch_artifacts waits for new versions, comments and data.

The library grows with every artifact, so agents keep it tidy. update_artifact with archived:true moves artifacts (ids for many at once) out of the library into the archive, reversibly: they keep their versions, data, comments and links, and archived:false restores them. list_artifacts and search_artifacts leave the archive out unless archived is include or only. When the person asks you to tidy up, archive what is stale, superseded or a throwaway test (search_artifacts sort:oldest or before:90d finds the stale), and say what you archived. delete_artifact with ids permanently deletes archived artifacts, to empty the archive when the person wants that. An artifact still in the library is deleted only when the person asks, with delete_artifact's confirmation.

Media (video, audio, images, WebVTT; MP4 H.264/AAC or WebM preferred) and data files (CSV, JSON, text, Markdown, XLSX, PDF): upload files. Add ?name=FILE to the upload URL to keep a file's name; artifacts read data files with await window.fs.readFile(name, {encoding: 'utf8'}) (omit encoding for bytes). Do not manually transcribe base64 into source (2 MiB limit). Shell agents: run the curl command from list_media (raw bytes, max 256 MiB). Only clients that can supply bytes programmatically use begin_media_upload then upload_media_chunk (<=1048576 bytes per chunk, use returned offset, final:true on last). If the shell cannot reach the upload host, say so. list_media returns reusable URLs; embed them literally, e.g. <video controls playsinline src="/media/ID.mp4">, <audio controls src="/media/ID.mp3">, <img src="/media/ID.png">, <track kind="captions" src="/media/ID.vtt" srclang="en"> (set crossorigin="anonymous" on the parent). Autoplay needs muted playsinline. Verify media decodes/plays in the saved preview; report missing or corrupt media instead of claiming success.

To hand someone a zip or any other file: upload it with ?name=FILE and Content-Type application/zip, or application/octet-stream for anything else (max 256 MiB), then create_artifact with kind file, a title, and the returned /media/ URL as content. It shows as a page with a Download button, and update_artifact with another URL adds a version. share:true on create_artifact or update_artifact returns share_url, a public read-only link, and download_url, the file itself; use it only when the person wants a link for people outside the network, and revoke links in the workspace.

Apps are full-stack micro frontends shown as tabs on the home page: a React/TypeScript frontend and an optional Go (or prebuilt Rust) backend with its own data, deployed as numbered versions you can preview, promote and roll back, and shared through public links. Use get_app (guide:true first: how to build one here), deploy_app (create, then ship versions) and manage_app (promote, update, restart, call, share, delete).

Ports: ports is the network's port registry, a ledger of which ports services use on each machine here. Before you publish a port anywhere on the network (a Docker container, a dev server, anything that listens), list the host's claims (reuse a host name from hosts) and claim the port, or claim without port to get the lowest free one at or above from; release it when you remove the service. It knows only what was claimed, so check the machine too when you can. App backends never need one: they listen on $PORT.

Before updating, get_artifact for the latest base_version. For small changes send edits (old_str/new_str copied exactly from the latest source) instead of resending content. Give people links on ` + links + `, e.g. ` + links + `/a/{id}, even if you connected through another address. Artifact operations return that link as url: copy it verbatim rather than building one. The upload URL below is for your shell, not for people.

New visual artifacts use the get_design_system default. Explicit user design instructions always override it. Preserve an existing artifact's design when editing; never restyle supplied source or plain code/data/diagrams.
` + claudeNote + uploadLines
	// The summary is what an agent must know before its first call: what it can make, how
	// not to lose an edit, what previews refuse, whose design to use, how to tidy up and
	// where uploads go. Everything else is one resources/read away.
	// In code mode the operations below are methods in execute, not tools, and search reads
	// the guide too.
	codeLine, guideAt := "", "resource "+guideURI
	if mode == mcpCode {
		codeLine, guideAt = codeModeSummary+"\n", "spec.guide in search, or resource "+guideURI
	}
	summary := `Create and iterate on artifacts on this local network. Kinds: html, react, markdown, slides, svg, mermaid, code, file.
` + codeLine + `Before updating, get_artifact for the latest base_version.
Previews are sandboxed: no network, iframes or external URLs (bundled libraries aside); localStorage lasts only for the page, so keep state in window.storage.
New visual artifacts use get_design_system. Explicit user design instructions always override it. Preserve an existing artifact's design when editing.
Archive with update_artifact archived:true (ids for many); empty the archive with delete_artifact ids.
Before publishing a port on a machine here (Docker, a dev server), list and claim it with ports.
Upload files with the curl command from list_media. Do not manually transcribe base64.
To share a zip or other file: upload it with ?name=, then create_artifact kind file with its /media/ URL as content; share:true returns a public link.
Give people links on ` + links + `, e.g. ` + links + `/a/{id}: copy the url that artifact operations return, verbatim. The upload URL is for your shell.
Full guide: ` + guideAt + ` (libraries, capabilities, comments, media, apps, ports).
` + uploadLines
	newServer := func() *mcp.Server {
		srv := mcp.NewServer(&mcp.Implementation{Name: "shartifacts", Version: appVersion}, &mcp.ServerOptions{Instructions: summary})
		srv.AddResource(&mcp.Resource{URI: guideURI, Name: "guide", Title: "Guide to shartifacts", MIMEType: "text/plain", Description: "How to work here in full: artifact kinds, libraries and capabilities, supporting files, search, comments, archiving, media uploads, apps, the port registry and the design system."}, func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
			return &mcp.ReadResourceResult{Contents: []*mcp.ResourceContents{{URI: guideURI, MIMEType: "text/plain", Text: guide}}}, nil
		})
		return srv
	}
	m := &toolset{}
	if mode == mcpTools {
		m.server = newServer()
	}
	type ListInput struct {
		Limit    int    `json:"limit,omitempty"`
		Cursor   string `json:"cursor,omitempty" jsonschema:"The next_cursor of the previous page, for the page after it"`
		Archived string `json:"archived,omitempty" jsonschema:"exclude (default): the library; only: just the archive; include: both"`
	}
	addTool(m, &mcp.Tool{Name: "list_artifacts", Description: "List the library, most recently updated first, 50 at a time (id, url, title, kind, version, updated_at, description, icon, tags, pinned, open_comments). Archived artifacts are left out unless archived is only or include (they carry archived_at). total counts those listed, archived counts the archive when it is left out, and next_cursor fetches the next page. To find something specific, search_artifacts is quicker."}, func(ctx context.Context, req *mcp.CallToolRequest, in ListInput) (*mcp.CallToolResult, any, error) {
		filter, err := store.ParseArchiveFilter(in.Archived)
		if err != nil {
			return nil, nil, err
		}
		all := s.Store.List(filter)
		page, next, err := pageOf(all, func(a store.Summary) (time.Time, string) { return a.UpdatedAt, a.ID }, in.Cursor, in.Limit)
		if err != nil {
			return nil, nil, err
		}
		type listed struct {
			store.Summary
			URL string `json:"url"`
		}
		artifacts := make([]listed, len(page))
		for i, a := range page {
			artifacts[i] = listed{a, artifactURL(links, a.ID)}
		}
		out := map[string]any{"artifacts": artifacts, "total": len(all)}
		if filter == store.ExcludeArchived {
			out["archived"] = len(s.Store.List(store.OnlyArchived))
		}
		if next != "" {
			out["next_cursor"] = next
		}
		return nil, out, nil
	})
	type SearchInput struct {
		Query    string `json:"query" jsonschema:"Words to find in titles, tags, descriptions, rendered text, notes and comments (typos and word forms are fine), with optional filters: \"exact phrase\", -exclude, kind:react, tag:finance or #finance, is:pinned, is:archived, has:comments|open|files|video|audio|image|chart|diagram|table|form|3d|math|data, updated:today|week|month|year|30d|2026-03, created:…, before:/after: dates (before:90d is untouched for 90 days)"`
		Sort     string `json:"sort,omitempty" jsonschema:"relevance (default with words), updated, oldest (least recently updated first, for tidying up), created or title"`
		Limit    int    `json:"limit,omitempty"`
		Archived string `json:"archived,omitempty" jsonschema:"exclude (default): the library; only: just the archive (as is:archived); include: both"`
	}
	addTool(m, &mcp.Tool{Name: "search_artifacts", Description: "Find artifacts by what they contain or are about, ranked, each with its url and a matching excerpt, plus a corrected query when words were misspelt. Use it before list_artifacts when looking for something specific."}, func(ctx context.Context, req *mcp.CallToolRequest, in SearchInput) (*mcp.CallToolResult, any, error) {
		limit := in.Limit
		if limit <= 0 {
			limit = 10
		}
		var filters map[string][]string
		if in.Archived != "" {
			if _, err := store.ParseArchiveFilter(in.Archived); err != nil {
				return nil, nil, err
			}
			filters = map[string][]string{"archived": {strings.ToLower(strings.TrimSpace(in.Archived))}}
		}
		res := s.runSearch(in.Query, filters, in.Sort, min(limit, 50))
		type result struct {
			ID          string   `json:"id"`
			URL         string   `json:"url"`
			Title       string   `json:"title"`
			Kind        string   `json:"kind"`
			Version     int      `json:"version"`
			UpdatedAt   string   `json:"updated_at"`
			Description string   `json:"description,omitempty"`
			Tags        []string `json:"tags,omitempty"`
			Matched     []string `json:"matched,omitempty"`
			Excerpt     string   `json:"excerpt,omitempty"`
			ArchivedAt  string   `json:"archived_at,omitempty"`
		}
		out := []result{}
		for _, r := range res.Results {
			var excerpt strings.Builder
			for _, seg := range r.Snippet {
				excerpt.WriteString(seg.Text)
			}
			archived := ""
			if !r.ArchivedAt.IsZero() {
				archived = r.ArchivedAt.Format("2006-01-02")
			}
			out = append(out, result{r.Summary.ID, artifactURL(links, r.Summary.ID), r.Title, r.Kind, r.Version, r.UpdatedAt.Format("2006-01-02"), r.Description, r.Summary.Tags, r.Matched, excerpt.String(), archived})
		}
		body := map[string]any{"results": out, "total": res.Total}
		if res.Suggestion != "" {
			body["did_you_mean"] = res.Suggestion
		}
		return nil, body, nil
	})
	type GetInput struct {
		ID      string `json:"id"`
		Version int    `json:"version,omitempty" jsonschema:"One revision instead of the latest"`
		History bool   `json:"history,omitempty"`
	}
	// saved acknowledges a write without echoing source the caller just sent.
	saved := func(a store.Artifact) map[string]any {
		r := a.Revisions[len(a.Revisions)-1]
		out := map[string]any{"id": a.ID, "url": artifactURL(links, a.ID), "version": r.Version, "title": r.Title, "kind": r.Kind}
		if problems := checkArtifact(r.Kind, r.Content, r.Files); len(problems) > 0 {
			out["warnings"] = problems
		}
		// An archived artifact stays archived as it changes; say so, since the person will
		// not find it in the library.
		if !a.ArchivedAt.IsZero() {
			out["archived_at"] = a.ArchivedAt
		}
		return out
	}
	addTool(m, &mcp.Tool{Name: "get_artifact", Description: "Read an artifact. Returns its url (the link to give people) and the latest revision; version for one revision; history:true for all. runtime_errors lists errors browsers hit in that version."}, func(ctx context.Context, req *mcp.CallToolRequest, in GetInput) (*mcp.CallToolResult, any, error) {
		a, e := s.Store.Get(in.ID)
		if e != nil {
			return nil, nil, e
		}
		version := len(a.Revisions)
		switch {
		case in.Version != 0:
			if in.Version < 1 || in.Version > len(a.Revisions) {
				return nil, nil, fmt.Errorf("version %d does not exist; latest is %d", in.Version, len(a.Revisions))
			}
			version = in.Version
			a.Revisions = a.Revisions[in.Version-1 : in.Version]
		case !in.History:
			a.Revisions = a.Revisions[len(a.Revisions)-1:]
		}
		return nil, struct {
			// First, so that it is not lost below a long source.
			URL string `json:"url"`
			store.Artifact
			RuntimeErrors []RuntimeError `json:"runtime_errors,omitempty"`
		}{artifactURL(links, a.ID), a, s.errors.forVersion(a.ID, version)}, nil
	})
	type CreateInput struct {
		Title       string   `json:"title"`
		Kind        string   `json:"kind"`
		Content     string   `json:"content"`
		Description string   `json:"description,omitempty"`
		Icon        string   `json:"icon,omitempty" jsonschema:"One short generic word for its icon (chart, calendar, recipe, code, map, game, list, money, timer, music, photo, book) or an emoji"`
		Tags        []string `json:"tags,omitempty"`
		// Capabilities are declared as on Claude's Artifact tool; db.rules take effect.
		Capabilities map[string]any    `json:"capabilities,omitempty" jsonschema:"Optional, as Claude's: {db: {rules: [{path, read, write}]}} sets who reads and writes which documents"`
		Files        map[string]string `json:"files,omitempty"`
		Note         string            `json:"note,omitempty"`
		Share        bool              `json:"share,omitempty" jsonschema:"Also make a public read-only link (needs a share origin); only when the person wants one for people outside the network. Returns share_url, and download_url for a file"`
	}
	addTool(m, &mcp.Tool{Name: "create_artifact", Description: "Create an artifact (title, kind, content, optional description, tags, files and note). For kind file, content is the /media/ URL of an uploaded file. Returns id, url (the link to give people, copied verbatim), version, title, kind, and warnings for problems the preview will hit."}, func(ctx context.Context, req *mcp.CallToolRequest, in CreateInput) (*mcp.CallToolResult, any, error) {
		files := map[string]*string{}
		for p, body := range in.Files {
			files[p] = &body
		}
		a, e := s.Store.Save("", store.Input{Title: in.Title, Kind: in.Kind, Content: in.Content, Files: files, Note: in.Note, Description: &in.Description, Icon: &in.Icon, Tags: &in.Tags, Capabilities: rawJSON(in.Capabilities)})
		if e != nil {
			return nil, nil, e
		}
		out := saved(a)
		if in.Share {
			s.shareForAgent(out, a)
		}
		return nil, out, nil
	})
	type UpdateInput struct {
		ID           string             `json:"id,omitempty"`
		IDs          []string           `json:"ids,omitempty" jsonschema:"Several artifacts (up to 200) to archive or restore together; with ids send only archived"`
		Archived     *bool              `json:"archived,omitempty" jsonschema:"true moves it to the archive (out of the library, list_artifacts and search_artifacts; reversible, keeps everything), false restores it; alone it adds no revision and needs no base_version"`
		Title        string             `json:"title,omitempty"`
		Kind         string             `json:"kind,omitempty"`
		Content      *string            `json:"content,omitempty" jsonschema:"Full new source; omit to keep or when sending edits"`
		Edits        []store.Edit       `json:"edits,omitempty" jsonschema:"old_str/new_str pairs against the latest source; each old_str copied exactly and occurring once; applied in order, all or none"`
		Files        map[string]*string `json:"files,omitempty" jsonschema:"Supporting files to add or replace by path; null removes one; files not named are kept"`
		Description  *string            `json:"description,omitempty"`
		Icon         *string            `json:"icon,omitempty"`
		Tags         *[]string          `json:"tags,omitempty"`
		Capabilities map[string]any     `json:"capabilities,omitempty"`
		Note         string             `json:"note,omitempty"`
		BaseVersion  int                `json:"base_version,omitempty" jsonschema:"Latest version from get_artifact; needed for every change but archived"`
		Share        bool               `json:"share,omitempty" jsonschema:"Also make, or find, its public read-only link that follows new versions (needs a share origin); alone it adds no revision. Only when the person wants one for people outside the network. Returns share_url, and download_url for a file"`
	}
	addTool(m, &mcp.Tool{Name: "update_artifact", Description: "Append a revision, or archive or restore without one. Prefer edits for small changes, content for rewrites. Omit a field to keep it. Pass the latest base_version; on conflict re-read. archived:true tidies an artifact (or ids, many at once) into the archive, reversibly; archived:false restores. Returns id, url (the link to give people, copied verbatim), version, title, kind, and any warnings; with ids, done and failed (with why) by id."}, func(ctx context.Context, req *mcp.CallToolRequest, in UpdateInput) (*mcp.CallToolResult, any, error) {
		// Archiving is not a revision: alone, it neither needs nor checks base_version.
		revising := in.Title != "" || in.Kind != "" || in.Content != nil || in.Edits != nil || in.Files != nil || in.Description != nil ||
			in.Icon != nil || in.Tags != nil || in.Capabilities != nil || in.Note != ""
		if in.IDs != nil {
			switch {
			case in.ID != "":
				return nil, nil, errors.New("send id or ids, not both")
			case in.Archived == nil || revising || in.Share:
				return nil, nil, errors.New("with ids, send only archived: true to archive them or false to restore them")
			}
			op := map[bool]string{true: "archive", false: "restore"}[*in.Archived]
			out, e := s.bulk(op, in.IDs)
			if e != nil {
				return nil, nil, e
			}
			return nil, out, nil
		}
		// Sharing is not a revision either.
		if in.Share && in.Archived == nil && !revising {
			a, e := s.Store.Get(in.ID)
			if e != nil {
				return nil, nil, e
			}
			out := saved(a)
			s.shareForAgent(out, a)
			return nil, out, nil
		}
		if in.Archived != nil && !revising {
			a, e := s.Store.SetArchived(in.ID, *in.Archived)
			if e != nil {
				return nil, nil, e
			}
			out := saved(a)
			out["archived"] = *in.Archived
			if in.Share {
				s.shareForAgent(out, a)
			}
			return nil, out, nil
		}
		next := store.Input{Title: in.Title, Kind: in.Kind, Edits: in.Edits, Files: in.Files, Note: in.Note, Description: in.Description, Icon: in.Icon, Tags: in.Tags, Capabilities: rawJSON(in.Capabilities), BaseVersion: in.BaseVersion}
		switch {
		case in.Content != nil && in.Edits != nil:
			return nil, nil, fmt.Errorf("send content or edits, not both")
		case in.Content != nil:
			next.Content = *in.Content
		case in.Edits == nil:
			next.Edits = []store.Edit{} // neither: keep the latest source
		}
		a, e := s.Store.Save(in.ID, next)
		if e != nil {
			return nil, nil, e
		}
		if in.Archived != nil {
			if a, e = s.Store.SetArchived(in.ID, *in.Archived); e != nil {
				return nil, nil, e
			}
		}
		out := saved(a)
		if in.Share {
			s.shareForAgent(out, a)
		}
		return nil, out, nil
	})
	type StorageInput struct {
		ID string `json:"id"`
		storageOp
	}
	addTool(m, &mcp.Tool{Name: "artifact_storage", Description: "Read or write the data an artifact keeps with window.storage (op get|set|delete|list; shared for the shared scope)."}, func(ctx context.Context, req *mcp.CallToolRequest, in StorageInput) (*mcp.CallToolResult, any, error) {
		result, e := s.runStorage(in.ID, in.storageOp)
		if e == nil && result == nil {
			result = map[string]any{"key": in.Key, "found": false, "shared": in.Shared}
		}
		return nil, result, e
	})
	s.addCommentTool(m)
	s.addAgentTools(m)
	s.addAppTools(m, baseURL, links)
	s.addPortsTool(m, agent)
	type ListMediaInput struct {
		Name   string `json:"name,omitempty"`
		Type   string `json:"type,omitempty" jsonschema:"Only this MIME type or family, e.g. video or image/png"`
		Limit  int    `json:"limit,omitempty"`
		Cursor string `json:"cursor,omitempty" jsonschema:"The next_cursor of the previous page, for the page after it"`
	}
	addTool(m, &mcp.Tool{Name: "list_media", Description: "List uploaded media, newest first, 50 at a time (url, MIME type, size, name; URLs are reusable), filtered by name or type; total counts the matches and next_cursor fetches the next page. Also returns the upload URL and a ready-to-run curl command for local files."}, func(ctx context.Context, req *mcp.CallToolRequest, in ListMediaInput) (*mcp.CallToolResult, any, error) {
		items, err := s.Store.ListMedia()
		if err != nil {
			return nil, nil, err
		}
		name, kind := strings.ToLower(strings.TrimSpace(in.Name)), strings.ToLower(strings.TrimSpace(in.Type))
		matches := items[:0]
		for _, it := range items {
			if (name == "" || strings.Contains(strings.ToLower(it.Name), name)) && (kind == "" || it.MIMEType == kind || strings.HasPrefix(it.MIMEType, strings.TrimSuffix(kind, "/")+"/")) {
				matches = append(matches, it)
			}
		}
		sort.SliceStable(matches, func(i, j int) bool { return matches[i].UploadedAt.After(*matches[j].UploadedAt) })
		page, next, err := pageOf(matches, func(m store.Media) (time.Time, string) { return *m.UploadedAt, m.ID }, in.Cursor, in.Limit)
		if err != nil {
			return nil, nil, err
		}
		out := map[string]any{"media": page, "total": len(matches), "upload_url": info.UploadURL, "base_url": info.BaseURL, "method": info.Method, "max_file_bytes": info.MaxFileBytes, "curl_example": info.CurlExample}
		if next != "" {
			out["next_cursor"] = next
		}
		return nil, out, nil
	})
	if !s.NoChunkUpload {
		type BeginMediaInput struct {
			MIMEType string `json:"mime_type"`
		}
		addTool(m, &mcp.Tool{Name: "begin_media_upload", Description: "Begin a chunked base64 upload (programmatic clients only; shells use list_media). Upload URL: " + info.UploadURL}, func(ctx context.Context, req *mcp.CallToolRequest, in BeginMediaInput) (*mcp.CallToolResult, any, error) {
			u, e := s.Store.BeginMediaUpload(in.MIMEType)
			return nil, struct {
				store.MediaUpload
				UploadURL   string `json:"upload_url"`
				CurlExample string `json:"curl_example"`
			}{u, info.UploadURL, info.CurlExample}, e
		})
		type ChunkInput struct {
			UploadID string `json:"upload_id"`
			Offset   int64  `json:"offset" jsonschema:"Byte offset from the previous call; starts at 0"`
			Data     string `json:"data_base64" jsonschema:"Base64 of <=1048576 bytes"`
			Final    bool   `json:"final"`
		}
		addTool(m, &mcp.Tool{Name: "upload_media_chunk", Description: "Append a chunk at the returned offset. final:true commits and returns {id,url,mime_type,size}; otherwise the next offset."}, func(ctx context.Context, req *mcp.CallToolRequest, in ChunkInput) (*mcp.CallToolResult, any, error) {
			if len(in.Data) > base64.StdEncoding.EncodedLen(store.MediaChunkSize) {
				return nil, nil, fmt.Errorf("chunk exceeds 1 MiB; split it before base64 encoding")
			}
			b, e := base64.StdEncoding.DecodeString(in.Data)
			if e != nil {
				return nil, nil, fmt.Errorf("invalid base64: %w", e)
			}
			result, e := s.Store.AppendMedia(in.UploadID, in.Offset, b, in.Final)
			return nil, result, e
		})
	}

	addTool(m, &mcp.Tool{Name: "get_design_system", Description: "Get the default artifact design: rules plus an HTML starter that embeds the shared CSS. Call it before making any new visual artifact (a page, report, dashboard, slides or React UI) and build on it, unless the person asks for another look. When editing an existing artifact, keep the design it has.", Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true}}, func(ctx context.Context, req *mcp.CallToolRequest, in struct{}) (*mcp.CallToolResult, any, error) {
		css, e := fs.ReadFile(s.Web, "design-system.css")
		if e != nil {
			return nil, nil, fmt.Errorf("design system unavailable: %w", e)
		}
		starter := "<!doctype html><html lang=\"en\"><head><meta charset=\"utf-8\"><meta name=\"viewport\" content=\"width=device-width,initial-scale=1\"><title>Your artifact</title><style>" + string(css) + "</style></head><body><main class=\"artifact-page\"><section><p class=\"eyebrow\">A small idea</p><h1>Your next idea.</h1><p>A little space to make something useful.</p><button class=\"primary\">Try it</button> <button>Learn more</button></section><section class=\"card\"><h3>Start here</h3><p>Replace this with your content.</p></section></main></body></html>"
		// Plain text, not JSON: avoids escaping the stylesheet and sending it twice (content + structuredContent).
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: designRules + "\n\nhtml_starter:\n" + starter}}}, nil, nil
	})
	if mode == mcpTools {
		return m.server
	}
	return s.codeServer(newServer(), m, guide)
}
