package tgju

import (
	"bytes"
	"fmt"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

// Selectors verified against live TGJU profile HTML:
//   - current price: .stocks-header [data-col="info.last_trade.PDrCotVal"]
//   - currency: h3 containing "واحد پولی" / span.value
//   - unit: h3 containing "واحد حجمی" / span.value
//   - source time: table cell after "زمان ثبت آخرین نرخ"
const (
	priceSelector   = `.stocks-header [data-col="info.last_trade.PDrCotVal"]`
	currencyLabel   = "واحد پولی"
	unitLabel       = "واحد حجمی"
	sourceTimeLabel = "زمان ثبت آخرین نرخ"
)

type ParsedQuote struct {
	RawPrice        string
	Value           int64
	Scale           int
	Currency        string
	Unit            string
	SourceUpdatedAt time.Time
	SourceTimeRaw   string
}

func ParseProfile(html []byte, now time.Time, loc *time.Location) (ParsedQuote, error) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(html))
	if err != nil {
		return ParsedQuote{}, fmt.Errorf("parse html: %w", err)
	}

	rawPrice := strings.TrimSpace(doc.Find(priceSelector).First().Text())
	if rawPrice == "" {
		return ParsedQuote{}, fmt.Errorf("missing current price element")
	}
	value, scale, err := ParseDecimal(rawPrice)
	if err != nil {
		return ParsedQuote{}, fmt.Errorf("invalid price %q: %w", rawPrice, err)
	}

	currency := mapCurrency(headerValue(doc, currencyLabel))
	unit := mapUnit(headerValue(doc, unitLabel))
	timeRaw := sourceTime(doc)
	sourceAt := parseSourceTime(timeRaw, now, loc)

	return ParsedQuote{
		RawPrice:        rawPrice,
		Value:           value,
		Scale:           scale,
		Currency:        currency,
		Unit:            unit,
		SourceUpdatedAt: sourceAt,
		SourceTimeRaw:   timeRaw,
	}, nil
}

func headerValue(doc *goquery.Document, label string) string {
	var found string
	doc.Find("h3").EachWithBreak(func(_ int, s *goquery.Selection) bool {
		text := strings.TrimSpace(s.Find(".label").First().Text())
		if !strings.Contains(text, label) {
			return true
		}
		found = strings.TrimSpace(s.Find(".value").First().Clone().Children().Remove().End().Text())
		if found == "" {
			found = strings.TrimSpace(s.Find(".value").First().Text())
		}
		return found == ""
	})
	return found
}

func sourceTime(doc *goquery.Document) string {
	var found string
	doc.Find("tr").EachWithBreak(func(_ int, s *goquery.Selection) bool {
		cells := s.Find("td")
		if cells.Length() < 2 {
			return true
		}
		if strings.Contains(strings.TrimSpace(cells.Eq(0).Text()), sourceTimeLabel) {
			found = strings.TrimSpace(cells.Eq(1).Text())
			return false
		}
		return true
	})
	return found
}

func mapCurrency(raw string) string {
	switch strings.TrimSpace(raw) {
	case "ریال":
		return "IRR"
	case "دلار":
		return "USD"
	case "تومان":
		return "IRT"
	default:
		return ""
	}
}

func mapUnit(raw string) string {
	switch strings.TrimSpace(raw) {
	case "گرم":
		return "gram"
	case "مثقال":
		return "mesghal"
	case "عدد":
		return "coin"
	case "اسکناس":
		return "banknote"
	case "انس":
		return "ounce"
	case "پوند":
		return "pound"
	case "":
		return ""
	default:
		return strings.TrimSpace(raw)
	}
}

func parseSourceTime(raw string, now time.Time, loc *time.Location) time.Time {
	if loc == nil {
		loc = time.UTC
	}
	clock := normalizeNumber(raw)
	parsed, err := time.ParseInLocation("15:04:05", clock, loc)
	if err != nil {
		return time.Time{}
	}
	localNow := now.In(loc)
	candidate := time.Date(localNow.Year(), localNow.Month(), localNow.Day(), parsed.Hour(), parsed.Minute(), parsed.Second(), 0, loc)
	if candidate.After(localNow.Add(2 * time.Hour)) {
		candidate = candidate.Add(-24 * time.Hour)
	}
	return candidate.UTC()
}
