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
}

func NewScreen() *Screen {

	return &Screen{

		Engine: eng.NewGameEngine(),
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

		rl.BeginDrawing()

		rl.ClearBackground(rl.Black)

		
		virtualWidht, virtualHeight := s.Engine.GetVirtualDim()

		// draw debug grid
		s.drawDebugGrid(virtualHeight, virtualWidht)

		// draw actual grid
		s.drawGrid(virtualHeight, virtualWidht)

		// draw pieces

		// draw next piece container and piece

		// // rl.DrawRectangle(50, 50, 20, 20, rl.White)
		// // rl.DrawRectangleLinesEx(rec, 10, rl.Red)
		// rec := rl.NewRectangle(40, 40, 20, 20)

		// for _ = range 20 {
		// 	for _ = range 10 {
		// 		rec.X += float32(20)
		// 		rl.DrawRectangleRoundedLinesEx(rec, 0.5, 20, 0.7, rl.Red)

		// 	}

		// 	rec.X = 40
		// 	rec.Y += 20

		// }

		rl.EndDrawing()

	}
}

func (s *Screen) drawDebugGrid(vWidht, vHeight int32) {
	// // rl.DrawRectangle(50, 50, 20, 20, rl.White)
	// rl.DrawRectangleLinesEx(rec, 10, rl.Red)
	rec := rl.NewRectangle(0, 0, pc.BlockWidth, pc.BlockWidth)

	for _ = range vHeight {
		for _ = range vWidht {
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

func (s * Screen) drawGrid(vWidht, vHeight int32) {

	vx0 := s.Engine.GetGrid().VX0*pc.BlockWidth
	vy0 := s.Engine.GetGrid().VY0*pc.BlockWidth
	gridW := int32(s.Engine.GetGrid().VWidth)
	gridH := int32(s.Engine.GetGrid().VHeight)

	rec := rl.NewRectangle(vx0, vy0, pc.BlockWidth, pc.BlockWidth)

	for _ = range gridH {
		for _ = range gridW {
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