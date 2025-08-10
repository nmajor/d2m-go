package convert

type SemanticMarkdownAST struct {
	Type     string                  `json:"type"`
	Level    int                     `json:"level,omitempty"`
	Content  interface{}             `json:"content,omitempty"`
	Href     string                  `json:"href,omitempty"`
	Src      string                  `json:"src,omitempty"`
	Alt      string                  `json:"alt,omitempty"`
	Ordered  bool                    `json:"ordered,omitempty"`
	Items    []ListItem              `json:"items,omitempty"`
	Rows     []TableRow              `json:"rows,omitempty"`
	ColIDs   []string                `json:"colIds,omitempty"`
	Language string                  `json:"language,omitempty"`
	Inline   bool                    `json:"inline,omitempty"`
	HTMLType string                  `json:"htmlType,omitempty"`
	Meta     *MetaContent            `json:"meta,omitempty"`
}

type ListItem struct {
	Type    string                `json:"type"`
	Content []SemanticMarkdownAST `json:"content"`
}

type TableCell struct {
	Type    string      `json:"type"`
	Content interface{} `json:"content"`
	ColID   *string     `json:"colId,omitempty"`
	Colspan int         `json:"colspan,omitempty"`
	Rowspan int         `json:"rowspan,omitempty"`
}

type TableRow struct {
	Type  string      `json:"type"`
	Cells []TableCell `json:"cells"`
}

type MetaContent struct {
	Standard  map[string]string `json:"standard,omitempty"`
	OpenGraph map[string]string `json:"openGraph,omitempty"`
	Twitter   map[string]string `json:"twitter,omitempty"`
	JSONLD    []map[string]any  `json:"jsonLd,omitempty"`
}

type ConversionOptions struct {
	WebsiteDomain           string
	ExtractMainContent      bool
	RefifyUrls              bool
	Debug                   bool
	EnableTableColumnTracks bool
	IncludeMetaData         string // "", "basic", "extended"
}