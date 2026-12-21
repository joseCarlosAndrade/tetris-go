package engine

import (
	"time"

	pc "github.com/joseCarlosAndrade/tetris-go/pieces"
)

// DEBUG: self-contained piece rotation showcase.
// To remove later: delete this file and remove the DEBUG hooks in engine.go and screen.go.

const debugRotateInterval = 1 * time.Second

type debugPieceEntry struct {
	piece pc.UniversalPiece
	x, y  int32
}

type debugPiecesShowcase struct {
	entries    []debugPieceEntry
	lastRotate time.Time
}

func (eng *Engine) initDebugPiecesShowcase() {
	eng.debugShowcase = &debugPiecesShowcase{
		entries: []debugPieceEntry{
			{piece: pc.NewJ(), x: 1, y: 0},
			{piece: pc.NewL(), x: 6, y: 0},
			{piece: pc.NewS(), x: 1, y: 5},
			{piece: pc.NewZ(), x: 6, y: 5},
			{piece: pc.NewT(), x: 1, y: 10},
			{piece: pc.NewSquare(), x: 5, y: 10},
			{piece: pc.NewI(), x: 3, y: 15},
		},
		lastRotate: time.Now(),
	}
	eng.renderDebugPiecesShowcase()
}

func (eng *Engine) UpdateDebugPiecesShowcase() {
	if eng.debugShowcase == nil {
		return
	}
	if time.Since(eng.debugShowcase.lastRotate) < debugRotateInterval {
		return
	}

	eng.debugShowcase.lastRotate = time.Now()
	for _, entry := range eng.debugShowcase.entries {
		entry.piece.RotateClockwise()
	}
	// eng.renderDebugPiecesShowcase()
}

func (eng *Engine) renderDebugPiecesShowcase() {
	eng.PieceContainer.ClearGrid()
	for _, entry := range eng.debugShowcase.entries {
		eng.PieceContainer.InsertPiece(entry.piece, entry.x, entry.y)
	}
}
