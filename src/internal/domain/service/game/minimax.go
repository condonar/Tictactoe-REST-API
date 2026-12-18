package game

func copyBoard(src [][]int) [][]int {
	dst := make([][]int, len(src))
	for i := range src {
		dst[i] = make([]int, len(src[i]))
		copy(dst[i], src[i])
	}
	return dst
}

func minimax(board [][]int, isMaximizing bool) int {
	w := winner(board)
	if w == PlayerO {
		return 1
	}
	if w == PlayerX {
		return -1
	}
	if !hasEmptyCell(board) {
		return 0
	}

	if isMaximizing {
		best := -2
		for r := 0; r < BoardSize; r++ {
			for c := 0; c < BoardSize; c++ {
				if board[r][c] != Empty {
					continue
				}
				board[r][c] = PlayerO
				score := minimax(board, false)
				board[r][c] = Empty
				if score > best {
					best = score
				}
			}
		}
		return best
	}

	best := 2
	for r := 0; r < BoardSize; r++ {
		for c := 0; c < BoardSize; c++ {
			if board[r][c] != Empty {
				continue
			}
			board[r][c] = PlayerX
			score := minimax(board, true)
			board[r][c] = Empty
			if score < best {
				best = score
			}
		}
	}
	return best
}

func hasEmptyCell(board [][]int) bool {
	for r := 0; r < BoardSize; r++ {
		for c := 0; c < BoardSize; c++ {
			if board[r][c] == Empty {
				return true
			}
		}
	}
	return false
}

func isValidShape(board [][]int) bool {
	if len(board) != BoardSize {
		return false
	}
	for r := 0; r < BoardSize; r++ {
		if len(board[r]) != BoardSize {
			return false
		}
	}
	return true
}

func winner(board [][]int) int {
	for r := 0; r < BoardSize; r++ {
		if board[r][0] != Empty &&
			board[r][0] == board[r][1] &&
			board[r][1] == board[r][2] {
			return board[r][0]
		}
	}
	for c := 0; c < BoardSize; c++ {
		if board[0][c] != Empty &&
			board[0][c] == board[1][c] &&
			board[1][c] == board[2][c] {
			return board[0][c]
		}
	}
	if board[0][0] != Empty &&
		board[0][0] == board[1][1] &&
		board[1][1] == board[2][2] {
		return board[0][0]
	}
	if board[0][2] != Empty &&
		board[0][2] == board[1][1] &&
		board[1][1] == board[2][0] {
		return board[0][2]
	}
	return Empty
}

func hasWinner(board [][]int) bool {
	return winner(board) != Empty
}
