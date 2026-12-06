package domain

type Cell int

const (
	Empty Cell = 0
	X     Cell = 1
	O     Cell = 2

	Player   Cell = X
	Computer Cell = O
)

type Board [3][3]Cell
