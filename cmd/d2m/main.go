package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"strings"
	"time"

	"semmantic-page-contents/internal/convert"
	"semmantic-page-contents/internal/fetch"
)

func main() {
	var (
		inputHTMLFile        string
		outputMarkdownFile   string
		extractMainContent   bool
		trackTableColumnIDs  bool
		includeMetadata      string
		refifyURLs           bool
		waitUntil            string
		debug                bool
	)

	flag.StringVar(&inputHTMLFile, "input-html-file", "", "Path to an input HTML file. If provided, the URL fetch is skipped.")
	flag.StringVar(&outputMarkdownFile, "output-markdown-file", "", "Path to write the resulting Markdown. Defaults to stdout if not provided.")
	flag.BoolVar(&extractMainContent, "extract-main-content", false, "Attempt to detect and extract the main content of the page before conversion.")
	flag.BoolVar(&trackTableColumnIDs, "track-table-column-ids", false, "Attach synthetic column identifiers to table cells for downstream correlation.")
	flag.StringVar(&includeMetadata, "include-metadata", "", "Include metadata from <head>: one of: basic | extended. Empty disables metadata.")
	flag.BoolVar(&refifyURLs, "refify-urls", false, "Refactor and shorten long/media URLs into reference-like aliases.")
	flag.StringVar(&waitUntil, "wait-until", "load", "Render wait strategy when fetching the URL: load | networkidle.")
	flag.BoolVar(&debug, "debug", false, "Enable debug logging during conversion.")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "\nUsage:\n  d2m [OPTIONS] <url>\n  d2m [OPTIONS] --input-html-file <file>\n\n")
		fmt.Fprintf(os.Stderr, "Description:\n  Fetch a webpage (with JS rendering) or read an HTML file, then output semantic Markdown.\n\n")
		fmt.Fprintf(os.Stderr, "Positional Arguments:\n  url\t\tThe URL to fetch and render (JS-enabled). If --input-html-file is provided, this is optional.\n\n")
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  d2m https://www.nmajor.com > page.md\n")
		fmt.Fprintf(os.Stderr, "  d2m --extract-main-content --include-metadata extended https://example.com\n")
		fmt.Fprintf(os.Stderr, "  d2m --input-html-file ./page.html --output-markdown-file ./out.md\n\n")
	}

	flag.Parse()

	positionalURL := ""
	if flag.NArg() > 0 {
		positionalURL = flag.Arg(0)
	}

	if err := validateOptions(strings.ToLower(includeMetadata)); err != nil {
		log.Fatal(err)
	}

	if positionalURL == "" && inputHTMLFile == "" {
		flag.Usage()
		log.Fatal("missing url positional argument or --input-html-file")
	}

	var htmlStr string
	var headStr string
	var baseDomain string

	if inputHTMLFile != "" {
		data, readErr := ioutil.ReadFile(inputHTMLFile)
		if readErr != nil {
			log.Fatalf("failed to read input file: %v", readErr)
		}
		htmlStr = string(data)
		baseDomain = domainFromURL(positionalURL)
	} else {
		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer cancel()
		page, fetchErr := fetch.FetchRenderedHTML(ctx, positionalURL, fetch.WaitStrategy(waitUntil))
		if fetchErr != nil {
			log.Fatalf("fetch failed: %v", fetchErr)
		}
		htmlStr = page.HTML
		headStr = page.HeadHTML
		baseDomain = domainFromURL(positionalURL)
	}

	options := convert.ConversionOptions{
		WebsiteDomain:           baseDomain,
		ExtractMainContent:      extractMainContent,
		RefifyUrls:              refifyURLs,
		Debug:                   debug,
		EnableTableColumnTracks: trackTableColumnIDs,
		IncludeMetaData:         strings.ToLower(includeMetadata),
	}

	md, convErr := convert.ConvertHTMLToMarkdown(htmlStr, headStr, options)
	if convErr != nil {
		log.Fatalf("conversion failed: %v", convErr)
	}

	if outputMarkdownFile == "" {
		fmt.Print(md)
		return
	}
	if writeErr := os.WriteFile(outputMarkdownFile, []byte(md), 0o644); writeErr != nil {
		log.Fatalf("failed to write output: %v", writeErr)
	}
}

func domainFromURL(u string) string {
	if u == "" {
		return ""
	}
	var scheme string
	if strings.HasPrefix(u, "http://") {
		scheme = "http://"
	} else if strings.HasPrefix(u, "https://") {
		scheme = "https://"
	} else {
		return ""
	}
	rest := strings.TrimPrefix(strings.TrimPrefix(u, "http://"), "https://")
	parts := strings.SplitN(rest, "/", 2)
	if len(parts) == 0 || parts[0] == "" {
		return ""
	}
	return scheme + parts[0]
}

func validateOptions(includeMeta string) error {
	if includeMeta == "" || includeMeta == "basic" || includeMeta == "extended" {
		return nil
	}
	return errors.New("--include-metadata must be one of: '', basic, extended")
}