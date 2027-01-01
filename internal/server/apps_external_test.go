package server

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/LaneBirmingham/shartifacts/internal/store"
)

// What a manifest may name under frontend.external: https origins, and nothing that could
// change the header they end up in.
func TestExternalManifest(t *testing.T) {
	read := func(manifest string) (appManifest, error) {
		dir := t.TempDir()
		os.WriteFile(filepath.Join(dir, manifestName), []byte(manifest), 0600)
		return readManifest(dir)
	}
	external := func(list string, sites ...string) string {
		b, _ := json.Marshal(map[string]any{"frontend": map[string]any{"external": map[string]any{list: sites}}})
		return string(b)
	}
	for _, site := range []string{
		"https://maps.googleapis.com", "https://*.googleapis.com", "https://example.com", "https://a-b.c1.example.co.uk",
		"https://xn--bcher-kva.example", "https://1.example.com", "https://example.xn--p1ai",
	} {
		for _, list := range []string{"script", "style", "font", "img", "connect", "frame"} {
			if m, err := read(external(list, site)); err != nil || m.Frontend.External == nil {
				t.Errorf("%s %q refused: %v", list, site, err)
			}
		}
	}
	for _, site := range []string{
		"", "*", "https:", "https://", "https://*", "https://*.", "https://*.com", "https://com", "https://localhost",
		"http://example.com", "wss://example.com", "data:", "blob:", "example.com", "//example.com", "*.example.com",
		"https://*example.com", "https://a.*.example.com", "https://*.*.example.com", "https://**.example.com",
		"https://example.com/", "https://example.com/maps", "https://example.com:443", "https://example.com:*",
		"https://example.com?x", "https://example.com#x", "https://me@example.com", "https://example.com.", "https://.example.com", "https://a..example.com",
		"https://192.168.1.20", "https://[::1]", "https://-a.example.com", "https://a-.example.com", "https://a_b.example.com",
		"HTTPS://example.com", "https://Example.com", "https://bücher.example", "https://\u212Aelvin.example",
		"https://example.com https://other.example", " https://example.com", "https://example.com ", "https://example.com\n", "https://example.com\r\nX-Evil: 1", "https://example.com\t", "https://example.com\x00",
		"https://example.com;", "https://example.com; script-src *", "https://example.com,", "https://example.com, default-src *",
		`https://example.com"`, "https://example.com'", "'self'", "'unsafe-eval'", "'none'", "'strict-dynamic'", "'nonce-abc'",
		"https://%2a.example.com", "https://" + strings.Repeat("a", 64) + ".example.com", "https://" + strings.Repeat("a.", 130) + "example.com",
	} {
		_, err := read(external("script", "https://fine.example.com", site))
		if err == nil || !strings.Contains(err.Error(), "frontend.external.script") || !strings.Contains(err.Error(), "https://*.example.com") {
			t.Errorf("%q: %v", site, err)
		}
	}
	// A list there is no directive for, and the fields an error names.
	if _, err := read(external("worker", "https://example.com")); err == nil || !strings.Contains(err.Error(), "frontend.external with lists script, style, font, img, connect and frame") {
		t.Errorf("unknown list: %v", err)
	}
	// The number and the length of all lists together are bounded.
	many := func(n, size int) []string {
		var out []string
		for i := range n {
			out = append(out, fmt.Sprintf("https://s%02d%s.example.com", i, strings.Repeat("a", size)))
		}
		return out
	}
	if _, err := read(external("img", many(maxExternal, 0)...)); err != nil {
		t.Errorf("%d sites: %v", maxExternal, err)
	}
	if _, err := read(external("img", many(maxExternal+1, 0)...)); err == nil || !strings.Contains(err.Error(), "at most 32 entries") {
		t.Errorf("%d sites: %v", maxExternal+1, err)
	}
	if _, err := read(external("img", many(maxExternal, 50)...)); err == nil || !strings.Contains(err.Error(), "2000 characters") {
		t.Errorf("long sites: %v", err)
	}
	// Naming nothing is the same as leaving the field out.
	for _, m := range []string{`{}`, `{"frontend":{"external":{}}}`, `{"frontend":{"external":null}}`, external("script")} {
		if got, err := read(m); err != nil || got.Frontend.External != nil {
			t.Errorf("%s: %+v %v", m, got.Frontend.External, err)
		}
	}
}

// The policy and headers of a page whose app names nothing, whole, so that any change to
// them is a deliberate one.
func plainCSP(origin, base, media, sandbox string) string {
	root, ws := origin+base, "ws"+strings.TrimPrefix(origin, "http")+base
	return "default-src 'none'; script-src 'unsafe-inline' 'unsafe-eval' " + origin + "/vendor/ " + root +
		"; style-src 'unsafe-inline' " + origin + "/vendor/ " + root +
		"; img-src data: blob: " + root + media + "; media-src data: blob: " + root + media +
		"; font-src data: " + origin + "/vendor/fonts/ " + root + "; connect-src " + root + " " + ws +
		"; worker-src blob: " + root + "; manifest-src " + root + "; frame-src 'none'; object-src 'none'; base-uri " + root +
		"; form-action " + root + "; frame-ancestors 'self'; sandbox " + sandbox
}

// An app's outside sites reach the policy of its pages wherever they are served, belong to
// the version that named them, and change nothing for an app that names none.
func TestExternalSites(t *testing.T) {
	s, h, plain, _ := privateServer(t)
	s.AppOrigin = "https://*.share.example.com"
	deploy := func(id, manifest string) map[string]any {
		target, files := "/api/apps/"+id+"/deployments", map[string]string{"index.html": "<h1>map</h1>", "app.js": "1", "sub/page.html": "<h1>sub</h1>"}
		if id == "" {
			target = "/api/apps"
		}
		if manifest != "" {
			files["shartifacts.json"] = manifest
		}
		b, _ := json.Marshal(map[string]any{"name": "Map", "label": "map", "files": files})
		if id != "" {
			b, _ = json.Marshal(map[string]any{"files": files})
		}
		return decodeBody(t, call(h, "POST", target, string(b)))
	}
	const named = `{"frontend":{"external":{"script":["https://*.maps.example"],"style":["https://fonts.maps.example"],"font":["https://files.maps.example"],"img":["https://*.maps.example","https://*.tiles.example"],"connect":["https://api.maps.example"],"frame":["https://player.example"]}}}`
	created := deploy("", named)
	id := created["app"].(map[string]any)["id"].(string)
	if d := created["deployment"].(map[string]any); d["status"] != "ready" || !strings.Contains(fmt.Sprint(d["external"]), "https://player.example") {
		t.Fatalf("deploy: %v", d)
	}
	share := func(id string) string {
		return decodeBody(t, call(h, "POST", "/api/apps/"+id+"/shares", `{"version":0}`))["url"].(string)
	}
	const inSandbox = previewSandbox
	const onOwn = previewSandbox + " allow-same-origin"

	check := func(name, target, want string, origin bool, headers ...string) {
		t.Helper()
		w := call(h, "GET", target, "", headers...)
		if got := w.Header().Values("Content-Security-Policy"); w.Code != 200 || len(got) != 1 || got[0] != want {
			t.Errorf("%s: %d\n got %q\nwant %q", name, w.Code, got, want)
		}
		// Only a page with outside sites names its origin to them, from inside the page: the
		// header stays, and so does whatever a proxy adds to it.
		if got := w.Header().Values("Referrer-Policy"); len(got) != 1 || got[0] != "no-referrer" {
			t.Errorf("%s: Referrer-Policy %q", name, got)
		}
		if got := strings.Contains(w.Body.String(), `<meta name="referrer" content="strict-origin">`); got != origin {
			t.Errorf("%s: names its origin: %v, want %v", name, got, origin)
		}
	}
	withSites := func(csp string) string {
		for _, d := range [][2]string{
			{"script-src", " https://*.maps.example blob:"}, {"style-src", " https://fonts.maps.example"}, {"font-src", " https://files.maps.example"},
			{"img-src", " https://*.maps.example https://*.tiles.example"}, {"connect-src", " https://api.maps.example data: blob:"},
		} {
			before, after, _ := strings.Cut(csp, d[0]+" ")
			list, rest, _ := strings.Cut(after, ";")
			csp = before + d[0] + " " + list + d[1] + ";" + rest
		}
		return strings.Replace(csp, "frame-src 'none'", "frame-src https://player.example", 1)
	}
	const lan = "http://127.0.0.1:8080"
	places := func(id, label string) [][4]string {
		link := mustURL(share(id))
		linkOrigin := "https://" + link.Host
		return [][4]string{
			{"live", lan, "/run/" + id + "/live/", inSandbox},
			{"version", lan, "/run/" + id + "/1/", inSandbox},
			{"private", "https://" + label + ".apps.example.com", "/", onOwn},
			{"link", linkOrigin, link.Path, onOwn},
		}
	}
	media := func(p [4]string) string {
		if p[0] == "link" {
			return ""
		}
		return " " + p[1] + "/media/"
	}
	for _, p := range places(plain, "budget") {
		check("plain "+p[0], p[1]+p[2], plainCSP(p[1], p[2], media(p), p[3]), false, visit...)
	}
	for _, p := range places(id, "map") {
		want := withSites(plainCSP(p[1], p[2], media(p), p[3]))
		check("named "+p[0], p[1]+p[2], want, true, visit...)
		check("named sub page "+p[0], p[1]+p[2]+"sub/page.html", want, true, visit...)
		// Only pages have a policy of their own; files keep the one that refuses everything.
		check("file "+p[0], p[1]+p[2]+"app.js", "default-src 'none'; sandbox", false, "Sec-Fetch-Site", "same-origin")
	}
	// Without hostnames for apps, a link is a sandboxed page on the share hostname.
	s.AppOrigin = ""
	link := mustURL(share(id))
	check("link on the share hostname", link.String(), withSites(plainCSP("https://share.example.com", link.Path, "", inSandbox)), true, visit...)

	// The next version names nothing, and a rollback brings the list back.
	if d := deploy(id, "")["deployment"].(map[string]any); d["status"] != "ready" || d["external"] != nil {
		t.Fatalf("second version: %v", d)
	}
	live := "/run/" + id + "/live/"
	check("live, naming nothing", live, plainCSP(lan, live, " "+lan+"/media/", inSandbox), false)
	check("version 1 still names them", "/run/"+id+"/1/", withSites(plainCSP(lan, "/run/"+id+"/1/", " "+lan+"/media/", inSandbox)), true)
	if w := call(h, "PUT", "/api/apps/"+id+"/live", `{"version":1}`); w.Code != 200 {
		t.Fatalf("rollback: %d %s", w.Code, w.Body)
	}
	check("rolled back", live, withSites(plainCSP(lan, live, " "+lan+"/media/", inSandbox)), true)

	// A bad entry, and this server's own names, fail the deploy. Names beside
	// this server's are outside sites like any other.
	for site, want := range map[string]string{
		"'unsafe-eval'":                        "no path, port",
		"https://shartifacts.example.com":      "a hostname of this server",
		"https://share.example.com":            "a hostname of this server",
		"https://budget.apps.example.com":      "a hostname of this server",
		"https://*.apps.example.com":           "a hostname of this server",
		"https://*.example.com":                "a hostname of this server",
		"https://*.deeper.budget.example.com":  "",
		"https://grafana.example.com":          "",
		"https://notshartifacts.example.com":   "",
		"https://shartifacts.example.com.evil": "",
	} {
		d := deploy(id, `{"frontend":{"external":{"connect":["`+site+`"]}}}`)["deployment"].(map[string]any)
		if want == "" {
			if d["status"] != "ready" {
				t.Errorf("%s refused: %v", site, d)
			}
		} else if d["status"] != "failed" || !strings.Contains(fmt.Sprint(d["error"]), want) || d["external"] != nil {
			t.Errorf("%s: %v, want %q", site, d, want)
		}
	}

	// The sites survive a restart with the version.
	again, err := store.Open(filepath.Dir(s.Store.AppsDir()))
	if err != nil {
		t.Fatal(err)
	}
	a, err := again.App(id)
	if err != nil || a.Deployments[0].External == nil || a.Deployments[1].External != nil {
		t.Fatalf("after a restart: %+v %v", a.Deployments[:2], err)
	}
}
