package sci

import (
	"bytes"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"

	"github.com/avent/market-data/internal/domain"
)

const (
	indexSheet   = "جدول 1"
	headlineRow  = "شاخص کل"
	nationalPref = "ts_national"
)

var (
	baseYearRE = regexp.MustCompile(`100\s*=\s*(\d{4})|(\d{4})\s*=\s*100`)
	monthIndex = map[string]int{
		"فروردین": 1, "اردیبهشت": 2, "خرداد": 3, "تیر": 4,
		"مرداد": 5, "شهریور": 6, "مهر": 7, "آبان": 8,
		"آذر": 9, "دی": 10, "بهمن": 11, "اسفند": 12,
	}
)

func ParseNationalWorkbook(body []byte) (domain.InflationSeries, error) {
	book, err := excelize.OpenReader(bytes.NewReader(body))
	if err != nil {
		return domain.InflationSeries{}, fmt.Errorf("open sci workbook: %w", err)
	}
	defer book.Close()
	rows, err := book.GetRows(indexSheet)
	if err != nil {
		return domain.InflationSeries{}, fmt.Errorf("sci sheet %s: %w", indexSheet, err)
	}
	if len(rows) < 4 {
		return domain.InflationSeries{}, fmt.Errorf("sci workbook has no index rows")
	}
	title := ""
	if len(rows[0]) > 0 {
		title = normalizeFA(rows[0][0])
	}
	years := rows[1]
	months := rows[2]
	var headline []string
	for _, row := range rows[3:] {
		if len(row) == 0 {
			continue
		}
		if normalizeFA(row[0]) == headlineRow {
			headline = row
			break
		}
	}
	if headline == nil {
		return domain.InflationSeries{}, fmt.Errorf("sci workbook missing headline CPI row")
	}
	points := make([]domain.InflationPoint, 0, 200)
	year := 0
	limit := len(months)
	if len(years) > limit {
		limit = len(years)
	}
	if len(headline) < limit {
		limit = len(headline)
	}
	for col := 1; col < limit; col++ {
		if col < len(years) {
			if y, ok := parseYear(years[col]); ok {
				year = y
			}
		}
		month := 0
		if col < len(months) {
			month = monthIndex[normalizeFA(months[col])]
		}
		if year == 0 || month == 0 || col >= len(headline) {
			continue
		}
		value, err := strconv.ParseFloat(strings.TrimSpace(headline[col]), 64)
		if err != nil || value <= 0 {
			continue
		}
		day := jalaliToGregorian(year, month, 1)
		points = append(points, domain.InflationPoint{
			Date:  day.Format("2006-01-02"),
			Year:  year,
			Month: month,
			Index: value,
		})
	}
	if len(points) == 0 {
		return domain.InflationSeries{}, fmt.Errorf("sci workbook has no usable CPI points")
	}
	baseYear := 0
	if m := baseYearRE.FindStringSubmatch(title); len(m) > 0 {
		for _, g := range m[1:] {
			if g == "" {
				continue
			}
			baseYear, _ = strconv.Atoi(g)
			break
		}
	}
	return domain.InflationSeries{
		ID:        "cpi_ir_national",
		Name:      "شاخص قیمت مصرف‌کننده خانوارهای کشور",
		Region:    "IR",
		Source:    "Statistical Centre of Iran",
		Frequency: "monthly",
		BaseYear:  baseYear,
		Unit:      "index",
		LastDate:  points[len(points)-1].Date,
		Points:    points,
	}, nil
}

func parseYear(raw string) (int, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, false
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1300 || n > 1600 {
		return 0, false
	}
	return n, true
}

func normalizeFA(text string) string {
	text = strings.ReplaceAll(text, "ي", "ی")
	text = strings.ReplaceAll(text, "ك", "ک")
	text = strings.ReplaceAll(text, "\u200c", "")
	text = strings.ReplaceAll(text, "\u200f", "")
	return strings.TrimSpace(text)
}

func newestNationalWorkbook(html string) string {
	re := regexp.MustCompile(`(?i)(/Portals/0/Statistics/ts_national[-_][^"' ]+\.xlsx)`)
	matches := re.FindAllStringSubmatch(html, -1)
	best := ""
	for _, m := range matches {
		if m[1] > best {
			best = m[1]
		}
	}
	return best
}
