# Artifacts

An artifact is one self-contained thing an agent or a person made: a page, a component, a document, a deck, a diagram, a source file or a file to download. Every save is a numbered, immutable version.

## Kinds

| Kind       | Source format                                  | Preview                        |
| ---------- | ---------------------------------------------- | ------------------------------ |
| `html`     | Self-contained HTML, inline CSS and JavaScript | Interactive webpage            |
| `react`    | JSX or TSX, default-export a component         | Interactive React 19 component |
| `markdown` | Markdown, fenced `mermaid` blocks, `$TeX$` math | Formatted document            |
| `slides`   | Markdown slides separated by `---` lines       | 16:9 slide deck                |
| `svg`      | SVG markup                                     | Vector graphic                 |
| `mermaid`  | Mermaid diagram source                         | Rendered diagram               |
| `code`     | Any text                                       | Syntax-highlighted source      |
| `file`     | The `/media/` URL of an uploaded file          | Name, size and a Download button |

A `file` artifact is how you hand someone a zip or anything else that isn't a page: **⋯ → Share a file** under the library, or see [Files](media.md#files-to-download). It has versions, comments and share links like any artifact, but no source to edit: **Replace file** in the details panel adds a version, and **Edit title, description & tags** still works.

React is TSX compiled locally by esbuild, and may import the bundled libraries listed below. Other package imports, filesystem imports, and URL imports are rejected with a visible preview error (and a `warnings` entry for agents). Style with Tailwind classes, inline CSS, or `<style>`. This version handles single-file artifacts, not multi-file app projects, arbitrary npm installations, or server-side execution.

All previews use an opaque-origin iframe sandbox, with a response CSP that also applies when opening a preview URL directly. Scripts can run inside the artifact, submit forms to their own handlers, use `alert`/`confirm`/`prompt`, start downloads, lock the pointer, and open links in a new tab. The frame may also ask for the camera, microphone, location, screen capture and clipboard writes; the browser prompts you, and these need a secure context (`localhost` or HTTPS, such as a TLS proxy). They cannot read the workspace or its cookies and localStorage, and their own `localStorage` and `sessionStorage` work but last only for the page (use `window.storage` to keep state). Errors thrown by browser extensions' injected scripts (wallets such as MetaMask) are ignored rather than shown as the artifact's. They cannot load nested frames, or fetch API or external resources; forms cannot be sent anywhere (`form-action 'none'`). Uploaded media can load from `/media/` URLs; images, media, and fonts can also use data URLs, and fonts the bundled `/vendor/fonts`; video/audio can use blob URLs, as can workers. External media URLs and embedded players such as YouTube remain blocked. Markdown HTML is confined to the same sandbox. A link click opens a new top-level tab outside the sandbox, so an artifact can send you to any site when you click; it still cannot make background requests. CSP and sandboxing constrain content capabilities; they do not provide CPU/memory isolation from a deliberately expensive browser program.

## The library

What changed most recently comes first, since that is what people open.

![The library by day, with the latest pages and the projects beside it](images/library.png)

- **By day.** The list runs Today, Yesterday, This week, Last week, Earlier, with anything pinned above it. A dot marks what changed in the last week and has not been opened in this browser since.
- **Release stacks.** `file` artifacts whose titles differ only in their version number (`Rocket 1.3.0 APK`, `Rocket 1.4.0 APK`) show as the newest, with **N earlier builds** under it.
- **Projects** gather artifacts by their first tag that names a subject rather than a sort of thing (`report`, `options`, `mockup` and the like are skipped), once four share it. `3d-print`, `3d-prints` and `3d-printing` are one project, and a title that starts with a project's name joins it. To put an artifact in one outright, tag it `project-<name>`. The home page lists the projects with their latest pages; picking one narrows the list to it.
- **Home** shows live, scaled-down renders of the **Latest** artifacts beside the list. Thumbnails read `window.storage`, so they show real state, but their writes are not saved and they cannot call Claude.
- **Opening an artifact** puts the library away to give the page the window. The button at the left of the toolbar brings it back beside the artifact, and the browser remembers which you prefer; the logo goes home. Up to 900 pixels wide, such as a phone or an unfolded foldable, the list is the home page and the back arrow returns to your place in it ([mobile](design/mobile.md)).
- **⋯** at the foot of the list has **New artifact** (or press **N**), **Share a file**, the **Media library**, **Filter by type, date or tag**, **Select several**, **Archive**, **Connect an agent**, sign-in, **Who are you?** and the theme. While filters are folded away, whatever is filtering the list stays above it as chips that remove themselves.
- The **Artifacts · Apps** switch is in the same corner on both pages.

## Editing

- An open artifact's toolbar has its title, **Share**, and **⋯** for everything else: **Details, tags and related**, **Versions**, **Comments**, **Comment on the page**, **View source**, **Edit by hand**, **Fullscreen** and **Archive**. A dot on **⋯** says it has open comments. **View source** adds a strip with the version and the views (Preview, Source, Split, Changes); **Preview** puts it away again.
- **⋯ → Edit by hand**, **Edit source** on the Source pane, or **E** enables the editor and opens Split; previews update after a short pause. The title, type, icon, description, tags and version note are edited in the row above the panes, where **Save version** (or **Cmd/Ctrl+S**) creates an immutable revision.
- Drafts are kept in this browser's localStorage and recovered on reload. Save them to persist on the server. **Discard draft** removes a local draft explicitly. Browsers that block localStorage show a notice.
- Choose an older version from **⋯ → Versions** (or the version picker above the source) to inspect it or download its exact source (a zip of the page and its files when it has any). A notice says which version you are viewing; **Restore this version** appends a new revision from it, files included, which preserves history, and **Back to latest** returns.
- **Changes** (also **See what changed** in the Versions tab) shows a line diff of the selected version against the one before it (or any earlier version), file by file, with unchanged stretches folded. While editing it compares your unsaved draft with the latest saved version.
- With files, the source pane has a file switcher; in edit mode **+ File** adds one and **Remove** deletes the one shown.
- **Share** holds the ways out. **Copy link** copies a URL pinned to the selected version; `/a/{id}` without a version follows the latest saved version. Links on your network have the same network access as the app, and are not permission boundaries. **Public link** is a switch: on, it makes a read-only link for people outside your network that follows new versions, and copies it; off, it revokes every public link the artifact has, after asking. **All public links and QR codes…** makes links to one version and shows or revokes each ([sharing.md](sharing.md)). **Open on its own** opens the full-page view at `/view/{id}`, and **Download** saves the source.
- **⋯ → Details, tags and related** (or **I**) opens the details panel beside the artifact, with three tabs. **About** has the description and tags, project, type and dates, related artifacts, **Edit title, description & tags**, and the actions: pin to the top of the library, duplicate, copy source, and, last and apart from them, archive and delete. **Versions** lists every saved version, newest first, with its note; pick one to view it. **Comments** is the comment threads. **Esc** or **×** closes the panel. From 1280 pixels it sits beside the artifact rather than over it.
- Delete removes the artifact and its history (with its storage and comments). It is permanent and requires confirmation. Concurrent changes also block stale deletes.
- **Archive** keeps the library short. An archived artifact leaves the library, search, related lists and the home page's cards, but keeps everything: its versions, data, comments and share links, and its own link still opens it, with a notice offering **Restore to library** and **Delete forever**. **Select several**, in the library's **⋯** menu, turns the list into checkboxes (Shift-click selects a range, **Select all** takes everything shown, so search or filter first to narrow it) for archiving many at once; each archive or restore offers **Undo**. **Archive**, in the same menu, lists the archive, newest first; search and filters work in it, and select there restores or permanently deletes. Agents archive and empty the archive too (see [agents.md](agents.md#how-agents-work-with-artifacts)).
- **Description** (in the editor, or `description` from an agent) is a one-line subtitle shown in the details panel and searched by the library. **Icon** is one generic word such as `chart`, `recipe`, `map` or `timer` (or an emoji), shown as the browser-tab icon. **Tags** are short labels (`finance`, `recipes`, `work`), typed with commas; the editor suggests some from the artifact's own words. None of these are versioned.
- **Copy source** in the details panel copies the file the source pane shows.
- The workspace follows the system light or dark theme until you pick one with the sun/moon switch under **⋯**, on either page. The choice is remembered in this browser. Artifacts built on the design system, and Markdown, slides, diagrams and code, follow it too ([dark mode](design/dark-mode.md)); other artifacts keep their own styling.

## Commenting

Comment on an artifact the way you would in Claude: point at the part you mean.

- **⋯ → Comment on the page** (or **C**) turns on comment mode. Hovering outlines what is under the pointer, and a click picks it instead of using it, so buttons, links and forms in the artifact do nothing until you finish. A composer opens beside what you picked; **Comment** posts it, **Send to agent** posts it marked for your agent (`to_claude`), and **Cmd/Ctrl+Enter** sends. Comment mode stays on for the next one; **Done** or **Esc** ends it. Selected text in comment mode is commented on as a quote.
- Outside comment mode, selecting text in the artifact shows a **Comment** chip that does the same for the words you selected.
- Open threads are pinned, numbered, to what they point at, and quoted text is highlighted. A pin opens its thread in **Comments**; a thread's **On …** line scrolls the artifact to it and flashes it (on a slide deck, it turns to that slide). Pins follow the page as it scrolls, resizes and re-renders. Resolving a thread removes its pin.
- A thread remembers what it points at by a CSS path, the words it quoted and the element's opening tag. A later version that moves things finds them again by the path or the words; when neither holds, the thread says **not found in this version**.
- **Comments** also takes notes about the whole artifact, and quotes source text you select in the source pane.

Pins, outlines and the chip are drawn by the preview's runtime in a shadow root outside the artifact's `<body>`, so the artifact's own DOM, selectors and styles never see them. They appear only in the workspace: gallery thumbnails, the full-page view and share links show none. A page that hides content, such as tabs, can listen for the `shartifacts:reveal` event, which bubbles from an element just before a thread scrolls to it.

## Finding things

Library search reads everything an artifact says, not just its title: the rendered text of HTML, Markdown and slides, the words a React app shows, SVG and diagram labels, supporting files, descriptions, tags, version notes and comments. It runs on the server with no external service.

- **Typos and word forms are fine.** `bugdet` finds budget, `recipe` finds recipes, `planning` finds planned, and accents fold (`pokemon` finds Pokémon). When a word matched nothing as typed, **Did you mean…** offers the correction. The last word matches as a prefix while you type.
- **It knows a few everyday synonyms**, such as chart and graph, video and movie, slides and presentation, budget and money.
- **Find things by what they are.** Results come from what an artifact contains (video, audio, images, charts, diagrams, tables, forms, math, 3D, data) as well as what it says: search `video`, or pick it from the **Contains…** menu.
- **Filters**, typed or picked: `kind:react` (or the type menu), `tag:finance` or `#finance` (or the tag chips under **⋯ → Filter by type, date or tag**), `is:pinned`, `is:archived` (search the archive, which is otherwise left out), `has:comments`, `has:open` (unresolved threads), `has:files`, `has:chart`, `updated:today|week|month|year|30d|2026-03|>2026-01-01` (or the time menu), `created:…`, `before:` and `after:` dates, `"exact phrase"` and `-word` to exclude.
- **Results** are ranked by where words appear (title, then tags, description, headings and text), each with a highlighted excerpt.
- **Related**, in the details panel's **About** tab, lists artifacts that share an artifact's most telling words, with the words they share.
- **Keyboard:** `/` or `Cmd/Ctrl+K` focuses search, `Enter` opens the best match, and the arrow keys move through the results.

Agents get the same search through `search_artifacts`, and `GET /api/search?q=` serves it over HTTP.

## Default design

The workspace uses the shared warm editorial system, in its Terracotta palette: `#f9f8f6` greige paper canvas, `#b5523b` terracotta primary actions, `#1a1716` warm ink, `#ebe6e0` stone cards and `#1c1a19` dark code surfaces. Regular-weight serif headings with negative tracking pair with humanist sans body text: Cormorant Garamond (its 500 cut), Inter and JetBrains Mono, bundled by the server (OFL, at `/vendor/fonts`), so nothing remote is fetched. Terracotta is kept scarce, depth comes from color blocks rather than shadows, and only the primary button changes state, darkening when pressed. Markdown, slides, diagrams and code artifacts render in the same system. It has a light and a dark side; [docs/design/dark-mode.md](design/dark-mode.md) specifies the dark one.

Under **Theme** in the **⋯** menu, each browser can switch the workspace to the Harbour (ink blue) or Sage (grey-green) palette, alongside the light/dark switch. The choice is the browser's own and changes only the workspace and share pages: artifacts, and the design system agents get from `get_design_system`, always use Terracotta (light or dark, following the switch).

The **`get_design_system`** MCP operation returns the same CSS file used by the workspace, the full design system as authoring rules (color, type scale, spacing, radii, components, do's and don'ts, breakpoints) and a self-contained HTML starter. Its own description, which every agent sees because it is a tool in [code mode](agents.md#code-mode) too, and the MCP instructions tell agents to use it for **new visual artifacts unless the user requests another style**. Existing designs stay intact during edits unless restyling is requested. This is agent guidance: the server does not inject styles into saved source or alter downloads. Copy the CSS into the artifact to use it; the returned starter already includes it. Claude/Anthropic branding is not part of artifact defaults.

## How artifacts are stored

Each artifact is one JSON file in the data directory, including all revisions, its description, tags, pin, when it was archived, owner and declared capabilities. Its `db` documents live in `db/{id}.json` and its assets in `assets/{id}/`; people in `meta/people.json`. Its `window.storage` data lives in `storage/{id}.json` and its comments in `comments/{id}.json`; uploaded media in `media/`, with upload names in `media/names.json`. Writes use a temporary file, fsync, and atomic rename. The server refuses corrupt saved files on startup instead of silently replacing them. Source content is limited to 2 MiB per revision (supporting files, stored in the revision, to 100 files of 2 MiB and 8 MiB in all); titles to 200 UTF-8 bytes, notes to 1000 bytes. Data is stored unencrypted; use disk encryption if needed.

Back up the data directory (or Docker volume). For a consistent multi-artifact snapshot, stop the service before copying it. Restore the files into the configured data directory and start the service. Run exactly one server process per data directory; the concurrency lock is process-local. Disk usage grows with revision history.
