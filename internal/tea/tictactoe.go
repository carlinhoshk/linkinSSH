package tea

import (
	"linkinSSH/internal/game"
	"fmt"
	"charm.land/lipgloss/v2"
	bubbletea "charm.land/bubbletea/v2"
)

var gameBoxStyle = lipgloss.NewStyle().
	Border(lipgloss.RoundedBorder()).
	BorderForeground(lipgloss.Color("230")).
	Padding(1, 2)

var gameCellStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color("86")).
	Bold(true).
	Width(5).
	AlignHorizontal(lipgloss.Center)

var gameStatusStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color("86")).
	Bold(true)

type TicTacToeModel struct {
	username   string
	game       *game.Game
	selected   int
	modeSelect bool
	gameMode   string
}

func NewTicTacToeModel(username string) *TicTacToeModel {
	return &TicTacToeModel{
		username:   username,
		game:      game.NewGame(""),
		selected:  0,
		modeSelect: true,
		gameMode:  "",
	}
}

func (m *TicTacToeModel) Init() bubbletea.Cmd {
	return nil
}

func (m *TicTacToeModel) Update(msg bubbletea.Msg) (bubbletea.Model, bubbletea.Cmd) {
	switch msg := msg.(type) {
	case bubbletea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q", "esc":
			return m, ChangeScreen("menu", m.username)
		case "left", "h":
			if m.selected%3 > 0 {
				m.selected--
			}
		case "right", "l":
			if m.selected%3 < 2 {
				m.selected++
			}
		case "up", "k":
			if m.selected >= 3 {
				m.selected -= 3
			}
		case "down", "j":
			if m.selected <= 5 {
				m.selected += 3
			}
		case "enter":
			return m, m.handleSelect()
		}
	}
	return m, nil
}

func (m *TicTacToeModel) handleSelect() bubbletea.Cmd {
	if m.modeSelect {
		switch m.selected {
		case 0:
			m.gameMode = "pvp"
			m.game = game.NewGame("pvp")
			m.modeSelect = false
			m.selected = 4
		case 1:
			m.gameMode = "bot"
			m.game = game.NewGame("bot")
			m.modeSelect = false
			m.selected = 4
		case 2:
			return ChangeScreen("menu", m.username)
		}
		return nil
	}

	row := m.selected / 3
	col := m.selected % 3

	if m.game.MakeMove(row, col) {
		if m.gameMode == "bot" && m.game.Winner == "" {
			botRow, botCol := m.game.BotMove()
			if botRow >= 0 {
				m.game.MakeMove(botRow, botCol)
			}
		}
	}

	if m.game.Winner != "" || m.game.IsDraw() {
		m.selected = 0
	}

	return nil
}

func (m *TicTacToeModel) View() bubbletea.View {
	if m.modeSelect {
		return m.viewModeSelect()
	}
	return m.viewGame()
}

func (m *TicTacToeModel) viewModeSelect() bubbletea.View {
	options := []string{
		"[1] Jogar contra outro jogador (PvP)",
		"[2] Jogar contra o Bot",
		"[3] Voltar ao menu",
	}

	var optionsView string
	for i, option := range options {
		cursor := " "
		if i == m.selected {
			cursor = ">"
			optionsView += selectedStyle.Render(cursor+" "+option) + "\n"
		} else {
			optionsView += optionStyle.Render(cursor+" "+option) + "\n"
		}
	}

	body := fmt.Sprintf("Selecione o modo de jogo:\n\n%s\n\nUse as teclas ^ para navegar\nENTER para selecionar", optionsView)
	return bubbletea.NewView(titleStyle.Render("JOGO DA VELHA") + "\n\n" + gameBoxStyle.Render(body))
}

func (m *TicTacToeModel) viewGame() bubbletea.View {
	var boardView string
	for i := 0; i < 3; i++ {
		var rowView string
		for j := 0; j < 3; j++ {
			idx := i*3 + j
			cell := m.game.Board[i][j]
			if idx == m.selected {
				rowView += selectedStyle.Width(5).Render(gameCellToString(cell)) + " "
			} else {
				rowView += gameCellStyle.Render(gameCellToString(cell)) + " "
			}
		}
		boardView += rowView + "\n"
	}

	status := ""
	if m.game.Winner != "" {
		status = fmt.Sprintf("Vencedor: %s!", m.game.Winner)
	} else if m.game.IsDraw() {
		status = "Empate!"
	} else {
		status = fmt.Sprintf("Vez do jogador: %s", m.game.Current)
	}

	helpText := "\nUse as teclas direcionais para mover\nENTER para selecionar | ESC para voltar | Ctrl+C para sair"

	result := titleStyle.Render("JOGO DA VELHA") + "\n\n"
	result += gameBoxStyle.Width(25).Render(boardView) + "\n\n"
	result += gameStatusStyle.Render(status) + helpText

	if m.game.Winner != "" || m.game.IsDraw() {
		result += "\n\n" + helpStyle.Render("Pressione ENTER para jogar novamente ou ESC para voltar")
	}

	return bubbletea.NewView(result)
}

func gameCellToString(p game.Player) string {
	if p == "" {
		return "."
	}
	return string(p)
}