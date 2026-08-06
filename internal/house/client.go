package house

import (
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const userAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/128.0.0.0 Safari/537.36"

type Client struct {
	HTTP   *http.Client
	Cookie string
}

func NewClient() *Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	if proxy := strings.TrimSpace(os.Getenv("HOUSE_PROXY")); proxy != "" {
		if u, err := url.Parse(proxy); err == nil {
			transport.Proxy = http.ProxyURL(u)
		}
	}
	if strings.TrimSpace(os.Getenv("HOUSE_INSECURE_TLS")) == "1" {
		if transport.TLSClientConfig == nil {
			transport.TLSClientConfig = &tls.Config{}
		}
		transport.TLSClientConfig.InsecureSkipVerify = true
	}
	return &Client{
		HTTP: &http.Client{
			Timeout:   35 * time.Second,
			Transport: transport,
		},
		Cookie: strings.TrimSpace(os.Getenv("HOUSE_COOKIE")),
	}
}

func (c *Client) Get(rawURL string) (string, error) {
	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "ru-RU,ru;q=0.9,en;q=0.8")
	if c.Cookie != "" {
		req.Header.Set("Cookie", c.Cookie)
	}

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return "", err
	}
	html := string(body)
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("http %d", resp.StatusCode)
	}
	if looksLikeCaptcha(html) {
		return "", fmt.Errorf("сайт вернул капчу: откройте сайт объявлений в браузере, скопируйте Cookie в HOUSE_COOKIE и перезапустите")
	}
	return html, nil
}

func looksLikeCaptcha(html string) bool {
	hasOffer := strings.Contains(html, `"bargainTerms"`) || strings.Contains(html, `"priceRur"`)
	if hasOffer {
		return false
	}
	low := strings.ToLower(html)
	return strings.Contains(low, "are you not a robot") ||
		strings.Contains(low, "captcha") ||
		strings.Contains(low, "не робот")
}
