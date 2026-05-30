package http

import (
	"net/url"
	"strings"
)

// normalizeOrigins - обрезает пробелы и фильтрует пустые источники.
func normalizeOrigins(origins []string) []string {
	if len(origins) == 0 {
		return nil
	}
	result := make([]string, 0, len(origins))
	for _, origin := range origins {
		trimmed := strings.TrimSpace(origin)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

// originAllowed - проверяет разрешение источника для CORS.
func originAllowed(origin, host string, allowed []string, allowAll bool) bool {
	if allowAll {
		return true
	}
	parsed, err := url.Parse(origin)
	if err != nil {
		return false
	}
	if len(allowed) == 0 {
		return parsed.Host == host
	}
	for _, allowedOrigin := range allowed {
		if origin == allowedOrigin {
			return true
		}
	}
	return false
}
