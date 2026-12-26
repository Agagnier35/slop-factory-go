package sim

import "testing"

func TestRedoBranchAndFailedEdit(t *testing.T) {
	editor := Editor{}
	editor.Edit(func(world *World) bool { return world.Place(0, 0, Belt, East) })
	first := editor.World
	editor.Edit(func(world *World) bool { return world.Place(1, 0, Furnace, South) })
	second := editor.World
	if !editor.Undo() || editor.World != first {
		t.Fatal("undo failed")
	}
	// Both a callback that fails after mutating and a successful no-op must
	// preserve the redo branch and leave the world unchanged.
	if editor.Edit(func(world *World) bool { world.DeliveredPlates = 99; return false }) ||
		editor.Edit(func(world *World) bool { return true }) || editor.World != first || !editor.Redo() || editor.World != second {
		t.Fatal("failed/no-op edit corrupted redo or the world")
	}
	editor.Undo()
	editor.Edit(func(world *World) bool { return world.Place(2, 0, Chest, East) })
	if editor.Redo() {
		t.Fatal("new edit must clear the abandoned redo branch")
	}
}

func TestResumeClearsUndoAndRedo(t *testing.T) {
	editor := Editor{}
	for x := 0; x < 2; x++ {
		editor.Edit(func(world *World) bool { return world.Place(x, 0, Belt, East) })
	}
	editor.Undo()
	editor.TogglePause()
	if editor.Paused || editor.Undo() || editor.Redo() {
		t.Fatal("history survived resume")
	}
	editor.TogglePause()
	if editor.Undo() || editor.Redo() {
		t.Fatal("pausing resurrected old history")
	}
}

func TestHistoryBoundAndRedoRoundTrip(t *testing.T) {
	editor := Editor{}
	var oldestRetained World
	for cellIndex := 0; cellIndex < 70; cellIndex++ {
		editor.Edit(func(world *World) bool { return world.Place(cellIndex%Width, cellIndex/Width, Belt, East) })
		if cellIndex == 5 {
			oldestRetained = editor.World
		}
	}
	latest := editor.World
	for range 64 {
		if !editor.Undo() {
			t.Fatal("missing undo state")
		}
	}
	if editor.Undo() || editor.World != oldestRetained {
		t.Fatal("undo exceeded the 64-edit bound")
	}
	for range 64 {
		if !editor.Redo() {
			t.Fatal("missing redo state")
		}
	}
	if editor.Redo() || editor.World != latest || len(editor.undoHistory) != 64 {
		t.Fatal("redo failed to restore the bounded history")
	}
}
