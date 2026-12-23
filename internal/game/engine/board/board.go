package board

import "fmt"

type Board struct {
	H, W   int
	isWrap bool
	cells  []bool
}

func (b Board) NextGen(isWrap bool) Board {
	err := b.checkCells()
	if err != nil {
		panic(err)
	}

	newBoard := EmptyBoard(b.H, b.W, isWrap)

	for i, cell := range b.cells {
		y := i / b.W
		x := i % b.W
		adjCount := b.adjCount(y, x)

		if cell {
			newBoard.cells[i] = adjCount == 2 || adjCount == 3
		} else {
			newBoard.cells[i] = adjCount == 3
		}
	}

	return newBoard
}

func (b Board) adjCount(y, x int) int {
	count := 0

	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if dy == 0 && dx == 0 {
				continue
			}

			ny, nx := y+dy, x+dx
			if b.isWrap {
				ny = (ny + b.H) % b.H
				nx = (nx + b.W) % b.W
			}

			cellIdx := b.getCellIdx(ny, nx)
			if cellIdx >= 0 && ny < len(b.cells) && b.cells[cellIdx] {
				count++
			}
		}
	}

	return count
}

func (b Board) getCellIdx(y, x int) int {
	err := b.checkCoords(y, x)
	if err != nil {
		panic(err)
	}
	return y*b.W + x
}

func (b Board) Dims() (h, w int) {
	return b.H, b.W
}

func (b Board) GetCell(y, x int) bool {
	err := b.checkCoords(y, x)
	if err != nil {
		panic(err)
	}

	return b.cells[b.getCellIdx(y, x)]
}

func (b Board) SetCell(y, x int, v bool) {
	err := b.checkCoords(y, x)
	if err != nil {
		panic(err)
	}

	b.cells[b.getCellIdx(y, x)] = v
}

func (b Board) checkCells() error {
	if len(b.cells) == 0 {
		return fmt.Errorf("board is empty")
	}

	return nil
}

func (b Board) checkCoords(y, x int) error {
	if y < 0 || y >= b.H || x < 0 || x >= b.W {
		return fmt.Errorf("x or y is out of range of the board")
	}

	return nil
}

func EmptyBoard(h, w int, isWrap bool) Board {
	return Board{H: h, W: w, isWrap: isWrap, cells: make([]bool, h*w)}
}
