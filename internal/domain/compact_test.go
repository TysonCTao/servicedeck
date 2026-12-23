package domain

import "testing"

func TestCompactWindowHeightForCounts(t *testing.T) {
	tests := []struct {
		services int
		groups   int
		want     int
	}{
		{services: 0, groups: 0, want: CompactHeight},
		{services: 3, groups: 0, want: 422},
		{services: 4, groups: 0, want: 490},
		{services: 6, groups: 0, want: 626},
		{services: 10, groups: 0, want: 898},
		{services: 2, groups: 8, want: 510},
		{services: 0, groups: 8, want: 430},
		{services: 3, groups: 4, want: 474},
		{services: 4, groups: 4, want: 542},
	}

	for _, test := range tests {
		if got := CompactWindowHeightForCounts(test.services, test.groups); got != test.want {
			t.Fatalf("CompactWindowHeightForCounts(%d, %d) = %d, want %d", test.services, test.groups, got, test.want)
		}
	}
}

func TestNormalizeCompactWindowBoundsUsesFixedWidth(t *testing.T) {
	got := NormalizeCompactWindowBounds(CompactWindowBounds{Width: 320, Height: 500, Valid: true})
	if got.Width != CompactWidth {
		t.Fatalf("NormalizeCompactWindowBounds width = %d, want %d", got.Width, CompactWidth)
	}
	if got.Height != 500 {
		t.Fatalf("NormalizeCompactWindowBounds height = %d, want 500", got.Height)
	}
}
