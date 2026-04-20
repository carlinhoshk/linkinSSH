package models

import "sync"

type User struct {
	Username  string
	Write    func([]byte) int
	Connected bool
}

type UserManager struct {
	mu      sync.RWMutex
	users   map[string]*User
}

func NewUserManager() *UserManager {
	return &UserManager{
		users: make(map[string]*User),
	}
}

func (um *UserManager) Add(username string, write func([]byte) int) {
	um.mu.Lock()
	defer um.mu.Unlock()
	um.users[username] = &User{
		Username:  username,
		Write:    write,
		Connected: true,
	}
}

func (um *UserManager) Remove(username string) {
	um.mu.Lock()
	defer um.mu.Unlock()
	if u, ok := um.users[username]; ok {
		u.Connected = false
		delete(um.users, username)
	}
}

func (um *UserManager) Get(username string) (*User, bool) {
	um.mu.RLock()
	defer um.mu.RUnlock()
	u, ok := um.users[username]
	return u, ok
}

func (um *UserManager) Broadcast(message []byte, excludeUsername string) {
	um.mu.RLock()
	defer um.mu.RUnlock()
	for _, u := range um.users {
		if u.Connected && u.Username != excludeUsername {
			u.Write(message)
		}
	}
}

func (um *UserManager) GetAllUsernames() []string {
	um.mu.RLock()
	defer um.mu.RUnlock()
	usernames := make([]string, 0, len(um.users))
	for _, u := range um.users {
		usernames = append(usernames, u.Username)
	}
	return usernames
}