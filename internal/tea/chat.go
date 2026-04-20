package tea

import (
	"linkinSSH/internal/session"
	"fmt"
	"charm.land/lipgloss/v2"
	"charm.land/bubbles/v2/textinput"
	bubbletea "charm.land/bubbletea/v2"
	"time"
)

var chatBoxStyle = lipgloss.NewStyle().
	Border(lipgloss.RoundedBorder()).
	BorderForeground(lipgloss.Color("230")).
	Padding(1, 2)

var chatMsgStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color("86"))

type ChatModel struct {
	username   string
	messages   []string
	input      textinput.Model
	focused    bool
	lastUpdate time.Time
}

func NewChatModel(username string) *ChatModel {
	ti := textinput.New()
	ti.Placeholder = "Digite uma mensagem..."
	ti.Focus()
	ti.Prompt = "> "

	return &ChatModel{
		username:   username,
		messages:   []string{},
		input:     ti,
		focused:   true,
		lastUpdate: time.Now(),
	}
}

func (m *ChatModel) Init() bubbletea.Cmd {
	return nil
}

func (m *ChatModel) Update(msg bubbletea.Msg) (bubbletea.Model, bubbletea.Cmd) {
	switch msg := msg.(type) {
	case bubbletea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, ChangeScreen("menu", m.username)
		case "enter":
			if m.input.Value() != "" {
				chatMsg := fmt.Sprintf("[%s] %s", m.username, m.input.Value())
				m.messages = append(m.messages, chatMsg)

				broadcastMsg := []byte(chatMsg + "\n")
				session.GetManager().Broadcast(m.username, broadcastMsg)

				m.input.SetValue("")
			}
		}
	case BackToMenuMsg:
		return m, ChangeScreen("menu", m.username)
	case SystemMessageMsg:
		m.messages = append(m.messages, msg.Message)
	}

	var cmd bubbletea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m *ChatModel) View() bubbletea.View {
	var messagesView string
	for _, msg := range m.messages {
		messagesView += chatMsgStyle.Render(msg) + "\n"
	}

	helpText := "ENTER para enviar | ESC para voltar ao menu | Ctrl+C para sair"
	content := chatBoxStyle.Width(60).Render(messagesView) + "\n\n" +
		m.input.View() + "\n\n" +
		helpStyle.Render(helpText)

	return bubbletea.NewView(content)
}

type BackToMenuMsg struct{}

type SystemMessageMsg struct {
	Message string
}

func SendSystemMessage(username, msg string) bubbletea.Cmd {
	return func() bubbletea.Msg {
		return SystemMessageMsg{Message: fmt.Sprintf("[Sistema] %s entrou no chat", username)}
	}
}