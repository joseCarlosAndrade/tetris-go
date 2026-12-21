package pieces

import (
	ut "github.com/joseCarlosAndrade/tetris-go/utils"
	rl "github.com/gen2brain/raylib-go/raylib"
)
 

const (

	Z_ROTATIONS_CONFIG int32 = 4
	Z_ROTATION_1 RotationConfig = iota
	Z_ROTATION_2
	Z_ROTATION_3
	Z_ROTATION_4
	
)

var (
	ZColor = rl.NewColor(255, 32, 32, 255)
	ZBorderColor = rl.NewColor(181, 17, 17, 255)
)


type Z struct {
	Blocks [4]UnitBlock
	Rotation  RotationConfig
}

// new Z with the initial position of the top left corner
func NewZ() *Z {
	
	unSequence := NewUnitBlockSequence(
		ZColor, 
		ZBorderColor,
		rl.NewVector2(0, 0), 
		rl.NewVector2(1, 0), 
		rl.NewVector2(1, 1), 
		rl.NewVector2(2, 1))

	s := &Z{
		Blocks: [4]UnitBlock(unSequence),
		Rotation: Z_ROTATION_1,
	}

	return s
}

func (s *Z) RotateClockwise() {
	newRotation := ut.EuclideanModulo(int32(s.Rotation)+1, Z_ROTATIONS_CONFIG)
	
	s.Rotation =  RotationConfig(newRotation) // (a%n + n) % n
}

func (s *Z) RotateCounterclockwise() {
	newRotation := ut.EuclideanModulo(int32(s.Rotation)-1, Z_ROTATIONS_CONFIG)

	s.Rotation =  RotationConfig(newRotation) // (a%n + n) % n
}

func (s *Z) GetPieces() []UnitBlock {
	r := make([]UnitBlock, len(s.Blocks))

	copy(r, s.Blocks[:])

	return r
}	