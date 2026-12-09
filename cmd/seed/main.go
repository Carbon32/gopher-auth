package main

import (
	"carb-backend/cmd/db"
	"carb-backend/service/auth"
	"carb-backend/service/types"
	"carb-backend/service/user"
	"carb-backend/service/utils"
	"context"
	"fmt"
	"log"
	"regexp"
	"strings"
	"time"
)

func main() {
	cfg := db.Environement
	if !cfg.SeedTestAccount {
		log.Println("Test account seeding is disabled")
		return
	}

	username := strings.ToLower(strings.TrimSpace(cfg.TestAccountUsername))
	email := strings.ToLower(strings.TrimSpace(cfg.TestAccountEmail))
	password := cfg.TestAccountPassword
	if username == "" || email == "" || password == "" {
		log.Fatal("SEED_TEST_ACCOUNT requires TEST_ACCOUNT_USERNAME, TEST_ACCOUNT_EMAIL, and TEST_ACCOUNT_PASSWORD")
	}
	if !regexp.MustCompile(`^[a-zA-Z0-9_]{3,32}$`).MatchString(username) {
		log.Fatal("TEST_ACCOUNT_USERNAME must between 3 and 32 letters, numbers, or underscores")
	}
	if err := utils.Validate.Struct(types.RegisterUser{Username: username, Email: email, Password: password}); err != nil {
		log.Fatal("invalid test account credentials: username, e-mail, or password does not meet the account rules")
	}

	passwordHash, err := auth.HashPassword(password)
	if err != nil {
		log.Fatal(err)
	}

	database, err := db.NewPostgresStorage(db.Config{
		Host: cfg.Host, Port: cfg.Port, User: cfg.User, Password: cfg.Password,
		Database: cfg.Database, SSLMode: cfg.SSLMode,
	})
	if err != nil {
		log.Fatal(err)
	}
	defer database.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	seededUser := types.User{
		FirstName: "Demo",
		LastName:  "Account",
		Username:  username,
		Email:     email,
		Password:  passwordHash,
		Verified:  true,
		Role:      types.RoleTest,
	}
	if err := user.NewStore(database).SeedTestAccount(ctx, seededUser); err != nil {
		log.Fatal(fmt.Errorf("seed test account: %w", err))
	}
	log.Printf("Test account %q is ready", username)
}
