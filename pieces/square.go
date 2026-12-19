package pieces

import (
	ut "github.com/joseCarlosAndrade/tetris-go/utils"
	rl "github.com/gen2brain/raylib-go/raylib"
)
 

const (

	N_ROTATIONS_CONFIG int32 = 4

	ROTATION_1 SquareRotationConfig = iota
	ROTATION_2
	ROTATION_3
	ROTATION_4
	
)

var (
	SquareColor = rl.Yellow
)

type SquareRotationConfig int32

type Square struct {
	Blocks [4]UnitBlock
	Rotation  SquareRotationConfig
}

// new square with the initial position of the top left corner
func NewSquare(x, y float32) *Square {
	
	unSequence := NewUnitBlockSequence(
		SquareColor, 
		rl.NewVector2(x, y), 
		rl.NewVector2(x+1, y), 
		rl.NewVector2(x, y+1), 
		rl.NewVector2(x+1, y+1))

	s := &Square{
		Blocks: [4]UnitBlock(unSequence),
		Rotation: ROTATION_1,
	}

	return s
}

func (s *Square) RotateClockwise() {
	newRotation := ut.EuclideanModulo(int32(s.Rotation)+1, N_ROTATIONS_CONFIG)
	
	s.Rotation =  SquareRotationConfig(newRotation) // (a%n + n) % n
}

func (s *Square) RotateCounterclockwise() {
	newRotation := ut.EuclideanModulo(int32(s.Rotation)-1, N_ROTATIONS_CONFIG)

	s.Rotation =  SquareRotationConfig(newRotation) // (a%n + n) % n
}