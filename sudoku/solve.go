package sudoku

func SolveSudoku(board *Board) bool {
	for i := 0; i < Size; i++ {
		for j := 0; j < Size; j++ {
			if (*board)[i][j] == '.' {
				for num := byte('1'); num <= '9'; num++ {
					if IsSafe(*board, i, j, num) {
						(*board)[i][j] = num
						if SolveSudoku(board) {
							return true
						}
						(*board)[i][j] = '.'
					}
				}
				return false
			}
		}
	}
	return true
}
