// Package sim owns factory rules. It intentionally has no graphics dependency.
package sim

import "fmt"

const Width, Height = 24, 16

// TicksPerSecond measures simulation time, independently of rendered frames.
// Each call to World.Step advances exactly 1/20 second of simulation time.
const TicksPerSecond = 20

const minerProductionTicks = TicksPerSecond
const furnaceProcessingTicks = 2 * TicksPerSecond

type Kind uint8

const (
	Empty Kind = iota
	Miner
	Belt
	Furnace
	Chest
)

type Item uint8

const (
	None Item = iota
	Ore
	Plate
)

type Direction uint8

const (
	East Direction = iota
	South
	West
	North
)

func (direction Direction) Delta() (int, int) { // returns new x,y coordinates as a delta from a direction
	switch direction % 4 {
	case East:
		return 1, 0
	case South:
		return 0, 1
	case West:
		return -1, 0
	default:
		return 0, -1
	}
}

type Building struct {
	Kind            Kind
	Direction       Direction
	Item            Item
	ProcessingTicks int
}

// World stores one bounded factory in a flat, row-major array: index = y*Width+x.
// Arrays are copied by value, so editor snapshots own independent cell storage.
// Runtime-sized maps would need explicit cloning and equality for those snapshots.
type World struct {
	Cells           [Width * Height]Building
	ElapsedTicks    uint64
	DeliveredPlates int
}

func Inside(x, y int) bool {
	return x >= 0 && y >= 0 && x < Width && y < Height // validate if cursor has a valid position
}

func HasOre(x, y int) bool {
	return x >= 2 && x <= 5 && y >= 6 && y <= 9 // This is an hardcoded 3x3 square of ore, i think theres a need for a cell object, which would have "ground" information and buildings, could be an exercice
}

func (world *World) At(x, y int) Building { // returns cell content at x,y, returns a new building if off-grid, why not null?
	if !Inside(x, y) {
		return Building{}
	}
	return world.Cells[y*Width+x]
}

func (world *World) Place(x, y int, kind Kind, direction Direction) bool { // write cell content, with output direction
	if world.PlacementError(x, y, kind) != nil {
		return false
	}
	world.Cells[y*Width+x] = Building{Kind: kind, Direction: direction % 4}
	return true
}

func (world *World) PlacementError(x, y int, kind Kind) error {
	if !Inside(x, y) {
		return fmt.Errorf("placement must be inside the map")
	}
	if kind < Miner || kind > Chest {
		return fmt.Errorf("select a building first")
	}
	if world.At(x, y).Kind != Empty {
		return fmt.Errorf("tile (%d, %d) is occupied", x, y)
	}
	if kind == Miner && !HasOre(x, y) {
		return fmt.Errorf("miner needs an ore deposit at (%d, %d)", x, y)
	}
	return nil
}

// RemoveRect is inclusive and accepts a drag in any direction.
func (world *World) RemoveRect(x0, y0, x1, y1 int) bool {
	if x0 > x1 {
		x0, x1 = x1, x0
	}
	if y0 > y1 {
		y0, y1 = y1, y0
	}
	changed := false
	for y := max(0, y0); y <= min(Height-1, y1); y++ {
		for x := max(0, x0); x <= min(Width-1, x1); x++ {
			cellIndex := y*Width + x
			if world.Cells[cellIndex].Kind != Empty {
				world.Cells[cellIndex] = Building{} // deletes cell content by setting a new building?
				changed = true
			}
		}
	}
	return changed
}

// Step uses a snapshot for transfers: an item moves at most one tile per tick.
// Contention is resolved in row-major order, deterministically, without loss.
func (world *World) Step() {
	world.ElapsedTicks++
	for cellIndex := range world.Cells {
		building := &world.Cells[cellIndex]
		if building.Kind == Miner && building.Item == None { // maybe this should be exercices, but each cell should call something like cell.process, and that class owns how it gets processed instead of world hold all the logic
			building.ProcessingTicks++
			if building.ProcessingTicks >= minerProductionTicks {
				building.Item = Ore
				building.ProcessingTicks = 0
			}
		}
		if building.Kind == Furnace && building.Item == Ore {
			building.ProcessingTicks++
			if building.ProcessingTicks >= furnaceProcessingTicks {
				building.Item = Plate
				building.ProcessingTicks = 0
			}
		}
	}
	// Read sources from the same snapshot so a newly received item cannot move
	// again this tick. Check live destinations too, so competing sources cannot
	// both fill the same tile.
	beforeTransfers := world.Cells // same idea as above cell.pushItems, then each implementation owns the logic of pushing and accepting items
	for sourceIndex, building := range beforeTransfers {
		if building.Item == None || building.Kind == Chest || (building.Kind == Furnace && building.Item != Plate) {
			continue
		}
		offsetX, offsetY := building.Direction.Delta()
		destinationX := sourceIndex%Width + offsetX
		destinationY := sourceIndex/Width + offsetY
		if !Inside(destinationX, destinationY) {
			continue
		}
		destinationIndex := destinationY*Width + destinationX
		destinationBuilding := &world.Cells[destinationIndex]
		if beforeTransfers[destinationIndex].Item != None || destinationBuilding.Item != None {
			continue
		}
		acceptsItem := destinationBuilding.Kind == Belt ||
			(destinationBuilding.Kind == Furnace && building.Item == Ore) ||
			(destinationBuilding.Kind == Chest && building.Item == Plate)
		if !acceptsItem {
			continue
		}
		world.Cells[sourceIndex].Item = None
		if destinationBuilding.Kind == Chest {
			world.DeliveredPlates++
		} else {
			destinationBuilding.Item = building.Item
		}
	}
}

func Demo() World { // hardcoded base factory setup.
	var world World
	world.Place(4, 8, Miner, East)
	for x := 5; x <= 8; x++ {
		world.Place(x, 8, Belt, East)
	}
	world.Place(9, 8, Furnace, East)
	for x := 10; x <= 13; x++ {
		world.Place(x, 8, Belt, East)
	}
	world.Place(14, 8, Chest, East)
	return world
}
