//go:build !chromedp

package fetch

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"strings"
	"time"
)

type WaitStrategy string

const (
	WaitLoad        WaitStrategy = "load"
	WaitNetworkIdle WaitStrategy = "networkidle"
)

type PageContent struct {
	HTML     string
	HeadHTML string
}

func FetchRenderedHTML(ctx context.Context, url string, wait WaitStrategy) (*PageContent, error) {
	if strings.TrimSpace(url) == "" {
		return nil, errors.New("url is empty")
	}

	bin := chromeBinaryPath()
	if bin == "" {
		return nil, errors.New("no Chrome/Chromium binary found; set CHROME_PATH or install Chrome")
	}

	args := []string{
		"--headless=new",
		"--disable-gpu",
		"--no-sandbox",
		"--disable-dev-shm-usage",
		"--hide-scrollbars",
		"--mute-audio",
		"--dump-dom",
		url,
	}
	// For networkidle we still rely on dump-dom (blocks until load). Keep simple.

	cctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()

	cmd := exec.CommandContext(cctx, bin, args...)
	var out bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return nil, errors.New(msg)
	}
	return &PageContent{HTML: out.String(), HeadHTML: ""}, nil
}

func chromeBinaryPath() string {
	if p := strings.TrimSpace(os.Getenv("CHROME_PATH")); p != "" {
		return p
	}
	candidates := []string{
		"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
		"/Applications/Chromium.app/Contents/MacOS/Chromium",
		"google-chrome",
		"chromium",
		"chromium-browser",
		"/usr/bin/google-chrome",
		"/usr/bin/chromium",
		"/usr/local/bin/google-chrome",
		"/usr/local/bin/chromium",
	}
	for _, c := range candidates {
		if _, err := exec.LookPath(c); err == nil {
			return c
		}
	}
	return ""
}