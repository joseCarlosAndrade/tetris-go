package pieces

import (
	ut "github.com/joseCarlosAndrade/tetris-go/utils"
	rl "github.com/gen2brain/raylib-go/raylib"
)
 

const J_ROTATIONS_CONFIG int32 = 4

const (
	J_ROTATION_1 RotationConfig = iota
	J_ROTATION_2
	J_ROTATION_3
	J_ROTATION_4
)

var (
	JColor = rl.Blue
	JBorderColor = rl.DarkBlue

	jRotations = [J_ROTATIONS_CONFIG][4]rl.Vector2{
		J_ROTATION_1: {rl.NewVector2(0, 0), rl.NewVector2(0, 1), rl.NewVector2(1, 1), rl.NewVector2(2, 1)},
		J_ROTATION_2: {rl.NewVector2(2, 0), rl.NewVector2(1, 0), rl.NewVector2(1, 1), rl.NewVector2(1, 2)},
		J_ROTATION_3: {rl.NewVector2(2, 2), rl.NewVector2(2, 1), rl.NewVector2(1, 1), rl.NewVector2(0, 1)},
		J_ROTATION_4: {rl.NewVector2(0, 2), rl.NewVector2(1, 2), rl.NewVector2(1, 1), rl.NewVector2(1, 0)},
	}
)

type RotationConfig int32

type J struct {
	Blocks [4]UnitBlock
	Rotation  RotationConfig
}

// new J with the initial position of the top left corner
func NewJ() *J {
	
	unSequence := NewUnitBlockSequence(
		JColor, 
		JBorderColor,
		rl.NewVector2(0, 0), 
		rl.NewVector2(0, 1), 
		rl.NewVector2(1, 1), 
		rl.NewVector2(2, 1))

	s := &J{
		Blocks: [4]UnitBlock(unSequence),
		Rotation: J_ROTATION_1,
	}

	return s
}

func (s *J) applyRotation() {
	positions := jRotations[s.Rotation]
	for i, pos := range positions {
		s.Blocks[i].X = pos.X
		s.Blocks[i].Y = pos.Y
	}
}

func (s *J) RotateClockwise() {
	newRotation := ut.EuclideanModulo(int32(s.Rotation)+1, J_ROTATIONS_CONFIG)
	
	s.Rotation =  RotationConfig(newRotation) // (a%n + n) % n
	s.applyRotation()
}

func (s *J) RotateCounterclockwise() {
	newRotation := ut.EuclideanModulo(int32(s.Rotation)-1, J_ROTATIONS_CONFIG)

	s.Rotation =  RotationConfig(newRotation) // (a%n + n) % n
	s.applyRotation()
}

func (s *J) GetPieces() []UnitBlock {
	r := make([]UnitBlock, len(s.Blocks))

	copy(r, s.Blocks[:])

	return r
}	