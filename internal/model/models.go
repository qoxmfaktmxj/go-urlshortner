package model

import "time"

type Link struct {
	ID          int64
	Code        string
	OriginalURL string
	CreatedAt   time.Time
}

type Click struct {
	ID        int64
	LinkID    int64
	Referer   string
	UserAgent string
	ClickedAt time.Time
}

type LinkStats struct {
	Link         Link
	TotalClicks  int
	RecentClicks []Click
}
