package structure

import (
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/agent-ecosystem/skill-validator/links"
	"github.com/agent-ecosystem/skill-validator/types"
	"github.com/agent-ecosystem/skill-validator/util"
)

// uriSchemePattern matches a link that starts with a URI scheme (RFC 3986,
// section 3.1). Two or more characters are required so that a Windows drive
// letter ("C:") is not taken for a scheme.
var uriSchemePattern = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+.-]+:`)

// CheckInternalLinks validates relative (internal) links in the skill body.
// Broken internal links indicate a structural problem: the skill references
// files that don't exist in the package.
func CheckInternalLinks(dir, body string) []types.Result {
	ctx := types.ResultContext{Category: "Structure", File: "SKILL.md"}
	allLinks := links.ExtractLinks(body)
	if len(allLinks) == 0 {
		return nil
	}

	var results []types.Result

	for _, link := range allLinks {
		// Skip template URLs containing {placeholder} variables (RFC 6570 URI Templates)
		if strings.Contains(link, "{") {
			continue
		}
		// Skip anything with a URI scheme (https:, mailto:, tel:, file:,
		// vscode:): those are not paths in the skill package. HTTP(S)
		// links are checked by validate links.
		if uriSchemePattern.MatchString(link) {
			continue
		}
		// Skip anchor links
		if strings.HasPrefix(link, "#") {
			continue
		}
		// Strip the fragment and query (e.g. "guide.md#heading" → "guide.md")
		link, _, _ = strings.Cut(link, "#")
		link, _, _ = strings.Cut(link, "?")
		if link == "" {
			continue
		}
		// A link destination is URL-encoded: references/my%20guide.md
		// names the file "references/my guide.md".
		if decoded, err := url.PathUnescape(link); err == nil {
			link = decoded
		}
		// Relative link — check file existence
		resolved := filepath.Clean(filepath.Join(dir, link))
		// Block path traversal: the resolved path must stay inside the skill directory.
		if !strings.HasPrefix(resolved, filepath.Clean(dir)+string(filepath.Separator)) {
			results = append(results, ctx.Errorf("internal link escapes skill directory: %s", link))
			continue
		}
		if _, err := os.Stat(resolved); os.IsNotExist(err) {
			results = append(results, ctx.Errorf("broken internal link: %s (file not found)", link))
			continue
		}
		// The syntactic check above cannot see symlinks: a path that looks
		// internal may still resolve outside the skill directory.
		inside, err := util.ResolvesWithin(dir, resolved)
		if err != nil || !inside {
			results = append(results, ctx.Errorf("internal link escapes skill directory: %s (resolves outside the skill package)", link))
			continue
		}
		results = append(results, ctx.Passf("internal link: %s (exists)", link))
	}

	return results
}
