package tea

import (
	"linkinSSH/internal/session"
	"linkinSSH/internal/game"
	"linkinSSH/internal/program"
	"fmt"
	"time"

	"charm.land/lipgloss/v2"
	"charm.land/bubbles/v2/textinput"
	"charm.land/log/v2"
	bubbletea "charm.land/bubbletea/v2"
)

var debugLog = log.WithPrefix("chat")

var titleStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color("86")).
	Bold(true).
	Padding(1)

var optionStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color("241")).
	PaddingLeft(2)

var selectedStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color("86")).
	Background(lipgloss.Color("34")).
	Bold(true).
	PaddingLeft(1)

var boxStyle = lipgloss.NewStyle().
	Border(lipgloss.RoundedBorder()).
	BorderForeground(lipgloss.Color("230")).
	Padding(1, 2)

var helpStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color("241"))

var errorStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color("196"))

type MainMenuModel struct {
	username   string
	authInput string
	isAuth    bool
	sessionID string // Para broadcast via program

	// Navegação
	current string
	selected int
	options []string

	// Estado do chat
	messages []string
	chatInput textinput.Model

	// Estado do jogo da velha
	tttGame       *game.Game
	tttSelected   int
	tttModeSelect bool
	tttMode       string
}

func NewMainMenuModelWithAuth(username string) *MainMenuModel {
	return NewMainMenuModelWithAuthAndSession(username, "")
}

func NewMainMenuModelWithAuthAndSession(username, sessionID string) *MainMenuModel {
	m := &MainMenuModel{
		username:  username,
		isAuth:    username == "" || username == "convidado",
		sessionID: sessionID,
		current:  "menu",
		selected: 0,
		options: []string{
			"[1] Chatpublico",
			"[2] Jogo da velha",
			"[3] Sair",
		},
		chatInput: textinput.New(),
	}
	m.chatInput.Placeholder = "Digite uma mensagem..."
	m.chatInput.Focus()
	m.chatInput.Prompt = "> "

	if !m.isAuth {
		session.GetManager().RegisterSession(username, func(data []byte) int {
			return 0
		})
	}
	return m
}

func (m *MainMenuModel) Init() bubbletea.Cmd {
	if m.isAuth {
		return nil
	}
	return m.startChatTimer()
}

func (m *MainMenuModel) startChatTimer() bubbletea.Cmd {
	return bubbletea.Tick(3*time.Second, func(time.Time) bubbletea.Msg {
		return ChatTickMsg{}
	})
}

type ChatTickMsg struct{}

var chatTickStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color("241")).
	Italic(true)

func (m *MainMenuModel) Update(msg bubbletea.Msg) (bubbletea.Model, bubbletea.Cmd) {
	switch msg := msg.(type) {
	case bubbletea.KeyMsg:
		if m.isAuth {
			return m.handleAuth(msg)
		}

		switch m.current {
		case "menu":
			return m.handleMenu(msg)
		case "chat":
			return m.handleChat(msg)
		case "tictactoe":
			return m.handleTicTacToe(msg)
		}
	case ChatTickMsg:
		if m.current == "chat" {
			m.messages = session.GetManager().GetChatHistory()
			return m, nil
		}
	case NewChatMessageMsg:
		debugLog.Info("Mensagem recebida via push", "msg", msg.Message)
		m.messages = session.GetManager().GetChatHistory()
	}
	return m, nil
}

func (m *MainMenuModel) handleAuth(msg bubbletea.KeyMsg) (bubbletea.Model, bubbletea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q":
		return m, bubbletea.Quit
	case "enter":
		if m.authInput == "" {
			return m, nil
		}
		m.username = m.authInput
		m.isAuth = false
		session.GetManager().RegisterSession(m.username, func(data []byte) int {
			return 0
		})
		m.selected = 0
	case "backspace":
		if len(m.authInput) > 0 {
			m.authInput = m.authInput[:len(m.authInput)-1]
		}
	default:
		m.authInput += msg.String()
	}
	return m, nil
}

func (m *MainMenuModel) handleMenu(msg bubbletea.KeyMsg) (bubbletea.Model, bubbletea.Cmd) {
	switch msg.String() {
	case "up", "k":
		if m.selected > 0 {
			m.selected--
		}
	case "down", "j":
		if m.selected < len(m.options)-1 {
			m.selected++
		}
	case "enter":
		switch m.selected {
		case 0:
			m.current = "chat"
			m.messages = session.GetManager().GetChatHistory()
			m.chatInput.SetValue("")
		case 1:
			m.current = "tictactoe"
			m.tttModeSelect = true
			m.tttSelected = 0
			m.tttGame = game.NewGame("")
		case 2:
			session.GetManager().UnregisterSession(m.username)
			return m, bubbletea.Quit
		}
	case "ctrl+c", "q":
		session.GetManager().UnregisterSession(m.username)
		return m, bubbletea.Quit
	}
	return m, nil
}

func (m *MainMenuModel) handleChat(msg bubbletea.KeyMsg) (bubbletea.Model, bubbletea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q", "esc":
		m.current = "menu"
	case "r":
		m.messages = session.GetManager().GetChatHistory()
		return m, nil
	case "enter":
		if m.chatInput.Value() != "" {
			chatMsg := fmt.Sprintf("[%s] %s", m.username, m.chatInput.Value())
			session.GetManager().AddChatMessage(chatMsg)
			m.messages = session.GetManager().GetChatHistory()

			debugLog.Info("Mensagem enviada",
				"username", m.username,
				"sessionID", m.sessionID,
				"totalPrograms", program.GetManager().Count(),
			)

			if m.sessionID != "" && program.GetManager().Count() > 1 {
				debugLog.Info("Fazendo broadcast", "msg", chatMsg)
				program.GetManager().BroadcastExcept(m.sessionID, NewChatMessage(chatMsg))
			}

			m.chatInput.SetValue("")
		}
	default:
		var cmd bubbletea.Cmd
		m.chatInput, cmd = m.chatInput.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m *MainMenuModel) handleTicTacToe(msg bubbletea.KeyMsg) (bubbletea.Model, bubbletea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q", "esc":
		m.current = "menu"
	case "enter":
		if m.tttModeSelect {
			switch m.tttSelected {
			case 0:
				m.tttMode = "pvp"
				m.tttGame = game.NewGame("pvp")
				m.tttModeSelect = false
				m.tttSelected = 4
			case 1:
				m.tttMode = "bot"
				m.tttGame = game.NewGame("bot")
				m.tttModeSelect = false
				m.tttSelected = 4
			case 2:
				m.current = "menu"
			}
			return m, nil
		}

		row := m.tttSelected / 3
		col := m.tttSelected % 3

		if m.tttGame.MakeMove(row, col) {
			if m.tttMode == "bot" && m.tttGame.Winner == "" {
				botRow, botCol := m.tttGame.BotMove()
				if botRow >= 0 {
					m.tttGame.MakeMove(botRow, botCol)
				}
			}
		}

		if m.tttGame.Winner != "" || m.tttGame.IsDraw() {
			m.tttSelected = 0
		}
	case "left", "h":
		if m.tttModeSelect {
			if m.tttSelected > 0 {
				m.tttSelected--
			}
		} else if m.tttSelected%3 > 0 {
			m.tttSelected--
		}
	case "right", "l":
		if m.tttModeSelect {
			if m.tttSelected < 2 {
				m.tttSelected++
			}
		} else if m.tttSelected%3 < 2 {
			m.tttSelected++
		}
	case "up", "k":
		if m.tttModeSelect {
			if m.tttSelected >= 3 {
				m.tttSelected -= 3
			}
		} else if m.tttSelected >= 3 {
			m.tttSelected -= 3
		}
	case "down", "j":
		if m.tttModeSelect {
			if m.tttSelected < 5 {
				m.tttSelected += 3
			}
		} else if m.tttSelected <= 5 {
			m.tttSelected += 3
		}
	}
	return m, nil
}

func (m *MainMenuModel) View() bubbletea.View {
	if m.isAuth {
		return m.viewAuth()
	}

	switch m.current {
	case "menu":
		return m.viewMenu()
	case "chat":
		return m.viewChat()
	case "tictactoe":
		return m.viewTicTacToe()
	}
	return bubbletea.NewView("")
}

func (m *MainMenuModel) viewAuth() bubbletea.View {
	body := "Bem-vindo ao LinkinSSH!\n\n"
	body += "Digite seu nome de usuario:\n\n"
	body += "> " + m.authInput + "\n\n"

	if m.username == "" && m.authInput == "" {
		body += "(Aguarde...)\n"
	}

	body += "\nPressione ENTER para continuar"
	body += "\nCtrl+C ou Q para sair"

	return bubbletea.NewView(titleStyle.Render("AUTENTICACAO") + "\n\n" + boxStyle.Render(body))
}

func (m *MainMenuModel) viewMenu() bubbletea.View {
	var optionsView string
	for i, option := range m.options {
		cursor := " "
		if i == m.selected {
			cursor = ">"
			optionsView += selectedStyle.Render(cursor + " " + option) + "\n"
		} else {
			optionsView += optionStyle.Render(cursor + " " + option) + "\n"
		}
	}

	users := session.GetManager().GetConnectedUsers()
	usersList := ""
	for _, u := range users {
		usersList += u + ", "
	}
	if usersList == "" {
		usersList = "Nenhum usuario conectado"
	} else {
		usersList = usersList[:len(usersList)-2]
	}

	body := fmt.Sprintf("Ola, %s!\n\nSelecione uma opcao:\n\n%s\n\nUse as teclas ^ para navegar\nENTER para selecionar\n\nUsuarios conectados: %s",
		m.username, optionsView, usersList)

	return bubbletea.NewView(titleStyle.Render("MENU PRINCIPAL") + "\n\n" + boxStyle.Render(body))
}

func (m *MainMenuModel) viewChat() bubbletea.View {
	var messagesView string
	for _, msg := range m.messages {
		messagesView += msgStyle.Render(msg) + "\n"
	}

	if len(messagesView) == 0 {
		messagesView = chatTickStyle.Render("(Aguarde... mensagens vao aparecer)")
	}

	var chatBoxStyle = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("230")).
		Padding(1, 2)

	statusMsg := "Pressione R para atualizar"
	helpText := statusMsg + " | ENTER para enviar | ESC para voltar | Ctrl+C para sair"
	content := chatBoxStyle.Width(60).Render(messagesView) + "\n\n" +
		m.chatInput.View() + "\n\n" +
		helpStyle.Render(helpText)

	return bubbletea.NewView(titleStyle.Render("CHAT PUBLICO") + "\n\n" + content)
}

var msgStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color("86"))

func (m *MainMenuModel) viewTicTacToe() bubbletea.View {
	if m.tttModeSelect {
		return m.viewTicTacToeModeSelect()
	}
	return m.viewTicTacToeGame()
}

func (m *MainMenuModel) viewTicTacToeModeSelect() bubbletea.View {
	options := []string{
		"[1] Jogar contra outro jogador (PvP)",
		"[2] Jogar contra o Bot",
		"[3] Voltar ao menu",
	}

	var optionsView string
	for i, option := range options {
		cursor := " "
		if i == m.tttSelected {
			cursor = ">"
			optionsView += selectedStyle.Render(cursor+" "+option) + "\n"
		} else {
			optionsView += optionStyle.Render(cursor+" "+option) + "\n"
		}
	}

	var gameBoxStyle = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("230")).
		Padding(1, 2)

	body := fmt.Sprintf("Selecione o modo de jogo:\n\n%s\n\nUse as teclas ^ para navegar\nENTER para selecionar", optionsView)
	return bubbletea.NewView(titleStyle.Render("JOGO DA VELHA") + "\n\n" + gameBoxStyle.Render(body))
}

func (m *MainMenuModel) viewTicTacToeGame() bubbletea.View {
	var boardView string
	for i := 0; i < 3; i++ {
		var rowView string
		for j := 0; j < 3; j++ {
			idx := i*3 + j
			cell := m.tttGame.Board[i][j]
			cellStr := "."
			if cell != "" {
				cellStr = string(cell)
			}

			var cellStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("86")).
				Bold(true).
				Width(5).
				AlignHorizontal(lipgloss.Center)

			if idx == m.tttSelected {
				rowView += selectedStyle.Width(5).Render(cellStr) + " "
			} else {
				rowView += cellStyle.Render(cellStr) + " "
			}
		}
		boardView += rowView + "\n"
	}

	status := ""
	if m.tttGame.Winner != "" {
		status = fmt.Sprintf("Vencedor: %s!", m.tttGame.Winner)
	} else if m.tttGame.IsDraw() {
		status = "Empate!"
	} else {
		status = fmt.Sprintf("Vez do jogador: %s", m.tttGame.Current)
	}

	helpText := "\nUse as teclas direcionais para mover\nENTER para selecionar | ESC para voltar | Ctrl+C para sair"

	var gameBoxStyle = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("230")).
		Padding(1, 2)

	var statusStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("86")).
		Bold(true)

	result := titleStyle.Render("JOGO DA VELHA") + "\n\n"
	result += gameBoxStyle.Width(25).Render(boardView) + "\n\n"
	result += statusStyle.Render(status) + helpText

	if m.tttGame.Winner != "" || m.tttGame.IsDraw() {
		result += "\n\n" + helpStyle.Render("Pressione ENTER para jogar novamente ou ESC para voltar")
	}

	return bubbletea.NewView(result)
}