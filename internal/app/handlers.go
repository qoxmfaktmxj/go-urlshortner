package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"shortlink/internal/model"
	"shortlink/internal/service"
	"shortlink/internal/store"
)

const (
	recentLinksLimit  = 10
	recentClicksLimit = 20
	timeLayout        = "2006-01-02T15:04:05Z07:00"
)

type requestError struct {
	Status  int
	Message string
}

func (e *requestError) Error() string {
	return e.Message
}

type homePageData struct {
	ErrorMessage   string
	SuccessMessage string
	FormURL        string
	FormAlias      string
	RecentLinks    []model.Link
}

type statsPageData struct {
	Stats model.LinkStats
}

type apiCreateLinkRequest struct {
	URL   string `json:"url"`
	Alias string `json:"alias"`
}

type apiLinkResponse struct {
	Code        string `json:"code"`
	OriginalURL string `json:"original_url"`
	ShortURL    string `json:"short_url"`
	CreatedAt   string `json:"created_at"`
}

type apiClickResponse struct {
	ClickedAt string `json:"clicked_at"`
	Referer   string `json:"referer"`
	UserAgent string `json:"user_agent"`
}

type apiStatsResponse struct {
	Code         string             `json:"code"`
	OriginalURL  string             `json:"original_url"`
	ShortURL     string             `json:"short_url"`
	CreatedAt    string             `json:"created_at"`
	TotalClicks  int                `json:"total_clicks"`
	RecentClicks []apiClickResponse `json:"recent_clicks"`
}

func (a *App) handleHome(w http.ResponseWriter, r *http.Request) {
	data, err := a.buildHomePageData(r.Context())
	if err != nil {
		a.respondInternalError(w, err)
		return
	}

	if code := service.NormalizeCode(r.URL.Query().Get("created")); code != "" {
		data.SuccessMessage = fmt.Sprintf("단축 링크가 생성되었습니다: %s", joinURL(strings.TrimRight(a.cfg.BaseURL, "/"), "/r/"+code))
	}

	a.renderHTML(w, http.StatusOK, "home", data)
}

func (a *App) handleCreateLinkHTML(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		a.respondHTMLFormError(w, r.Context(), http.StatusBadRequest, "폼 데이터를 읽을 수 없습니다", "", "")
		return
	}

	link, err := a.createLink(r.Context(), r.FormValue("url"), r.FormValue("alias"))
	if err != nil {
		a.handleCreateLinkHTMLError(w, r.Context(), err, r.FormValue("url"), r.FormValue("alias"))
		return
	}

	http.Redirect(w, r, "/?created="+link.Code, http.StatusSeeOther)
}

func (a *App) handleCreateLinkAPI(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var payload apiCreateLinkRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&payload); err != nil {
		if errors.Is(err, io.EOF) {
			a.respondJSONError(w, http.StatusBadRequest, "요청 본문이 비어 있습니다")
			return
		}
		a.respondJSONError(w, http.StatusBadRequest, "JSON 요청 본문이 올바르지 않습니다")
		return
	}

	link, err := a.createLink(r.Context(), payload.URL, payload.Alias)
	if err != nil {
		a.respondCreateLinkAPIError(w, err)
		return
	}

	a.respondJSON(w, http.StatusCreated, a.linkResponse(link))
}

func (a *App) handleGetLinkAPI(w http.ResponseWriter, r *http.Request, code string) {
	link, err := a.repo.GetLinkByCode(r.Context(), service.NormalizeCode(code))
	if err != nil {
		a.respondLookupError(w, r, err)
		return
	}

	a.respondJSON(w, http.StatusOK, a.linkResponse(link))
}

func (a *App) handleGetStatsAPI(w http.ResponseWriter, r *http.Request, code string) {
	stats, err := a.repo.GetStatsByCode(r.Context(), service.NormalizeCode(code), recentClicksLimit)
	if err != nil {
		a.respondLookupError(w, r, err)
		return
	}

	a.respondJSON(w, http.StatusOK, a.statsResponse(stats))
}

func (a *App) handleStatsHTML(w http.ResponseWriter, r *http.Request, code string) {
	stats, err := a.repo.GetStatsByCode(r.Context(), service.NormalizeCode(code), recentClicksLimit)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			a.respondNotFound(w, r)
			return
		}
		a.respondInternalError(w, err)
		return
	}

	a.renderHTML(w, http.StatusOK, "stats", statsPageData{Stats: stats})
}

func (a *App) handleRedirect(w http.ResponseWriter, r *http.Request, code string) {
	link, err := a.repo.GetLinkByCode(r.Context(), service.NormalizeCode(code))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			a.respondNotFound(w, r)
			return
		}
		a.respondInternalError(w, err)
		return
	}

	if err := a.repo.RecordClick(r.Context(), link.ID, r.Referer(), r.UserAgent()); err != nil {
		a.logger.Printf("record click failed for %s: %v", link.Code, err)
	}

	http.Redirect(w, r, link.OriginalURL, http.StatusFound)
}

func (a *App) createLink(ctx context.Context, rawURL, rawAlias string) (model.Link, error) {
	normalizedURL, err := service.NormalizeURL(rawURL)
	if err != nil {
		return model.Link{}, &requestError{Status: http.StatusBadRequest, Message: err.Error()}
	}

	alias := service.NormalizeCode(rawAlias)
	if alias != "" {
		if err := service.ValidateAlias(alias); err != nil {
			return model.Link{}, &requestError{Status: http.StatusBadRequest, Message: err.Error()}
		}

		link, err := a.repo.CreateLink(ctx, alias, normalizedURL)
		if err != nil {
			if errors.Is(err, store.ErrCodeConflict) {
				return model.Link{}, &requestError{Status: http.StatusConflict, Message: "이미 사용 중인 커스텀 별칭입니다"}
			}
			return model.Link{}, err
		}
		return link, nil
	}

	for attempt := 0; attempt < 5; attempt++ {
		code, err := a.codeFactory.Generate(service.DefaultCodeLength)
		if err != nil {
			return model.Link{}, err
		}

		link, err := a.repo.CreateLink(ctx, code, normalizedURL)
		if err == nil {
			return link, nil
		}
		if errors.Is(err, store.ErrCodeConflict) {
			continue
		}
		return model.Link{}, err
	}

	return model.Link{}, errors.New("고유한 단축 코드를 생성하지 못했습니다")
}

func (a *App) buildHomePageData(ctx context.Context) (homePageData, error) {
	links, err := a.repo.ListRecentLinks(ctx, recentLinksLimit)
	if err != nil {
		return homePageData{}, err
	}

	return homePageData{RecentLinks: links}, nil
}

func (a *App) handleCreateLinkHTMLError(w http.ResponseWriter, ctx context.Context, err error, rawURL, rawAlias string) {
	var reqErr *requestError
	if errors.As(err, &reqErr) {
		a.respondHTMLFormError(w, ctx, reqErr.Status, reqErr.Message, rawURL, rawAlias)
		return
	}
	a.respondInternalError(w, err)
}

func (a *App) respondCreateLinkAPIError(w http.ResponseWriter, err error) {
	var reqErr *requestError
	if errors.As(err, &reqErr) {
		a.respondJSONError(w, reqErr.Status, reqErr.Message)
		return
	}
	a.respondJSONError(w, http.StatusInternalServerError, "서버 오류가 발생했습니다")
}

func (a *App) respondLookupError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, store.ErrNotFound) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			a.respondJSONError(w, http.StatusNotFound, "해당 단축 링크를 찾을 수 없습니다")
			return
		}
		a.respondNotFound(w, r)
		return
	}

	if strings.HasPrefix(r.URL.Path, "/api/") {
		a.respondJSONError(w, http.StatusInternalServerError, "서버 오류가 발생했습니다")
		return
	}
	a.respondInternalError(w, err)
}

func (a *App) respondHTMLFormError(w http.ResponseWriter, ctx context.Context, status int, message, rawURL, rawAlias string) {
	data, err := a.buildHomePageData(ctx)
	if err != nil {
		a.respondInternalError(w, err)
		return
	}
	data.ErrorMessage = message
	data.FormURL = rawURL
	data.FormAlias = rawAlias
	a.renderHTML(w, status, "home", data)
}

func (a *App) respondNotFound(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/") {
		a.respondJSONError(w, http.StatusNotFound, "요청한 경로를 찾을 수 없습니다")
		return
	}
	a.renderHTML(w, http.StatusNotFound, "not_found", map[string]string{"Path": r.URL.Path})
}

func (a *App) respondInternalError(w http.ResponseWriter, err error) {
	a.logger.Printf("internal error: %v", err)
	http.Error(w, "서버 오류가 발생했습니다", http.StatusInternalServerError)
}

func (a *App) renderHTML(w http.ResponseWriter, status int, name string, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := a.templates.ExecuteTemplate(w, name, data); err != nil {
		a.logger.Printf("render template %s failed: %v", name, err)
	}
}

func (a *App) respondJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		a.logger.Printf("encode json failed: %v", err)
	}
}

func (a *App) respondJSONError(w http.ResponseWriter, status int, message string) {
	a.respondJSON(w, status, map[string]string{"error": message})
}

func (a *App) linkResponse(link model.Link) apiLinkResponse {
	return apiLinkResponse{
		Code:        link.Code,
		OriginalURL: link.OriginalURL,
		ShortURL:    joinURL(strings.TrimRight(a.cfg.BaseURL, "/"), "/r/"+link.Code),
		CreatedAt:   link.CreatedAt.UTC().Format(timeLayout),
	}
}

func (a *App) statsResponse(stats model.LinkStats) apiStatsResponse {
	clicks := make([]apiClickResponse, 0, len(stats.RecentClicks))
	for _, click := range stats.RecentClicks {
		clicks = append(clicks, apiClickResponse{
			ClickedAt: click.ClickedAt.UTC().Format(timeLayout),
			Referer:   click.Referer,
			UserAgent: click.UserAgent,
		})
	}

	return apiStatsResponse{
		Code:         stats.Link.Code,
		OriginalURL:  stats.Link.OriginalURL,
		ShortURL:     joinURL(strings.TrimRight(a.cfg.BaseURL, "/"), "/r/"+stats.Link.Code),
		CreatedAt:    stats.Link.CreatedAt.UTC().Format(timeLayout),
		TotalClicks:  stats.TotalClicks,
		RecentClicks: clicks,
	}
}
