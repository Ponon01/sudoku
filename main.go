package main

import (
	"fmt"
	"os"
	"sudoku-solver/sudoku"
)

func main() {
	if len(os.Args) != sudoku.Size+1 {
		fmt.Println("Error")
		return
	}

	board, valid := sudoku.NewBoard(os.Args[1:])
	if !valid || !sudoku.IsValidSudoku(board) {
		fmt.Println("Error")
		return
	}

	if sudoku.SolveSudoku(&board) {
		sudoku.PrintBoard(board)
	} else {
		fmt.Println("Error")
	}
}
