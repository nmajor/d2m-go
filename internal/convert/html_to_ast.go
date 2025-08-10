package convert

import (
	"strconv"
	"strings"

	"golang.org/x/net/html"
)

func HTMLToMarkdownAST(doc *html.Node, options ConversionOptions, indent int) []SemanticMarkdownAST {
	var result []SemanticMarkdownAST
	for c := doc.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.TextNode {
			text := strings.TrimSpace(c.Data)
			if text != "" {
				result = append(result, SemanticMarkdownAST{Type: "text", Content: c.Data})
			}
			continue
		}
		if c.Type != html.ElementNode {
			continue
		}
		tag := strings.ToLower(c.Data)
		switch {
		case strings.HasPrefix(tag, "h") && len(tag) == 2 && tag[1] >= '1' && tag[1] <= '6':
			lvl := int(tag[1] - '0')
			result = append(result, SemanticMarkdownAST{Type: "heading", Level: lvl, Content: HTMLToMarkdownAST(c, options, indent)})
		case tag == "p":
			result = append(result, HTMLToMarkdownAST(c, options, indent)...)
			result = append(result, SemanticMarkdownAST{Type: "text", Content: "\n\n"})
		case tag == "a":
			href := getAttr(c, "href")
			if options.WebsiteDomain != "" && strings.HasPrefix(href, options.WebsiteDomain) {
				href = strings.TrimPrefix(href, options.WebsiteDomain)
			}
			result = append(result, SemanticMarkdownAST{Type: "link", Href: href, Content: HTMLToMarkdownAST(c, options, indent)})
		case tag == "img":
			src := getAttr(c, "src")
			if strings.HasPrefix(src, "data:image") {
				src = "-"
			} else if options.WebsiteDomain != "" && strings.HasPrefix(src, options.WebsiteDomain) {
				src = strings.TrimPrefix(src, options.WebsiteDomain)
			}
			alt := getAttr(c, "alt")
			result = append(result, SemanticMarkdownAST{Type: "image", Src: src, Alt: escapeMD(alt)})
		case tag == "video":
			result = append(result, SemanticMarkdownAST{Type: "video", Src: getAttr(c, "src")})
		case tag == "ul" || tag == "ol":
			ordered := tag == "ol"
			var items []ListItem
			for li := c.FirstChild; li != nil; li = li.NextSibling {
				if li.Type == html.ElementNode && strings.ToLower(li.Data) == "li" {
					items = append(items, ListItem{Type: "listItem", Content: HTMLToMarkdownAST(li, options, indent+1)})
				}
			}
			result = append(result, SemanticMarkdownAST{Type: "list", Ordered: ordered, Items: items})
		case tag == "br":
			result = append(result, SemanticMarkdownAST{Type: "text", Content: "\n"})
		case tag == "table":
			var colIDs []string
			if options.EnableTableColumnTracks {
				firstRow := findFirst(c, "tr")
				if firstRow != nil {
					idx := 0
					for cell := firstRow.FirstChild; cell != nil; cell = cell.NextSibling {
						if cell.Type == html.ElementNode && (strings.ToLower(cell.Data) == "th" || strings.ToLower(cell.Data) == "td") {
							colIDs = append(colIDs, "col-"+strconv.Itoa(idx))
							idx++
						}
					}
				}
			}
			var rows []TableRow
			for tr := c.FirstChild; tr != nil; tr = tr.NextSibling {
				if tr.Type != html.ElementNode || strings.ToLower(tr.Data) != "tr" {
					continue
				}
				var cells []TableCell
				colIndex := 0
				for td := tr.FirstChild; td != nil; td = td.NextSibling {
					if td.Type == html.ElementNode && (strings.ToLower(td.Data) == "td" || strings.ToLower(td.Data) == "th") {
						var colID *string
						if options.EnableTableColumnTracks && colIndex < len(colIDs) {
							cid := colIDs[colIndex]
							colID = &cid
						}
						cells = append(cells, TableCell{Type: "tableCell", Content: HTMLToMarkdownAST(td, options, indent+1), ColID: colID})
						colIndex++
					}
				}
				rows = append(rows, TableRow{Type: "tableRow", Cells: cells})
			}
			result = append(result, SemanticMarkdownAST{Type: "table", Rows: rows, ColIDs: colIDs})
		case tag == "head":
			continue
		case tag == "noscript" || tag == "script" || tag == "style" || tag == "html":
			continue
		case tag == "strong" || tag == "b":
			result = append(result, SemanticMarkdownAST{Type: "bold", Content: HTMLToMarkdownAST(c, options, indent+1)})
		case tag == "em" || tag == "i":
			result = append(result, SemanticMarkdownAST{Type: "italic", Content: HTMLToMarkdownAST(c, options, indent+1)})
		case tag == "s" || tag == "strike":
			result = append(result, SemanticMarkdownAST{Type: "strikethrough", Content: HTMLToMarkdownAST(c, options, indent+1)})
		case tag == "blockquote":
			result = append(result, SemanticMarkdownAST{Type: "blockquote", Content: HTMLToMarkdownAST(c, options, indent)})
		case tag == "article" || tag == "aside" || tag == "details" || tag == "figcaption" || tag == "figure" || tag == "footer" || tag == "header" || tag == "main" || tag == "mark" || tag == "nav" || tag == "section" || tag == "summary" || tag == "time":
			result = append(result, SemanticMarkdownAST{Type: "semanticHtml", HTMLType: tag, Content: HTMLToMarkdownAST(c, options, indent)})
		default:
			result = append(result, HTMLToMarkdownAST(c, options, indent+1)...)
		}
	}
	return result
}

func findFirst(n *html.Node, tag string) *html.Node {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode && strings.EqualFold(c.Data, tag) {
			return c
		}
		if f := findFirst(c, tag); f != nil {
			return f
		}
	}
	return nil
}

func getAttr(n *html.Node, k string) string {
	for _, a := range n.Attr {
		if strings.EqualFold(a.Key, k) {
			return a.Val
		}
	}
	return ""
}

func escapeMD(s string) string {
	if strings.TrimSpace(s) == "" {
		return s
	}
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "`", "\\`")
	s = strings.ReplaceAll(s, "*", "\\*")
	s = strings.ReplaceAll(s, "_", "\\_")
	s = strings.ReplaceAll(s, "{", "\\{")
	s = strings.ReplaceAll(s, "}", "\\}")
	s = strings.ReplaceAll(s, "[", "\\[")
	s = strings.ReplaceAll(s, "]", "\\]")
	s = strings.ReplaceAll(s, "#", "\\#")
	s = strings.ReplaceAll(s, "+", "\\+")
	s = strings.ReplaceAll(s, "!", "\\!")
	s = strings.ReplaceAll(s, "|", "\\|")
	return s
}