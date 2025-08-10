package convert

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

func markdownMetaToString(nodes []SemanticMarkdownAST, options ConversionOptions) string {
	if options.IncludeMetaData == "" {
		return ""
	}
	var meta *MetaContent
	for _, n := range nodes {
		if n.Type == "meta" && n.Meta != nil {
			meta = n.Meta
			break
		}
	}
	if meta == nil {
		return "---\n---\n\n"
	}
	var b bytes.Buffer
	b.WriteString("---\n")
	if len(meta.Standard) > 0 {
		keys := mapsorted(meta.Standard)
		for _, k := range keys {
			v := strings.ReplaceAll(meta.Standard[k], "\"", "\\\"")
			fmt.Fprintf(&b, "%s: \"%s\"\n", k, v)
		}
	}
	if options.IncludeMetaData == "extended" {
		if len(meta.OpenGraph) > 0 {
			b.WriteString("openGraph:\n")
			keys := mapsorted(meta.OpenGraph)
			for _, k := range keys {
				v := strings.ReplaceAll(meta.OpenGraph[k], "\"", "\\\"")
				fmt.Fprintf(&b, "  %s: \"%s\"\n", k, v)
			}
		}
		if len(meta.Twitter) > 0 {
			b.WriteString("twitter:\n")
			keys := mapsorted(meta.Twitter)
			for _, k := range keys {
				v := strings.ReplaceAll(meta.Twitter[k], "\"", "\\\"")
				fmt.Fprintf(&b, "  %s: \"%s\"\n", k, v)
			}
		}
		if len(meta.JSONLD) > 0 {
			b.WriteString("schema:\n")
			for _, item := range meta.JSONLD {
				if item == nil {
					continue
				}
				typ, _ := item["@type"].(string)
				title := typ
				if title == "" {
					title = "(unknown type)"
				}
				b.WriteString(fmt.Sprintf("  %s:\n", title))
				for k, v := range item {
					if k == "@context" || k == "@type" {
						continue
					}
					enc, _ := json.Marshal(v)
					b.WriteString(fmt.Sprintf("    %s: %s\n", k, string(enc)))
				}
			}
		}
	}
	b.WriteString("---\n\n\n")
	return b.String()
}

func mapsorted(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func markdownContentToString(nodes []SemanticMarkdownAST, options ConversionOptions, indent int) string {
	var b strings.Builder
	for i, n := range nodes {
		if n.Type == "meta" {
			continue
		}
		var s string
		switch n.Type {
		case "text":
			s, _ = n.Content.(string)
		case "bold":
			s = "**" + strings.TrimSpace(markdownContentToString(asChildren(n.Content), options, indent)) + "**"
		case "italic":
			s = "*" + strings.TrimSpace(markdownContentToString(asChildren(n.Content), options, indent)) + "*"
		case "strikethrough":
			s = "~~" + strings.TrimSpace(markdownContentToString(asChildren(n.Content), options, indent)) + "~~"
		case "link":
			content := strings.TrimSpace(markdownContentToString(asChildren(n.Content), options, indent))
			if content != "" && !strings.Contains(content, "<") && !strings.Contains(content, "\n") {
				s = fmt.Sprintf("[%s](%s)", content, n.Href)
			} else {
				s = fmt.Sprintf("<a href=\"%s\">%s</a>", n.Href, content)
			}
		case "heading":
			s = strings.Repeat("#", n.Level) + " " + strings.TrimSpace(markdownContentToString(asChildren(n.Content), options, indent)) + "\n\n"
		case "image":
			s = fmt.Sprintf("![%s](%s)\n", strings.TrimSpace(n.Alt), n.Src)
		case "list":
			for idx, it := range n.Items {
				prefix := "-"
				if n.Ordered {
					prefix = fmt.Sprintf("%d.", idx+1)
				}
				itemContent := strings.TrimSpace(markdownContentToString(it.Content, options, indent+1))
				b.WriteString(strings.Repeat(" ", indent*2) + prefix + " " + itemContent + "\n")
			}
			continue
		case "video":
			s = fmt.Sprintf("\n![Video](%s)\n", n.Src)
		case "table":
			for _, row := range n.Rows {
				var rowParts []string
				for _, cell := range row.Cells {
					cellStr := strings.TrimSpace(markdownContentToString(asChildren(cell.Content), options, indent+1))
					cellStr = strings.ReplaceAll(cellStr, "|", "\\|")
					if cell.ColID != nil {
						cellStr += fmt.Sprintf(" <!-- %s -->", *cell.ColID)
					}
					rowParts = append(rowParts, cellStr)
				}
				b.WriteString("| " + strings.Join(rowParts, " | ") + " |\n")
			}
			continue
		case "code":
			code, _ := n.Content.(string)
			if n.Inline {
				s = "`" + code + "`"
			} else {
				s = "```" + n.Language + "\n" + code + "\n```\n"
			}
		case "blockquote":
			raw := strings.TrimSpace(markdownContentToString(asChildren(n.Content), options, indent))
			if raw == "" {
				s = "> \n"
			} else {
				lines := strings.Split(raw, "\n")
				for i, ln := range lines {
					lines[i] = "> " + strings.TrimSpace(ln)
				}
				s = strings.Join(lines, "\n") + "\n"
			}
		case "semanticHtml":
			inner := markdownContentToString(asChildren(n.Content), options, indent)
			switch n.HTMLType {
			case "article":
				s = inner
			case "section":
				s = "---\n\n" + inner + "\n\n---\n"
			default:
				s = fmt.Sprintf("<!-- <%s> -->\n%s\n<!-- </%s> -->\n", n.HTMLType, inner, n.HTMLType)
			}
		default:
			s = markdownContentToString(asChildren(n.Content), options, indent)
		}

		if s == "" {
			continue
		}
		if isBlock(n) {
			if b.Len() > 0 && !strings.HasSuffix(b.String(), "\n") {
				b.WriteString("\n")
			}
			if b.Len() > 0 && !strings.HasSuffix(b.String(), "\n\n") && !strings.HasSuffix(s, "\n") {
				b.WriteString("\n")
			}
		}
		b.WriteString(s)
		if i < len(nodes)-1 && isBlock(n) {
			next := nodes[i+1]
			if isBlock(next) {
				if !strings.HasSuffix(s, "\n\n") {
					if !strings.HasSuffix(s, "\n") {
						b.WriteString("\n\n")
					} else {
						b.WriteString("\n")
					}
				}
			} else if !strings.HasSuffix(s, "\n") {
				b.WriteString("\n")
			}
		}
	}
	return b.String()
}

func isBlock(n SemanticMarkdownAST) bool {
	switch n.Type {
	case "heading", "image", "list", "video", "table", "code", "blockquote", "semanticHtml":
		return true
	}
	return false
}

func asChildren(c interface{}) []SemanticMarkdownAST {
	switch v := c.(type) {
	case nil:
		return nil
	case string:
		return []SemanticMarkdownAST{{Type: "text", Content: v}}
	case []SemanticMarkdownAST:
		return v
	default:
		return nil
	}
}

func MarkdownASTToString(nodes []SemanticMarkdownAST, options ConversionOptions, indent int) string {
	meta := markdownMetaToString(nodes, options)
	content := markdownContentToString(nodes, options, indent)
	if meta == "" && content == "" {
		return ""
	}
	if content == "" {
		return meta
	}
	return strings.TrimRight(meta+content, "\n")
}