package main

import (
	"fmt"
	"errors"
)

type PlayerInterface interface {
    GetSymbol() string
}

type Player struct {
	Id int
	Name string
	Symbol string
}

func (p *Player) GetSymbol() string {
    return p.Symbol
}

type Bot struct {
	Player
	Difficulty Difficulty
	isBot bool
}

func (b *Bot) GetSymbol() string {
    return b.Symbol
}

var	symbols []string = []string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J", "K", "L", "M", "N", "O", "P", "Q", "R", "S", "T"}
var symbol_idx int = 0


func initialise_players(n int, bots int) ([]PlayerInterface, error) {

	if n > 10 {
		return []PlayerInterface{}, errors.New("There cant be more than 10 players")
	}

	var playing_players int = n-bots;

	players := make([]PlayerInterface, 0, n)

	for i:=0; i<playing_players; i++{
		player_name := fmt.Sprintf("Player %d", i)
		players = append(players, &Player{symbol_idx, player_name, symbols[symbol_idx]})
		symbol_idx++
	}

	for i:=0; i<bots;i++ {
		players = append(players, &Bot{
            Player: Player{
                Id:     symbol_idx,
                Name:   fmt.Sprintf("Bot %d", i),
                Symbol: symbols[symbol_idx],
            },
            Difficulty: 1,    // Set actual difficulty as needed
            isBot:      true,
        })
		symbol_idx++
	}

	return players, nil

}