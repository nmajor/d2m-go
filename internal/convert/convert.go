package convert

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"

	"golang.org/x/net/html"
)

func ConvertHTMLToMarkdown(htmlStr string, headStr string, options ConversionOptions) (string, error) {
	if strings.TrimSpace(htmlStr) == "" {
		return "", errors.New("empty html input")
	}
	doc, err := html.Parse(strings.NewReader(htmlStr))
	if err != nil {
		return "", err
	}

	var root *html.Node
	if options.ExtractMainContent {
		root = findMainElement(doc)
		if root == nil {
			root = findBodyOrDoc(doc)
		}
	} else {
		root = findBodyOrDoc(doc)
	}

	var nodes []SemanticMarkdownAST
	if options.IncludeMetaData != "" {
		var meta *MetaContent
		if strings.TrimSpace(headStr) != "" {
			meta = extractMeta(headStr, options)
		} else {
			meta = extractMetaFromDocRoot(doc, options)
		}
		if meta != nil {
			nodes = append(nodes, SemanticMarkdownAST{Type: "meta", Meta: meta})
		}
	}

	nodes = append(nodes, HTMLToMarkdownAST(root, options, 0)...)

	if options.RefifyUrls {
		RefifyURLs(nodes, nil)
	}

	return MarkdownASTToString(nodes, options, 0), nil
}

func findBodyOrDoc(doc *html.Node) *html.Node {
	if b := query(doc, "body"); b != nil {
		return b
	}
	return doc
}

func findMainElement(doc *html.Node) *html.Node {
	if m := query(doc, "main"); m != nil {
		return m
	}
	var found *html.Node
	var dfs func(*html.Node)
	dfs = func(n *html.Node) {
		if found != nil {
			return
		}
		if n.Type == html.ElementNode {
			for _, a := range n.Attr {
				if strings.EqualFold(a.Key, "role") && strings.Contains(strings.ToLower(a.Val), "main") {
					found = n
					return
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			dfs(c)
		}
	}
	dfs(doc)
	if found != nil {
		return found
	}
	best := doc
	bestScore := 0
	var score func(*html.Node) int
	score = func(n *html.Node) int {
		pCount := 0
		textLen := 0
		var walk func(*html.Node)
		walk = func(x *html.Node) {
			if x.Type == html.ElementNode && strings.EqualFold(x.Data, "p") {
				pCount++
			}
			if x.Type == html.TextNode {
				textLen += len(strings.TrimSpace(x.Data))
			}
			for c := x.FirstChild; c != nil; c = c.NextSibling {
				walk(c)
			}
		}
		walk(n)
		sc := min(pCount, 5) + min(textLen/200, 5)
		return sc
	}
	var traverse func(*html.Node)
	traverse = func(n *html.Node) {
		s := score(n)
		if s > bestScore {
			bestScore, best = s, n
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			traverse(c)
		}
	}
	traverse(doc)
	return best
}

func extractMeta(headStr string, options ConversionOptions) *MetaContent {
	if strings.TrimSpace(headStr) == "" {
		return &MetaContent{Standard: map[string]string{}}
	}
	headDoc, err := html.Parse(strings.NewReader("<html>" + headStr + "</html>"))
	if err != nil {
		return nil
	}
	head := query(headDoc, "head")
	if head == nil {
		return nil
	}
	return extractMetaFromHeadNode(head, options)
}

func extractMetaFromDocRoot(doc *html.Node, options ConversionOptions) *MetaContent {
	head := query(doc, "head")
	if head == nil {
		return &MetaContent{Standard: map[string]string{}}
	}
	return extractMetaFromHeadNode(head, options)
}

func extractMetaFromHeadNode(head *html.Node, options ConversionOptions) *MetaContent {
	meta := &MetaContent{Standard: map[string]string{}, OpenGraph: map[string]string{}, Twitter: map[string]string{}}
	if t := query(head, "title"); t != nil && t.FirstChild != nil {
		meta.Standard["title"] = escapeMD(strings.TrimSpace(t.FirstChild.Data))
	}
	for n := head.FirstChild; n != nil; n = n.NextSibling {
		if n.Type == html.ElementNode && strings.EqualFold(n.Data, "meta") {
			name := attr(n, "name")
			property := attr(n, "property")
			content := attr(n, "content")
			if property != "" && strings.HasPrefix(property, "og:") && content != "" {
				if options.IncludeMetaData == "extended" {
					meta.OpenGraph[strings.TrimPrefix(property, "og:")] = content
				}
			} else if name != "" && strings.HasPrefix(name, "twitter:") && content != "" {
				if options.IncludeMetaData == "extended" {
					meta.Twitter[strings.TrimPrefix(name, "twitter:")] = content
				}
			} else if name != "" && content != "" {
				switch strings.ToLower(name) {
				case "viewport", "referrer", "content-security-policy":
					// skip non-semantic
				default:
					meta.Standard[name] = content
				}
			}
		}
	}
	if options.IncludeMetaData == "extended" {
		var jsonlds []map[string]any
		for n := head.FirstChild; n != nil; n = n.NextSibling {
			if n.Type == html.ElementNode && strings.EqualFold(n.Data, "script") && strings.EqualFold(attr(n, "type"), "application/ld+json") {
				buf := textContent(n)
				if strings.TrimSpace(buf) == "" {
					continue
				}
				var obj map[string]any
				if err := json.Unmarshal([]byte(buf), &obj); err == nil {
					jsonlds = append(jsonlds, obj)
				}
			}
		}
		if len(jsonlds) > 0 {
			meta.JSONLD = jsonlds
		}
	}
	return meta
}

func textContent(n *html.Node) string {
	var b bytes.Buffer
	var walk func(*html.Node)
	walk = func(x *html.Node) {
		if x.Type == html.TextNode {
			b.WriteString(x.Data)
		}
		for c := x.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return b.String()
}

func query(root *html.Node, tag string) *html.Node {
	var found *html.Node
	var dfs func(*html.Node)
	dfs = func(n *html.Node) {
		if found != nil {
			return
		}
		if n.Type == html.ElementNode && strings.EqualFold(n.Data, tag) {
			found = n
			return
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			dfs(c)
		}
	}
	dfs(root)
	return found
}

func attr(n *html.Node, k string) string {
	for _, a := range n.Attr {
		if strings.EqualFold(a.Key, k) {
			return a.Val
		}
	}
	return ""
}

func min(a, b int) int { if a < b { return a }; return b }