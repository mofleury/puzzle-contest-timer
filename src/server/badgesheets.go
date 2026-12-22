// The papers badges print on: A4 pages of equal labels, their grid centred on the page.
package server

import (
	"strconv"
	"strings"
)

const plainPaper = "plain"

type badgeSheet struct {
	Code                  string
	WidthMM, HeightMM     float64
	Columns, Rows         int
	ColumnGapMM, RowGapMM float64
	CuttingLines          bool
}

func (s badgeSheet) PerPage() int { return s.Columns * s.Rows }

var badgeSheets = []badgeSheet{
	{Code: plainPaper, WidthMM: 95, HeightMM: 68, Columns: 2, Rows: 4, CuttingLines: true},
	{Code: "3652", WidthMM: 70, HeightMM: 42.3, Columns: 3, Rows: 7},
	{Code: "3474", WidthMM: 70, HeightMM: 37, Columns: 3, Rows: 8},
	{Code: "3669", WidthMM: 70, HeightMM: 50.8, Columns: 3, Rows: 5},
	{Code: "4781", WidthMM: 97, HeightMM: 42.3, Columns: 2, Rows: 6},
	{Code: "L4784 – L4787", WidthMM: 80, HeightMM: 50, Columns: 2, Rows: 5, ColumnGapMM: 15, RowGapMM: 5},
}

type badgePaper struct {
	badgeSheet
	Label string
}

func (h handlers) badgePapers(lang string) []badgePaper {
	size := func(mm float64) string {
		text := strconv.FormatFloat(mm, 'f', -1, 64)
		if lang == "fr" {
			text = strings.ReplaceAll(text, ".", ",")
		}
		return text
	}
	var papers []badgePaper
	for _, sheet := range badgeSheets {
		label := h.tr(lang, "badges.paper_plain", "count", sheet.PerPage())
		if sheet.Code != plainPaper {
			label = h.tr(lang, "badges.paper_labels", "code", sheet.Code,
				"width", size(sheet.WidthMM), "height", size(sheet.HeightMM), "count", sheet.PerPage())
		}
		papers = append(papers, badgePaper{sheet, label})
	}
	return papers
}
