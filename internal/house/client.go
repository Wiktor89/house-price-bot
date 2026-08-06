package house

import (
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"strings"
	"time"
)

const userAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/128.0.0.0 Safari/537.36"

type Client struct {
	HTTP   *http.Client
	Cookie string
	Base   string
	Log    *FetchLog
}

func NewClient() *Client {
	return NewClientWithCookie(strings.TrimSpace(os.Getenv("HOUSE_COOKIE")))
}

func NewClientWithCookie(cookie string) *Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.ForceAttemptHTTP2 = false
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

	jar, _ := cookiejar.New(nil)
	cookie = NormalizeCookie(cookie)
	if cookie == "" {
		cookie = NormalizeCookie(os.Getenv("HOUSE_COOKIE"))
	}
	base := BaseURL()
	applyCookies(jar, base, cookie)
	return &Client{
		HTTP: &http.Client{
			Timeout:   45 * time.Second,
			Transport: transport,
			Jar:       jar,
		},
		Cookie: cookie,
		Base:   base,
		Log:    NewFetchLog(),
	}
}

func (c *Client) CookieLen() int {
	return len(c.Cookie)
}

func (c *Client) logAdd(format string, args ...any) {
	c.Log.Add(format, args...)
}

func (c *Client) Get(rawURL string) (string, error) {
	html, _, err := c.getWithMeta(rawURL, rawURL)
	return html, err
}

func (c *Client) getWithMeta(rawURL, referer string) (string, string, error) {
	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return "", "", err
	}
	c.setBrowserHeaders(req, referer)
	if c.Cookie != "" {
		req.Header.Set("Cookie", c.Cookie)
	}

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return "", "", formatNetworkErr(err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return "", "", err
	}
	html := string(body)
	meta := fmt.Sprintf("HTTP %d", resp.StatusCode)

	switch {
	case resp.StatusCode == http.StatusOK:
		if looksLikeCaptcha(html) {
			return "", meta, fmt.Errorf("%s", blockedHint("капча", c.CookieLen()))
		}
		return html, meta, nil
	case resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusUnauthorized:
		return "", meta, fmt.Errorf("%s", blockedHint(fmt.Sprintf("http %d", resp.StatusCode), c.CookieLen()))
	case resp.StatusCode >= 400:
		return "", meta, fmt.Errorf("http %d", resp.StatusCode)
	default:
		return html, meta, nil
	}
}

func formatNetworkErr(err error) error {
	msg := err.Error()
	if strings.Contains(msg, "INTERNAL_ERROR") || strings.Contains(msg, "stream error") {
		return fmt.Errorf("сбой HTTP/2 со стороны сайта (%s). Перезапустите ./run.sh — в новой версии HTTP/2 отключён", msg)
	}
	return err
}

func (c *Client) setBrowserHeaders(req *http.Request, referer string) {
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,*/*;q=0.8")
	req.Header.Set("Accept-Language", "ru-RU,ru;q=0.9,en-US;q=0.8,en;q=0.7")
	req.Header.Set("Cache-Control", "no-cache")
	req.Header.Set("Pragma", "no-cache")
	req.Header.Set("Upgrade-Insecure-Requests", "1")
	req.Header.Set("Sec-Fetch-Dest", "document")
	req.Header.Set("Sec-Fetch-Mode", "navigate")
	req.Header.Set("Sec-Fetch-User", "?1")
	req.Header.Set("sec-ch-ua", `"Chromium";v="128", "Not;A=Brand";v="24", "Google Chrome";v="128"`)
	req.Header.Set("sec-ch-ua-mobile", "?0")
	req.Header.Set("sec-ch-ua-platform", `"Windows"`)
	if referer != "" {
		req.Header.Set("Referer", referer)
		req.Header.Set("Sec-Fetch-Site", "same-origin")
	} else if c.Base != "" {
		req.Header.Set("Referer", c.Base+"/")
	}
}

func blockedHint(reason string, cookieLen int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s. Сайт режет запросы с IP виртуалки", reason)
	if cookieLen > 0 {
		fmt.Fprintf(&b, " (cookie: %d символов)", cookieLen)
	} else {
		b.WriteString(" (cookie не передан)")
	}
	b.WriteString(`.

Cookie копируйте из запроса «document» (sale/flat/...), не из frontend-metrics.
Если 403 остаётся — HOUSE_PROXY или запуск на домашнем ПК.`)
	return b.String()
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
