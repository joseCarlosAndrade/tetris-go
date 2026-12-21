package screen

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
	eng "github.com/joseCarlosAndrade/tetris-go/engine"
	pc "github.com/joseCarlosAndrade/tetris-go/pieces"
)

// screen interface
// holds-> the game engine (which provides access to the blocks container)
// access-> keyboard inputs
// plots everything, no game logic here.
// accepts keyboard, sends signal to the game engine, returns the new grid sate, plots
// no logic here!!

type Screen struct {
	Engine *eng.Engine
	VWidth int32
	VHeight int32
}

func NewScreen() *Screen {
	eng := eng.NewGameEngine()
	virtualWidht, virtualHeight := eng.GetVirtualDim()

	return &Screen{

		Engine: eng,
		VWidth: virtualWidht,
		VHeight: virtualHeight,
	}
}

func (s *Screen) InitScreen() {
	rl.InitWindow(eng.RWidth, eng.RHeight, "tetris!")

	rl.SetWindowMinSize(eng.RWidth, eng.RHeight)
	rl.SetWindowMaxSize(eng.RWidth, eng.RHeight)

	rl.SetTargetFPS(60)
}

func (s *Screen) Exit() {

	defer rl.CloseWindow()

}

func (s *Screen) StartGame() {
	for !rl.WindowShouldClose() {
		s.handleInput()
		s.Engine.Update(rl.GetFrameTime())

		rl.BeginDrawing()

		rl.ClearBackground(rl.Black)

		// draw debug grid
		s.drawDebugGrid()

		// draw actual grid
		s.drawGrid()

		// draw pieces
		s.drawContainerPieces()
		s.drawGhostPiece()
		s.drawCurrentPiece()

		// draw next piece container and piece
		s.drawNextPiece()
		s.drawBufferPiece()
		s.drawScore()

		rl.EndDrawing()

	}
}

func (s *Screen) handleInput() {
	if rl.IsKeyPressed(rl.KeyUp) {
		s.Engine.HandleInput(eng.ActionUp)
	}
	if rl.IsKeyPressed(rl.KeyLeft) || rl.IsKeyPressedRepeat(rl.KeyLeft) {
		s.Engine.HandleInput(eng.ActionLeft)
	}
	if rl.IsKeyPressed(rl.KeyRight) || rl.IsKeyPressedRepeat(rl.KeyRight) {
		s.Engine.HandleInput(eng.ActionRight)
	}
	if rl.IsKeyPressed(rl.KeyDown) || rl.IsKeyPressedRepeat(rl.KeyDown) {
		s.Engine.HandleInput(eng.ActionDown)
	}
	if rl.IsKeyPressed(rl.KeyC) || rl.IsKeyPressed(rl.KeyLeftShift) {
		s.Engine.HandleInput(eng.ActionHold)
	}
}

func (s *Screen) drawDebugGrid() {
	// // rl.DrawRectangle(50, 50, 20, 20, rl.White)
	// rl.DrawRectangleLinesEx(rec, 10, rl.Red)

	vWidht, vHeight := s.VWidth, s.VHeight

	rec := rl.NewRectangle(0, 0, pc.BlockWidth, pc.BlockWidth)

	for range vHeight {
		for range vWidht {
			rl.DrawRectangleRoundedLinesEx(
				rec, 
				pc.BlockRoundess, 
				pc.BlockRoundnessSegment, 
				pc.BlockLineThickness, 
				eng.DebugGridColor)

			rec.X += float32(pc.BlockWidth)

		}

		rec.X = 0
		rec.Y += pc.BlockWidth

	}
}

func (s * Screen) drawGrid() {

	vx0 := s.Engine.GetGrid().VX0*pc.BlockWidth
	vy0 := s.Engine.GetGrid().VY0*pc.BlockWidth
	gridW := int(s.Engine.GetGrid().VWidth)
	gridH := int(s.Engine.GetGrid().VHeight)

	rec := rl.NewRectangle(vx0, vy0, pc.BlockWidth, pc.BlockWidth)

	for  range gridH {
		for  range gridW {
			rl.DrawRectangleRoundedLinesEx(
				rec, 
				pc.BlockRoundess, 
				pc.BlockRoundnessSegment, 
				pc.BlockLineThickness, 
				eng.GridColor)

			rec.X += float32(pc.BlockWidth)

		}

		rec.X = s.Engine.GetGrid().VX0*pc.BlockWidth
		rec.Y += pc.BlockWidth

	}
}

func (s * Screen) drawContainerPieces() {

	containerGrid := s.Engine.GetPieceContainer().Grid


	vx0 := s.Engine.GetGrid().VX0*pc.BlockWidth
	vy0 := s.Engine.GetGrid().VY0*pc.BlockWidth
	gridW := int(s.Engine.GetGrid().VWidth)
	gridH := int(s.Engine.GetGrid().VHeight)

	rec := rl.NewRectangle(vx0, vy0, pc.BlockWidth, pc.BlockWidth)

	for h := range gridH {
		for w:= range gridW {
			block := containerGrid[h][w]
			if block.Occupied {
				rl.DrawRectangleRounded(
					rec, 
					pc.BlockRoundess, 
					pc.BlockRoundnessSegment, 
					block.Color)
				rl.DrawRectangleRoundedLinesEx(
					rec, 
					pc.BlockRoundess, 
					pc.BlockRoundnessSegment-5, 
					pc.BlockLineThickness+1,
					block.BorderColor)
			
			}


			rec.X += float32(pc.BlockWidth)

		}

		rec.X = s.Engine.GetGrid().VX0*pc.BlockWidth
		rec.Y += pc.BlockWidth

	}
}

func (s *Screen) drawGhostPiece() {
	piece := s.Engine.GetCurrentPiece()
	if piece == nil {
		return
	}

	px, py := s.Engine.GetCurrentPiecePos()
	ghostY := s.Engine.GetGhostPieceY()
	if ghostY == py {
		return
	}

	grid := s.Engine.GetGrid()
	vx0 := grid.VX0 * pc.BlockWidth
	vy0 := grid.VY0 * pc.BlockWidth

	for _, block := range piece.GetPieces() {
		if !block.Occupied {
			continue
		}
		rec := rl.NewRectangle(
			vx0+(float32(px)+block.X)*pc.BlockWidth,
			vy0+(float32(ghostY)+block.Y)*pc.BlockWidth,
			pc.BlockWidth,
			pc.BlockWidth,
		)
		rl.DrawRectangleRounded(
			rec,
			pc.BlockRoundess,
			pc.BlockRoundnessSegment,
			rl.Fade(block.Color, 0.18),
		)
		rl.DrawRectangleRoundedLinesEx(
			rec,
			pc.BlockRoundess,
			pc.BlockRoundnessSegment-5,
			pc.BlockLineThickness+1,
			rl.Fade(block.BorderColor, 0.45),
		)
	}
}

func (s *Screen) drawCurrentPiece() {
	piece := s.Engine.GetCurrentPiece()
	if piece == nil {
		return
	}

	px, py := s.Engine.GetCurrentPiecePos()
	grid := s.Engine.GetGrid()
	vx0 := grid.VX0 * pc.BlockWidth
	vy0 := grid.VY0 * pc.BlockWidth

	for _, block := range piece.GetPieces() {
		if !block.Occupied {
			continue
		}
		rec := rl.NewRectangle(
			vx0+(float32(px)+block.X)*pc.BlockWidth,
			vy0+(float32(py)+block.Y)*pc.BlockWidth,
			pc.BlockWidth,
			pc.BlockWidth,
		)
		rl.DrawRectangleRounded(
			rec,
			pc.BlockRoundess,
			pc.BlockRoundnessSegment,
			block.Color,
		)
		rl.DrawRectangleRoundedLinesEx(
			rec,
			pc.BlockRoundess,
			pc.BlockRoundnessSegment-5,
			pc.BlockLineThickness+1,
			block.BorderColor,
		)
	}
}

func (s *Screen) drawNextPiece() {
	grid := s.Engine.GetGrid()

	// place the next-piece container to the right of the main grid
	boxVX0 := grid.VX0 + grid.VWidth + 2
	boxVY0 := grid.VY0
	boxVW := float32(6)
	boxVH := float32(4)

	boxX := boxVX0 * pc.BlockWidth
	boxY := boxVY0 * pc.BlockWidth
	boxW := boxVW * pc.BlockWidth
	boxH := boxVH * pc.BlockWidth

	rl.DrawText("NEXT", int32(boxX), int32(boxY-pc.BlockWidth), 16, eng.GridColor)

	containerRec := rl.NewRectangle(boxX, boxY, boxW, boxH)
	rl.DrawRectangleRoundedLinesEx(
		containerRec,
		0.15,
		pc.BlockRoundnessSegment,
		pc.BlockLineThickness+1,
		eng.GridColor,
	)

	nextPiece := s.Engine.GetNextPiece()
	if nextPiece == nil {
		return
	}
	pieceOffsetX := boxX + 1.0*pc.BlockWidth
	pieceOffsetY := boxY + 1.0*pc.BlockWidth

	for _, block := range nextPiece.GetPieces() {
		if !block.Occupied {
			continue
		}
		rec := rl.NewRectangle(
			pieceOffsetX+block.X*pc.BlockWidth,
			pieceOffsetY+block.Y*pc.BlockWidth,
			pc.BlockWidth,
			pc.BlockWidth,
		)
		rl.DrawRectangleRounded(
			rec,
			pc.BlockRoundess,
			pc.BlockRoundnessSegment,
			block.Color,
		)
		rl.DrawRectangleRoundedLinesEx(
			rec,
			pc.BlockRoundess,
			pc.BlockRoundnessSegment-5,
			pc.BlockLineThickness+1,
			block.BorderColor,
		)
	}
}

func (s *Screen) drawBufferPiece() {
	grid := s.Engine.GetGrid()

	// place the hold/buffer container below the next-piece container
	boxVX0 := grid.VX0 + grid.VWidth + 2
	boxVY0 := grid.VY0 + 6
	boxVW := float32(6)
	boxVH := float32(4)

	boxX := boxVX0 * pc.BlockWidth
	boxY := boxVY0 * pc.BlockWidth
	boxW := boxVW * pc.BlockWidth
	boxH := boxVH * pc.BlockWidth

	rl.DrawText("HOLD", int32(boxX), int32(boxY-pc.BlockWidth), 16, eng.GridColor)

	containerRec := rl.NewRectangle(boxX, boxY, boxW, boxH)
	rl.DrawRectangleRoundedLinesEx(
		containerRec,
		0.15,
		pc.BlockRoundnessSegment,
		pc.BlockLineThickness+1,
		eng.GridColor,
	)

	bufferPiece := s.Engine.GetBufferPiece()
	if bufferPiece == nil {
		return
	}
	pieceOffsetX := boxX + 1.0*pc.BlockWidth
	pieceOffsetY := boxY + 1.0*pc.BlockWidth

	for _, block := range bufferPiece.GetPieces() {
		if !block.Occupied {
			continue
		}
		rec := rl.NewRectangle(
			pieceOffsetX+block.X*pc.BlockWidth,
			pieceOffsetY+block.Y*pc.BlockWidth,
			pc.BlockWidth,
			pc.BlockWidth,
		)
		rl.DrawRectangleRounded(
			rec,
			pc.BlockRoundess,
			pc.BlockRoundnessSegment,
			block.Color,
		)
		rl.DrawRectangleRoundedLinesEx(
			rec,
			pc.BlockRoundess,
			pc.BlockRoundnessSegment-5,
			pc.BlockLineThickness+1,
			block.BorderColor,
		)
	}
}

func (s *Screen) drawScore() {
	grid := s.Engine.GetGrid()

	x := int32((grid.VX0 + grid.VWidth + 2) * pc.BlockWidth)
	y := int32((grid.VY0 + 12) * pc.BlockWidth)

	rl.DrawText("SCORE", x, y, 16, eng.GridColor)
	rl.DrawText(fmt.Sprintf("%d", s.Engine.GetScore()), x, y+22, 22, rl.White)

	rl.DrawText("LINES", x, y+60, 16, eng.GridColor)
	rl.DrawText(fmt.Sprintf("%d", s.Engine.GetLinesCleared()), x, y+82, 22, rl.White)

	rl.DrawText("LEVEL", x, y+120, 16, eng.GridColor)
	rl.DrawText(fmt.Sprintf("%d", s.Engine.GetLevel()), x, y+142, 22, rl.White)
}