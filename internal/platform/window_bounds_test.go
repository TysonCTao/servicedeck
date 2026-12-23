package platform

import (
	"testing"

	"servicedeck/internal/domain"
)

func TestSnapPositionToWorkAreaClampsAndSnaps(t *testing.T) {
	area := WindowWorkArea{X: 0, Y: 0, Width: 1920, Height: 1040}

	tests := []struct {
		name  string
		x, y  int
		wantX int
		wantY int
	}{
		{name: "inside stays", x: 500, y: 300, wantX: 500, wantY: 300},
		{name: "snaps to left and top", x: 10, y: 10, wantX: 0, wantY: 0},
		{name: "snaps to right and bottom", x: 1920 - 320 - 8, y: 1040 - 280 - 8, wantX: 1600, wantY: 760},
		{name: "clamps beyond right", x: 2000, y: 200, wantX: 1600, wantY: 200},
		{name: "clamps beyond bottom", x: 200, y: 1200, wantX: 200, wantY: 760},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotX, gotY := snapPositionToWorkArea(tc.x, tc.y, 320, 280, area)
			if gotX != tc.wantX || gotY != tc.wantY {
				t.Fatalf("got (%d, %d), want (%d, %d)", gotX, gotY, tc.wantX, tc.wantY)
			}
		})
	}
}

func TestSnapPositionKeepsWindowOnSecondaryWorkArea(t *testing.T) {
	area := WindowWorkArea{X: 1920, Y: 0, Width: 1920, Height: 1080}
	if gotX, gotY := snapPositionToWorkArea(1930, 20, 320, 280, area); gotX != 1920 || gotY != 0 {
		t.Fatalf("got (%d, %d), want (1920, 0)", gotX, gotY)
	}
}

func TestSnapCompactWindowMovesDisconnectedMonitorPositionIntoPrimary(t *testing.T) {
	// 2560x1600 at 150% scaling is 1707x1067 DIP, with a 1019 DIP work area.
	// The old external-monitor position must not be treated as physical pixels.
	primary := WindowWorkArea{X: 0, Y: 0, Width: 1707, Height: 1019}
	gotX, gotY := SnapCompactWindowPosition(2172, 25, 320, 476, []WindowWorkArea{primary}, primary)
	if gotX != 1387 || gotY != 25 {
		t.Fatalf("got (%d, %d), want (1387, 25)", gotX, gotY)
	}
}

func TestSnapCompactWindowPrefersOverlappingScreen(t *testing.T) {
	primary := WindowWorkArea{X: 0, Y: 0, Width: 1707, Height: 1019}
	secondary := WindowWorkArea{X: 1707, Y: 0, Width: 1707, Height: 1019}
	gotX, gotY := SnapCompactWindowPosition(1800, 25, 320, 476, []WindowWorkArea{primary, secondary}, primary)
	if gotX != 1800 || gotY != 25 {
		t.Fatalf("got (%d, %d), want (1800, 25)", gotX, gotY)
	}
}

func TestComputeCompactWindowBoundsUsesPrimaryDIPWorkArea(t *testing.T) {
	primary := WindowWorkArea{X: 0, Y: 0, Width: 1707, Height: 1019}
	got := ComputeCompactWindowBounds(domain.CompactWindowBounds{Width: 520, Height: 476}, []WindowWorkArea{primary}, primary)
	if !got.Valid || got.Width != 520 || got.X != 1163 || got.Y != 24 {
		t.Fatalf("got %+v, want valid width 520 at position (1163, 24)", got)
	}
}

func TestCompactWindowHeightLimitUsesDIPWorkArea(t *testing.T) {
	primary := WindowWorkArea{X: 0, Y: 0, Width: 1707, Height: 1019}
	if got := CompactWindowHeightLimit(0, 0, 320, 476, []WindowWorkArea{primary}, primary); got != 1003 {
		t.Fatalf("CompactWindowHeightLimit() = %d, want 1003", got)
	}
}
