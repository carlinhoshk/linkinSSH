package session

import (
	"linkinSSH/internal/models"
	"sync"
)

type Manager struct {
	mu          sync.RWMutex
	sessions    map[string]*models.UserManager
	chatHistory []string
}

var globalManager *Manager

func GetManager() *Manager {
	if globalManager == nil {
		globalManager = &Manager{
			sessions:    make(map[string]*models.UserManager),
			chatHistory: make([]string, 0),
		}
	}
	return globalManager
}

func (m *Manager) RegisterSession(username string, write func([]byte) int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.sessions[username]; !ok {
		m.sessions[username] = models.NewUserManager()
	}
	m.sessions[username].Add(username, write)
}

func (m *Manager) UnregisterSession(username string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if um, ok := m.sessions[username]; ok {
		um.Remove(username)
		if len(um.GetAllUsernames()) == 0 {
			delete(m.sessions, username)
		}
	}
}

func (m *Manager) Broadcast(username string, message []byte) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if um, ok := m.sessions[username]; ok {
		um.Broadcast(message, username)
	}
}

func (m *Manager) BroadcastToAll(message []byte) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, um := range m.sessions {
		um.Broadcast(message, "")
	}
}

func (m *Manager) GetConnectedUsers() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var allUsers []string
	for _, um := range m.sessions {
		allUsers = append(allUsers, um.GetAllUsernames()...)
	}
	return allUsers
}

func (m *Manager) AddChatMessage(msg string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.chatHistory = append(m.chatHistory, msg)
	if len(m.chatHistory) > 100 {
		m.chatHistory = m.chatHistory[len(m.chatHistory)-100:]
	}
}

func (m *Manager) GetChatHistory() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make([]string, len(m.chatHistory))
	copy(result, m.chatHistory)
	return result
}