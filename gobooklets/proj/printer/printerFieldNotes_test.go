package printer

import (
	"testing"

	"github.com/raibru/gobooklet/generator"
)

func TestGenerateYearDays_FN(t *testing.T) {
	//t.Error("Check test failure")

	// Test 1: Normales Jahr (2025 -> 365 Tage)
	days2026 := generator.GenerateYearDays(2026)
	outDir := "../build/tests/fieldnotes"
	assetRootDir := "../assets"

	cerr, err := PrintYearOverviewSection_FN(2026, days2026, outDir, assetRootDir)
	if err != nil {
		t.Errorf("Erstellen der Jahresübersicht Sektion war fehlerhaft mit (%v) %v", cerr, err)
	}
}

func TestPrintYearMonthSectionPage1_FN(t *testing.T) {
	//t.Error("Check test failure")

	testYear := 2026
	outDir := "../build/tests/fieldnotes"
	assetRootDir := "../assets"
	days2026 := generator.GenerateYearDays(testYear)
	months2026 := generator.GroupDaysByMonth(testYear, days2026)
	cerr, err := PrintYearMonthSectionPage1_FN(testYear, months2026, 4, outDir, assetRootDir)
	if err != nil {
		t.Errorf("Erstellen der Year-Month Sektion Pages war fehlerhaft mit (%v) %v", cerr, err)
	}
}

func TestPrintYearMonthSectionPage2_FN(t *testing.T) {
	//t.Error("Check test failure")

	testYear := 2026
	outDir := "../build/tests/fieldnotes"
	assetRootDir := "../assets"
	days2026 := generator.GenerateYearDays(testYear)
	months2026 := generator.GroupDaysByMonth(testYear, days2026)
	cerr, err := PrintYearMonthSectionPage2_FN(testYear, months2026, 4, outDir, assetRootDir)
	if err != nil {
		t.Errorf("Erstellen der Year-Month Sektion Pages war fehlerhaft mit (%v) %v", cerr, err)
	}
}

func TestPrintMonthlySectionPage1_FN(t *testing.T) {
	//t.Error("Check test failure")

	// Test 1: Normales Jahr (2025 -> 365 Tage)
	testYear := 2026
	outDir := "../build/tests/fieldnotes"
	assetRootDir := "../assets"
	days2026 := generator.GenerateYearDays(testYear)
	months2026 := generator.GroupDaysByMonth(testYear, days2026)
	cerr, err := PrintMonthSectionPage1_FN(testYear, months2026, 2, outDir, assetRootDir)
	if err != nil {
		t.Errorf("Erstellen der Monthly Sektion Page 1 war fehlerhaft mit (%v) %v", cerr, err)
	}
}

func TestPrintMonthlySectionPage2_FN(t *testing.T) {
	//t.Error("Check test failure")

	// Test 1: Normales Jahr (2025 -> 365 Tage)
	testYear := 2026
	outDir := "../build/tests/fieldnotes"
	assetRootDir := "../assets"
	days2026 := generator.GenerateYearDays(testYear)
	months2026 := generator.GroupDaysByMonth(testYear, days2026)
	cerr, err := PrintMonthSectionPage2_FN(testYear, months2026, 2, outDir, assetRootDir)
	if err != nil {
		t.Errorf("Erstellen der Monthly Sektion Page 2 war fehlerhaft mit (%v) %v", cerr, err)
	}
}
