package sudoku

import "fmt"

func PrintBoard(board Board) {
	for _, row := range board {
		for i, cell := range row {
			fmt.Print(string(cell))
			if i < Size-1 {
				fmt.Print(" ")
			}
		}
		fmt.Println()
	}
}
