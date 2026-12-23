package platform

import "servicedeck/internal/domain"

const (
	compactWindowMargin  = 24
	compactHeightReserve = 16
	compactSnapThreshold = 20
)

// WindowWorkArea is a work area in the same coordinate space as
// application.WebviewWindow positions. On Windows, Wails window positions are
// DIPs, so callers must pass DIP work areas (application.Screen.WorkArea) here
// instead of Win32 physical-pixel work areas.
type WindowWorkArea struct {
	X      int
	Y      int
	Width  int
	Height int
}

func (area WindowWorkArea) right() int {
	return area.X + area.Width
}

func (area WindowWorkArea) bottom() int {
	return area.Y + area.Height
}

func (area WindowWorkArea) valid() bool {
	return area.Width > 0 && area.Height > 0
}

// ComputeCompactWindowBounds fills in missing compact window coordinates,
// placing the window at the top-right corner of the primary work area.
func ComputeCompactWindowBounds(current domain.CompactWindowBounds, areas []WindowWorkArea, primary WindowWorkArea) domain.CompactWindowBounds {
	bounds := domain.NormalizeCompactWindowBounds(current)
	if bounds.Valid {
		return bounds
	}
	if !primary.valid() {
		if len(areas) == 0 {
			return bounds
		}
		primary = areas[0]
	}

	bounds.X = primary.right() - bounds.Width - compactWindowMargin
	if bounds.X < primary.X {
		bounds.X = primary.X
	}
	bounds.Y = primary.Y + compactWindowMargin
	bounds.Valid = true
	return bounds
}

// SnapCompactWindowPosition keeps the compact window inside the work area of
// the monitor it belongs to. Positions within compactSnapThreshold pixels of an
// edge snap flush to that edge. A window outside all connected work areas is
// moved into the primary work area.
func SnapCompactWindowPosition(x, y, width, height int, areas []WindowWorkArea, primary WindowWorkArea) (int, int) {
	if len(areas) == 0 {
		return x, y
	}
	area := compactWorkAreaForRect(x, y, width, height, areas, primary)
	if !area.valid() {
		return x, y
	}
	return snapPositionToWorkArea(x, y, width, height, area)
}

// CompactWindowHeightLimit returns the usable height of the monitor that
// currently holds the compact window. The compact window uses this to grow with
// its service list without extending past the work area.
func CompactWindowHeightLimit(x, y, width, height int, areas []WindowWorkArea, primary WindowWorkArea) int {
	if len(areas) == 0 {
		return 0
	}
	area := compactWorkAreaForRect(x, y, width, height, areas, primary)
	if !area.valid() {
		return 0
	}
	limit := area.Height - compactHeightReserve
	if limit < 1 {
		return 0
	}
	return limit
}

func compactWorkAreaForRect(x, y, width, height int, areas []WindowWorkArea, primary WindowWorkArea) WindowWorkArea {
	best := WindowWorkArea{}
	bestOverlap := 0
	for _, area := range areas {
		overlap := overlapArea(x, y, width, height, area)
		if overlap > bestOverlap {
			best = area
			bestOverlap = overlap
		}
	}
	if bestOverlap > 0 {
		return best
	}
	if primary.valid() {
		return primary
	}
	if len(areas) > 0 {
		return areas[0]
	}
	return WindowWorkArea{}
}

func overlapArea(x, y, width, height int, area WindowWorkArea) int {
	left := x
	if area.X > left {
		left = area.X
	}
	top := y
	if area.Y > top {
		top = area.Y
	}
	right := x + width
	if area.right() < right {
		right = area.right()
	}
	bottom := y + height
	if area.bottom() < bottom {
		bottom = area.bottom()
	}
	if right <= left || bottom <= top {
		return 0
	}
	return (right - left) * (bottom - top)
}

func snapPositionToWorkArea(x, y, width, height int, area WindowWorkArea) (int, int) {
	left := area.X
	top := area.Y
	right := area.right()
	bottom := area.bottom()

	maxX := right - width
	if maxX < left {
		maxX = left
	}
	maxY := bottom - height
	if maxY < top {
		maxY = top
	}

	if x < left {
		x = left
	} else if x > maxX {
		x = maxX
	}
	if y < top {
		y = top
	} else if y > maxY {
		y = maxY
	}

	if x-left <= compactSnapThreshold {
		x = left
	}
	if maxX-x <= compactSnapThreshold {
		x = maxX
	}
	if y-top <= compactSnapThreshold {
		y = top
	}
	if maxY-y <= compactSnapThreshold {
		y = maxY
	}

	return x, y
}
