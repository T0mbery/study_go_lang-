package main

import (
	"fmt"
	"time"

	"week2/repositories"
	"week2/repositories/inmemory"
	"week2/repositories/mock"
)

func main() {
	u1 := repositories.User{
		ID:        "1",
		Name:      "N1",
		Email:     "E1",
		Role:      1,
		CreatedAt: time.Now(),
	}

	u2 := repositories.User{
		ID:        "2",
		Name:      "N2",
		Email:     "E2",
		Role:      2,
		CreatedAt: time.Now(),
	}

	var userRepo repositories.UserRepository = inmemory.InMemoryUserRepo{
		Users: make(map[string]repositories.User),
	}

	userRepo.Save(u1)
	userRepo.Save(u2)

	all_us := userRepo.FindAll()
	fmt.Println("All users: ", all_us)

	var mockRepo repositories.UserRepository = mock.MockUserRepo{}
	mockRepo.Save(u1)

	printUser := func(repo repositories.UserRepository, id string) {
		user, err := repo.FindByID(id)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		fmt.Println("Found user:", user)
	}

	printUser(userRepo, "1")
	printUser(mockRepo, "2")
	printUser(userRepo, "2")

	users_by_role := userRepo.FindByRole(1)
	fmt.Println("Users: ", users_by_role)
}
