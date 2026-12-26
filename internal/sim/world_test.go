package sim

import "testing"

func TestDemoProducesPlates(t *testing.T) {
	world := Demo()
	for range 400 {
		world.Step()
	}
	if world.DeliveredPlates < 5 {
		t.Fatalf("only %d plates", world.DeliveredPlates)
	}
}
func TestPlacement(t *testing.T) {
	var world World
	if world.Place(-1, 0, Belt, East) || world.Place(0, 0, Miner, East) {
		t.Fatal("invalid placement accepted")
	}
	if !world.Place(2, 6, Miner, East) || world.Place(2, 6, Belt, East) {
		t.Fatal("placement or overlap incorrect")
	}
}
func TestTransferOneTileAndBackpressure(t *testing.T) {
	var world World
	for x := 0; x < 3; x++ {
		world.Place(x, 0, Belt, East)
	}
	world.Cells[0].Item = Ore
	world.Step()
	if world.Cells[1].Item != Ore || world.Cells[2].Item != None {
		t.Fatal("item must move exactly one tile")
	}
	world.Step()
	world.Step()
	if world.Cells[2].Item != Ore {
		t.Fatal("blocked item lost")
	}
}
func TestMergeConservesItems(t *testing.T) {
	var world World
	world.Place(0, 1, Belt, East)
	world.Place(1, 0, Belt, South)
	world.Place(1, 1, Belt, East)
	world.Cells[Width].Item = Ore
	world.Cells[1].Item = Ore
	world.Step()
	count := 0
	for _, building := range world.Cells {
		if building.Item == Ore {
			count++
		}
	}
	if count != 2 {
		t.Fatalf("merge lost items: %d", count)
	}
}
func TestFurnaceTiming(t *testing.T) {
	var world World
	world.Place(0, 0, Furnace, East)
	world.Cells[0].Item = Ore
	for range 2*TicksPerSecond - 1 {
		world.Step()
	}
	if world.Cells[0].Item != Ore {
		t.Fatal("smelted too soon")
	}
	world.Step()
	if world.Cells[0].Item != Plate {
		t.Fatal("did not smelt")
	}
}
func TestBulkUndoAndCommit(t *testing.T) {
	editor := Editor{World: Demo()}
	before := editor.World
	if !editor.Edit(func(world *World) bool { return world.RemoveRect(14, 8, 4, 8) }) || !editor.Paused {
		t.Fatal("bulk edit failed")
	}
	if !editor.Undo() || editor.World != before {
		t.Fatal("undo did not restore complete state")
	}
	editor.Edit(func(world *World) bool { return world.RemoveRect(-10, -10, 30, 30) })
	editor.TogglePause()
	if editor.Undo() {
		t.Fatal("undo must not cross simulation time")
	}
}
func TestDeterminism(t *testing.T) {
	firstWorld, secondWorld := Demo(), Demo()
	for range 1000 {
		firstWorld.Step()
		secondWorld.Step()
	}
	if firstWorld != secondWorld {
		t.Fatal("nondeterministic simulation")
	}
}
