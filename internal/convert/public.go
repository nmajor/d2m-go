package convert

import "strings"

func ConvertElementToMarkdown(ast []SemanticMarkdownAST, options ConversionOptions) string {
	if options.RefifyUrls {
		RefifyURLs(ast, map[string]string{})
	}
	return MarkdownASTToString(ast, options, 0)
}

func ConvertHtmlStringToMarkdown(htmlStr string, options ConversionOptions) (string, error) {
	return ConvertHTMLToMarkdown(htmlStr, "", options)
}

func GetMainContent(markdown string) string {
	if strings.Contains(markdown, "<-main->") {
		start := strings.Index(markdown, "<-main->") + len("<-main->")
		end := strings.Index(markdown, "</-main->")
		if start >= 0 && end > start {
			return markdown[start:end]
		}
		return ""
	}
	replacer := []struct{ open, close string }{
		{"<-nav->", "</-nav->"},
		{"<-footer->", "</-footer->"},
		{"<-header->", "</-header->"},
		{"<-aside->", "</-aside->"},
	}
	out := markdown
	for _, r := range replacer {
		for {
			s := strings.Index(out, r.open)
			if s < 0 {
				break
			}
			e := strings.Index(out[s+len(r.open):], r.close)
			if e < 0 {
				break
			}
			eAbs := s + len(r.open) + e + len(r.close)
			out = out[:s] + out[eAbs:]
		}
	}
	return out
}