package pieces

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	
)

const (

	// block roundness config
	BlockRoundess float32 = 0.5
	BlockRoundnessSegment int32 = 20
	BlockLineThickness float32 = 0.7

	// block universal width
	BlockWidth float32 = 20.0


)

type UnitBlock struct {
	X float32
	Y float32
	Color rl.Color
}


type UniversalBlock interface {

	RotateClockwise() 
	RotateCounterclockwise()
}

// generates a sequence of unit blocks of the same color based on a slice of positions
func NewUnitBlockSequence(color rl.Color , positions ...rl.Vector2) []UnitBlock {
	unBlocks := make([]UnitBlock, 0)
	
	for _, pos := range positions {
		unBlocks = append(unBlocks, UnitBlock{pos.X, pos.Y, color})
	}

	return unBlocks
}