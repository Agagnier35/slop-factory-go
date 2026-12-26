package sim

// Editor keeps undo within a paused editing session. Resuming commits the edits.
// Whole-world values are cheap at this prototype's fixed map size.
type Editor struct {
	World       World
	Paused      bool
	undoHistory []World // Each snapshot includes held items and processing progress.
	redoHistory []World
}

func (editor *Editor) Edit(change func(*World) bool) bool {
	before := editor.World
	if !change(&editor.World) || editor.World == before {
		editor.World = before
		return false
	}
	editor.Paused = true
	if len(editor.undoHistory) >= 64 {
		editor.undoHistory = editor.undoHistory[1:]
	}
	editor.undoHistory = append(editor.undoHistory, before)
	editor.redoHistory = nil
	return true
}

func (editor *Editor) Undo() bool {
	if len(editor.undoHistory) == 0 {
		return false
	}
	editor.redoHistory = append(editor.redoHistory, editor.World)
	editor.World = editor.undoHistory[len(editor.undoHistory)-1]
	editor.undoHistory = editor.undoHistory[:len(editor.undoHistory)-1]
	editor.Paused = true
	return true
}

func (editor *Editor) Redo() bool {
	if len(editor.redoHistory) == 0 {
		return false
	}
	editor.undoHistory = append(editor.undoHistory, editor.World)
	editor.World = editor.redoHistory[len(editor.redoHistory)-1]
	editor.redoHistory = editor.redoHistory[:len(editor.redoHistory)-1]
	editor.Paused = true
	return true
}

func (editor *Editor) TogglePause() {
	editor.Paused = !editor.Paused
	if !editor.Paused {
		editor.undoHistory = nil
		editor.redoHistory = nil
	}
}
