package house

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	reOfferURL    = regexp.MustCompile(`(?i)(?:https?://[^\s/]+)?/sale/flat/(\d+)`)
	reTitle       = regexp.MustCompile(`(?is)<title>(.*?)</title>`)
	rePriceTerms  = regexp.MustCompile(`"bargainTerms"\s*:\s*\{[^}]*"price"\s*:\s*(\d+)`)
	reTotalArea   = regexp.MustCompile(`"totalArea"\s*:\s*"?(?P<v>[\d.]+)"?`)
	reKitchen     = regexp.MustCompile(`"kitchenArea"\s*:\s*"?(?P<v>[\d.]+)"?`)
	reRooms       = regexp.MustCompile(`"roomsCount"\s*:\s*(\d+)`)
	reFloor       = regexp.MustCompile(`"floorNumber"\s*:\s*(\d+)`)
	reFloors      = regexp.MustCompile(`"floorsCount"\s*:\s*(\d+)`)
	reYear        = regexp.MustCompile(`"buildYear"\s*:\s*(\d+)`)
	reMaterial    = regexp.MustCompile(`"(?:houseMaterialType|materialType)"\s*:\s*"([^"]+)"`)
	reRepair      = regexp.MustCompile(`"repairType"\s*:\s*"([^"]+)"`)
	reCreation    = regexp.MustCompile(`"creationDate"\s*:\s*"([^"]+)"`)
	reEdit        = regexp.MustCompile(`"editDate"\s*:\s*"([^"]+)"`)
	reBalconies   = regexp.MustCompile(`"balconiesCount"\s*:\s*(\d+)`)
	reLoggias     = regexp.MustCompile(`"loggiasCount"\s*:\s*(\d+)`)
	reCeiling     = regexp.MustCompile(`"ceilingHeight"\s*:\s*"?(?P<v>[\d.]+)"?`)
	reSaleType    = regexp.MustCompile(`"saleType"\s*:\s*"([^"]+)"`)
	reDesc        = regexp.MustCompile(`"description"\s*:\s*"(.*?)"\s*,\s*"`)
	reAddrItem    = regexp.MustCompile(`\{"fullName":"([^"]+)","id":(\d+),"locationTypeId":-?\d+,"name":"([^"]+)","shortName":"([^"]+)","type":"([^"]+)"`)
	reUnderground = regexp.MustCompile(`\{"id":(\d+),"name":"([^"]+)","lineColor":"[^"]*","travelType":"([^"]+)","travelTime":(\d+)`)
	rePriceRur    = regexp.MustCompile(`"priceRur"\s*:\s*(\d+)`)
	reOfferID     = regexp.MustCompile(`"cianId"\s*:\s*(\d+)`)
	reUsefulArea  = regexp.MustCompile(`(?i)площад[ьюя]\s*([\d,\.]+)\s*(?:кв\.?\s*м|м²).*?без учета`)
)

type GeoPart struct {
	ID        int
	Type      string
	Name      string
	ShortName string
	FullName  string
}

type Metro struct {
	ID         int
	Name       string
	TravelType string
	TravelTime int
}

type Offer struct {
	ID             string
	URL            string
	Title          string
	Price          int64
	TotalArea      float64
	KitchenArea    float64
	UsefulAreaHint float64
	Rooms          int
	Floor          int
	Floors         int
	Year           int
	Material       string
	Repair         string
	Ceiling        float64
	Balconies      int
	Loggias        int
	SaleType       string
	Description    string
	CreatedAt      time.Time
	EditedAt       time.Time
	Address        []GeoPart
	Metros         []Metro
	DistrictID     int
	StreetID       int
	HouseID        int
	OkrugID        int
}

type Comp struct {
	ID     string
	Price  int64
	Area   float64
	PPM    int
	Floor  int
	Floors int
	Year   int
	Rooms  int
	Repair string
}

func ExtractOfferID(text string) (string, bool) {
	m := reOfferURL.FindStringSubmatch(text)
	if m == nil {
		return "", false
	}
	return m[1], true
}

func OfferURL(id string) string {
	return BaseURL() + "/sale/flat/" + id + "/"
}

func ParseOffer(id, html string) (*Offer, error) {
	o := &Offer{
		ID:  id,
		URL: OfferURL(id),
	}
	if m := reTitle.FindStringSubmatch(html); m != nil {
		o.Title = strings.TrimSpace(stripTags(m[1]))
	}

	chunk := offerChunk(html, id)
	if chunk == "" {
		chunk = html
	}
	// Price/area sometimes sit outside the first offer id window — fall back to full HTML.
	search := chunk
	if !rePriceTerms.MatchString(search) && !rePriceRur.MatchString(search) {
		search = html
	}

	if v, ok := firstInt64(rePriceTerms, search); ok {
		o.Price = v
	} else if v, ok := firstInt64(rePriceRur, search); ok {
		o.Price = v
	} else {
		return nil, fmt.Errorf("не нашёл цену в объявлении %s", id)
	}

	areaSearch := chunk
	if !reTotalArea.MatchString(areaSearch) {
		areaSearch = html
	}
	if v, ok := firstFloatNearPrice(areaSearch, o.Price); ok {
		o.TotalArea = v
	} else if v, ok := firstFloat(reTotalArea, areaSearch); ok {
		o.TotalArea = v
	} else {
		return nil, fmt.Errorf("не нашёл площадь в объявлении %s", id)
	}

	fieldSrc := chunk
	if len(fieldSrc) < 1000 {
		fieldSrc = html
	}
	o.KitchenArea, _ = firstFloat(reKitchen, fieldSrc)
	o.Rooms, _ = firstInt(reRooms, fieldSrc)
	o.Floor, _ = firstInt(reFloor, fieldSrc)
	o.Floors, _ = firstInt(reFloors, fieldSrc)
	o.Year, _ = firstInt(reYear, fieldSrc)
	o.Material, _ = firstString(reMaterial, fieldSrc)
	o.Repair, _ = firstString(reRepair, fieldSrc)
	o.Ceiling, _ = firstFloat(reCeiling, fieldSrc)
	o.Balconies, _ = firstInt(reBalconies, fieldSrc)
	o.Loggias, _ = firstInt(reLoggias, fieldSrc)
	o.SaleType, _ = firstString(reSaleType, fieldSrc)
	if s, ok := firstString(reDesc, fieldSrc); ok {
		o.Description = unescapeJSON(s)
	}
	if s, ok := firstString(reCreation, fieldSrc); ok {
		o.CreatedAt, _ = time.Parse(time.RFC3339Nano, s)
		if o.CreatedAt.IsZero() {
			o.CreatedAt, _ = time.Parse("2006-01-02T15:04:05.999", strings.TrimSuffix(s, "Z"))
		}
	}
	if s, ok := firstString(reEdit, fieldSrc); ok {
		o.EditedAt, _ = time.Parse(time.RFC3339Nano, s)
	}
	if m := reUsefulArea.FindStringSubmatch(o.Description); m != nil {
		o.UsefulAreaHint, _ = strconv.ParseFloat(strings.ReplaceAll(m[1], ",", "."), 64)
	}

	geoSrc := fieldSrc
	if !reAddrItem.MatchString(geoSrc) {
		geoSrc = html
	}
	for _, m := range reAddrItem.FindAllStringSubmatch(geoSrc, -1) {
		idNum, _ := strconv.Atoi(m[2])
		part := GeoPart{ID: idNum, FullName: m[1], Name: m[3], ShortName: m[4], Type: m[5]}
		o.Address = append(o.Address, part)
		switch part.Type {
		case "okrug":
			o.OkrugID = part.ID
		case "raion":
			o.DistrictID = part.ID
		case "street":
			o.StreetID = part.ID
		case "house":
			o.HouseID = part.ID
		}
	}
	for _, m := range reUnderground.FindAllStringSubmatch(geoSrc, -1) {
		idNum, _ := strconv.Atoi(m[1])
		tt, _ := strconv.Atoi(m[4])
		o.Metros = append(o.Metros, Metro{ID: idNum, Name: m[2], TravelType: m[3], TravelTime: tt})
	}

	return o, nil
}

func firstFloatNearPrice(html string, price int64) (float64, bool) {
	priceStr := strconv.FormatInt(price, 10)
	idx := strings.Index(html, `"price":`+priceStr)
	if idx < 0 {
		idx = strings.Index(html, `"priceRur":`+priceStr)
	}
	if idx < 0 {
		return 0, false
	}
	start := idx - 2500
	if start < 0 {
		start = 0
	}
	end := idx + 2500
	if end > len(html) {
		end = len(html)
	}
	return closestFloat(reTotalArea, html[start:end], idx-start)
}

func ParseComps(html string, minArea, maxArea float64, minPrice, maxPrice int64, excludeID string) []Comp {
	idxs := rePriceRur.FindAllStringSubmatchIndex(html, -1)
	seen := map[string]struct{}{}
	out := make([]Comp, 0, len(idxs))
	for _, loc := range idxs {
		price, _ := strconv.ParseInt(html[loc[2]:loc[3]], 10, 64)
		start := loc[0] - 8000
		if start < 0 {
			start = 0
		}
		end := loc[1] + 3000
		if end > len(html) {
			end = len(html)
		}
		chunk := html[start:end]
		area, ok := closestFloat(reTotalArea, chunk, loc[0]-start)
		if !ok || area < minArea || area > maxArea || price < minPrice || price > maxPrice {
			continue
		}
		id := closestID(chunk, loc[0]-start)
		if id == "" || id == excludeID {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		c := Comp{
			ID:    id,
			Price: price,
			Area:  area,
			PPM:   int(float64(price) / area),
		}
		c.Floor, _ = firstInt(reFloor, chunk)
		c.Floors, _ = firstInt(reFloors, chunk)
		c.Year, _ = firstInt(reYear, chunk)
		c.Rooms, _ = firstInt(reRooms, chunk)
		c.Repair, _ = firstString(reRepair, chunk)
		out = append(out, c)
	}
	return out
}

func offerChunk(html, id string) string {
	// Prefer the main card payload: bargainTerms is far from the first offer id mention.
	if idx := strings.Index(html, `"bargainTerms":{"price":`); idx >= 0 {
		start := idx - 8000
		if start < 0 {
			start = 0
		}
		end := idx + 12000
		if end > len(html) {
			end = len(html)
		}
		chunk := html[start:end]
		if strings.Contains(chunk, id) || strings.Contains(chunk, `"totalArea"`) {
			return chunk
		}
	}
	for _, needle := range []string{`"cianId":` + id, `"id":` + id} {
		idx := strings.Index(html, needle)
		if idx < 0 {
			continue
		}
		start := idx - 2000
		if start < 0 {
			start = 0
		}
		end := idx + 30000
		if end > len(html) {
			end = len(html)
		}
		return html[start:end]
	}
	return ""
}

func firstInt(re *regexp.Regexp, s string) (int, bool) {
	m := re.FindStringSubmatch(s)
	if m == nil {
		return 0, false
	}
	v, err := strconv.Atoi(m[len(m)-1])
	return v, err == nil
}

func firstInt64(re *regexp.Regexp, s string) (int64, bool) {
	m := re.FindStringSubmatch(s)
	if m == nil {
		return 0, false
	}
	v, err := strconv.ParseInt(m[len(m)-1], 10, 64)
	return v, err == nil
}

func firstFloat(re *regexp.Regexp, s string) (float64, bool) {
	m := re.FindStringSubmatch(s)
	if m == nil {
		return 0, false
	}
	v, err := strconv.ParseFloat(m[len(m)-1], 64)
	return v, err == nil
}

func firstString(re *regexp.Regexp, s string) (string, bool) {
	m := re.FindStringSubmatch(s)
	if m == nil {
		return "", false
	}
	return m[len(m)-1], true
}

func closestFloat(re *regexp.Regexp, chunk string, anchor int) (float64, bool) {
	bestDist := int(^uint(0) >> 1)
	var best float64
	found := false
	for _, m := range re.FindAllStringSubmatchIndex(chunk, -1) {
		dist := abs(m[0] - anchor)
		if dist < bestDist {
			v, err := strconv.ParseFloat(chunk[m[2]:m[3]], 64)
			if err == nil {
				bestDist = dist
				best = v
				found = true
			}
		}
	}
	return best, found
}

func closestID(chunk string, anchor int) string {
	bestDist := int(^uint(0) >> 1)
	id := ""
	for _, m := range reOfferID.FindAllStringSubmatchIndex(chunk, -1) {
		dist := abs(m[0] - anchor)
		if dist < bestDist {
			bestDist = dist
			id = chunk[m[2]:m[3]]
		}
	}
	return id
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func stripTags(s string) string {
	return regexp.MustCompile(`<[^>]+>`).ReplaceAllString(s, "")
}

func unescapeJSON(s string) string {
	r := strings.NewReplacer(
		`\n`, "\n",
		`\u002F`, "/",
		`\/`, "/",
		`\"`, `"`,
		`\xa0`, " ",
	)
	return r.Replace(s)
}

func (o *Offer) AddressLine() string {
	parts := make([]string, 0, len(o.Address))
	for _, p := range o.Address {
		if p.Type == "location" {
			continue
		}
		parts = append(parts, p.ShortName)
	}
	return strings.Join(parts, ", ")
}

func (o *Offer) PPM() int {
	if o.TotalArea <= 0 {
		return 0
	}
	return int(float64(o.Price) / o.TotalArea)
}

func (o *Offer) DaysOnMarket(now time.Time) int {
	if o.CreatedAt.IsZero() {
		return 0
	}
	d := int(now.Sub(o.CreatedAt).Hours() / 24)
	if d < 0 {
		return 0
	}
	return d
}
