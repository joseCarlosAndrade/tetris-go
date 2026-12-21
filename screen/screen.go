package screen

import (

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
		// DEBUG: remove with engine/debug_pieces.go
		s.Engine.UpdateDebugPiecesShowcase()

		rl.BeginDrawing()

		rl.ClearBackground(rl.Black)

		// draw debug grid
		s.drawDebugGrid()

		// draw actual grid
		s.drawGrid()

		// draw pieces
		s.drawContainerPieces()

		// draw next piece container and piece


		rl.EndDrawing()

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