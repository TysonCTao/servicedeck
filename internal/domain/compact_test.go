package domain

import "testing"

func TestCompactWindowHeightForCounts(t *testing.T) {
	tests := []struct {
		services int
		groups   int
		want     int
	}{
		{services: 0, groups: 0, want: CompactHeight},
		{services: 3, groups: 0, want: 402},
		{services: 4, groups: 0, want: 470},
		{services: 6, groups: 0, want: 606},
		{services: 10, groups: 0, want: 878},
		{services: 2, groups: 8, want: 490},
		{services: 0, groups: 8, want: 410},
		{services: 3, groups: 4, want: 454},
		{services: 4, groups: 4, want: 522},
	}

	for _, test := range tests {
		if got := CompactWindowHeightForCounts(test.services, test.groups); got != test.want {
			t.Fatalf("CompactWindowHeightForCounts(%d, %d) = %d, want %d", test.services, test.groups, got, test.want)
		}
	}
}

func TestNormalizeCompactWindowBoundsClampsWidth(t *testing.T) {
	tests := []struct {
		name      string
		width     int
		wantWidth int
	}{
		{name: "empty uses default width", width: 0, wantWidth: CompactWidth},
		{name: "below minimum clamps to minimum", width: 320, wantWidth: CompactMinWidth},
		{name: "custom width is kept", width: 520, wantWidth: 520},
		{name: "above maximum clamps to maximum", width: 2000, wantWidth: CompactMaxWidth},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := NormalizeCompactWindowBounds(CompactWindowBounds{Width: test.width, Height: 500, Valid: true})
			if got.Width != test.wantWidth {
				t.Fatalf("NormalizeCompactWindowBounds width = %d, want %d", got.Width, test.wantWidth)
			}
			if got.Height != 500 {
				t.Fatalf("NormalizeCompactWindowBounds height = %d, want 500", got.Height)
			}
		})
	}
}

func TestNormalizeCompactWindowBoundsRestoresSmallHeight(t *testing.T) {
	got := NormalizeCompactWindowBounds(CompactWindowBounds{Width: 520, Height: 100, Valid: true})
	if got.Height != CompactHeight {
		t.Fatalf("NormalizeCompactWindowBounds height = %d, want %d", got.Height, CompactHeight)
	}
}
