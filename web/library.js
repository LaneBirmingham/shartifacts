// How the library is laid out: what an artifact's project is, which release files are
// builds of one thing, which day something belongs to, and what is new since it was last
// opened here. Everything is worked out from the list the browser already has, so agents
// need not file anything. app.js draws it.

// Tags that say what a page is rather than what it is about, so they never name a project.
const genericTags = new Set(
  ("agents ai android apk app apps architecture art artwork automation benchmark benchmarks bug build checklist claude claude-code code codex " +
    "comparison concept concepts dashboard data demo design design-options diagram doc docs document download draft experiment file game games guide " +
    "home html idea ideas image images ios layout linux list macos mcp mock mocks mockup mockups note notes option options pitch plan plans poster " +
    "presentation prior-art product proposal prototype recipe recipes reference release releases report reports research review sample script self-hosting " +
    "settings slides spec status storyboard summary test testing tests tool tools trailer ui update usage ux video web website widget wip windows").split(" "),
);
// How many artifacts share a leading tag before it counts as a project.
const projectSize = 4;
const otherProject = "other";
// 3d-print, 3d-prints and 3d-printing are one project.
const tagStem = (t) => t.replace(/(?:ing|s)$/, "");
const slugOf = (text) => text.toLowerCase().replace(/[^\p{L}\p{N}]+/gu, "-").replace(/^-|-$/g, "");
const wordsOf = (slug) =>
  slug.replace(/-/g, " ").replace(/^\p{L}/u, (c) => c.toUpperCase()).replace(/\b(\d)d\b/g, "$1D");
const mostCommon = (counts) => [...counts].sort((a, b) => b[1] - a[1])[0]?.[0];
const bump = (counts, key) => counts.set(key, (counts.get(key) || 0) + 1);

// findProjects groups artifacts by the first tag of each that is not a generic one, which is
// where agents put the project. A tag project-<name> says so outright and always wins; a
// title that starts with a project's name joins it even without the tag. Returns the
// projects, busiest in the last month first, and of(artifact), the key of its project.
function findProjects(items, now = Date.now()) {
  const found = new Map();
  const add = (key, tag, explicit) => {
    if (!found.has(key)) found.set(key, { key, tags: new Map(), names: new Map(), lead: 0, explicit: false });
    const p = found.get(key);
    p.lead++;
    p.explicit ||= explicit;
    bump(p.tags, tag);
  };
  const stated = (a) => (a.tags || []).find((t) => t.startsWith("project-") && t.length > 8)?.slice(8);
  for (const a of items) {
    const tag = stated(a),
      lead = tag || (a.tags || []).find((t) => !genericTags.has(t));
    if (lead) add(tagStem(lead), lead, !!tag);
  }
  for (const [key, p] of found) if (!p.explicit && p.lead < projectSize) found.delete(key);
  // A project is called what titles call it (Trail Mate, not trail-mate).
  for (const a of items) {
    const words = a.title.split(/\s+/);
    for (let n = 1; n <= Math.min(4, words.length); n++) {
      const name = words.slice(0, n).join(" ").replace(/[:,·—–-]+$/, "");
      const p = found.get(tagStem(slugOf(name)));
      if (p) bump(p.names, name);
    }
  }
  for (const p of found.values()) p.name = mostCommon(p.names) || wordsOf([...p.tags.keys()].sort((a, b) => b.length - a.length)[0]);
  const byName = [...found.values()].sort((a, b) => b.name.length - a.name.length);
  const of = (a) => {
    const tag = stated(a);
    if (tag && found.has(tagStem(tag))) return tagStem(tag);
    const slug = slugOf(a.title) + "-";
    const named = byName.find((p) => slug.startsWith(slugOf(p.name) + "-"));
    if (named) return named.key;
    const own = (a.tags || []).find((t) => !genericTags.has(t) && found.has(tagStem(t)));
    return own ? tagStem(own) : otherProject;
  };
  const other = { key: otherProject, name: "Other", items: [], recent: 0 };
  for (const p of found.values()) Object.assign(p, { items: [], recent: 0 });
  for (const a of items) {
    const p = found.get(of(a)) || other;
    p.items.push(a);
    if (now - new Date(a.updated_at) < 30 * 86400e3) p.recent++;
  }
  const list = [...found.values()]
    .filter((p) => p.items.length)
    .sort((a, b) => b.recent - a.recent || b.items.length - a.items.length || a.name.localeCompare(b.name));
  return { list, other, of, name: (a) => found.get(of(a))?.name || "" };
}
// A title without its project's name in front, for where the project is already said.
function shortTitle(title, name) {
  if (!name || title.slice(0, name.length).toLowerCase() !== name.toLowerCase()) return title;
  const rest = title.slice(name.length).match(/^\s*(?::|·|—|–|-\s)\s*(.+)$/)?.[1];
  return rest ? rest[0].toUpperCase() + rest.slice(1) : title;
}
// stackBuilds folds release files whose titles differ only in their version number into the
// newest of them: [{ a, key, earlier }], in the order given (newest first).
function stackBuilds(items) {
  const stacks = new Map(),
    out = [];
  for (const a of items) {
    const key = a.kind === "file" && !a.pinned && /\bv?\d+(?:\.\d+)+/i.test(a.title)
      ? a.title.replace(/\bv?\d+(?:\.\d+)+/i, "#").toLowerCase()
      : "";
    if (key && stacks.has(key)) stacks.get(key).earlier.push(a);
    else {
      const entry = { a, key, earlier: [] };
      if (key) stacks.set(key, entry);
      out.push(entry);
    }
  }
  return out;
}
const dayStart = (date) => new Date(date.getFullYear(), date.getMonth(), date.getDate());
// dayGroup names the heading a date sits under. Weeks start on Monday.
function dayGroup(iso, now = new Date()) {
  const today = dayStart(now),
    before = (from, days) => new Date(from.getFullYear(), from.getMonth(), from.getDate() - days),
    monday = before(today, (today.getDay() + 6) % 7),
    d = new Date(iso);
  if (d >= today) return "Today";
  if (d >= before(today, 1)) return "Yesterday";
  if (d >= monday) return "This week";
  if (d >= before(monday, 7)) return "Last week";
  return "Earlier";
}
// shortWhen is the time beside a title: the clock today and yesterday, the weekday this
// week, then the date.
function shortWhen(iso, now = new Date()) {
  const d = new Date(iso);
  switch (dayGroup(iso, now)) {
    case "Today":
    case "Yesterday":
      return d.toLocaleTimeString(undefined, { hour: "numeric", minute: "2-digit" });
    case "This week":
      return d.toLocaleDateString(undefined, { weekday: "short" });
  }
  return d.toLocaleDateString(undefined, {
    day: "numeric",
    month: "short",
    ...(d.getFullYear() === now.getFullYear() ? {} : { year: "numeric" }),
  });
}
// longWhen reads on its own, where no heading says the day: today 10:24, Thu, 18 Dec.
function longWhen(iso, now = new Date()) {
  const day = dayGroup(iso, now);
  return (day === "Today" || day === "Yesterday" ? day.toLowerCase() + " " : "") + shortWhen(iso, now);
}
// What a row's icon says: something to pick from, a report, a release, something to watch,
// or a page. Titles and tags say more than the kind, since most artifacts are HTML.
function rowKind(a) {
  if (a.kind === "file") return "release";
  const said = `${a.title} ${(a.tags || []).join(" ")}`;
  if (/\b(options?|mock-?ups?|directions|variants|storyboards|concepts|looks|ideas)\b/i.test(said)) return "options";
  if (a.kind === "slides" || /\b(trailer|video|poster|gallery)\b/i.test(said)) return "show";
  if (/\b(reports?|reviews?|research|benchmarks?|analysis|comparison|findings|vs)\b/i.test(said)) return "report";
  return "page";
}
const rowIcons = {
  options: '<rect x="3" y="4" width="7" height="12" rx="1.5"/><rect x="12" y="4" width="5" height="12" rx="1.5"/>',
  report: '<path d="M4 16V9M10 16V4M16 16v-5"/>',
  release: '<path d="M10 3v9M6.5 8.5 10 12l3.5-3.5M4 16h12"/>',
  show: '<path d="M6 4.5v11l9-5.5z"/>',
  page: '<path d="M5 3h7l3 3v11H5zM8 9h4M8 12.5h4"/>',
  next: '<path d="M8 4.5 13.5 10 8 15.5"/>',
};
function lineIcon(name, size = 18) {
  const span = document.createElement("span");
  span.className = "line-icon";
  span.setAttribute("aria-hidden", "true");
  span.innerHTML = `<svg viewBox="0 0 20 20" width="${size}" height="${size}" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">${rowIcons[name]}</svg>`;
  return span;
}
// What is new: changed in the last week and not opened in this browser since. The first
// visit starts the clock, so a library that is already long does not light up all at once.
const seen = (() => {
  const key = "shartifacts.seen";
  let kept;
  try {
    kept = JSON.parse(localStorage.getItem(key));
  } catch {}
  if (!kept?.since || typeof kept.versions !== "object") kept = { since: new Date().toISOString(), versions: {} };
  const save = () => {
    try {
      localStorage.setItem(key, JSON.stringify(kept));
    } catch {}
  };
  save();
  return {
    isNew: (a, now = Date.now()) =>
      new Date(a.updated_at) > new Date(kept.since) &&
      now - new Date(a.updated_at) < 7 * 86400e3 &&
      (kept.versions[a.id] || 0) < a.version,
    // Remembers an opened version, and forgets artifacts that are gone.
    mark(id, version, ids) {
      if ((kept.versions[id] || 0) < version) kept.versions[id] = version;
      if (ids.length) for (const k of Object.keys(kept.versions)) if (k !== id && !ids.includes(k)) delete kept.versions[k];
      save();
    },
  };
})();
