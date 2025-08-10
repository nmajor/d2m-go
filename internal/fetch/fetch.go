//go:build chromedp

package fetch

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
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

	allocCtx, cancelAlloc := chromedp.NewExecAllocator(ctx,
		chromedp.NoFirstRun,
		chromedp.NoDefaultBrowserCheck,
		chromedp.Headless,
		chromedp.DisableGPU,
		chromedp.Flag("hide-scrollbars", true),
		chromedp.Flag("mute-audio", true),
	)
	defer cancelAlloc()

	ctxTimeout, cancel := context.WithTimeout(allocCtx, 40*time.Second)
	defer cancel()

	chromeCtx, cancelCtx := chromedp.NewContext(ctxTimeout)
	defer cancelCtx()

	var bodyOuter, headOuter string

	tasks := []chromedp.Action{
		chromedp.Navigate(url),
	}
	if wait == WaitNetworkIdle {
		tasks = append(tasks, chromedp.Sleep(2*time.Second))
	} else {
		tasks = append(tasks, chromedp.WaitReady("body", chromedp.ByQuery))
	}
	tasks = append(tasks,
		chromedp.OuterHTML("html", &bodyOuter, chromedp.ByQuery),
		chromedp.OuterHTML("head", &headOuter, chromedp.ByQuery),
	)

	if err := chromedp.Run(chromeCtx, tasks...); err != nil {
		return nil, err
	}

	return &PageContent{HTML: bodyOuter, HeadHTML: headOuter}, nil
}