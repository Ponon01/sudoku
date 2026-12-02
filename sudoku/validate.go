package sudoku

func IsValidSudoku(board Board) bool {
	rows, cols, boxes := [Size][Size]bool{}, [Size][Size]bool{}, [Size][Size]bool{}

	for i := 0; i < Size; i++ {
		for j := 0; j < Size; j++ {
			if board[i][j] == '.' {
				continue
			}
			num := board[i][j] - '1'
			boxIndex := (i/3)*3 + j/3
			if rows[i][num] || cols[j][num] || boxes[boxIndex][num] {
				return false
			}
			rows[i][num], cols[j][num], boxes[boxIndex][num] = true, true, true
		}
	}
	return true
}
