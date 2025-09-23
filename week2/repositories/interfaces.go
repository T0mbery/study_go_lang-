package repositories

import "time"

type User struct {
	ID        string
	Name      string
	Email     string
	Role      int
	CreatedAt time.Time
}

type UserRepository interface {
	Save(user User) error
	FindByID(id string) (User, error)
	FindAll() []User
	DeleteByID(id string) error
	FindByRole(role int) []User
}