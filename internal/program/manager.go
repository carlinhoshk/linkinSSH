package program

import (
	bubbletea "charm.land/bubbletea/v2"
	"sync"
)

type Manager struct {
	mu       sync.RWMutex
	programs map[string]*bubbletea.Program
}

var globalManager *Manager

func GetManager() *Manager {
	if globalManager == nil {
		globalManager = &Manager{
			programs: make(map[string]*bubbletea.Program),
		}
	}
	return globalManager
}

func (m *Manager) Register(sessionID string, prog *bubbletea.Program) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.programs[sessionID] = prog
}

func (m *Manager) Unregister(sessionID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.programs, sessionID)
}

func (m *Manager) Get(sessionID string) (*bubbletea.Program, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	prog, ok := m.programs[sessionID]
	return prog, ok
}

func (m *Manager) GetAll() []*bubbletea.Program {
	m.mu.RLock()
	defer m.mu.RUnlock()

	progs := make([]*bubbletea.Program, 0, len(m.programs))
	for _, prog := range m.programs {
		progs = append(progs, prog)
	}
	return progs
}

func (m *Manager) Broadcast(msg bubbletea.Msg) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, prog := range m.programs {
		prog.Send(msg)
	}
}

func (m *Manager) BroadcastExcept(sessionIDExclude string, msg bubbletea.Msg) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for id, prog := range m.programs {
		if id != sessionIDExclude {
			prog.Send(msg)
		}
	}
}

func (m *Manager) Count() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.programs)
}