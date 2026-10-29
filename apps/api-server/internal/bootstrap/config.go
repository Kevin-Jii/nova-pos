// Package bootstrap initializes configuration before framework components are created.
package bootstrap

import (
	"os"
	"strings"
)

func envDefault(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}
