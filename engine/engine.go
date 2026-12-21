package engine

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	pc "github.com/joseCarlosAndrade/tetris-go/pieces"
)

// controls the game logic and the rule here

// holds the engine, the position of every piece, the state of the game

// responsible for converting the blocks virtual position to/from real position
// every piece of grid, block, unit is in virtual position

const (
	RWidth  = 640
	RHeight  = 640
	VWidth float32 = 10
	VHeight float32 = 20
	VHeightNotVisible float32 = 20
)

var (
	GridColor = rl.NewColor(170, 170, 170, 200)
	DebugGridColor = rl.NewColor(40, 40, 40, 200)
)

type Grid struct {
	VX0 float32 // virtual virtual bc the grid position will always start at 0, 0  for the pieces
	VY0 float32

	VWidth float32
	VHeight float32
	VHeightNotVisible float32
	Color rl.Color
}

type Engine struct {
	grid * Grid // visual effect, plot first
	PieceContainer *pc.Container
	scWidth int32
	scHeight int32
	vScWidht int32
	vScHeight int32
	debugShowcase *debugPiecesShowcase // DEBUG: remove with engine/debug_pieces.go
}

func NewGameEngine() *Engine{
	grid := &Grid {
		VX0: 4,
		VY0: 3,
		VWidth: VWidth,
		VHeight: VHeight,
		VHeightNotVisible: VHeightNotVisible,

	}

	engine := &Engine{
		grid: grid,
		scWidth: RWidth,
		scHeight: RHeight,
		vScWidht: RWidth/int32(pc.BlockWidth),
		vScHeight: RHeight/int32(pc.BlockWidth),
		PieceContainer: pc.NewContainer(),
	}

	// DEBUG: remove with engine/debug_pieces.go
	engine.initDebugPiecesShowcase()

	return engine
}

// returns virtual width and height on that order
func (eng * Engine) GetVirtualDim() (int32, int32) {
	return eng.vScWidht, eng.vScHeight 
}

func (eng *Engine) GetGrid() *Grid {
	return eng.grid
}

func (eng *Engine) GetPieceContainer() *pc.Container {
	return eng.PieceContainer
}