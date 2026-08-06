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
}

func NewClient() *Client {
	return NewClientWithCookie(strings.TrimSpace(os.Getenv("HOUSE_COOKIE")))
}

func NewClientWithCookie(cookie string) *Client {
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

	jar, _ := cookiejar.New(nil)
	cookie = strings.TrimSpace(cookie)
	if cookie == "" {
		cookie = strings.TrimSpace(os.Getenv("HOUSE_COOKIE"))
	}
	return &Client{
		HTTP: &http.Client{
			Timeout:   35 * time.Second,
			Transport: transport,
			Jar:       jar,
		},
		Cookie: cookie,
		Base:   BaseURL(),
	}
}

func (c *Client) Get(rawURL string) (string, error) {
	// Without browser cookie, warmup usually just burns another 403 on VPS.
	if c.Cookie != "" {
		_ = c.warmup()
	}
	return c.get(rawURL)
}

func (c *Client) warmup() error {
	if c.Base == "" {
		return nil
	}
	_, err := c.get(c.Base + "/")
	return err
}

func (c *Client) get(rawURL string) (string, error) {
	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return "", err
	}
	c.setBrowserHeaders(req)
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

	switch {
	case resp.StatusCode == http.StatusOK:
		if looksLikeCaptcha(html) {
			return "", fmt.Errorf("%s", blockedHint("капча"))
		}
		return html, nil
	case resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusUnauthorized:
		return "", fmt.Errorf("%s", blockedHint(fmt.Sprintf("http %d", resp.StatusCode)))
	case resp.StatusCode >= 400:
		return "", fmt.Errorf("http %d", resp.StatusCode)
	default:
		return html, nil
	}
}

func (c *Client) setBrowserHeaders(req *http.Request) {
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,*/*;q=0.8")
	req.Header.Set("Accept-Language", "ru-RU,ru;q=0.9,en-US;q=0.8,en;q=0.7")
	req.Header.Set("Cache-Control", "no-cache")
	req.Header.Set("Pragma", "no-cache")
	req.Header.Set("Upgrade-Insecure-Requests", "1")
	req.Header.Set("Sec-Fetch-Dest", "document")
	req.Header.Set("Sec-Fetch-Mode", "navigate")
	req.Header.Set("Sec-Fetch-Site", "none")
	req.Header.Set("Sec-Fetch-User", "?1")
	req.Header.Set("sec-ch-ua", `"Chromium";v="128", "Not;A=Brand";v="24", "Google Chrome";v="128"`)
	req.Header.Set("sec-ch-ua-mobile", "?0")
	req.Header.Set("sec-ch-ua-platform", `"Windows"`)
	if c.Base != "" {
		req.Header.Set("Referer", c.Base+"/")
		req.Header.Set("Sec-Fetch-Site", "same-origin")
	}
}

func blockedHint(reason string) string {
	return reason + `. Сайт режет запросы с этой машины.

Вставьте cookie в поле внизу страницы и отправьте ссылку снова.
Cookie: браузер → F12 → Network → документ страницы → Request Headers → cookie.`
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
