// A full-page view of one artifact: /view/{id} follows the latest version (refreshing when
// it changes); /view/{id}?version=N stays on that version.
const id = decodeURIComponent(location.pathname.split("/")[2] || "");
const pinned = Number(new URL(location.href).searchParams.get("version")) || 0;
const frame = document.getElementById("preview");
let shown = 0,
  kind = "";
forwardDeckKeys(
  () => frame,
  () => kind === "slides",
);
const frameFor = (w) =>
  w === frame.contentWindow ? { id, src: frame.getAttribute("src") } : null;
bridgeArtifactFrames(frameFor);
let publishingKeepFrame = 0;
hostArtifactFrames(frameFor, {
  publishing: (_, keepFrame) => {
    if (!keepFrame) return null;
    publishingKeepFrame++;
    return () => {
      publishingKeepFrame = Math.max(0, publishingKeepFrame - 1);
    };
  },
  // A files publish keeps this frame running on the version it made.
  published: async (_, version, keepFrame) => {
    if (keepFrame) shown = version;
    await refresh();
  },
});
let refreshing = false,
  refreshQueued = false;
async function refresh() {
  if (refreshing) {
    refreshQueued = true;
    return;
  }
  refreshing = true;
  try {
    const r = await fetch(`/api/artifacts/${encodeURIComponent(id)}?version=${pinned || "latest"}`);
    if (!r.ok) {
      document.getElementById("view-title").textContent =
        r.status === 404 ? "Artifact not found" : "Cannot reach shartifacts";
      return;
    }
    const a = await r.json();
    const latest = a.revisions.length;
    const version = pinned >= 1 && pinned <= latest ? pinned : latest;
    const rev = a.revisions[version - 1];
    kind = rev.kind;
    document.title = rev.title;
    setTabIcon(a.icon);
    document.getElementById("view-title").textContent = rev.title;
    document.getElementById("view-version").textContent =
      `v${version}${version === latest ? "" : ` of ${latest}`}`;
    document.getElementById("view-edit").href =
      `/a/${encodeURIComponent(id)}?version=${version}`;
    if (version !== shown) {
      shown = version;
      frame.src = rev.files
        ? `/preview/${encodeURIComponent(id)}/${version}/`
        : `/preview/${encodeURIComponent(id)}?version=${version}`;
    }
  } finally {
    refreshing = false;
    if (refreshQueued) {
      refreshQueued = false;
      refresh().catch(() => {});
    }
  }
}
refresh();
if (!pinned) {
  const peer = Array.from(crypto.getRandomValues(new Uint8Array(12)), (b) => "abcdefghijklmnopqrstuvwxyz0123456789"[b % 36]).join("");
  let connectedOnce = false;
  const es = new EventSource(`/api/artifacts/${encodeURIComponent(id)}/live?peer=${peer}&viewer=${encodeURIComponent(viewerId())}`);
  es.onopen = () => {
    // Re-sync after a reconnect in case a version landed while disconnected.
    if (connectedOnce) refresh().catch(() => {});
    connectedOnce = true;
  };
  es.onmessage = (m) => {
    let ev;
    try {
      ev = JSON.parse(m.data);
    } catch {
      return;
    }
    if (ev.type === "version" && !publishingKeepFrame) refresh().catch(() => {});
    else if (ev.type === "deleted") refresh().catch(() => {});
  };
  // Slow safety-net poll in case a proxy buffers or drops server-sent events.
  setInterval(() => refresh().catch(() => {}), 30000);
}
