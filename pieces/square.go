package pieces

import (
	ut "github.com/joseCarlosAndrade/tetris-go/utils"
	rl "github.com/gen2brain/raylib-go/raylib"
)
 

const SQ_ROTATIONS_CONFIG int32 = 4

const (
	SQ_ROTATION_1 RotationConfig = iota
	SQ_ROTATION_2
	SQ_ROTATION_3
	SQ_ROTATION_4
)

var (
	SquareColor = rl.Yellow
	SquareBorderColor = rl.Orange
)


type Square struct {
	Blocks [4]UnitBlock
	Rotation  RotationConfig
}

// new square with the initial position of the top left corner
func NewSquare() *Square {
	
	unSequence := NewUnitBlockSequence(
		SquareColor, 
		SquareBorderColor,
		rl.NewVector2(1, 0), 
		rl.NewVector2(2, 0), 
		rl.NewVector2(1, 1), 
		rl.NewVector2(2, 1))

	s := &Square{
		Blocks: [4]UnitBlock(unSequence),
		Rotation: SQ_ROTATION_1,
	}

	return s
}

func (s *Square) RotateClockwise() {
	newRotation := ut.EuclideanModulo(int32(s.Rotation)+1, SQ_ROTATIONS_CONFIG)
	
	s.Rotation =  RotationConfig(newRotation) // (a%n + n) % n
}

func (s *Square) RotateCounterclockwise() {
	newRotation := ut.EuclideanModulo(int32(s.Rotation)-1, SQ_ROTATIONS_CONFIG)

	s.Rotation =  RotationConfig(newRotation) // (a%n + n) % n
}

func (s *Square) GetPieces() []UnitBlock {
	r := make([]UnitBlock, len(s.Blocks))

	copy(r, s.Blocks[:])

	return r
}