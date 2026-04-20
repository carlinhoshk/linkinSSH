package middleware

import (
	"fmt"
	"linkinSSH/internal/session"
	"charm.land/log/v2"
	"charm.land/wish/v2"
	"charm.land/bubbletea/v2"
	tea "charm.land/bubbletea/v2"
	"os"
	"strings"
)

func AuthMiddleware() wish.Middleware {
	return func(app wish.Application) wish.Application {
		return tea.NewProgram(
			&authModel{app: app},
			tea.WithAltScreen(),
		)
	}
}

type authModel struct {
	app       wish.Application
	username  string
	input     string
	focused   int
	err       string
}

func (m *authModel) Init() tea.Cmd {
	return nil
}

func (m *authModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "enter":
			if m.username == "" {
				m.err = "Digite um nome de usuário"
				return m, nil
			}
			m.username = strings.TrimSpace(m.input)
			if m.username == "" {
				m.err = "Nome de usuário não pode ser vazio"
				m.input = ""
				return m, nil
			}
			return m, StartApp(m.username, m.app)
		case "backspace":
			if len(m.input) > 0 {
				m.input = m.input[:len(m.input)-1]
			}
		default:
			m.input += msg.String()
			m.err = ""
		}
	case tea.WindowSizeMsg:
		m.focused = int(msg.Width)
	}
	return m, nil
}

func (m *authModel) View() string {
	s := "\n"
	s += "╔════════════════════════════════════════╗\n"
	s += "║      Bem-vindo ao LinkinSSH!         ║\n"
	s += "╠════════════════════════════════════════╣\n"
	s += "║  Digite seu nome de usuário:          ║\n"
	s += "║                                      ║\n"
	s += fmt.Sprintf("║  > %-32s ║\n", m.input)
	s += "║                                      ║\n"
	if m.err != "" {
		s += fmt.Sprintf("║  %-33s ║\n", m.err)
	}
	s += "╠════════════════════════════════════════╣\n"
	s += "║  Pressione ENTER para continuar       ║\n"
	s += "║  Ctrl+C ou Q para sair                ║\n"
	s += "╚════════════════════════════════════════╝\n"
	return s
}

func StartApp(username string, app wish.Application) tea.Cmd {
	log.Info("Usuário autenticado", "username", username)
	session.GetManager().RegisterSession(username, func(data []byte) int {
		return 0
	})
	return func() tea.Msg {
		return wish.ExecResult{
			Session: app.Session(),
			Model:   username,
		}
	}
}