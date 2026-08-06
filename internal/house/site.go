package house

import (
	"os"
	"strings"
)

func BaseURL() string {
	if v := strings.TrimSpace(os.Getenv("HOUSE_BASE_URL")); v != "" {
		return strings.TrimRight(v, "/")
	}
	return "https://www.cian.ru"
}
