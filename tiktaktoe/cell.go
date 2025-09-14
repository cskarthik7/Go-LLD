package main

type Cell struct {
	Row int
	Column int
	State CellState
	Player PlayerInterface
}

func (c *Cell) IsEmpty() bool {
	return c.State == CellValueEmpty
}

func (c *Cell) IsFilled() bool {
	return c.State == CellValueFilled
}