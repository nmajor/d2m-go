### d2m-go — DOM to Semantic Markdown (Go CLI)

Convert any webpage (with JS rendering) or raw HTML into compact, LLM-friendly semantic Markdown.

This project is inspired by and aims to stay compatible in spirit with the excellent TypeScript project dom-to-semantic-markdown. See Credits below.

---

### Why

- **LLM-ready Markdown**: Strip noise, keep semantics (headings, lists, tables, blockquotes, semantic sections) for better downstream prompting.
- **Works with dynamic sites**: Fetch with headless Chrome so client-side rendered pages produce the final DOM.
- **Metadata-first**: Optional front-matter-like YAML header from the HTML <head> (basic or extended).

---

### Features

- **JS-rendered fetch** via headless Chrome (two modes; see Build). Supports simple wait strategies: `load` (default) or `networkidle`.
- **Main content extraction** heuristic (`--extract-main-content`).
- **URL refification** (`--refify-urls`) to shorten long/media URLs into stable aliases like `ref0://file.png` or `ref3`.
- **Table column tracking** (`--track-table-column-ids`) adds HTML comments like `<!-- col-0 -->` to each cell, enabling column-aware parsing.
- **Metadata front matter** (`--include-metadata basic|extended`):
  - basic: title, description, keywords, and other standard meta.
  - extended: adds Open Graph, Twitter Card, and JSON-LD (as a structured YAML section).
- **Domain-aware normalization**: Links/images from the same domain as the fetched URL are normalized by dropping the origin.

---

### Installation

Prerequisites:

- Go 1.24+
- Chrome or Chromium installed locally

Build quickly using the helper script:

```bash
./build.sh
```

Manual builds:

- Default mode (external Chrome binary, no build tags):

```bash
go build -o d2m ./cmd/d2m
```

- Chromedp mode (controls Chrome via the Chrome DevTools Protocol):

```bash
go build -tags chromedp -o d2m ./cmd/d2m
```

Cross-compile example (Linux amd64):

```bash
GOOS=linux GOARCH=amd64 go build -o d2m-linux ./cmd/d2m
```

Chrome discovery in default mode:

- If `CHROME_PATH` is set, it will be used.
- Otherwise common paths are probed (e.g., `/Applications/Google Chrome.app/...`, `google-chrome`, `chromium`, etc.).

---

### Usage

```text
Usage:
  d2m [OPTIONS] <url>
  d2m [OPTIONS] --input-html-file <file>

Description:
  Fetch a webpage (with JS rendering) or read an HTML file, then output semantic Markdown.

Positional Arguments:
  url		The URL to fetch and render (JS-enabled). If --input-html-file is provided, this is optional.

Options:
  -debug
    	Enable debug logging during conversion.
  -extract-main-content
    	Attempt to detect and extract the main content of the page before conversion.
  -include-metadata string
    	Include metadata from <head>: one of: basic | extended. Empty disables metadata.
  -input-html-file string
    	Path to an input HTML file. If provided, the URL fetch is skipped.
  -output-markdown-file string
    	Path to write the resulting Markdown. Defaults to stdout if not provided.
  -refify-urls
    	Refactor and shorten long/media URLs into reference-like aliases.
  -track-table-column-ids
    	Attach synthetic column identifiers to table cells for downstream correlation.
  -wait-until string
    	Render wait strategy when fetching the URL: load | networkidle. (default "load")

Examples:
  d2m https://www.nmajor.com > page.md
  d2m --extract-main-content --include-metadata extended https://example.com
  d2m --input-html-file ./page.html --output-markdown-file ./out.md
```

Notes on `--wait-until`:

- `load` (default): waits for `body` to be ready and then reads the DOM.
- `networkidle`: favors “settled” pages; implemented as a short idle delay after navigation. YMMV on complex apps; keep it simple.

---

### Output details

- Headings, lists, images, links, blockquotes, code, and tables are serialized into Markdown.
- Semantic HTML wrappers (`header`, `nav`, `aside`, `footer`, etc.) are preserved via HTML comments, enabling targeted post-processing. Sections may be separated by `---`.
- Images with data URLs are replaced by `-` to avoid bloating output.
- Table cells may include `<!-- col-N -->` when `--track-table-column-ids` is enabled.
- When `--refify-urls` is used:
  - Media URLs (png/jpg/gif/mp4/pdf/…): rewritten to `refX://filename.ext` with a stable prefix per directory.
  - Very long non-media URLs: collapsed to `refX`.

Metadata front matter (when enabled) is emitted as YAML at the top. For `extended`, Open Graph, Twitter, and JSON-LD are included in dedicated subsections.

---

### Examples

Convert a dynamic page and include extended metadata:

```bash
d2m --include-metadata extended https://example.com > example.md
```

Only main content from a local HTML file:

```bash
d2m --input-html-file ./page.html --extract-main-content > main.md
```

Shorten media URLs and track table columns:

```bash
d2m --refify-urls --track-table-column-ids https://site.com/article
```

---

### Build modes: how fetching works

- Default build (no tags): invokes your system Chrome/Chromium with `--headless=new --dump-dom` and captures the DOM.
- `-tags chromedp`: uses the Chrome DevTools Protocol via `chromedp` to navigate, wait, and read `<html>` and `<head>`.

In both modes you need a local Chrome/Chromium install. You can point to a specific binary using `CHROME_PATH` in default mode.

---

### Development

- Go version: see `go.mod` (Go 1.24 toolchain).
- Build: `go build -o d2m ./cmd/d2m` or `./build.sh`.
- Module path: internal code lives under `internal/convert` and `internal/fetch`; CLI entrypoint is `cmd/d2m`.

---

### Credits

This project was inspired by the TypeScript project dom-to-semantic-markdown. Their README and design strongly influenced the flag set and output format.

- dom-to-semantic-markdown: https://github.com/romansky/dom-to-semantic-markdown

Differences:

- This is a Go CLI with a minimal dependency surface and a focus on batch/offline workflows.
- Options and output are intentionally similar but not identical; minor differences exist in how tables and metadata are rendered.

---

### License

MIT. See `LICENSE`.
