package storage

import "sync"

type User struct {
	Email    string
	Password string
}

var (
	users = make(map[string]User)
	mu    sync.RWMutex
)

func SaveUser(email, hashedPassword string) {
	mu.Lock()
	defer mu.Unlock()

	users[email] = User{
		Email:    email,
		Password: hashedPassword,
	}
}

func GetUserByEmail(email string) (User, bool) {
	mu.RLock()
	defer mu.RUnlock()

	user, exists := users[email]
	return user, exists
}
