package sim

import "fmt"

// Rect includes both corners. NewRect accepts drags in any direction.
type Rect struct {
	X0, Y0, X1, Y1 int
}

func NewRect(x0, y0, x1, y1 int) Rect {
	return Rect{min(x0, x1), min(y0, y1), max(x0, x1), max(y0, y1)}
}

func (rectangle Rect) Valid() bool {
	return rectangle.X0 <= rectangle.X1 && rectangle.Y0 <= rectangle.Y1 &&
		Inside(rectangle.X0, rectangle.Y0) && Inside(rectangle.X1, rectangle.Y1)
}

// Group is a rectangular snapshot, including its empty spaces. Fixed arrays
// keep snapshots independent: assigning a Group copies its buildings too.
// Cells are packed in rows of Width, unlike World's fixed-width rows.
type Group struct {
	Width, Height int
	Cells         [Width * Height]Building
	source        Rect
	original      [Width * Height]Building
}

func (world *World) Capture(rectangle Rect) (Group, error) {
	if !rectangle.Valid() {
		return Group{}, fmt.Errorf("selection must be inside the map")
	}
	group := Group{Width: rectangle.X1 - rectangle.X0 + 1, Height: rectangle.Y1 - rectangle.Y0 + 1, source: rectangle}
	found := false
	for y := 0; y < group.Height; y++ {
		for x := 0; x < group.Width; x++ {
			building := world.At(rectangle.X0+x, rectangle.Y0+y)
			group.Cells[y*group.Width+x] = building
			found = found || building.Kind != Empty
		}
	}
	if !found {
		return Group{}, fmt.Errorf("selection contains no buildings")
	}
	group.original = group.Cells
	return group, nil
}

// Rotate returns a clockwise quarter-turn, keeping the original move source.
func (group Group) Rotate() Group {
	rotated := group
	rotated.Width, rotated.Height = group.Height, group.Width
	rotated.Cells = [Width * Height]Building{}
	for y := 0; y < group.Height; y++ {
		for x := 0; x < group.Width; x++ {
			building := group.Cells[y*group.Width+x]
			if building.Kind != Empty {
				building.Direction = (building.Direction + 1) % 4
			}
			rotatedX, rotatedY := group.Height-1-y, x
			rotated.Cells[rotatedY*rotated.Width+rotatedX] = building
		}
	}
	return rotated
}

// PreviewGroup computes a complete candidate world without changing world.
// Empty spaces do not erase or collide with destination buildings. The full
// rectangle must fit on the map. Moves can overlap their own source footprint.
func (world *World) PreviewGroup(group Group, x, y int, move bool) (World, error) {
	next := *world
	if group.Width <= 0 || group.Height <= 0 || group.Width > Width || group.Height > Height ||
		x < 0 || y < 0 || x > Width-group.Width || y > Height-group.Height {
		return *world, fmt.Errorf("whole group must fit inside the map")
	}
	if move {
		if !group.source.Valid() {
			return *world, fmt.Errorf("move has no valid source")
		}
		sourceWidth := group.source.X1 - group.source.X0 + 1
		for sourceY := group.source.Y0; sourceY <= group.source.Y1; sourceY++ {
			for sourceX := group.source.X0; sourceX <= group.source.X1; sourceX++ {
				cellIndex := (sourceY-group.source.Y0)*sourceWidth + sourceX - group.source.X0
				if world.At(sourceX, sourceY) != group.original[cellIndex] {
					return *world, fmt.Errorf("source changed; select the group again")
				}
				next.Cells[sourceY*Width+sourceX] = Building{}
			}
		}
	}
	for groupY := 0; groupY < group.Height; groupY++ {
		for groupX := 0; groupX < group.Width; groupX++ {
			building := group.Cells[groupY*group.Width+groupX]
			if building.Kind == Empty {
				continue
			}
			destinationX, destinationY := x+groupX, y+groupY
			if err := next.PlacementError(destinationX, destinationY, building.Kind); err != nil {
				return *world, err
			}
			if !move {
				building.Item, building.ProcessingTicks = None, 0
			}
			next.Cells[destinationY*Width+destinationX] = building
		}
	}
	if next == *world {
		return *world, fmt.Errorf("placement would not change the factory")
	}
	return next, nil
}

// PlaceGroup records exactly one undo entry, or leaves all editor state intact.
func (editor *Editor) PlaceGroup(group Group, x, y int, move bool) error {
	next, err := editor.World.PreviewGroup(group, x, y, move)
	if err != nil {
		return err
	}
	editor.Edit(func(world *World) bool {
		*world = next
		return true
	})
	return nil
}
