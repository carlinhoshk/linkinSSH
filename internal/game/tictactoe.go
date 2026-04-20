package game

import (
	"fmt"
	"math/rand"
)

type Player string

const (
	Empty Player = ""
	X      Player = "X"
	O      Player = "O"
)

type Game struct {
	Board   [3][3]Player
	Current Player
	Winner  Player
	Mode    string
}

func NewGame(mode string) *Game {
	return &Game{
		Board:   [3][3]Player{},
		Current: X,
		Mode:    mode,
	}
}

func (g *Game) MakeMove(row, col int) bool {
	if row < 0 || row > 2 || col < 0 || col > 2 {
		return false
	}
	if g.Board[row][col] != Empty {
		return false
	}
	if g.Winner != Empty {
		return false
	}

	g.Board[row][col] = g.Current

	if g.checkWinner() {
		return true
	}

	g.Current = g.switchPlayer()
	return true
}

func (g *Game) switchPlayer() Player {
	if g.Current == X {
		return O
	}
	return X
}

func (g *Game) checkWinner() bool {
	for i := 0; i < 3; i++ {
		if g.Board[i][0] != Empty && g.Board[i][0] == g.Board[i][1] && g.Board[i][1] == g.Board[i][2] {
			g.Winner = g.Board[i][0]
			return true
		}
		if g.Board[0][i] != Empty && g.Board[0][i] == g.Board[1][i] && g.Board[1][i] == g.Board[2][i] {
			g.Winner = g.Board[0][i]
			return true
		}
	}

	if g.Board[0][0] != Empty && g.Board[0][0] == g.Board[1][1] && g.Board[1][1] == g.Board[2][2] {
		g.Winner = g.Board[0][0]
		return true
	}
	if g.Board[0][2] != Empty && g.Board[0][2] == g.Board[1][1] && g.Board[1][1] == g.Board[2][0] {
		g.Winner = g.Board[0][2]
		return true
	}

	return false
}

func (g *Game) IsDraw() bool {
	if g.Winner != Empty {
		return false
	}
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if g.Board[i][j] == Empty {
				return false
			}
		}
	}
	return true
}

func (g *Game) BotMove() (int, int) {
	if g.Mode != "bot" {
		return -1, -1
	}

	row, col := g.findBestMove()
	return row, col
}

func (g *Game) findBestMove() (int, int) {
	if g.Current != O {
		return -1, -1
	}

	emptyCells := []struct{ row, col int }{}
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if g.Board[i][j] == Empty {
				emptyCells = append(emptyCells, struct{ row, col int }{i, j})
			}
		}
	}

	if len(emptyCells) == 0 {
		return -1, -1
	}

	for _, cell := range emptyCells {
		g.Board[cell.row][cell.col] = O
		if g.checkWinner() {
			g.Board[cell.row][cell.col] = Empty
			return cell.row, cell.col
		}
		g.Board[cell.row][cell.col] = Empty
	}

	for _, cell := range emptyCells {
		g.Board[cell.row][cell.col] = X
		if g.checkWinner() {
			g.Board[cell.row][cell.col] = Empty
			return cell.row, cell.col
		}
		g.Board[cell.row][cell.col] = Empty
	}

	center := [2]int{1, 1}
	if g.Board[center[0]][center[1]] == Empty {
		return center[0], center[1]
	}

	corners := [][2]int{{0, 0}, {0, 2}, {2, 0}, {2, 2}}
	availableCorners := []struct{ row, col int }{}
	for _, c := range corners {
		if g.Board[c[0]][c[1]] == Empty {
			availableCorners = append(availableCorners, struct{ row, col int }{c[0], c[1]})
		}
	}
	if len(availableCorners) > 0 {
		idx := rand.Intn(len(availableCorners))
		return availableCorners[idx].row, availableCorners[idx].col
	}

	idx := rand.Intn(len(emptyCells))
	return emptyCells[idx].row, emptyCells[idx].col
}

func (g *Game) String() string {
	return fmt.Sprintf(" %c | %c | %c \n---+---+---\n %c | %c | %c \n---+---+---\n %c | %c | %c ",
		g.CellToRune(0, 0), g.CellToRune(0, 1), g.CellToRune(0, 2),
		g.CellToRune(1, 0), g.CellToRune(1, 1), g.CellToRune(1, 2),
		g.CellToRune(2, 0), g.CellToRune(2, 1), g.CellToRune(2, 2))
}

func (g *Game) CellToRune(row, col int) rune {
	p := g.Board[row][col]
	if p == Empty {
		return ' '
	}
	return []rune(string(p))[0]
}