package pieces

import (
	ut "github.com/joseCarlosAndrade/tetris-go/utils"
	rl "github.com/gen2brain/raylib-go/raylib"
)
 

const (

	S_ROTATIONS_CONFIG int32 = 4
	S_ROTATION_1 RotationConfig = iota
	S_ROTATION_2
	S_ROTATION_3
	S_ROTATION_4
	
)

var (
	SColor = rl.NewColor(81, 255, 40, 255)
	SBorderColor = rl.NewColor(39, 153, 12, 255)
)


type S struct {
	Blocks [4]UnitBlock
	Rotation  RotationConfig
}

// new S with the initial position of the top left corner
func NewS() *S {
	
	unSequence := NewUnitBlockSequence(
		SColor, 
		SBorderColor,
		rl.NewVector2(0, 1), 
		rl.NewVector2(1, 1), 
		rl.NewVector2(1, 0), 
		rl.NewVector2(2, 0))

	s := &S{
		Blocks: [4]UnitBlock(unSequence),
		Rotation: S_ROTATION_1,
	}

	return s
}

func (s *S) RotateClockwise() {
	newRotation := ut.EuclideanModulo(int32(s.Rotation)+1, S_ROTATIONS_CONFIG)
	
	s.Rotation =  RotationConfig(newRotation) // (a%n + n) % n
}

func (s *S) RotateCounterclockwise() {
	newRotation := ut.EuclideanModulo(int32(s.Rotation)-1, S_ROTATIONS_CONFIG)

	s.Rotation =  RotationConfig(newRotation) // (a%n + n) % n
}

func (s *S) GetPieces() []UnitBlock {
	r := make([]UnitBlock, len(s.Blocks))

	copy(r, s.Blocks[:])

	return r
}	