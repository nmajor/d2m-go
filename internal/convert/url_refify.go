package convert

import (
	"strconv"
	"strings"
)

func RefifyURLs(nodes []SemanticMarkdownAST, prefixes map[string]string) map[string]string {
	if prefixes == nil {
		prefixes = map[string]string{}
	}
	for i := range nodes {
		refifyNode(&nodes[i], prefixes)
	}
	return prefixes
}

func refifyNode(n *SemanticMarkdownAST, prefixes map[string]string) {
	switch n.Type {
	case "link":
		n.Href = processURL(n.Href, prefixes)
		children := asChildren(n.Content)
		for i := range children {
			refifyNode(&children[i], prefixes)
		}
	case "image", "video":
		n.Src = processURL(n.Src, prefixes)
	case "list":
		for i := range n.Items {
			for j := range n.Items[i].Content {
				refifyNode(&n.Items[i].Content[j], prefixes)
			}
		}
	case "table":
		for ri := range n.Rows {
			for ci := range n.Rows[ri].Cells {
				child := asChildren(n.Rows[ri].Cells[ci].Content)
				for k := range child {
					refifyNode(&child[k], prefixes)
				}
			}
		}
	case "blockquote", "semanticHtml":
		children := asChildren(n.Content)
		for i := range children {
			refifyNode(&children[i], prefixes)
		}
	}
}

var mediaSuffixes = map[string]struct{}{
	"jpeg": {}, "jpg": {}, "png": {}, "gif": {}, "bmp": {}, "tiff": {}, "tif": {}, "svg": {},
	"webp": {}, "ico": {}, "avi": {}, "mov": {}, "mp4": {}, "mkv": {}, "flv": {}, "wmv": {}, "webm": {}, "mpeg": {},
	"mpg": {}, "mp3": {}, "wav": {}, "aac": {}, "ogg": {}, "flac": {}, "m4a": {}, "pdf": {}, "doc": {}, "docx": {},
	"ppt": {}, "pptx": {}, "xls": {}, "xlsx": {}, "txt": {}, "css": {}, "js": {}, "xml": {}, "json": {},
	"html": {}, "htm": {},
}

func addRefPrefix(prefix string, prefixes map[string]string) string {
	if _, ok := prefixes[prefix]; !ok {
		prefixes[prefix] = "ref" + strconv.Itoa(len(prefixes))
	}
	return prefixes[prefix]
}

func processURL(url string, prefixes map[string]string) string {
	if !strings.HasPrefix(url, "http") {
		return url
	}
	dotIdx := strings.LastIndex(url, ".")
	if dotIdx > 0 && dotIdx < len(url)-1 {
		suf := strings.ToLower(url[dotIdx+1:])
		if _, ok := mediaSuffixes[suf]; ok {
			parts := strings.Split(url, "/")
			prefix := strings.Join(parts[:len(parts)-1], "/")
			ref := addRefPrefix(prefix, prefixes)
			return ref + "://" + parts[len(parts)-1]
		}
	}
	if len(strings.Split(url, "/")) > 4 {
		return addRefPrefix(url, prefixes)
	}
	return url
}