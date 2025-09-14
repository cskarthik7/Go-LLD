# 🏗️ LLD Implementation Repository

A comprehensive collection of Low-Level Design (LLD) implementations showcasing various design patterns, system architectures, and best practices in software engineering.

## 📋 Table of Contents

- [Overview](#overview)
- [Projects](#projects)
- [Design Patterns Used](#design-patterns-used)
- [Technologies](#technologies)
- [Getting Started](#getting-started)
- [Contributing](#contributing)
- [License](#license)

## 🎯 Overview

This repository contains implementations of various system designs and low-level design problems commonly asked in technical interviews and real-world applications. Each project demonstrates clean code principles, proper separation of concerns, and scalable architecture patterns.

## 🚀 Projects

### 🎮 [Tic-Tac-Toe Game](./tiktaktoe/)
A fully functional Tic-Tac-Toe game implementation in Go with support for:
- Configurable board sizes (3x3 to 10x10)
- Multiple players (human and AI bots)
- Clean object-oriented design
- Interactive command-line interface

**Key Features:**
- ✨ Dynamic board sizing
- 🤖 AI bot players with different difficulty levels
- 👥 Multi-player support (up to 10 players)
- 🎯 Win detection algorithms (row, column, diagonal)
- 📊 Game state management

## 🎨 Design Patterns Used

- **Strategy Pattern**: Different winning strategies and bot difficulties
- **Interface Segregation**: Clean separation of player interfaces
- **Single Responsibility**: Each class has a focused purpose
- **Factory Pattern**: Player and game initialization
- **State Pattern**: Cell states and game states

## 🛠️ Technologies

- **Go 1.25+**: Primary programming language
- **Command Line Interface**: Interactive user experience
- **Modular Architecture**: Clean separation of concerns

## 🚀 Getting Started

### Prerequisites

- Go 1.25 or higher
- Git

### Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd LLD-Implementations
```

2. Navigate to any project directory:
```bash
cd tiktaktoe
```

3. Run the project:
```bash
go run main.go
```

### Running Individual Projects

Each project has its own README with specific instructions. Navigate to the project directory and follow the setup instructions.

## 📁 Repository Structure

```
LLD-Implementations/
├── README.md                 # This file
├── tiktaktoe/               # Tic-Tac-Toe game implementation
│   ├── README.md
│   ├── main.go
│   ├── game.go
│   ├── player.go
│   ├── board.go
│   ├── cell.go
│   ├── enums.go
│   └── go.mod
└── [Future Projects...]
```

