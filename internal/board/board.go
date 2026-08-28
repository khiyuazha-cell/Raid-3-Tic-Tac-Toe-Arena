package board

import (
	"fmt"
	"strings"
)

type Board struct {
	Cells []string
	Size  int
}

func New(size int) Board {
	cells := make([]string, size*size)
	return Board{Cells: cells, Size: size}
}

func (b *Board) Reset() {
	for i := range b.Cells {
		b.Cells[i] = ""
	}
}

func (b *Board) Place(cell int, mark string) {
	b.Cells[cell-1] = mark
}

func (b *Board) IsTaken(cell int) bool {
	return b.Cells[cell-1] != ""
}

func cellContent(b Board, i int) string {
	if b.Cells[i] == "" {
		return fmt.Sprintf("%d", i+1)
	}
	return b.Cells[i]
}

func (b Board) Print() {
	size := b.Size
	for row := 0; row < size; row++ {
		line := ""
		for col := 0; col < size; col++ {
			i := row*size + col
			line += fmt.Sprintf(" %s ", cellContent(b, i))
			if col < size-1 {
				line += "|"
			}
		}
		fmt.Println(line)
		if row < size-1 {
			fmt.Println(strings.Repeat("---+", size-1) + "---")
		}
	}
}

func (b Board) CheckWin(mark string) (bool, []int) {
	size := b.Size
	lines := [][]int{}

	for i := 0; i < size; i++ {
		row := []int{}
		col := []int{}
		for j := 0; j < size; j++ {
			row = append(row, i*size+j)
			col = append(col, j*size+i)
		}
		lines = append(lines, row, col)
	}

	diag1 := []int{}
	diag2 := []int{}
	for i := 0; i < size; i++ {
		diag1 = append(diag1, i*size+i)
		diag2 = append(diag2, i*size+(size-1-i))
	}
	lines = append(lines, diag1, diag2)

	for _, line := range lines {
		win := true
		for _, idx := range line {
			if b.Cells[idx] != mark {
				win = false
				break
			}
		}
		if win {
			return true, line
		}
	}
	return false, nil
}

func (b Board) IsFull() bool {
	for _, cell := range b.Cells {
		if cell == "" {
			return false
		}
	}
	return true
}
