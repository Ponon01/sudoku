package sudoku

const Size = 9

type Board [][]byte

func NewBoard(input []string) (Board, bool) {
	if len(input) != Size {
		return nil, false
	}

	board := make(Board, Size)
	for i := 0; i < Size; i++ {
		if len(input[i]) != Size {
			return nil, false
		}
		board[i] = []byte(input[i])
	}
	return board, true
}
