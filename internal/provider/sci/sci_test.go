package sci

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestJalaliFarvardin1400(t *testing.T) {
	got := jalaliToGregorian(1400, 1, 1)
	if got.Format("2006-01-02") != "2021-03-21" {
		t.Fatalf("1400/1/1 = %s", got.Format("2006-01-02"))
	}
}

func TestParseNationalWorkbookFixture(t *testing.T) {
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "tests", "fixtures", "sci", "ts_national.xlsx"))
	if err != nil {
		t.Fatal(err)
	}
	series, err := ParseNationalWorkbook(body)
	if err != nil {
		t.Fatal(err)
	}
	if series.Frequency != "monthly" || series.BaseYear != 1400 {
		t.Fatalf("meta %+v", series)
	}
	if len(series.Points) < 180 {
		t.Fatalf("points %d", len(series.Points))
	}
	first := series.Points[0]
	if first.Year != 1390 || first.Month != 1 || first.Index <= 0 {
		t.Fatalf("first %+v", first)
	}
	last := series.Points[len(series.Points)-1]
	if last.Year != 1405 || last.Month != 8 {
		t.Fatalf("last %+v", last)
	}
	if last.Index < 700 {
		t.Fatalf("last index too small: %v", last.Index)
	}
	if _, err := time.Parse("2006-01-02", last.Date); err != nil {
		t.Fatal(err)
	}
}

func TestSCILiveFetch(t *testing.T) {
	if os.Getenv("SCI_LIVE") != "1" {
		t.Skip("set SCI_LIVE=1 to fetch the official workbook")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	series, err := NewClient().CPI(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if series.Frequency != "monthly" || len(series.Points) < 12 || series.LastDate == "" {
		t.Fatalf("live series %+v", series)
	}
}

func TestNewestNationalWorkbook(t *testing.T) {
	html := `
	<a href="/Portals/0/Statistics/ts_national_140507-14050801010101.xlsx">old</a>
	<a href="/Portals/0/Statistics/ts_national_140508-14050924144435.xlsx">new</a>
	<a href="/Portals/0/Statistics/ts_urban_140508-14050924144735.xlsx">urban</a>`
	got := newestNationalWorkbook(html)
	if got != "/Portals/0/Statistics/ts_national_140508-14050924144435.xlsx" {
		t.Fatalf("got %s", got)
	}
}
