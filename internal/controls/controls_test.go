package controls

import (
	"testing"

	"slop-factory/internal/sim"
)

func mouse(x, y int, down, pressed, released bool) Input {
	return Input{X: x, Y: y, Inside: sim.Inside(x, y), LeftDown: down, LeftPressed: pressed, LeftReleased: released}
}

func selectArea(controller *Controller, x0, y0, x1, y1 int) {
	controller.Update(Input{Select: true})
	controller.Update(mouse(x0, y0, true, true, false))
	controller.Update(mouse(x1, y1, false, false, true))
}

func TestSelectCopyRotateRepeatUndoRedo(t *testing.T) {
	controller := New()
	before := controller.Editor.World
	selectArea(&controller, 8, 8, 5, 8)
	if controller.Selection == nil || controller.Selection.X0 != 5 || !controller.Editor.Paused || controller.Editor.World != before || controller.Editor.Undo() {
		t.Fatal("selection must pause without changing world/history")
	}
	controller.Update(Input{Copy: true})
	controller.Update(Input{Rotate: true})
	if controller.Group == nil || controller.Group.Width != 1 || controller.Group.Height != 4 {
		t.Fatal("copy/rotation did not create a vertical preview")
	}
	controller.Update(mouse(1, 1, true, true, false))
	controller.Update(mouse(2, 1, true, false, false)) // Holding should not stamp again.
	if controller.Editor.World.At(2, 1).Kind != sim.Empty {
		t.Fatal("held button stamped another group")
	}
	controller.Update(mouse(2, 1, false, false, true))
	controller.Update(mouse(2, 1, true, true, false))
	for y := 1; y <= 4; y++ {
		if controller.Editor.World.At(1, y) != (sim.Building{Kind: sim.Belt, Direction: sim.South}) ||
			controller.Editor.World.At(2, y) != (sim.Building{Kind: sim.Belt, Direction: sim.South}) {
			t.Fatal("repeated copy did not place rotated buildings")
		}
	}
	after := controller.Editor.World
	controller.Update(Input{Undo: true})
	if controller.Group != nil || controller.Selection != nil || controller.Editor.World.At(2, 1).Kind != sim.Empty || controller.Editor.World.At(1, 1).Kind != sim.Belt {
		t.Fatal("undo must cancel preview and remove one complete stamp")
	}
	controller.Update(Input{Redo: true})
	if controller.Editor.World != after {
		t.Fatal("redo failed")
	}
}

func TestMovePreviewCancelAndResume(t *testing.T) {
	for _, action := range []Input{{Cancel: true}, {Pause: true}, {Building: sim.Furnace}} {
		controller := New()
		controller.Editor.World.Cells[8*sim.Width+9].Item = sim.Ore
		controller.Editor.World.Cells[8*sim.Width+9].ProcessingTicks = 11
		before := controller.Editor.World
		selectArea(&controller, 9, 8, 9, 8)
		controller.Update(Input{Move: true})
		controller.Update(Input{Rotate: true})
		if controller.Editor.World != before {
			t.Fatal("move preview removed source before commit")
		}
		controller.Update(action)
		if controller.Group != nil || controller.Dragging || controller.Selection != nil || controller.Editor.World != before || controller.Editor.Undo() {
			t.Fatal("cancelling pending move changed the world/history")
		}
	}
}

func TestMoveCommitFailureAndUndo(t *testing.T) {
	controller := New()
	controller.Editor.World.Cells[8*sim.Width+9].Item = sim.Ore
	controller.Editor.World.Cells[8*sim.Width+9].ProcessingTicks = 11
	before := controller.Editor.World
	selectArea(&controller, 9, 8, 9, 8)
	controller.Update(Input{Move: true})
	controller.Update(mouse(10, 8, true, true, false)) // Existing belt blocks placement.
	if controller.Group == nil || controller.Editor.World != before {
		t.Fatal("failed move must leave preview/source intact")
	}
	controller.Update(mouse(10, 7, false, false, true))
	controller.Update(mouse(10, 7, true, true, false))
	if controller.Group != nil || controller.Moving || controller.Editor.World.At(9, 8).Kind != sim.Empty || controller.Editor.World.At(10, 7) != before.At(9, 8) {
		t.Fatal("move failed to preserve furnace state")
	}
	controller.Update(Input{Undo: true})
	if controller.Editor.World != before {
		t.Fatal("undo did not restore moved furnace")
	}
}

func TestCancelDragDoesNotPaintWithHeldMouse(t *testing.T) {
	for _, selectMode := range []bool{false, true} {
		controller := New()
		before := controller.Editor.World
		if selectMode {
			controller.Update(Input{Select: true})
		}
		start := mouse(5, 8, true, true, false)
		start.Shift = !selectMode
		controller.Update(start)
		cancel := mouse(0, 0, true, false, false)
		cancel.Cancel = true
		controller.Update(cancel)
		controller.Update(mouse(0, 0, true, false, false))
		controller.Update(mouse(0, 0, false, false, true))
		if controller.Editor.World != before || controller.Dragging {
			t.Fatal("cancelled drag turned into an edit while mouse stayed held")
		}
		controller.Update(mouse(0, 0, true, true, false))
		if controller.Editor.World.At(0, 0).Kind != sim.Belt {
			t.Fatal("fresh mouse press did not restore painting")
		}
	}
}

func TestBulkRemovalLocksGestureAndCancelsOutside(t *testing.T) {
	controller := New()
	before := controller.Editor.World
	start := mouse(14, 8, true, true, false)
	start.Shift = true
	controller.Update(start)
	// Releasing Shift during the gesture must not start painting/removing a tile.
	controller.Update(mouse(0, 0, true, false, false))
	if controller.Editor.World != before {
		t.Fatal("gesture changed before mouse release")
	}
	controller.Update(mouse(-1, -1, false, false, true))
	if controller.Editor.World != before || controller.Dragging {
		t.Fatal("out-of-map release edited the factory")
	}
	controller.Update(start)
	controller.Update(mouse(4, 8, false, false, true))
	for x := 4; x <= 14; x++ {
		if controller.Editor.World.At(x, 8).Kind != sim.Empty {
			t.Fatal("bulk removal did not retain its mode after Shift release")
		}
	}
	controller.Update(Input{Undo: true})
	if controller.Editor.World != before || controller.Editor.Undo() {
		t.Fatal("bulk removal must have exactly one undo entry")
	}
}

func TestEmptySelectionAndResumeClearHistory(t *testing.T) {
	controller := New()
	selectArea(&controller, 0, 0, 1, 1)
	controller.Update(Input{Copy: true})
	if controller.Selection != nil || controller.Group != nil {
		t.Fatal("empty area created a usable selection/clipboard")
	}
	controller.Update(Input{Building: sim.Belt})
	controller.Update(mouse(0, 0, true, true, false))
	controller.Update(Input{Undo: true})
	controller.Update(Input{Pause: true})
	controller.Update(Input{Redo: true})
	if controller.Editor.Paused || controller.Editor.World.At(0, 0).Kind != sim.Empty {
		t.Fatal("redo crossed resumed simulation")
	}
}
