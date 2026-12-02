package sudoku

func IsSafe(board Board, row, col int, num byte) bool {
	boxRow, boxCol := (row/3)*3, (col/3)*3

	for i := 0; i < Size; i++ {
		if board[row][i] == num || board[i][col] == num || board[boxRow+i/3][boxCol+i%3] == num {
			return false
		}
	}
	return true
}
