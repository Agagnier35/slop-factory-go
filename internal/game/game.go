// Package game adapts input and drawing to the independent simulation.
package game

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"slop-factory/internal/controls"
	"slop-factory/internal/sim"
)

// UpdatesPerSecond is the fixed input/update rate configured at startup.
// Draw runs separately at the display's frame rate.
const UpdatesPerSecond = 60

// The update rate must be a positive multiple of the simulation rate.
const updatesPerSimulationTick = UpdatesPerSecond / sim.TicksPerSecond

const tileSize = 40
const gridLeft, gridTop = 36, 168
const screenWidth, screenHeight = 1032, 838

var textColor = color.RGBA{218, 230, 225, 255}
var validPlacementColor = color.RGBA{115, 230, 172, 255}
var invalidPlacementColor = color.RGBA{255, 123, 112, 255}
var selectionColor = color.RGBA{125, 192, 255, 255}
var buildingColors = map[sim.Kind]color.RGBA{
	sim.Miner:   {211, 164, 78, 255},
	sim.Belt:    {85, 130, 143, 255},
	sim.Furnace: {215, 112, 74, 255},
	sim.Chest:   {109, 177, 136, 255},
}
var buildingNames = []string{"", "MINER", "BELT", "FURNACE", "DEPOT"}

type Game struct {
	controls                      controls.Controller
	updateCount, smokeUpdateLimit int
}

func New(smokeUpdateLimit int) *Game {
	if updatesPerSimulationTick < 1 || UpdatesPerSecond%sim.TicksPerSecond != 0 {
		panic("game update rate must be a positive multiple of the simulation rate")
	}
	return &Game{controls: controls.New(), smokeUpdateLimit: smokeUpdateLimit}
}

func cursorTile() (int, int, bool) {
	x, y := ebiten.CursorPosition()
	if x < gridLeft || y < gridTop {
		return -1, -1, false
	}
	x = (x - gridLeft) / tileSize
	y = (y - gridTop) / tileSize
	return x, y, sim.Inside(x, y)
}

func (game *Game) Update() error {
	game.updateCount++
	if game.smokeUpdateLimit > 0 && game.updateCount > game.smokeUpdateLimit {
		return ebiten.Termination
	}
	x, y, inside := cursorTile()
	input := controls.Input{
		X: x, Y: y, Inside: inside,
		LeftDown:     ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft),
		RightDown:    ebiten.IsMouseButtonPressed(ebiten.MouseButtonRight),
		LeftPressed:  inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft),
		LeftReleased: inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft),
		Shift:        ebiten.IsKeyPressed(ebiten.KeyShiftLeft) || ebiten.IsKeyPressed(ebiten.KeyShiftRight),
		Select:       inpututil.IsKeyJustPressed(ebiten.KeyQ),
		Copy:         inpututil.IsKeyJustPressed(ebiten.KeyC),
		Move:         inpututil.IsKeyJustPressed(ebiten.KeyX),
		Rotate:       inpututil.IsKeyJustPressed(ebiten.KeyR),
		Cancel:       inpututil.IsKeyJustPressed(ebiten.KeyEscape),
		Pause:        inpututil.IsKeyJustPressed(ebiten.KeySpace),
		Undo:         inpututil.IsKeyJustPressed(ebiten.KeyZ),
		Redo:         inpututil.IsKeyJustPressed(ebiten.KeyY),
	}
	for buildingIndex, key := range []ebiten.Key{ebiten.Key1, ebiten.Key2, ebiten.Key3, ebiten.Key4} {
		if inpututil.IsKeyJustPressed(key) {
			input.Building = sim.Kind(buildingIndex + 1)
		}
	}
	game.controls.Update(input)
	// These are fixed engine updates, not rendered frames. At 60 updates/second,
	// every third update advances one 50 ms simulation tick, regardless of FPS.
	if !game.controls.Editor.Paused && game.updateCount%updatesPerSimulationTick == 0 {
		game.controls.Editor.World.Step()
	}
	return nil
}

func drawLabel(screen *ebiten.Image, text string, x, y int) {
	ebitenutil.DebugPrintAt(screen, text, x, y)
}

func drawBuilding(screen *ebiten.Image, x, y int, building sim.Building, ghost bool) {
	pixelX, pixelY := float32(gridLeft+x*tileSize), float32(gridTop+y*tileSize)
	base := buildingColors[building.Kind]
	var fill color.Color = base
	if ghost {
		fill = color.NRGBA{R: base.R, G: base.G, B: base.B, A: 150}
	}
	vector.FillRect(screen, pixelX+4, pixelY+4, tileSize-9, tileSize-9, fill, false)
	drawLabel(screen, []string{"", "M", "B", "F", "D"}[building.Kind], int(pixelX+9), int(pixelY+6))
	offsetX, offsetY := building.Direction.Delta()
	arrowX, arrowY := pixelX+25, pixelY+25
	vector.StrokeLine(screen, arrowX, arrowY, arrowX+float32(offsetX)*9, arrowY+float32(offsetY)*9, 2, textColor, false)
	vector.FillRect(screen, arrowX+float32(offsetX)*9, arrowY+float32(offsetY)*9, 2, 2, textColor, false)
	if building.Item != sim.None {
		itemColor := color.RGBA{246, 191, 73, 255}
		if building.Item == sim.Plate {
			itemColor = color.RGBA{202, 235, 242, 255}
		}
		vector.FillRect(screen, pixelX+12, pixelY+27, 4, 4, itemColor, false)
	}
}

func drawRectangleOutline(screen *ebiten.Image, rectangle sim.Rect, outlineColor color.Color) {
	vector.StrokeRect(screen, float32(gridLeft+rectangle.X0*tileSize), float32(gridTop+rectangle.Y0*tileSize), float32((rectangle.X1-rectangle.X0+1)*tileSize), float32((rectangle.Y1-rectangle.Y0+1)*tileSize), 2, outlineColor, false)
}

func (game *Game) Draw(screen *ebiten.Image) {
	controller := &game.controls
	world := &controller.Editor.World
	screen.Fill(color.RGBA{18, 26, 32, 255})
	drawLabel(screen, "S L O P   F A C T O R Y   /   FIRST SHIFT", gridLeft, 18)
	state := "RUNNING"
	if controller.Editor.Paused {
		state = "PAUSED / EDIT SESSION"
	}
	drawLabel(screen, fmt.Sprintf("%s     PLATES DELIVERED: %d     TIME: %.1fs", state, world.DeliveredPlates, float64(world.ElapsedTicks)/sim.TicksPerSecond), gridLeft, 42)
	drawLabel(screen, fmt.Sprintf("[1] Miner   [2] Belt   [3] Furnace   [4] Depot     Selected: %s %s", buildingNames[controller.Selected], []string{"EAST", "SOUTH", "WEST", "NORTH"}[controller.Direction]), gridLeft, 66)
	drawLabel(screen, "LMB paint | RMB remove | Shift+drag bulk remove | Space pause/run | Z undo | Y redo", gridLeft, 88)
	drawLabel(screen, "Q select + drag | C copy | X move | R rotate placement/group | Escape cancel", gridLeft, 106)
	drawLabel(screen, controller.Message, gridLeft, 126)
	for y := 0; y < sim.Height; y++ {
		for x := 0; x < sim.Width; x++ {
			pixelX, pixelY := float32(gridLeft+x*tileSize), float32(gridTop+y*tileSize)
			ground := color.RGBA{31, 43, 48, 255}
			if (x+y)%2 == 0 {
				ground = color.RGBA{33, 46, 51, 255}
			}
			if sim.HasOre(x, y) {
				ground = color.RGBA{78, 65, 45, 255}
			}
			vector.FillRect(screen, pixelX, pixelY, tileSize-1, tileSize-1, ground, false)
			building := world.At(x, y)
			if building.Kind == sim.Empty {
				if sim.HasOre(x, y) {
					drawLabel(screen, ".", int(pixelX+18), int(pixelY+10))
				}
				continue
			}
			drawBuilding(screen, x, y, building, false)
		}
	}
	if controller.Selection != nil {
		drawRectangleOutline(screen, *controller.Selection, selectionColor)
	}
	x, y, inside := cursorTile()
	hint := "BUILD: choose 1-4, or Q to select a group."
	if controller.Group != nil {
		group := controller.Group
		mode := "COPY (empty machines)"
		if controller.Moving {
			mode = "MOVE (keeps contents)"
		}
		_, err := world.PreviewGroup(*group, x, y, controller.Moving)
		stroke := validPlacementColor
		hint = mode + " / VALID: click to place; R rotates around the preview's top-left."
		if err != nil {
			stroke = invalidPlacementColor
			hint = mode + " / BLOCKED: " + err.Error()
		}
		if inside {
			for groupY := 0; groupY < group.Height; groupY++ {
				for groupX := 0; groupX < group.Width; groupX++ {
					building := group.Cells[groupY*group.Width+groupX]
					if building.Kind == sim.Empty || !sim.Inside(x+groupX, y+groupY) {
						continue
					}
					if !controller.Moving {
						building.Item, building.ProcessingTicks = sim.None, 0
					}
					drawBuilding(screen, x+groupX, y+groupY, building, true)
					drawRectangleOutline(screen, sim.NewRect(x+groupX, y+groupY, x+groupX, y+groupY), stroke)
				}
			}
			drawRectangleOutline(screen, sim.NewRect(x, y, min(sim.Width-1, x+group.Width-1), min(sim.Height-1, y+group.Height-1)), stroke)
		}
	} else if controller.Dragging {
		hint = "SELECT: release inside the map to finish."
		stroke := selectionColor
		if controller.Removing {
			hint = "REMOVE: release inside the map to remove this rectangle."
			stroke = invalidPlacementColor
		}
		if inside {
			drawRectangleOutline(screen, sim.NewRect(controller.StartX, controller.StartY, x, y), stroke)
		} else {
			hint = "Release outside the map to cancel this rectangle."
		}
	} else if controller.Selecting {
		hint = "SELECT: drag a rectangle; C copies; X moves; Q exits selection mode."
	} else if inside {
		stroke := validPlacementColor
		hint = "VALID: click/drag to build."
		if err := world.PlacementError(x, y, controller.Selected); err != nil {
			stroke = invalidPlacementColor
			hint = "BLOCKED: " + err.Error()
		} else {
			drawBuilding(screen, x, y, sim.Building{Kind: controller.Selected, Direction: controller.Direction}, true)
		}
		drawRectangleOutline(screen, sim.NewRect(x, y, x, y), stroke)
	}
	drawLabel(screen, hint, gridLeft, 146)
	drawLabel(screen, "M miner (ore ground)  >  B belt  >  F furnace (2s)  >  D depot (plates only)", gridLeft, 816)
}

func (*Game) Layout(int, int) (int, int) {
	return screenWidth, screenHeight
}
