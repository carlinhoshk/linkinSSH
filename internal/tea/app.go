package tea

import (
	bubbletea "charm.land/bubbletea/v2"
)

type AppModel struct {
	current   string
	username  string
	menu      *MainMenuModel
	chat      *ChatModel
	tictactoe *TicTacToeModel
}

func NewAppModel(username string) *AppModel {
	return &AppModel{
		current:  "menu",
		username: username,
		menu:    NewMainMenuModelWithAuth(username),
	}
}

func (m *AppModel) Init() bubbletea.Cmd {
	return nil
}

func (m *AppModel) Update(msg bubbletea.Msg) (bubbletea.Model, bubbletea.Cmd) {
	switch msg := msg.(type) {
	case ChangeScreenMsg:
		return m.handleScreenChange(msg)
	}

	switch m.current {
	case "menu":
		if m.menu != nil {
			updated, cmd := m.menu.Update(msg)
			m.menu = updated.(*MainMenuModel)
			return m, cmd
		}
	case "chat":
		if m.chat != nil {
			updated, cmd := m.chat.Update(msg)
			m.chat = updated.(*ChatModel)
			return m, cmd
		}
	case "tictactoe":
		if m.tictactoe != nil {
			updated, cmd := m.tictactoe.Update(msg)
			m.tictactoe = updated.(*TicTacToeModel)
			return m, cmd
		}
	}
	return m, nil
}

func (m *AppModel) handleScreenChange(msg ChangeScreenMsg) (bubbletea.Model, bubbletea.Cmd) {
	m.current = msg.Screen
	switch msg.Screen {
	case "chat":
		m.chat = NewChatModel(msg.Username)
	case "tictactoe":
		m.tictactoe = NewTicTacToeModel(msg.Username)
	case "menu":
		m.menu = NewMainMenuModelWithAuth(msg.Username)
	}
	return m, nil
}

func (m *AppModel) View() bubbletea.View {
	switch m.current {
	case "menu":
		if m.menu != nil {
			return m.menu.View()
		}
	case "chat":
		if m.chat != nil {
			return m.chat.View()
		}
	case "tictactoe":
		if m.tictactoe != nil {
			return m.tictactoe.View()
		}
	}
	return bubbletea.NewView("")
}