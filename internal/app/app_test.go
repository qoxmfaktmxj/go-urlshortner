package app

import (
	"context"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"shortlink/internal/config"
	"shortlink/internal/model"
)

func TestHandleCreateLinkAPISuccess(t *testing.T) {
	t.Parallel()

	repo := &fakeRepo{
		createLinkFn: func(_ context.Context, code, originalURL string) (model.Link, error) {
			if code != "demo123" {
				t.Fatalf("unexpected code: %s", code)
			}
			if originalURL != "https://example.com" {
				t.Fatalf("unexpected original URL: %s", originalURL)
			}
			return model.Link{
				ID:          1,
				Code:        code,
				OriginalURL: originalURL,
			}, nil
		},
	}

	application := newTestApp(t, repo)
	request := httptest.NewRequest(http.MethodPost, "/api/links", strings.NewReader(`{"url":"https://example.com","alias":"demo123"}`))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()

	application.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusCreated)
	}
	if !strings.Contains(recorder.Body.String(), `"code":"demo123"`) {
		t.Fatalf("unexpected body: %s", recorder.Body.String())
	}
}

func TestHandleCreateLinkAPIValidationError(t *testing.T) {
	t.Parallel()

	application := newTestApp(t, &fakeRepo{})
	request := httptest.NewRequest(http.MethodPost, "/api/links", strings.NewReader(`{"url":"ftp://example.com/file"}`))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()

	application.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
	if !strings.Contains(recorder.Body.String(), "http 또는 https") {
		t.Fatalf("unexpected body: %s", recorder.Body.String())
	}
}

func newTestApp(t *testing.T, repo LinkRepository) *App {
	t.Helper()

	application, err := New(
		config.Config{BaseURL: "http://localhost:8080"},
		repo,
		log.New(io.Discard, "", 0),
	)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	return application
}

type fakeRepo struct {
	createLinkFn  func(ctx context.Context, code, originalURL string) (model.Link, error)
	getLinkFn     func(ctx context.Context, code string) (model.Link, error)
	listLinksFn   func(ctx context.Context, limit int) ([]model.Link, error)
	getStatsFn    func(ctx context.Context, code string, limit int) (model.LinkStats, error)
	recordClickFn func(ctx context.Context, linkID int64, referer, userAgent string) error
}

func (f *fakeRepo) CreateLink(ctx context.Context, code, originalURL string) (model.Link, error) {
	if f.createLinkFn == nil {
		return model.Link{}, nil
	}
	return f.createLinkFn(ctx, code, originalURL)
}

func (f *fakeRepo) GetLinkByCode(ctx context.Context, code string) (model.Link, error) {
	if f.getLinkFn == nil {
		return model.Link{}, nil
	}
	return f.getLinkFn(ctx, code)
}

func (f *fakeRepo) ListRecentLinks(ctx context.Context, limit int) ([]model.Link, error) {
	if f.listLinksFn == nil {
		return nil, nil
	}
	return f.listLinksFn(ctx, limit)
}

func (f *fakeRepo) GetStatsByCode(ctx context.Context, code string, limit int) (model.LinkStats, error) {
	if f.getStatsFn == nil {
		return model.LinkStats{}, nil
	}
	return f.getStatsFn(ctx, code, limit)
}

func (f *fakeRepo) RecordClick(ctx context.Context, linkID int64, referer, userAgent string) error {
	if f.recordClickFn == nil {
		return nil
	}
	return f.recordClickFn(ctx, linkID, referer, userAgent)
}
