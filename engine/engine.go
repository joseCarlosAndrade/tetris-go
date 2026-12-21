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

	BaseTickInterval float32 = 0.8  // seconds per gravity tick at level 1
	MinTickInterval  float32 = 0.05 // fastest gravity tick at high levels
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
	pieceBag *pc.PieceBag
	CurrentPiece pc.UniversalPiece
	CurrentX int32
	CurrentY int32
	NextPiece pc.UniversalPiece
	BufferPiece pc.UniversalPiece
	bufferUsed bool
	level int
	score int
	linesCleared int
	tickInterval float32
	tickAccumulator float32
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

	bag := pc.NewPieceBag()

	engine := &Engine{
		grid: grid,
		scWidth: RWidth,
		scHeight: RHeight,
		vScWidht: RWidth/int32(pc.BlockWidth),
		vScHeight: RHeight/int32(pc.BlockWidth),
		PieceContainer: pc.NewContainer(),
		pieceBag: bag,
		CurrentPiece: bag.Next(),
		CurrentX: 3,
		CurrentY: 0,
		NextPiece: bag.Next(),
		level: 1,
		tickInterval: TickIntervalForLevel(1),
	}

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

func (eng *Engine) GetCurrentPiece() pc.UniversalPiece {
	return eng.CurrentPiece
}

func (eng *Engine) GetCurrentPiecePos() (int32, int32) {
	return eng.CurrentX, eng.CurrentY
}

// GetGhostPieceY returns the lowest valid Y coordinate for CurrentPiece at CurrentX.
func (eng *Engine) GetGhostPieceY() int32 {
	if eng.CurrentPiece == nil {
		return eng.CurrentY
	}
	y := eng.CurrentY
	for eng.canPlace(eng.CurrentPiece, eng.CurrentX, y+1) {
		y++
	}
	return y
}

func (eng *Engine) GetNextPiece() pc.UniversalPiece {
	return eng.NextPiece
}

func (eng *Engine) GetBufferPiece() pc.UniversalPiece {
	return eng.BufferPiece
}

func (eng *Engine) AdvancePiece() {
	eng.CurrentPiece = eng.NextPiece
	eng.NextPiece = eng.pieceBag.Next()
	eng.CurrentX = 3
	eng.CurrentY = 0
	eng.bufferUsed = false
}

func (eng *Engine) HoldCurrentPiece() {
	if eng.bufferUsed || eng.CurrentPiece == nil {
		return
	}
	if eng.BufferPiece == nil {
		eng.BufferPiece = eng.CurrentPiece
		eng.AdvancePiece()
	} else {
		eng.CurrentPiece, eng.BufferPiece = eng.BufferPiece, eng.CurrentPiece
		eng.CurrentX = 3
		eng.CurrentY = 0
	}
	eng.bufferUsed = true
	eng.tickAccumulator = 0
}

func (eng *Engine) canPlace(piece pc.UniversalPiece, x, y int32) bool {
	for _, block := range piece.GetPieces() {
		gx := x + int32(block.X)
		gy := y + int32(block.Y)
		if gx < 0 || gx >= int32(VWidth) || gy < 0 || gy >= int32(VHeight) {
			return false
		}
		if eng.PieceContainer.Grid[gy][gx].Occupied {
			return false
		}
	}
	return true
}

// TickIntervalForLevel returns the gravity tick interval (in seconds) for a given level.
func TickIntervalForLevel(level int) float32 {
	if level < 1 {
		level = 1
	}
	interval := BaseTickInterval - float32(level-1)*0.07
	if interval < MinTickInterval {
		return MinTickInterval
	}
	return interval
}

func (eng *Engine) SetLevel(level int) {
	if level < 1 {
		level = 1
	}
	eng.level = level
	eng.tickInterval = TickIntervalForLevel(level)
}

func (eng *Engine) GetLevel() int {
	return eng.level
}

func (eng *Engine) GetScore() int {
	return eng.score
}

func (eng *Engine) GetLinesCleared() int {
	return eng.linesCleared
}

func (eng *Engine) addScore(cleared int) {
	basePoints := [...]int{0, 100, 300, 500, 800}
	points := 0
	if cleared >= 1 && cleared < len(basePoints) {
		points = basePoints[cleared]
	} else if cleared >= len(basePoints) {
		points = basePoints[len(basePoints)-1]
	}
	eng.score += points * eng.level
	eng.linesCleared += cleared

	newLevel := eng.linesCleared/10 + 1
	if newLevel > eng.level {
		eng.SetLevel(newLevel)
	}
}

func (eng *Engine) GetTickInterval() float32 {
	return eng.tickInterval
}

// update advances the gravity timer by dt seconds and runs game ticks when due.
// called every render frame while input continues to be polled at full framerate.
func (eng *Engine) Update(dt float32) {
	eng.tickAccumulator += dt
	for eng.tickAccumulator >= eng.tickInterval {
		eng.tickAccumulator -= eng.tickInterval
		eng.step()
	}
}

// step executes a single gravity tick.
func (eng *Engine) step() {
	if eng.CurrentPiece == nil {
		return
	}
	if eng.canPlace(eng.CurrentPiece, eng.CurrentX, eng.CurrentY+1) {
		eng.CurrentY++
		return
	}
	// collision with bottom or locked blocks: lock piece, clear full rows, and spawn next
	eng.PieceContainer.InsertPiece(eng.CurrentPiece, eng.CurrentX, eng.CurrentY)
	if cleared := eng.PieceContainer.ClearFullRows(); cleared > 0 {
		eng.addScore(cleared)
	}
	eng.AdvancePiece()
}

type InputAction int

const (
	ActionLeft InputAction = iota
	ActionRight
	ActionDown
	ActionUp
	ActionHold
)

func (eng *Engine) HandleInput(action InputAction) {
	if eng.CurrentPiece == nil {
		return
	}

	switch action {
	case ActionLeft:
		if eng.canPlace(eng.CurrentPiece, eng.CurrentX-1, eng.CurrentY) {
			eng.CurrentX--
		}
	case ActionRight:
		if eng.canPlace(eng.CurrentPiece, eng.CurrentX+1, eng.CurrentY) {
			eng.CurrentX++
		}
	case ActionDown:
		if eng.canPlace(eng.CurrentPiece, eng.CurrentX, eng.CurrentY+1) {
			eng.CurrentY++
			eng.tickAccumulator = 0
		}
	case ActionUp:
		eng.CurrentPiece.RotateClockwise()
		// try in-place first, then simple horizontal wall kicks
		kicks := []int32{0, -1, 1, -2, 2}
		placed := false
		for _, dx := range kicks {
			if eng.canPlace(eng.CurrentPiece, eng.CurrentX+dx, eng.CurrentY) {
				eng.CurrentX += dx
				placed = true
				break
			}
		}
		if !placed {
			eng.CurrentPiece.RotateCounterclockwise()
		}
	case ActionHold:
		eng.HoldCurrentPiece()
	}
}