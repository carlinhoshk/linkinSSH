package tea

import bubbletea "charm.land/bubbletea/v2"

type NewChatMessageMsg struct {
	Message string
}

func NewChatMessage(msg string) bubbletea.Msg {
	return NewChatMessageMsg{Message: msg}
}