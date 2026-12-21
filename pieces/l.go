package pieces

import (
	ut "github.com/joseCarlosAndrade/tetris-go/utils"
	rl "github.com/gen2brain/raylib-go/raylib"
)
 

const L_ROTATIONS_CONFIG int32 = 4

const (
	L_ROTATION_1 RotationConfig = iota
	L_ROTATION_2
	L_ROTATION_3
	L_ROTATION_4
)

var (
	LColor = rl.NewColor(255, 174, 0, 255)
	LBorderColor = rl.NewColor(173, 118, 0, 255)

	lRotations = [L_ROTATIONS_CONFIG][4]rl.Vector2{
		L_ROTATION_1: {rl.NewVector2(0, 1), rl.NewVector2(1, 1), rl.NewVector2(2, 1), rl.NewVector2(2, 0)},
		L_ROTATION_2: {rl.NewVector2(1, 0), rl.NewVector2(1, 1), rl.NewVector2(1, 2), rl.NewVector2(2, 2)},
		L_ROTATION_3: {rl.NewVector2(2, 1), rl.NewVector2(1, 1), rl.NewVector2(0, 1), rl.NewVector2(0, 2)},
		L_ROTATION_4: {rl.NewVector2(1, 2), rl.NewVector2(1, 1), rl.NewVector2(1, 0), rl.NewVector2(0, 0)},
	}
)


type L struct {
	Blocks [4]UnitBlock
	Rotation  RotationConfig
}

// new L with the initial position of the top left corner
func NewL() *L {
	
	unSequence := NewUnitBlockSequence(
		LColor, 
		LBorderColor,
		rl.NewVector2(0, 1), 
		rl.NewVector2(1, 1), 
		rl.NewVector2(2, 1), 
		rl.NewVector2(2, 0))

	s := &L{
		Blocks: [4]UnitBlock(unSequence),
		Rotation: L_ROTATION_1,
	}

	return s
}

func (s *L) applyRotation() {
	positions := lRotations[s.Rotation]
	for i, pos := range positions {
		s.Blocks[i].X = pos.X
		s.Blocks[i].Y = pos.Y
	}
}

func (s *L) RotateClockwise() {
	newRotation := ut.EuclideanModulo(int32(s.Rotation)+1, L_ROTATIONS_CONFIG)
	
	s.Rotation =  RotationConfig(newRotation) // (a%n + n) % n
	s.applyRotation()
}

func (s *L) RotateCounterclockwise() {
	newRotation := ut.EuclideanModulo(int32(s.Rotation)-1, L_ROTATIONS_CONFIG)

	s.Rotation =  RotationConfig(newRotation) // (a%n + n) % n
	s.applyRotation()
}

func (s *L) GetPieces() []UnitBlock {
	r := make([]UnitBlock, len(s.Blocks))

	copy(r, s.Blocks[:])

	return r
}	