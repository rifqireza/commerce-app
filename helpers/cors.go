package helpers

import (
	"commerce/config"
	"strings"
)

func GetCorsOrigin() []string {
	originEnv := config.GetEnv("CORS_ORIGIN", "")
	rawOrigins := strings.Split(originEnv, ",")
	uniqueOrigins := make(map[string]bool)

	var cleanOrigins []string
	for _, rawOrigin := range rawOrigins {
		trimmed := strings.TrimSpace(rawOrigin)
		trimmed = strings.Trim(trimmed, "\"'")
		trimmed = strings.TrimRight(trimmed, "/")

		if trimmed == "" {
			continue
		}

		if !uniqueOrigins[trimmed] {
			uniqueOrigins[trimmed] = true
			cleanOrigins = append(cleanOrigins, trimmed)
		}
	}

	return cleanOrigins
}
