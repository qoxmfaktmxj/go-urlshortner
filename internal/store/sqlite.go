package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	_ "modernc.org/sqlite"

	"shortlink/internal/model"
)

var (
	ErrNotFound     = errors.New("not found")
	ErrCodeConflict = errors.New("code already exists")
)

type SQLiteStore struct {
	db *sql.DB
}

func Open(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}

	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(0)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if _, err := db.ExecContext(ctx, `PRAGMA foreign_keys = ON;`); err != nil {
		db.Close()
		return nil, fmt.Errorf("enable foreign keys: %w", err)
	}

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}

	return db, nil
}

func NewSQLiteStore(db *sql.DB) *SQLiteStore {
	return &SQLiteStore{db: db}
}

func (s *SQLiteStore) CreateLink(ctx context.Context, code, originalURL string) (model.Link, error) {
	createdAt := time.Now().UTC()
	result, err := s.db.ExecContext(
		ctx,
		`INSERT INTO links (code, original_url, created_at) VALUES (?, ?, ?)`,
		code,
		originalURL,
		createdAt.Format(time.RFC3339Nano),
	)
	if err != nil {
		return model.Link{}, wrapStoreError("create link", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return model.Link{}, fmt.Errorf("create link: read last insert id: %w", err)
	}

	return model.Link{
		ID:          id,
		Code:        code,
		OriginalURL: originalURL,
		CreatedAt:   createdAt,
	}, nil
}

func (s *SQLiteStore) GetLinkByCode(ctx context.Context, code string) (model.Link, error) {
	row := s.db.QueryRowContext(
		ctx,
		`SELECT id, code, original_url, created_at FROM links WHERE code = ?`,
		code,
	)

	var (
		link       model.Link
		createdRaw string
	)

	if err := row.Scan(&link.ID, &link.Code, &link.OriginalURL, &createdRaw); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Link{}, ErrNotFound
		}
		return model.Link{}, fmt.Errorf("get link by code: %w", err)
	}

	createdAt, err := parseDBTime(createdRaw)
	if err != nil {
		return model.Link{}, fmt.Errorf("get link by code: parse created_at: %w", err)
	}
	link.CreatedAt = createdAt

	return link, nil
}

func (s *SQLiteStore) ListRecentLinks(ctx context.Context, limit int) ([]model.Link, error) {
	rows, err := s.db.QueryContext(
		ctx,
		`SELECT id, code, original_url, created_at FROM links ORDER BY created_at DESC LIMIT ?`,
		limit,
	)
	if err != nil {
		return nil, fmt.Errorf("list recent links: %w", err)
	}
	defer rows.Close()

	var links []model.Link
	for rows.Next() {
		link, err := scanLink(rows)
		if err != nil {
			return nil, fmt.Errorf("list recent links: %w", err)
		}
		links = append(links, link)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list recent links rows: %w", err)
	}

	return links, nil
}

func (s *SQLiteStore) RecordClick(ctx context.Context, linkID int64, referer, userAgent string) error {
	return s.insertClick(ctx, linkID, referer, userAgent, time.Now().UTC())
}

func (s *SQLiteStore) GetStatsByCode(ctx context.Context, code string, limit int) (model.LinkStats, error) {
	link, err := s.GetLinkByCode(ctx, code)
	if err != nil {
		return model.LinkStats{}, err
	}

	var total int
	if err := s.db.QueryRowContext(
		ctx,
		`SELECT COUNT(*) FROM clicks WHERE link_id = ?`,
		link.ID,
	).Scan(&total); err != nil {
		return model.LinkStats{}, fmt.Errorf("count clicks: %w", err)
	}

	rows, err := s.db.QueryContext(
		ctx,
		`SELECT id, link_id, referer, user_agent, clicked_at
		 FROM clicks
		 WHERE link_id = ?
		 ORDER BY clicked_at DESC
		 LIMIT ?`,
		link.ID,
		limit,
	)
	if err != nil {
		return model.LinkStats{}, fmt.Errorf("list clicks: %w", err)
	}
	defer rows.Close()

	clicks := make([]model.Click, 0, limit)
	for rows.Next() {
		click, err := scanClick(rows)
		if err != nil {
			return model.LinkStats{}, fmt.Errorf("list clicks: %w", err)
		}
		clicks = append(clicks, click)
	}

	if err := rows.Err(); err != nil {
		return model.LinkStats{}, fmt.Errorf("list clicks rows: %w", err)
	}

	return model.LinkStats{
		Link:         link,
		TotalClicks:  total,
		RecentClicks: clicks,
	}, nil
}

func (s *SQLiteStore) CountLinks(ctx context.Context) (int, error) {
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM links`).Scan(&count); err != nil {
		return 0, fmt.Errorf("count links: %w", err)
	}
	return count, nil
}

func (s *SQLiteStore) insertClick(ctx context.Context, linkID int64, referer, userAgent string, clickedAt time.Time) error {
	_, err := s.db.ExecContext(
		ctx,
		`INSERT INTO clicks (link_id, referer, user_agent, clicked_at) VALUES (?, ?, ?, ?)`,
		linkID,
		referer,
		userAgent,
		clickedAt.UTC().Format(time.RFC3339Nano),
	)
	if err != nil {
		return fmt.Errorf("record click: %w", err)
	}
	return nil
}

func scanLink(scanner interface {
	Scan(dest ...any) error
}) (model.Link, error) {
	var (
		link       model.Link
		createdRaw string
	)
	if err := scanner.Scan(&link.ID, &link.Code, &link.OriginalURL, &createdRaw); err != nil {
		return model.Link{}, err
	}
	createdAt, err := parseDBTime(createdRaw)
	if err != nil {
		return model.Link{}, err
	}
	link.CreatedAt = createdAt
	return link, nil
}

func scanClick(scanner interface {
	Scan(dest ...any) error
}) (model.Click, error) {
	var (
		click      model.Click
		clickedRaw string
	)
	if err := scanner.Scan(&click.ID, &click.LinkID, &click.Referer, &click.UserAgent, &clickedRaw); err != nil {
		return model.Click{}, err
	}
	clickedAt, err := parseDBTime(clickedRaw)
	if err != nil {
		return model.Click{}, err
	}
	click.ClickedAt = clickedAt
	return click, nil
}

func parseDBTime(raw string) (time.Time, error) {
	layouts := []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02 15:04:05",
		"2006-01-02 15:04:05Z07:00",
	}
	for _, layout := range layouts {
		parsed, err := time.Parse(layout, raw)
		if err == nil {
			return parsed, nil
		}
	}
	return time.Time{}, fmt.Errorf("unsupported time format %q", raw)
}

func wrapStoreError(prefix string, err error) error {
	if err == nil {
		return nil
	}

	lowered := strings.ToLower(err.Error())
	if strings.Contains(lowered, "unique constraint failed") {
		return fmt.Errorf("%s: %w", prefix, ErrCodeConflict)
	}
	return fmt.Errorf("%s: %w", prefix, err)
}
