
package main

type CellState int

const (
	CellValueEmpty CellState = iota
	CellValueFilled
	CellValueBlocked
)

type Difficulty int

const (
	DifficultyEasy Difficulty = iota
	DifficultyMedium
	DifficultyHard
)
type WinningStrategy int 

const (
	RowWin WinningStrategy = iota
	ColumnWin
	DiagonalWin
)