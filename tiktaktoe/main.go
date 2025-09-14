package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("Welcome to Tic-Tac-Toe!")
	fmt.Print("Enter board size (3-10): ")

	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)

	boardSize, err := strconv.Atoi(input)
	if err != nil || boardSize < 3 || boardSize > 10 {
		fmt.Println("Invalid board size. Using default size 3.")
		boardSize = 3
	}

	fmt.Print("Enter number of human players: ")
	input, _ = reader.ReadString('\n')
	input = strings.TrimSpace(input)

	humanPlayers, err := strconv.Atoi(input)
	if err != nil || humanPlayers < 1 || humanPlayers > 10 {
		fmt.Println("Invalid number of players. Using 2 players.")
		humanPlayers = 2
	}

	fmt.Print("Enter number of bots: ")
	input, _ = reader.ReadString('\n')
	input = strings.TrimSpace(input)

	bots, err := strconv.Atoi(input)
	if err != nil || bots < 0 || bots > 10 {
		fmt.Println("Invalid number of bots. Using 0 bots.")
		bots = 0
	}

	totalPlayers := humanPlayers + bots
	if totalPlayers > 10 {
		fmt.Println("Total players cannot exceed 10. Adjusting...")
		totalPlayers = 10
		bots = totalPlayers - humanPlayers
	}

	players, err := initialise_players(totalPlayers, bots)
	if err != nil {
		fmt.Printf("Error initializing players: %v\n", err)
		return
	}

	game := initialise_game(boardSize, players)

	fmt.Printf("\nGame started with %d players on a %dx%d board!\n", totalPlayers, boardSize, boardSize)
	fmt.Println("Players:", func() string {
		var playerNames []string
		for i, p := range players {
			if i < humanPlayers {
				playerNames = append(playerNames, fmt.Sprintf("Player %d (%s)", i+1, p.GetSymbol()))
			} else {
				playerNames = append(playerNames, fmt.Sprintf("Bot %d (%s)", i-humanPlayers+1, p.GetSymbol()))
			}
		}
		return strings.Join(playerNames, ", ")
	}())

	for !game.IsGameOver() {
		game.DisplayBoard()

		currentPlayer := game.PlayerTurn
		fmt.Printf("It's %s's turn (symbol: %s)\n", func() string {
			for i, p := range players {
				if p == currentPlayer {
					if i < humanPlayers {
						return fmt.Sprintf("Player %d", i+1)
					} else {
						return fmt.Sprintf("Bot %d", i-humanPlayers+1)
					}
				}
			}
			return "Unknown"
		}(), currentPlayer.GetSymbol())

		// Check if current player is a bot
		if _, ok := currentPlayer.(*Bot); ok {
			// Simple bot logic - make a random valid move
			row, col := getBotMove(game)
			fmt.Printf("Bot chose position (%d, %d)\n", row, col)
			game.MakeNextMove(currentPlayer, row, col)
		} else {
			// Human player input
			fmt.Print("Enter row (0-based): ")
			input, _ := reader.ReadString('\n')
			input = strings.TrimSpace(input)
			row, err := strconv.Atoi(input)
			if err != nil {
				fmt.Println("Invalid input. Please enter a number.")
				continue
			}

			fmt.Print("Enter column (0-based): ")
			input, _ = reader.ReadString('\n')
			input = strings.TrimSpace(input)
			col, err := strconv.Atoi(input)
			if err != nil {
				fmt.Println("Invalid input. Please enter a number.")
				continue
			}

			if row < 0 || row >= boardSize || col < 0 || col >= boardSize {
				fmt.Println("Invalid position. Please enter valid row and column.")
				continue
			}

			if game.Board.cells[row][col].State != CellValueEmpty {
				fmt.Println("Position already occupied. Please choose another position.")
				continue
			}

			game.MakeNextMove(currentPlayer, row, col)
		}
	}

	game.DisplayBoard()
	fmt.Println(game.GetGameResult())
	fmt.Println("Thanks for playing!")
}

func getBotMove(game *Game) (int, int) {
	// Simple bot strategy - find first available empty cell
	for i := 0; i < game.Board.N; i++ {
		for j := 0; j < game.Board.N; j++ {
			if game.Board.cells[i][j].State == CellValueEmpty {
				return i, j
			}
		}
	}
	return 0, 0 // This should never be reached if game is not over
}
