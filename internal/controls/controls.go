// Package controls handles editor gestures without depending on a display.
package controls

import (
	"fmt"

	"slop-factory/internal/sim"
)

// Input describes one engine update. Pressed/Released fields and key actions are edges;
// Down and Shift fields describe buttons currently held.
type Input struct {
	X, Y                       int
	Inside                     bool
	LeftDown, RightDown        bool
	LeftPressed, LeftReleased  bool
	Shift                      bool
	Select, Copy, Move, Rotate bool
	Cancel, Pause, Undo, Redo  bool
	Building                   sim.Kind
}

type Controller struct {
	Editor             sim.Editor
	Selected           sim.Kind
	Direction          sim.Direction
	Selection          *sim.Rect
	Group              *sim.Group
	Moving, Selecting  bool
	Dragging, Removing bool
	StartX, StartY     int
	Message            string
	suppressMouse      bool
}

func New() Controller {
	return Controller{
		Editor: sim.Editor{World: sim.Demo()}, Selected: sim.Belt,
		Message: "Demo running. Q selects groups; 1-4 choose a building.",
	}
}

func (controller *Controller) cancel(input Input) {
	controller.Selection, controller.Group = nil, nil
	controller.Moving, controller.Selecting, controller.Dragging, controller.Removing = false, false, false, false
	// Cancelling a drag must not turn the still-held button into painting.
	controller.suppressMouse = input.LeftDown || input.RightDown
}

func (controller *Controller) Update(input Input) {
	if !input.LeftDown && !input.RightDown {
		controller.suppressMouse = false
	}
	if input.Cancel {
		controller.cancel(input)
		controller.Message = "Selection/preview cancelled. The factory is unchanged."
		return
	}
	if input.Pause {
		controller.cancel(input)
		controller.Editor.TogglePause()
		controller.Message = "Resuming commits edits and clears undo/redo."
		return
	}
	if input.Undo || input.Redo {
		controller.cancel(input)
		if input.Redo {
			controller.Message = "No edit to redo in this paused session."
			if controller.Editor.Redo() {
				controller.Message = "Edit redone."
			}
		} else {
			controller.Message = "No edit to undo in this paused session."
			if controller.Editor.Undo() {
				controller.Message = "Edit undone."
			}
		}
		return
	}
	if input.Building >= sim.Miner && input.Building <= sim.Chest {
		controller.cancel(input)
		controller.Selected = input.Building
		controller.Message = "Paint buildings with LMB; R rotates placement."
		return
	}
	if input.Select {
		selecting := !controller.Selecting
		controller.cancel(input)
		controller.Selecting = selecting
		if selecting {
			controller.Editor.Paused = true
			controller.Message = "Drag a rectangle, then C to copy or X to move its buildings."
		} else {
			controller.Message = "Selection mode off. LMB paints buildings."
		}
		return
	}
	if input.Copy || input.Move {
		if controller.Selection == nil || controller.Dragging {
			controller.Message = "Press Q and drag a selection first."
			return
		}
		group, err := controller.Editor.World.Capture(*controller.Selection)
		if err != nil {
			controller.Message = err.Error()
			return
		}
		controller.Group, controller.Moving = &group, input.Move
		controller.Editor.Paused = true
		controller.suppressMouse = input.LeftDown || input.RightDown
		controller.Message = "LMB places the group; R rotates; Escape cancels."
		return
	}
	if input.Rotate {
		if controller.Group != nil {
			rotated := controller.Group.Rotate()
			controller.Group = &rotated
		} else {
			controller.Direction = (controller.Direction + 1) % 4
		}
	}
	if controller.suppressMouse {
		return
	}
	if controller.Group != nil {
		if input.LeftPressed && input.Inside {
			if err := controller.Editor.PlaceGroup(*controller.Group, input.X, input.Y, controller.Moving); err != nil {
				controller.Message = err.Error()
			} else if controller.Moving {
				rectangle := sim.NewRect(input.X, input.Y, input.X+controller.Group.Width-1, input.Y+controller.Group.Height-1)
				controller.Selection, controller.Group, controller.Moving = &rectangle, nil, false
				controller.Message = "Group moved. Items and processing progress preserved."
			} else {
				controller.Message = "Group copied with empty machines. Click to place another; Escape exits."
			}
		}
		return
	}
	if controller.Dragging {
		if input.LeftReleased {
			controller.Dragging = false
			if !input.Inside {
				controller.Message = "Rectangle cancelled outside the map."
				return
			}
			rectangle := sim.NewRect(controller.StartX, controller.StartY, input.X, input.Y)
			if controller.Removing {
				if controller.Editor.Edit(func(world *sim.World) bool {
					return world.RemoveRect(rectangle.X0, rectangle.Y0, rectangle.X1, rectangle.Y1)
				}) {
					controller.Selection = nil
					controller.Message = "Bulk removal complete. Z undoes; Y redoes."
				} else {
					controller.Message = "No buildings in that rectangle."
				}
			} else if _, err := controller.Editor.World.Capture(rectangle); err != nil {
				controller.Selection = nil
				controller.Message = err.Error()
			} else {
				controller.Selection = &rectangle
				controller.Message = fmt.Sprintf("Selected %dx%d area. C copies; X moves; R rotates the preview.", rectangle.X1-rectangle.X0+1, rectangle.Y1-rectangle.Y0+1)
			}
		}
		return
	}
	if input.Inside && input.LeftPressed && (input.Shift || controller.Selecting) {
		controller.Dragging, controller.Removing = true, input.Shift
		controller.StartX, controller.StartY = input.X, input.Y
		return
	}
	if controller.Selecting {
		return
	}
	if input.Inside && input.LeftDown && !input.Shift {
		if controller.Editor.Edit(func(world *sim.World) bool {
			return world.Place(input.X, input.Y, controller.Selected, controller.Direction)
		}) {
			controller.Message = "Placed. Space runs your factory; Z undoes; Y redoes."
		} else if input.LeftPressed {
			if err := controller.Editor.World.PlacementError(input.X, input.Y, controller.Selected); err != nil {
				controller.Message = err.Error()
			}
		}
	}
	if input.Inside && input.RightDown {
		controller.Editor.Edit(func(world *sim.World) bool { return world.RemoveRect(input.X, input.Y, input.X, input.Y) })
	}
}
