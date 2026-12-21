package pieces

import "math/rand/v2"

// PieceBag implements the standard Tetris 7-bag randomizer:
// all 7 pieces are shuffled into a bag and dealt one by one before refilling.
type PieceBag struct {
	bag []func() UniversalPiece
}

func NewPieceBag() *PieceBag {
	b := &PieceBag{}
	b.refill()
	return b
}

func (b *PieceBag) refill() {
	b.bag = []func() UniversalPiece{
		func() UniversalPiece { return NewI() },
		func() UniversalPiece { return NewJ() },
		func() UniversalPiece { return NewL() },
		func() UniversalPiece { return NewS() },
		func() UniversalPiece { return NewSquare() },
		func() UniversalPiece { return NewT() },
		func() UniversalPiece { return NewZ() },
	}
	rand.Shuffle(len(b.bag), func(i, j int) {
		b.bag[i], b.bag[j] = b.bag[j], b.bag[i]
	})
}

func (b *PieceBag) Next() UniversalPiece {
	if len(b.bag) == 0 {
		b.refill()
	}
	last := len(b.bag) - 1
	piece := b.bag[last]()
	b.bag = b.bag[:last]
	return piece
}
