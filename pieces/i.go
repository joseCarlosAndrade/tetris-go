package pieces

import (
	ut "github.com/joseCarlosAndrade/tetris-go/utils"
	rl "github.com/gen2brain/raylib-go/raylib"
)
 

const (

	I_ROTATIONS_CONFIG int32 = 4
	I_ROTATION_1 RotationConfig = iota
	I_ROTATION_2
	I_ROTATION_3
	I_ROTATION_4
	
)

var (
	IColor = rl.NewColor(30, 236, 255, 255)
	IBorderColor = rl.NewColor(32, 124, 133, 255)
)


type I struct {
	Blocks [4]UnitBlock
	Rotation  RotationConfig
}

// new I with the initial position of the top left corner
func NewI() *I {
	
	unSequence := NewUnitBlockSequence(
		IColor, 
		IBorderColor,
		rl.NewVector2(0, 1), 
		rl.NewVector2(1, 1), 
		rl.NewVector2(2, 1), 
		rl.NewVector2(3, 1))

	s := &I{
		Blocks: [4]UnitBlock(unSequence),
		Rotation: I_ROTATION_1,
	}

	return s
}

func (s *I) RotateClockwise() {
	newRotation := ut.EuclideanModulo(int32(s.Rotation)+1, I_ROTATIONS_CONFIG)
	
	s.Rotation =  RotationConfig(newRotation) // (a%n + n) % n
}

func (s *I) RotateCounterclockwise() {
	newRotation := ut.EuclideanModulo(int32(s.Rotation)-1, I_ROTATIONS_CONFIG)

	s.Rotation =  RotationConfig(newRotation) // (a%n + n) % n
}

func (s *I) GetPieces() []UnitBlock {
	r := make([]UnitBlock, len(s.Blocks))

	copy(r, s.Blocks[:])

	return r
}	