package learning

import (
	"regexp"
	"strings"
)

var dangerousTags = []string{
	"script", "style", "iframe", "object", "embed",
	"applet", "form", "input", "button", "textarea",
	"select", "meta", "link", "base",
}

var (
	reTagBlocks    = buildTagBlockRegexes()
	reDangerousVoid = regexp.MustCompile(`(?is)<\s*(script|style|iframe|object|embed|applet|form|input|button|textarea|select|meta|link|base)\b[^>]*/?>`)
	reDangerousEnd  = regexp.MustCompile(`(?is)</\s*(script|style|iframe|object|embed|applet|form|input|button|textarea|select|meta|link|base)\s*>`)
	reEventHandler  = regexp.MustCompile(`(?is)\s+on[a-z]+\s*=\s*(?:"[^"]*"|'[^']*'|[^\s>]+)`)
	reSrcDoc        = regexp.MustCompile(`(?is)\s+srcdoc\s*=\s*(?:"[^"]*"|'[^']*'|[^\s>]+)`)
	reDangerousURI  = regexp.MustCompile(`(?is)(href|src)\s*=\s*(?:"\s*(?:javascript|vbscript|data:text/html)[^"]*"|'\s*(?:javascript|vbscript|data:text/html)[^']*')`)
)

func buildTagBlockRegexes() []*regexp.Regexp {
	out := make([]*regexp.Regexp, 0, len(dangerousTags))
	for _, tag := range dangerousTags {
		out = append(out, regexp.MustCompile(`(?is)<\s*`+tag+`\b[^>]*>.*?<\s*/\s*`+tag+`\s*>`))
	}
	return out
}

// SanitizeHTML removes executable scripts, frames, form elements, event handlers, and javascript: URIs
// while preserving rich educational HTML formatting authored by administrators and permitted evaluators.
func SanitizeHTML(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	for _, re := range reTagBlocks {
		s = re.ReplaceAllString(s, "")
	}
	s = reDangerousVoid.ReplaceAllString(s, "")
	s = reDangerousEnd.ReplaceAllString(s, "")
	s = reEventHandler.ReplaceAllString(s, "")
	s = reSrcDoc.ReplaceAllString(s, "")
	s = reDangerousURI.ReplaceAllString(s, `$1="#"`)
	return strings.TrimSpace(s)
}
