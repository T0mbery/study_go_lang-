package mock

import (
	"log/slog"
	"week2/repositories"
)

type MockUserRepo struct{}

func (mur MockUserRepo) Save(u repositories.User) error {
	slog.Info("User successfully saved in DB", "id", u.ID)
	return nil
}

func (mur MockUserRepo) FindByID(id string) (repositories.User, error) {
	slog.Error("Can't find user in DB", "id", id)
	return repositories.User{}, nil
}

func (mur MockUserRepo) FindAll() []repositories.User {
	slog.Info("Collections of users are blank")
	return nil
}

func (mur MockUserRepo) DeleteByID(id string) error {
	slog.Info("User successfully deleted from DB", "id", id)
	return nil
}

func (mur MockUserRepo) FindByRole(role int) []repositories.User {
	slog.Info("Try get all users with role %d from DB", role)
	return nil
}
