package service

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

var aliasPattern = regexp.MustCompile(`^[a-z0-9_-]{4,32}$`)

var reservedCodes = map[string]struct{}{
	"api":    {},
	"links":  {},
	"r":      {},
	"static": {},
}

func NormalizeURL(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", fmt.Errorf("긴 URL을 입력해 주세요")
	}

	parsed, err := url.Parse(trimmed)
	if err != nil {
		return "", fmt.Errorf("유효한 URL 형식이 아닙니다")
	}

	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return "", fmt.Errorf("유효한 http 또는 https URL만 허용됩니다")
	}
	if parsed.Host == "" {
		return "", fmt.Errorf("호스트가 포함된 완전한 URL을 입력해 주세요")
	}

	parsed.Scheme = scheme
	parsed.Host = strings.ToLower(parsed.Host)

	return parsed.String(), nil
}

func NormalizeCode(code string) string {
	return strings.ToLower(strings.TrimSpace(code))
}

func ValidateAlias(alias string) error {
	normalized := NormalizeCode(alias)
	if normalized == "" {
		return fmt.Errorf("커스텀 별칭을 입력해 주세요")
	}
	if _, reserved := reservedCodes[normalized]; reserved {
		return fmt.Errorf("해당 별칭은 예약어라서 사용할 수 없습니다")
	}
	if !aliasPattern.MatchString(normalized) {
		return fmt.Errorf("별칭은 4-32자의 소문자, 숫자, -, _ 만 사용할 수 있습니다")
	}
	return nil
}
