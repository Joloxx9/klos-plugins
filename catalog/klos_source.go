package catalog

import (
	"regexp"
	"strings"
)

// Kłos plugin copies keep the upstream manifest.json untouched, so their
// presentation still names the Silo repository. The Kłos catalog lists the
// copy, so the upstream repository's URLs in the presentation are pointed at
// the copy (Joloxx9/klos-plugin-<name>) before the catalog checks them.
var upstreamPluginRepoRe = regexp.MustCompile(`(?i)^https://github\.com/(?:Silo-Server/silo-plugin-|Silo-Community/silo-plugins?-)([a-z0-9-]+)`)

func klosRepoFor(upstreamURL, repo string) (string, bool) {
	m := upstreamPluginRepoRe.FindStringSubmatch(strings.TrimSpace(upstreamURL))
	if m == nil {
		return "", false
	}
	want := "https://github.com/" + repo
	if !strings.EqualFold(want, "https://github.com/Joloxx9/klos-plugin-"+m[1]) {
		return "", false
	}
	return want + strings.TrimPrefix(strings.TrimSpace(upstreamURL), m[0]), true
}

// pointPresentationAtCopy rewrites the presentation URLs that name the
// upstream repository of the copy in repo.
func pointPresentationAtCopy(source *SourceManifest, repo string) {
	p := source.GetPresentation()
	if p == nil {
		return
	}
	if u, ok := klosRepoFor(p.GetSourceUrl(), repo); ok {
		p.SourceUrl = u
	}
	if u, ok := klosRepoFor(p.GetHomepageUrl(), repo); ok {
		p.HomepageUrl = u
	}
	if u, ok := klosRepoFor(p.GetSupportUrl(), repo); ok {
		p.SupportUrl = u
	}
	if u, ok := klosRepoFor(p.GetChangelogUrl(), repo); ok {
		p.ChangelogUrl = u
	}
}
