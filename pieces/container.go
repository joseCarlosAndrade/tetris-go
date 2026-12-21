package pieces

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// container pieces, provides information of the estabilshed pieces
// so we can plot them

type Container struct {
	Grid [20][10]UnitBlock

}

func NewContainer() *Container {
	return &Container{
		// auto initalizes
	}
}

// gets the row, starts at 0 top left and 19 bottom
func (c * Container) GetUnitBlocksRow(y int32) ([]UnitBlock, error) {
	if y < 0 || y >= 20 {
		return nil, fmt.Errorf("y out of bounds: %d", y)
	}

	row := make([]UnitBlock, 10)

	// for i, v := range c.Grid[y] {
	// 	row[i] = v
	// }

	copy(row, c.Grid[y][:])
	// row := c.Grid[y][:] // if we dont need to mutate, we use this

	return row, nil
}

func (c* Container) GetNonEmptyBlocksRow(y int32) ([]bool, error) {
	if y < 0 || y >= 20 {
		return nil, fmt.Errorf("y out of bounds: %d", y)
	}

	row := make([]bool, 10)

	for i, v := range c.Grid[y] {
		row[i] = v.Occupied
	}

	return row, nil
}

func (c * Container) GetTopology() ([]UnitBlock, error) {
	// there are better ways of doing this instead of a sequential search
	// but since its a fixed worse case of 200 ops, its quite fast

	topology := make([]UnitBlock, 10)

	for j := 0; j < len(c.Grid[0]); j++ {
		found := false
		
		for i := 0; i < len(c.Grid) && !found; i++ {
			if c.Grid[i][j].Occupied {
				// found topest for this one
				topology[i] = c.Grid[i][j]
				found = true
			}
		}
	}

	return topology, nil
}

func (c * Container) GetColorsGrid() *[20][10]rl.Color {
	var colors [20][10]rl.Color
	
	for r := range c.Grid {
		for cl := range c.Grid[r] {
			block := c.Grid[r][cl]
			if block.Occupied {
				  colors[r][cl] = block.Color
			}
		}
	}

	return &colors
}

func (c* Container) ExtractOccupied() *[20][10]bool {
	var result [20][10] bool

	for r := range c.Grid {
		for cl := range c.Grid[r] {
			block := c.Grid[r][cl]
			if block.Occupied {
				  result[r][cl] = true
			}
		}
	}

	return &result
}

func (c * Container) InsertPiece(piece UniversalPiece, x, y int32) {
	blocks := piece.GetPieces()

	for _, block := range blocks {
		c.Grid[y+int32(block.Y)][x+int32(block.X)] = block
	}
}

func (c * Container)ClearGrid() {
	clear(c.Grid[:])
}

// ClearFullRows removes every completely occupied row, shifts rows above down,
// and returns the number of cleared rows.
func (c *Container) ClearFullRows() int {
	cleared := 0
	writeRow := len(c.Grid) - 1

	for readRow := len(c.Grid) - 1; readRow >= 0; readRow-- {
		full := true
		for col := range c.Grid[readRow] {
			if !c.Grid[readRow][col].Occupied {
				full = false
				break
			}
		}
		if full {
			cleared++
			continue
		}
		if writeRow != readRow {
			c.Grid[writeRow] = c.Grid[readRow]
		}
		writeRow--
	}

	for r := writeRow; r >= 0; r-- {
		c.Grid[r] = [10]UnitBlock{}
	}

	return cleared
}