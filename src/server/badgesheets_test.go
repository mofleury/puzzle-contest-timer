package server

import "testing"

func TestEveryBadgeSheetFitsOnAnA4Page(t *testing.T) {
	for _, s := range badgeSheets {
		width := float64(s.Columns)*s.WidthMM + float64(s.Columns-1)*s.ColumnGapMM
		height := float64(s.Rows)*s.HeightMM + float64(s.Rows-1)*s.RowGapMM
		if width > 210 || height > 297 {
			t.Errorf("%s takes %g × %g mm", s.Code, width, height)
		}
	}
}
