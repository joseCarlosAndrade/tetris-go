package pieces

import (
	ut "github.com/joseCarlosAndrade/tetris-go/utils"
	rl "github.com/gen2brain/raylib-go/raylib"
)
 

const Z_ROTATIONS_CONFIG int32 = 4

const (
	Z_ROTATION_1 RotationConfig = iota
	Z_ROTATION_2
	Z_ROTATION_3
	Z_ROTATION_4
)

var (
	ZColor = rl.NewColor(255, 32, 32, 255)
	ZBorderColor = rl.NewColor(181, 17, 17, 255)

	zRotations = [Z_ROTATIONS_CONFIG][4]rl.Vector2{
		Z_ROTATION_1: {rl.NewVector2(0, 0), rl.NewVector2(1, 0), rl.NewVector2(1, 1), rl.NewVector2(2, 1)},
		Z_ROTATION_2: {rl.NewVector2(2, 0), rl.NewVector2(2, 1), rl.NewVector2(1, 1), rl.NewVector2(1, 2)},
		Z_ROTATION_3: {rl.NewVector2(2, 2), rl.NewVector2(1, 2), rl.NewVector2(1, 1), rl.NewVector2(0, 1)},
		Z_ROTATION_4: {rl.NewVector2(0, 2), rl.NewVector2(0, 1), rl.NewVector2(1, 1), rl.NewVector2(1, 0)},
	}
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

func (s *Z) applyRotation() {
	positions := zRotations[s.Rotation]
	for i, pos := range positions {
		s.Blocks[i].X = pos.X
		s.Blocks[i].Y = pos.Y
	}
}

func (s *Z) RotateClockwise() {
	newRotation := ut.EuclideanModulo(int32(s.Rotation)+1, Z_ROTATIONS_CONFIG)
	
	s.Rotation =  RotationConfig(newRotation) // (a%n + n) % n
	s.applyRotation()
}

func (s *Z) RotateCounterclockwise() {
	newRotation := ut.EuclideanModulo(int32(s.Rotation)-1, Z_ROTATIONS_CONFIG)

	s.Rotation =  RotationConfig(newRotation) // (a%n + n) % n
	s.applyRotation()
}

func (s *Z) GetPieces() []UnitBlock {
	r := make([]UnitBlock, len(s.Blocks))

	copy(r, s.Blocks[:])

	return r
}	