package house

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

func (c *Client) FetchOffer(id string) (*Offer, string, error) {
	url := OfferURL(id)
	c.logAdd("объявление id=%s", id)
	c.logAdd("GET %s", url)
	html, meta, err := c.getWithMeta(url, url)
	if err != nil {
		c.logAdd("ошибка: %v", err)
		return nil, "", err
	}
	c.logAdd("ответ: %s, %d байт", meta, len(html))
	offer, err := ParseOffer(id, html)
	if err != nil {
		c.logAdd("парсинг: %v", err)
		return nil, html, err
	}
	c.logAdd("распознано: %dк, %.1f м², %s", offer.Rooms, offer.TotalArea, moneyShort(offer.Price))
	return offer, html, err
}

func (c *Client) FetchComps(offer *Offer) ([]Comp, error) {
	seen := map[string]struct{}{}
	var all []Comp

	minArea := offer.TotalArea * 0.85
	maxArea := offer.TotalArea * 1.20
	if minArea < 50 {
		minArea = 50
	}
	maxPrice := offer.Price * 140 / 100
	if maxPrice < 35_000_000 {
		maxPrice = 35_000_000
	}
	minPrice := offer.Price * 60 / 100
	if minPrice < 8_000_000 {
		minPrice = 8_000_000
	}

	urls := compSearchURLs(offer, minArea, maxArea, maxPrice)
	c.logAdd("поиск аналогов: %d выдач, площадь %.0f–%.0f м²", len(urls), minArea, maxArea)

	for i, u := range urls {
		label := compSourceLabel(u)
		c.logAdd("аналоги [%d/%d] %s", i+1, len(urls), label)
		html, meta, err := c.getWithMeta(u, offer.URL)
		if err != nil {
			c.logAdd("  → %v", err)
			continue
		}
		batch := 0
		for _, comp := range ParseComps(html, minArea, maxArea, minPrice, maxPrice, offer.ID) {
			if offer.Rooms > 0 && comp.Rooms > 0 && comp.Rooms != offer.Rooms {
				continue
			}
			if _, ok := seen[comp.ID]; ok {
				continue
			}
			seen[comp.ID] = struct{}{}
			all = append(all, comp)
			batch++
		}
		c.logAdd("  → %s, +%d (всего %d)", meta, batch, len(all))
	}
	c.logAdd("итого аналогов: %d", len(all))
	return all, nil
}

func compSourceLabel(u string) string {
	p, err := url.Parse(u)
	if err != nil {
		return "выдача"
	}
	q := p.Query()
	switch {
	case q.Get("house[0]") != "":
		return "дом " + q.Get("house[0]")
	case q.Get("street[0]") != "":
		return "улица " + q.Get("street[0]")
	case q.Get("district[0]") != "":
		return "район " + q.Get("district[0]")
	case q.Get("metro[0]") != "":
		return "метро " + q.Get("metro[0]")
	default:
		return "общая выдача"
	}
}

func moneyShort(v int64) string {
	if v >= 1_000_000 {
		return fmt.Sprintf("%.2f млн", float64(v)/1_000_000)
	}
	return fmt.Sprintf("%d", v)
}

func compSearchURLs(offer *Offer, minArea, maxArea float64, maxPrice int64) []string {
	var out []string
	q := url.Values{}
	q.Set("deal_type", "sale")
	q.Set("engine_version", "2")
	q.Set("offer_type", "flat")
	q.Set("region", "1")
	q.Set("currency", "2")
	q.Set("minarea", fmt.Sprintf("%.0f", minArea))
	q.Set("maxarea", fmt.Sprintf("%.0f", maxArea))
	q.Set("maxprice", strconv.FormatInt(maxPrice, 10))
	if offer.Rooms > 0 {
		q.Set("room"+strconv.Itoa(offer.Rooms), "1")
	}

	if offer.HouseID > 0 {
		hq := cloneValues(q)
		hq.Del("region")
		hq.Del("minarea")
		hq.Del("maxarea")
		hq.Del("maxprice")
		hq.Set("house[0]", strconv.Itoa(offer.HouseID))
		out = append(out, BaseURL()+"/cat.php?"+hq.Encode())
	}
	if offer.StreetID > 0 {
		sq := cloneValues(q)
		sq.Set("street[0]", strconv.Itoa(offer.StreetID))
		out = append(out, BaseURL()+"/cat.php?"+sq.Encode())
	}
	if offer.DistrictID > 0 {
		dq := cloneValues(q)
		dq.Set("district[0]", strconv.Itoa(offer.DistrictID))
		out = append(out, BaseURL()+"/cat.php?"+dq.Encode())
	}
	for i, m := range offer.Metros {
		if i >= 2 {
			break
		}
		mq := cloneValues(q)
		mq.Set("metro[0]", strconv.Itoa(m.ID))
		mq.Set("only_flat", "1")
		out = append(out, BaseURL()+"/cat.php?"+mq.Encode())
	}
	if len(out) == 0 {
		out = append(out, BaseURL()+"/cat.php?"+q.Encode())
	}
	return out
}

func cloneValues(v url.Values) url.Values {
	out := url.Values{}
	for k, vals := range v {
		out[k] = append([]string{}, vals...)
	}
	return out
}

func MaterialRU(s string) string {
	switch strings.ToLower(s) {
	case "monolith":
		return "монолит"
	case "panel":
		return "панель"
	case "brick":
		return "кирпич"
	case "block":
		return "блок"
	case "monolithbrick":
		return "монолит-кирпич"
	default:
		if s == "" {
			return "—"
		}
		return s
	}
}

func RepairRU(s string) string {
	switch strings.ToLower(s) {
	case "cosmetic":
		return "косметика"
	case "euro":
		return "евро"
	case "design":
		return "дизайн"
	case "no":
		return "без отделки"
	default:
		if s == "" {
			return "—"
		}
		return s
	}
}
