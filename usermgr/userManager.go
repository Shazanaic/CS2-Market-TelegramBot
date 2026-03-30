package usermgr

import "sync"

type UserManager struct {
	mu          sync.Mutex
	subscribers map[int64]bool
}

func NewUserManager() *UserManager {
	return &UserManager{
		subscribers: make(map[int64]bool),
	}
}

func (um *UserManager) Add(chatID int64) {
	um.mu.Lock()
	defer um.mu.Unlock()
	um.subscribers[chatID] = true
}

func (um *UserManager) Remove(chatID int64) {
	um.mu.Lock()
	defer um.mu.Unlock()
	delete(um.subscribers, chatID)
}

func (um *UserManager) GetAll() []int64 {
	um.mu.Lock()
	defer um.mu.Unlock()

	ids := make([]int64, 0, len(um.subscribers))
	for id := range um.subscribers {
		ids = append(ids, id)
	}
	return ids
}
