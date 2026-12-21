package pieces

import (
	ut "github.com/joseCarlosAndrade/tetris-go/utils"
	rl "github.com/gen2brain/raylib-go/raylib"
)
 

const T_ROTATIONS_CONFIG int32 = 4

const (
	T_ROTATION_1 RotationConfig = iota
	T_ROTATION_2
	T_ROTATION_3
	T_ROTATION_4
)

var (
	TColor = rl.NewColor(255, 14, 235, 255)
	TBorderColor = rl.NewColor(115, 8, 120, 255)

	tRotations = [T_ROTATIONS_CONFIG][4]rl.Vector2{
		T_ROTATION_1: {rl.NewVector2(0, 1), rl.NewVector2(1, 1), rl.NewVector2(2, 1), rl.NewVector2(1, 0)},
		T_ROTATION_2: {rl.NewVector2(1, 0), rl.NewVector2(1, 1), rl.NewVector2(1, 2), rl.NewVector2(2, 1)},
		T_ROTATION_3: {rl.NewVector2(2, 1), rl.NewVector2(1, 1), rl.NewVector2(0, 1), rl.NewVector2(1, 2)},
		T_ROTATION_4: {rl.NewVector2(1, 2), rl.NewVector2(1, 1), rl.NewVector2(1, 0), rl.NewVector2(0, 1)},
	}
)


type T struct {
	Blocks [4]UnitBlock
	Rotation  RotationConfig
}

// new T with the initial position of the top left corner
func NewT() *T {
	
	unSequence := NewUnitBlockSequence(
		TColor, 
		TBorderColor,
		rl.NewVector2(0, 1), 
		rl.NewVector2(1, 1), 
		rl.NewVector2(2, 1), 
		rl.NewVector2(1, 0))

	s := &T{
		Blocks: [4]UnitBlock(unSequence),
		Rotation: T_ROTATION_1,
	}

	return s
}

func (s *T) applyRotation() {
	positions := tRotations[s.Rotation]
	for i, pos := range positions {
		s.Blocks[i].X = pos.X
		s.Blocks[i].Y = pos.Y
	}
}

func (s *T) RotateClockwise() {
	newRotation := ut.EuclideanModulo(int32(s.Rotation)+1, T_ROTATIONS_CONFIG)
	
	s.Rotation =  RotationConfig(newRotation) // (a%n + n) % n
	s.applyRotation()
}

func (s *T) RotateCounterclockwise() {
	newRotation := ut.EuclideanModulo(int32(s.Rotation)-1, T_ROTATIONS_CONFIG)

	s.Rotation =  RotationConfig(newRotation) // (a%n + n) % n
	s.applyRotation()
}

func (s *T) GetPieces() []UnitBlock {
	r := make([]UnitBlock, len(s.Blocks))

	copy(r, s.Blocks[:])

	return r
}	