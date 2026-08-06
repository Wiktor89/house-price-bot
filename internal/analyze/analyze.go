package analyze

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"house-price-bot/internal/house"
)

type Result struct {
	Offer      *house.Offer
	Comps      []house.Comp
	MedianPPM  int
	FairPrice  int64
	DeltaPct   float64
	Verdict    string
	Negotiable string
	Summary    string
}

func Evaluate(offer *house.Offer, comps []house.Comp, now time.Time) Result {
	ppms := make([]int, 0, len(comps))
	for _, c := range comps {
		ppms = append(ppms, c.PPM)
	}
	sort.Ints(ppms)

	res := Result{Offer: offer, Comps: comps}
	targetPPM := offer.PPM()

	if len(ppms) == 0 {
		res.Verdict = "мало данных"
		res.Summary = formatSparse(offer, now)
		return res
	}

	res.MedianPPM = median(ppms)
	res.FairPrice = int64(float64(res.MedianPPM) * offer.TotalArea)
	res.DeltaPct = (float64(targetPPM)/float64(res.MedianPPM) - 1) * 100

	floorAdj := 0.0
	if offer.Floor > 0 && offer.Floors >= 10 && offer.Floor <= 2 {
		floorAdj = -6
	} else if offer.Floor > 0 && offer.Floors > 0 && offer.Floor == offer.Floors {
		floorAdj = -4
	}
	adjustedFair := int64(float64(res.FairPrice) * (1 + floorAdj/100))
	low := int64(float64(adjustedFair) * 0.96)
	high := int64(float64(adjustedFair) * 1.02)
	res.Negotiable = fmt.Sprintf("%s – %s", money(low), money(high))

	switch {
	case res.DeltaPct >= 12:
		res.Verdict = "завышена"
	case res.DeltaPct >= 5:
		res.Verdict = "чуть выше рынка"
	case res.DeltaPct <= -8:
		res.Verdict = "похоже на интересную"
	case res.DeltaPct <= -3:
		res.Verdict = "чуть ниже рынка"
	default:
		res.Verdict = "около рынка"
	}

	res.Summary = formatFull(res, adjustedFair, now)
	return res
}

func formatSparse(o *house.Offer, now time.Time) string {
	var b strings.Builder
	b.WriteString("**Мало аналогов в выдаче** — ориентир грубый.\n\n")
	writeOffer(&b, o, now)
	b.WriteString("\nПопробуйте обновить HOUSE_COOKIE или проверить ссылку позже.")
	return b.String()
}

func formatFull(r Result, adjustedFair int64, now time.Time) string {
	o := r.Offer
	var b strings.Builder

	switch r.Verdict {
	case "завышена":
		b.WriteString("**Вердикт: цена завышена.**\n\n")
	case "чуть выше рынка":
		b.WriteString("**Вердикт: чуть выше рынка**, есть смысл торговаться.\n\n")
	case "около рынка":
		b.WriteString("**Вердикт: около рынка.** Сильного завышения нет.\n\n")
	case "чуть ниже рынка":
		b.WriteString("**Вердикт: чуть ниже рынка.**\n\n")
	case "похоже на интересную":
		b.WriteString("**Вердикт: выглядит интересно** относительно текущей выдачи.\n\n")
	default:
		b.WriteString("**Вердикт:** " + r.Verdict + "\n\n")
	}

	b.WriteString("### Объект\n")
	writeOffer(&b, o, now)

	b.WriteString("\n### Сравнение\n")
	fmt.Fprintf(&b, "- Аналогов в выборке: **%d**\n", len(r.Comps))
	fmt.Fprintf(&b, "- Медиана аналогов: **%s ₽/м²**\n", formatInt(r.MedianPPM))
	fmt.Fprintf(&b, "- Ваш объект: **%s ₽/м²** (%+.1f%% к медиане)\n", formatInt(o.PPM()), r.DeltaPct)
	fmt.Fprintf(&b, "- Рыночный ориентир: **%s**\n", money(r.FairPrice))
	fmt.Fprintf(&b, "- С поправкой на этаж/нюансы: **%s**\n", money(adjustedFair))

	if o.UsefulAreaHint > 0 && o.UsefulAreaHint < o.TotalArea {
		ppmUseful := int(float64(o.Price) / o.UsefulAreaHint)
		fmt.Fprintf(&b, "- По «полезной» площади ~%.1f м²: **%s ₽/м²**\n", o.UsefulAreaHint, formatInt(ppmUseful))
	}

	b.WriteString("\n### Торг\n")
	fmt.Fprintf(&b, "- Цель: **%s**\n", r.Negotiable)
	fmt.Fprintf(&b, "- От ask %s: примерно **%.0f…%.0f%%**\n",
		money(o.Price),
		(1-float64(adjustedFair)*1.02/float64(o.Price))*100,
		(1-float64(adjustedFair)*0.96/float64(o.Price))*100,
	)

	if reasons := discountReasons(o); len(reasons) > 0 {
		b.WriteString("\n### Почему торговаться\n")
		for _, r := range reasons {
			fmt.Fprintf(&b, "- %s\n", r)
		}
	}

	if len(r.Comps) > 0 {
		b.WriteString("\n### Ближайшие по ₽/м²\n")
		sorted := append([]house.Comp(nil), r.Comps...)
		sort.Slice(sorted, func(i, j int) bool { return sorted[i].PPM < sorted[j].PPM })
		limit := 8
		if len(sorted) < limit {
			limit = len(sorted)
		}
		for _, c := range sorted[:limit] {
			fmt.Fprintf(&b, "- %s ₽/м² | %s | %.1f м² | эт %s | %s\n",
				formatInt(c.PPM),
				money(c.Price),
				c.Area,
				floorLabel(c.Floor, c.Floors),
				yearLabel(c.Year),
			)
		}
	}

	return b.String()
}

func writeOffer(b *strings.Builder, o *house.Offer, now time.Time) {
	fmt.Fprintf(b, "- %s\n", o.AddressLine())
	if len(o.Metros) > 0 {
		m := o.Metros[0]
		fmt.Fprintf(b, "- Метро: %s ~%d мин (%s)\n", m.Name, m.TravelTime, m.TravelType)
	}
	fmt.Fprintf(b, "- %dк, **%.1f м²**, эт **%s**, %s %s, ремонт: %s\n",
		o.Rooms, o.TotalArea, floorLabel(o.Floor, o.Floors), yearLabel(o.Year), house.MaterialRU(o.Material), house.RepairRU(o.Repair))
	fmt.Fprintf(b, "- Цена: **%s** → **%s ₽/м²**\n", money(o.Price), formatInt(o.PPM()))
	if d := o.DaysOnMarket(now); d > 0 {
		fmt.Fprintf(b, "- В продаже: ~**%d** дн.\n", d)
	}
	fmt.Fprintf(b, "- Ссылка: %s\n", o.URL)
}

func discountReasons(o *house.Offer) []string {
	var out []string
	if o.Floor > 0 && o.Floors >= 10 && o.Floor <= 2 {
		out = append(out, "низкий этаж в высотке обычно −5…−8% к середине дома")
	}
	if strings.EqualFold(o.Repair, "cosmetic") {
		out = append(out, "косметика, не «дизайн» — премию за ремонт рынок отдаёт частично")
	}
	if o.UsefulAreaHint > 0 && o.UsefulAreaHint < o.TotalArea*0.95 {
		out = append(out, "в описании полезная площадь меньше общей (балконы в метраже)")
	}
	if o.DaysOnMarket(time.Now()) >= 30 {
		out = append(out, "объект висит 30+ дней — торг реалистичнее")
	}
	if strings.Contains(strings.ToLower(o.Description), "собственник") &&
		(strings.Contains(o.Description, "Три") || strings.Contains(o.Description, "трое") || strings.Contains(o.Description, "3 ")) {
		out = append(out, "несколько собственников — сделка тяжелее")
	}
	return out
}

func median(vals []int) int {
	if len(vals) == 0 {
		return 0
	}
	n := len(vals)
	if n%2 == 1 {
		return vals[n/2]
	}
	return (vals[n/2-1] + vals[n/2]) / 2
}

func money(v int64) string {
	return formatInt(int(v)) + " ₽"
}

func formatInt(v int) string {
	sign := ""
	if v < 0 {
		sign = "-"
		v = -v
	}
	s := fmt.Sprintf("%d", v)
	var b strings.Builder
	b.WriteString(sign)
	for i, ch := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(' ')
		}
		b.WriteRune(ch)
	}
	return b.String()
}

func floorLabel(floor, floors int) string {
	if floor == 0 && floors == 0 {
		return "—"
	}
	if floors == 0 {
		return fmt.Sprintf("%d", floor)
	}
	return fmt.Sprintf("%d/%d", floor, floors)
}

func yearLabel(year int) string {
	if year == 0 {
		return "—"
	}
	return fmt.Sprintf("%d", year)
}
