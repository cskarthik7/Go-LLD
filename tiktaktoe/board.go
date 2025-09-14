package main

type Board struct {
	N int
	cells [][]Cell
}

func initialise_board(n int) *Board{
	cells := make([][]Cell, n)
	for i:=0; i<n; i++ {
		cells[i] = make([]Cell, n)
		for j:=0; j<n; j++ {
			cell := Cell{
				Row: i,
				Column: j,
				State: 0,
			}
			cells[i][j] = cell
		}
	}
	return &Board{N: n, cells: cells}
}

