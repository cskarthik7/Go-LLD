package main

import "fmt"

type Game struct {
	Board           Board
	Players         []PlayerInterface
	Winner          PlayerInterface
	WinningStrategy WinningStrategy
	PlayerTurn      PlayerInterface
	PlayerIdx       int
	Moves           []Cell
	is_draw         bool
}

func initialise_game(n int, players []PlayerInterface) *Game {
	board := initialise_board(n)
	return &Game{
		Board:      *board,
		Players:    players,
		PlayerTurn: players[0],
		Moves:      []Cell{},
		PlayerIdx:  0,
	}
}

func (g *Game) CheckRowWin(player PlayerInterface) bool {

	for i := 0; i < g.Board.N; i++ {
		for j := 0; j < g.Board.N; j++ {
			if g.Board.cells[i][j].Player != player {
				break
			}

			if j == g.Board.N-1 {
				return true
			}
		}
	}

	return false
}

func (g *Game) CheckColumnWin(player PlayerInterface) bool {
	for i := 0; i < g.Board.N; i++ {
		for j := 0; j < g.Board.N; j++ {
			if g.Board.cells[j][i].Player != player {
				break
			}

			if j == g.Board.N-1 {
				return true
			}
		}
	}

	return false
}

func (g *Game) CheckForwardDiagonalWin(player PlayerInterface) bool {
	for i := 0; i < g.Board.N; i++ {
		if g.Board.cells[i][i].Player != player {
			return false
		}
	}

	return true
}

func (g *Game) CheckReverseDiagonalWin(player PlayerInterface) bool {
	for i := 0; i < g.Board.N; i++ {
		if g.Board.cells[i][g.Board.N-1-i].Player != player {
			return false
		}
	}

	return true
}

func (g *Game) CheckDraw() bool {
	for i := 0; i < g.Board.N; i++ {
		for j := 0; j < g.Board.N; j++ {
			if g.Board.cells[i][j].State == CellValueEmpty {
				return false
			}
		}
	}

	return true
}

func (g *Game) CheckWinningStrategy(player PlayerInterface) (bool, int) {
	if g.CheckRowWin(player) {
		return true, int(RowWin)
	} else if g.CheckColumnWin(player) {
		return true, int(ColumnWin)
	} else if g.CheckForwardDiagonalWin(player) || g.CheckReverseDiagonalWin(player) {
		return true, int(DiagonalWin)
	} else {
		return false, 0
	}
}

func (g *Game) MakeNextMove(player PlayerInterface, row int, column int) {
	if g.PlayerTurn != player {
		return
	}

	if g.Board.cells[row][column].State != CellValueEmpty {
		return
	}

	g.Board.cells[row][column].State = CellValueFilled
	g.Board.cells[row][column].Player = player
	g.Moves = append(g.Moves, g.Board.cells[row][column])
	g.PlayerIdx = (g.PlayerIdx + 1) % len(g.Players)
	g.PlayerTurn = g.Players[g.PlayerIdx]

	// check if game is over by winning or draw
	is_won, winning_type := g.CheckWinningStrategy(player)

	if is_won {
		g.Winner = player
		g.WinningStrategy = WinningStrategy(winning_type)
		return
	}

	check_draw := g.CheckDraw()

	if check_draw {
		g.is_draw = true
	}

}

func (g *Game) DisplayBoard() {
	fmt.Println("\nCurrent Board:")
	for i := 0; i < g.Board.N; i++ {
		for j := 0; j < g.Board.N; j++ {
			if g.Board.cells[i][j].State == CellValueEmpty {
				fmt.Print("_ ")
			} else {
				fmt.Print(g.Board.cells[i][j].Player.GetSymbol(), " ")
			}
		}
		fmt.Println()
	}
	fmt.Println()
}

func (g *Game) IsGameOver() bool {
	return g.Winner != nil || g.is_draw
}

func (g *Game) GetGameResult() string {
	if g.Winner != nil {
		return fmt.Sprintf("Player %s wins!", g.Winner.GetSymbol())
	} else if g.is_draw {
		return "It's a draw!"
	}
	return "Game is still in progress"
}
