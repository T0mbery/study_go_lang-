package inmemory

import (
	"fmt"
	"week2/repositories"
)

type InMemoryUserRepo struct {
	Users map[string]repositories.User
}

func (imur InMemoryUserRepo) Save(u repositories.User) error {
	imur.Users[u.ID] = u
	return fmt.Errorf("ошибка")
}

func (imur InMemoryUserRepo) FindByID(id string) (repositories.User, error) {
	if user, exists := imur.Users[id]; exists {
		return user, nil
	}
	return repositories.User{}, fmt.Errorf("Error: User with id %s not found", id)
}

func (imur InMemoryUserRepo) FindAll() []repositories.User {
	users := make([]repositories.User, 0, len(imur.Users))
	for _, v := range imur.Users {
		users = append(users, v)
	}
	return users
}

func (imur InMemoryUserRepo) DeleteByID(id string) error {
	if _, exists := imur.Users[id]; exists {
		delete(imur.Users, id)
		return nil
	}
	return fmt.Errorf("Error: User with id %s is absent", id)
}

func (imur InMemoryUserRepo) FindByRole(role int) []repositories.User {
	users := make([]repositories.User, 0)
	for _, v := range imur.Users {
		if v.Role == role {
			users = append(users, v)
		}
	}

	return users
}
