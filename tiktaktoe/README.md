# 🎮 Tic-Tac-Toe Game

A comprehensive implementation of the classic Tic-Tac-Toe game in Go, featuring configurable board sizes, multiple players, and AI bot support.

## 📋 Table of Contents

- [Overview](#overview)
- [Features](#features)
- [Architecture](#architecture)
- [Installation](#installation)
- [Usage](#usage)
- [Game Rules](#game-rules)
- [Code Structure](#code-structure)
- [Design Patterns](#design-patterns)
- [Screenshots](#screenshots)
- [Future Enhancements](#future-enhancements)

## 🎯 Overview

This Tic-Tac-Toe implementation demonstrates clean object-oriented design principles and showcases various design patterns commonly used in software engineering. The game supports flexible board sizes, multiple players (both human and AI), and provides an interactive command-line interface.

## ✨ Features

- 🎲 **Configurable Board Size**: Play on boards from 3x3 to 10x10
- 👥 **Multi-Player Support**: Up to 10 players per game
- 🤖 **AI Bot Players**: Intelligent computer opponents
- 🎯 **Smart Win Detection**: Row, column, and diagonal win detection
- 🎨 **Clean UI**: Interactive command-line interface
- 📊 **Game State Management**: Complete game lifecycle tracking
- 🔄 **Turn Management**: Automatic player rotation
- 🏆 **Result Display**: Clear win/lose/draw announcements

## 🏗️ Architecture

The project follows a modular architecture with clear separation of concerns:

```
tiktaktoe/
├── main.go          # Entry point and game loop
├── game.go          # Core game logic and state management
├── player.go        # Player and Bot implementations
├── board.go         # Board initialization and management
├── cell.go          # Individual cell representation
├── enums.go         # Game constants and enums
└── go.mod           # Go module configuration
```

## 🚀 Installation

### Prerequisites

- Go 1.25 or higher
- Terminal/Command Prompt

### Setup

1. **Clone the repository** (if not already done):
```bash
git clone <repository-url>
cd LLD-Implementations/tiktaktoe
```

2. **Verify Go installation**:
```bash
go version
```

3. **Run the game**:
```bash
go run main.go
```

## 🎮 Usage

### Starting a New Game

1. **Launch the game**:
```bash
go run main.go
```

2. **Configure game settings**:
   - Enter board size (3-10)
   - Enter number of human players (1-10)
   - Enter number of AI bots (0-10)

3. **Play the game**:
   - Follow the prompts to make your moves
   - Enter row and column coordinates (0-based indexing)
   - Watch AI bots make their moves automatically

### Example Game Session

```
Welcome to Tic-Tac-Toe!
Enter board size (3-10): 3
Enter number of human players: 2
Enter number of bots: 1

Game started with 3 players on a 3x3 board!
Players: Player 1 (A), Player 2 (B), Bot 1 (C)

Current Board:
_ _ _
_ _ _
_ _ _

It's Player 1's turn (symbol: A)
Enter row (0-based): 1
Enter column (0-based): 1

Current Board:
_ _ _
_ A _
_ _ _

It's Player 2's turn (symbol: B)
Enter row (0-based): 0
Enter column (0-based): 0

Current Board:
B _ _
_ A _
_ _ _

It's Bot 1's turn (symbol: C)
Bot chose position (0, 1)

Current Board:
B C _
_ A _
_ _ _

... (game continues until win or draw)
```

## 🎯 Game Rules

- **Objective**: Be the first to get N symbols in a row (row, column, or diagonal)
- **Turns**: Players take turns placing their symbols
- **Valid Moves**: Only empty cells can be selected
- **Win Conditions**:
  - Complete a row with your symbol
  - Complete a column with your symbol
  - Complete a diagonal with your symbol
- **Draw**: When all cells are filled and no player has won

## 📁 Code Structure

### Core Components

#### `main.go`
- Game initialization and configuration
- Main game loop
- User input handling
- Bot move generation

#### `game.go`
- Game state management
- Win condition checking
- Move validation and execution
- Board display logic

#### `player.go`
- Player interface definition
- Human player implementation
- Bot player implementation
- Player initialization logic

#### `board.go`
- Board structure and initialization
- Cell management

#### `cell.go`
- Individual cell representation
- Cell state management

#### `enums.go`
- Game constants and enumerations
- Cell states, difficulties, and winning strategies

## 🎨 Design Patterns

### 1. **Interface Segregation**
```go
type PlayerInterface interface {
    GetSymbol() string
}
```

### 2. **Strategy Pattern**
- Different winning strategies (row, column, diagonal)
- Various bot difficulty levels

### 3. **Factory Pattern**
- Player creation and initialization
- Game setup and configuration

### 4. **State Pattern**
- Cell states (Empty, Filled, Blocked)
- Game states (In Progress, Won, Draw)

### 5. **Single Responsibility Principle**
- Each struct has a focused purpose
- Clear separation of concerns

## 🖼️ Screenshots

### Game Start
```
Welcome to Tic-Tac-Toe!
Enter board size (3-10): 3
Enter number of human players: 2
Enter number of bots: 0
```

### Game Board
```
Current Board:
X _ O
_ X _
O _ X
```

### Game End
```
Player X wins!
Thanks for playing!
```

## 🔧 Configuration Options

| Setting | Range | Default | Description |
|---------|-------|---------|-------------|
| Board Size | 3-10 | 3 | Size of the game board |
| Human Players | 1-10 | 2 | Number of human players |
| AI Bots | 0-10 | 0 | Number of computer players |
| Total Players | 1-10 | 2 | Combined human and bot players |

