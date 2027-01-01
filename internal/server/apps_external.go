package server

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/LaneBirmingham/shartifacts/internal/store"
)

// Outside sites. An app's pages load nothing from outside unless its shartifacts.json names
// the sites, by what may be loaded from each (frontend.external). The list ends up in the
// pages' Content-Security-Policy, a header whose syntax a loose value could rewrite, so an
// entry is an https origin and nothing else: no keyword, scheme, path, port or separator has
// a way in. It is recorded with the version, so a rollback also takes back what may be loaded.

const (
	// maxExternal and maxExternalBytes bound the header: reverse proxies commonly give all
	// of a response's headers 4 KiB, and answer 502 past that.
	maxExternal      = 32
	maxExternalBytes = 2000
	externalRule     = "each entry is https:// and a lowercase hostname, like https://maps.example.com, or https://*.example.com for every subdomain of a domain; no path, port, IP address, other scheme, bare * or CSP keyword"
)

// externalSite is an https origin: a hostname of two or more labels, the last of them not a
// number (an IP address), with "*." allowed in front.
var externalSite = regexp.MustCompile(`^https://(?:\*\.)?(?:[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z](?:[a-z0-9-]{0,61}[a-z0-9])?$`)

// externalLists are the lists by their names in the manifest.
func externalLists(e *store.ExternalSites) []struct {
	name  string
	sites []string
} {
	return []struct {
		name  string
		sites []string
	}{{"script", e.Script}, {"style", e.Style}, {"font", e.Font}, {"img", e.Img}, {"connect", e.Connect}, {"frame", e.Frame}}
}

// checkExternal returns the sites a manifest names, nil when it names none, or says which
// entry is refused and what is allowed.
func checkExternal(e *store.ExternalSites) (*store.ExternalSites, error) {
	if e == nil {
		return nil, nil
	}
	count, size := 0, 0
	for _, l := range externalLists(e) {
		for _, site := range l.sites {
			// A hostname has at most 253 characters.
			if !externalSite.MatchString(site) || len(strings.TrimPrefix(site, "https://")) > 253 {
				return nil, fmt.Errorf("%s: frontend.external.%s: %q is not allowed: %s", manifestName, l.name, site, externalRule)
			}
			count, size = count+1, size+len(site)+1
		}
	}
	if count > maxExternal || size > maxExternalBytes {
		return nil, fmt.Errorf("%s: frontend.external names too many sites: at most %d entries and %d characters in all its lists together (https://*.example.com covers every subdomain)", manifestName, maxExternal, maxExternalBytes)
	}
	if count == 0 {
		return nil, nil
	}
	return e, nil
}

// ownSite returns the first site that is, or covers, one of this server's own hostnames. The
// guard refuses what other sites' pages ask of the workspace, and this keeps an app from
// being given a way to ask: on its own hostname a browser counts it as the same site.
func (s *Server) ownSite(e *store.ExternalSites) string {
	if e == nil {
		return ""
	}
	own := append([]string{s.PublicOrigin, s.ShareOrigin, s.AppOrigin, s.PrivateAppOrigin}, s.AllowedHosts...)
	for _, l := range externalLists(e) {
		for _, site := range l.sites {
			for _, o := range own {
				if sitesOverlap(strings.TrimPrefix(site, "https://"), siteHost(o)) {
					return site
				}
			}
		}
	}
	return ""
}

// siteHost is the hostname, or *. pattern, of an origin or a bare host.
func siteHost(o string) string {
	o = strings.ToLower(strings.TrimSpace(o))
	if !strings.Contains(o, "://") {
		o = "https://" + o
	}
	u, err := url.Parse(o)
	if err != nil {
		return ""
	}
	return u.Hostname()
}

// sitesOverlap reports whether two hostnames, either of which may start with "*.", have a
// name in common.
func sitesOverlap(a, b string) bool {
	under := func(host, pattern string) bool {
		suffix, wild := strings.CutPrefix(pattern, "*")
		return wild && strings.HasSuffix(strings.TrimPrefix(host, "*"), suffix)
	}
	return a != "" && b != "" && (a == b || under(a, b) || under(b, a))
}

// externalCSP is what an app's outside sites add to its pages' policy: sources to append to
// each directive (with a leading space), and frame-src whole. All of them are empty, and
// frames stay refused, for an app that names none.
type externalCSP struct{ script, style, font, img, connect, frame string }

func cspFor(e *store.ExternalSites) externalCSP {
	p := externalCSP{frame: "'none'"}
	if e == nil {
		return p
	}
	add := func(sites []string, also string) string {
		if len(sites) == 0 {
			return ""
		}
		return " " + strings.Join(sites, " ") + also
	}
	// Libraries loaded from outside commonly start from blob: scripts and fetch data: and
	// blob: URLs they made themselves (Google Maps documents needing all three). None of
	// them reaches anything: the page may already run any inline script, and those URLs
	// hold only what the page put in them.
	p.script, p.connect = add(e.Script, " blob:"), add(e.Connect, " data: blob:")
	p.style, p.font, p.img = add(e.Style, ""), add(e.Font, ""), add(e.Img, "")
	if len(e.Frame) > 0 {
		p.frame = strings.Join(e.Frame, " ")
	}
	return p
}
