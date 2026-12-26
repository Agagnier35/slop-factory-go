package sim

import "testing"

func capture(t *testing.T, world *World, rectangle Rect) Group {
	t.Helper()
	group, err := world.Capture(rectangle)
	if err != nil {
		t.Fatal(err)
	}
	return group
}

func TestCaptureBoundsAndEmpty(t *testing.T) {
	world := Demo()
	for _, rectangle := range []Rect{{-1, 0, 1, 1}, {0, 0, Width, Height}, {5, 5, 4, 4}, {0, 0, 1, 1}} {
		if _, err := world.Capture(rectangle); err == nil {
			t.Fatalf("accepted invalid/empty rectangle %+v", rectangle)
		}
	}
	group := capture(t, &world, NewRect(14, 8, 4, 8))
	if group.Width != 11 || group.Height != 1 || group.Cells[0].Kind != Miner || group.Cells[10].Kind != Chest {
		t.Fatal("reverse drag did not capture the full production line")
	}
}

func TestRotateRectangularGroup(t *testing.T) {
	var world World
	world.Place(2, 2, Belt, East)
	world.Place(4, 3, Furnace, North)
	world.Cells[3*Width+4].Item, world.Cells[3*Width+4].ProcessingTicks = Ore, 17
	group := capture(t, &world, NewRect(2, 2, 4, 3))
	rotatedGroup := group.Rotate()
	if rotatedGroup.Width != 2 || rotatedGroup.Height != 3 || rotatedGroup.Cells[1].Kind != Belt || rotatedGroup.Cells[1].Direction != South ||
		rotatedGroup.Cells[4].Kind != Furnace || rotatedGroup.Cells[4].Direction != East || rotatedGroup.Cells[4].ProcessingTicks != 17 {
		t.Fatalf("incorrect rotated group: %+v", rotatedGroup.Cells[:6])
	}
	for range 3 {
		rotatedGroup = rotatedGroup.Rotate()
	}
	if rotatedGroup != group {
		t.Fatal("four rotations must restore all state and leave the original independent")
	}
	// A 24-wide selection rotates to 24 high. Rotation itself is safe, but
	// placement rejects it until it is rotated back to fit the 24x16 world.
	wide := capture(t, &world, NewRect(0, 2, Width-1, 2)).Rotate()
	if _, err := world.PreviewGroup(wide, 0, 0, false); err == nil {
		t.Fatal("accepted a rectangle taller than the map")
	}
}

func TestCopyClearsContentsAndProgress(t *testing.T) {
	editor := Editor{}
	editor.World.Place(0, 0, Belt, East)
	editor.World.Place(1, 0, Furnace, South)
	editor.World.Cells[0].Item = Plate
	editor.World.Cells[1].Item, editor.World.Cells[1].ProcessingTicks = Ore, 19
	editor.World.ElapsedTicks, editor.World.DeliveredPlates = 90, 7
	before := editor.World
	group := capture(t, &editor.World, NewRect(0, 0, 1, 0))
	preview, err := editor.World.PreviewGroup(group, 3, 2, false)
	if err != nil || editor.World != before {
		t.Fatal("preview must validate without changing the world", err)
	}
	if err := editor.PlaceGroup(group, 3, 2, false); err != nil {
		t.Fatal(err)
	}
	if editor.World != preview || !editor.Paused || len(editor.undoHistory) != 1 {
		t.Fatal("preview and single-transaction commit differ")
	}
	if editor.World.At(3, 2) != (Building{Kind: Belt, Direction: East}) ||
		editor.World.At(4, 2) != (Building{Kind: Furnace, Direction: South}) ||
		editor.World.Cells[0] != before.Cells[0] || editor.World.Cells[1] != before.Cells[1] ||
		editor.World.ElapsedTicks != 90 || editor.World.DeliveredPlates != 7 {
		t.Fatal("copy changed source/counters or duplicated buffered inventory/progress")
	}
	if !editor.Undo() || editor.World != before || !editor.Redo() || editor.World != preview {
		t.Fatal("copy undo/redo did not restore complete states")
	}
}

func TestMoveOverlapsAndPreservesState(t *testing.T) {
	editor := Editor{}
	editor.World.Place(0, 0, Belt, East)
	editor.World.Place(1, 0, Furnace, South)
	editor.World.Cells[0].Item = Plate
	editor.World.Cells[1].Item, editor.World.Cells[1].ProcessingTicks = Ore, 13
	editor.World.ElapsedTicks, editor.World.DeliveredPlates = 100, 4
	before := editor.World
	group := capture(t, &editor.World, NewRect(0, 0, 1, 0))
	if err := editor.PlaceGroup(group, 1, 0, true); err != nil {
		t.Fatal(err)
	}
	if editor.World.At(0, 0).Kind != Empty || editor.World.At(1, 0) != before.Cells[0] || editor.World.At(2, 0) != before.Cells[1] ||
		editor.World.ElapsedTicks != 100 || editor.World.DeliveredPlates != 4 {
		t.Fatal("overlapping move lost or duplicated state")
	}
	after := editor.World
	if !editor.Undo() || editor.World != before || editor.Undo() || !editor.Redo() || editor.World != after {
		t.Fatal("move was not a single reversible transaction")
	}
}

func TestRotatedMoveAndSparseDestination(t *testing.T) {
	editor := Editor{}
	editor.World.Place(0, 0, Belt, East)
	editor.World.Place(2, 0, Furnace, West)
	editor.World.Cells[2].Item, editor.World.Cells[2].ProcessingTicks = Ore, 9
	editor.World.Place(5, 6, Chest, North) // Falls in the rotated group's empty middle.
	group := capture(t, &editor.World, NewRect(0, 0, 2, 0)).Rotate()
	if err := editor.PlaceGroup(group, 5, 5, true); err != nil {
		t.Fatal(err)
	}
	if editor.World.At(5, 5) != (Building{Kind: Belt, Direction: South}) ||
		editor.World.At(5, 6) != (Building{Kind: Chest, Direction: North}) ||
		editor.World.At(5, 7) != (Building{Kind: Furnace, Direction: North, Item: Ore, ProcessingTicks: 9}) ||
		editor.World.At(0, 0).Kind != Empty || editor.World.At(2, 0).Kind != Empty {
		t.Fatal("rotated move did not preserve state or destination in a gap")
	}
}

func TestFailedGroupPlacementIsAtomic(t *testing.T) {
	for _, move := range []bool{false, true} {
		for _, testCase := range []struct {
			name string
			x, y int
		}{
			{"collision in second cell", 9, 8},
			{"miner off ore", 10, 1},
			{"right edge", Width - 1, 8},
			{"negative origin", -1, 8},
			{"bottom edge", 2, Height},
		} {
			t.Run(testCase.name+map[bool]string{false: "/copy", true: "/move"}[move], func(t *testing.T) {
				editor := Editor{}
				// The belt validates before the miner; failure must roll it back too.
				editor.World.Place(3, 8, Belt, East)
				editor.World.Place(4, 8, Miner, East)
				editor.World.Place(10, 8, Chest, East)
				group := capture(t, &editor.World, NewRect(3, 8, 4, 8))
				before := editor.World
				if err := editor.PlaceGroup(group, testCase.x, testCase.y, move); err == nil {
					t.Fatal("invalid batch accepted")
				}
				if editor.World != before || editor.Paused || len(editor.undoHistory) != 0 || len(editor.redoHistory) != 0 {
					t.Fatal("failed batch changed world or editing session")
				}
			})
		}
	}
}

func TestMoveRejectsStaleSourceAndNoChange(t *testing.T) {
	editor := Editor{World: Demo()}
	group := capture(t, &editor.World, NewRect(5, 8, 6, 8))
	if err := editor.PlaceGroup(group, 5, 8, true); err == nil || editor.Paused {
		t.Fatal("no-op move must not record an edit or pause")
	}
	editor.World.Cells[8*Width+5].Item = Ore
	before := editor.World
	if err := editor.PlaceGroup(group, 7, 3, true); err == nil || editor.World != before {
		t.Fatal("stale source accepted or changed the world")
	}
}
