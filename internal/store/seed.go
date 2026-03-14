package store

import (
	"context"
	"errors"
	"fmt"
	"time"
)

func (s *SQLiteStore) SeedSampleData(ctx context.Context) (int, error) {
	type sample struct {
		Code        string
		OriginalURL string
		Clicks      []seedClick
	}

	now := time.Now().UTC()
	samples := []sample{
		{
			Code:        "welcome",
			OriginalURL: "https://go.dev/",
			Clicks: []seedClick{
				{Referer: "https://news.ycombinator.com/", UserAgent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64)", ClickedAt: now.Add(-4 * time.Hour)},
				{Referer: "https://google.com/", UserAgent: "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)", ClickedAt: now.Add(-2 * time.Hour)},
			},
		},
		{
			Code:        "golang",
			OriginalURL: "https://pkg.go.dev/net/http",
			Clicks: []seedClick{
				{Referer: "https://go.dev/doc/", UserAgent: "curl/8.6.0", ClickedAt: now.Add(-90 * time.Minute)},
			},
		},
		{
			Code:        "sqlite",
			OriginalURL: "https://www.sqlite.org/docs.html",
			Clicks: []seedClick{
				{Referer: "https://example.com/blog/sqlite", UserAgent: "Mozilla/5.0 (X11; Linux x86_64)", ClickedAt: now.Add(-30 * time.Minute)},
			},
		},
	}

	created := 0
	for _, sample := range samples {
		link, err := s.GetLinkByCode(ctx, sample.Code)
		if err == nil {
			continue
		}
		if !errors.Is(err, ErrNotFound) {
			return created, fmt.Errorf("seed lookup %s: %w", sample.Code, err)
		}

		link, err = s.CreateLink(ctx, sample.Code, sample.OriginalURL)
		if err != nil {
			if errors.Is(err, ErrCodeConflict) {
				continue
			}
			return created, fmt.Errorf("seed create %s: %w", sample.Code, err)
		}

		for _, click := range sample.Clicks {
			if err := s.insertClick(ctx, link.ID, click.Referer, click.UserAgent, click.ClickedAt); err != nil {
				return created, fmt.Errorf("seed click %s: %w", sample.Code, err)
			}
		}

		created++
	}

	return created, nil
}

type seedClick struct {
	Referer   string
	UserAgent string
	ClickedAt time.Time
}
