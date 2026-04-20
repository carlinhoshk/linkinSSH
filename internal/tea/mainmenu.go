package tea

import (
	"linkinSSH/internal/session"
	"fmt"
	"charm.land/lipgloss/v2"
	bubbletea "charm.land/bubbletea/v2"
)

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
	username  string
	authInput string
	isAuth    bool
	selected int
	options  []string
	err      string
}

func NewMainMenuModelWithAuth(username string) *MainMenuModel {
	m := &MainMenuModel{
		username: username,
		isAuth:   username == "" || username == "convidado",
		selected: 0,
		options: []string{
			"[1] Chatpublico",
			"[2] Jogo da velha",
			"[3] Sair",
		},
	}
	if !m.isAuth {
		session.GetManager().RegisterSession(username, func(data []byte) int {
			return 0
		})
	}
	return m
}

func (m *MainMenuModel) Init() bubbletea.Cmd {
	return nil
}

func (m *MainMenuModel) Update(msg bubbletea.Msg) (bubbletea.Model, bubbletea.Cmd) {
	switch msg := msg.(type) {
	case bubbletea.KeyMsg:
		if m.isAuth {
			return m.handleAuth(msg)
		}
		return m.handleMenu(msg)
	}
	return m, nil
}

func (m *MainMenuModel) handleAuth(msg bubbletea.KeyMsg) (bubbletea.Model, bubbletea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q":
		return m, bubbletea.Quit
	case "enter":
		if m.authInput == "" {
			m.err = "Digite um nome de usuario"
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
			m.err = ""
		}
	default:
		m.authInput += msg.String()
		m.err = ""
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
		_, cmd := m.handleSelect()
		return m, cmd
	case "ctrl+c", "q":
		session.GetManager().UnregisterSession(m.username)
		return m, bubbletea.Quit
	}
	return m, nil
}

func (m *MainMenuModel) handleSelect() (bubbletea.Model, bubbletea.Cmd) {
	switch m.selected {
	case 0:
		return m, func() bubbletea.Msg {
			return ChangeScreenMsg{Screen: "chat", Username: m.username}
		}
	case 1:
		return m, func() bubbletea.Msg {
			return ChangeScreenMsg{Screen: "tictactoe", Username: m.username}
		}
	case 2:
		session.GetManager().UnregisterSession(m.username)
		return m, bubbletea.Quit
	}
	return m, nil
}

func (m *MainMenuModel) View() bubbletea.View {
	if m.isAuth {
		return m.viewAuth()
	}
	return m.viewMenu()
}

func (m *MainMenuModel) viewAuth() bubbletea.View {
	body := "Bem-vindo ao LinkinSSH!\n\n"
	body += "Digite seu nome de usuario:\n\n"
	body += "> " + m.authInput + "\n\n"
	if m.err != "" {
		body += errorStyle.Render(m.err) + "\n"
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

type ChangeScreenMsg struct {
	Screen   string
	Username string
}

func ChangeScreen(screen, username string) bubbletea.Cmd {
	return func() bubbletea.Msg {
		return ChangeScreenMsg{Screen: screen, Username: username}
	}
}