package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/joho/godotenv"
)

type Environment struct {
	DiscordApplicationID string
	DiscordAuthorization string
	DatabasePath         string
}

var applicationEnvironment *Environment

func initEnvironment() (*Environment, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	applicationID := os.Getenv("DISCORD_APPLICATION_ID")
	if applicationID == "" {
		return nil, fmt.Errorf("environment variable DISCORD_APPLICATION_ID not set")
	}
	authorization := os.Getenv("DISCORD_AUTHORIZATION")
	if authorization == "" {
		return nil, fmt.Errorf("environment variable DISCORD_AUTHORIZATION not set")
	}
	databasePath := os.Getenv("DB_PATH")
	if databasePath == "" {
		return nil, fmt.Errorf("environment variable DB_PATH not set")
	}
	applicationEnvironment = &Environment{
		DatabasePath:         databasePath,
		DiscordApplicationID: applicationID,
		DiscordAuthorization: authorization,
	}
	return applicationEnvironment, nil
}

func GetEnvironment() (*Environment, error) {
	if applicationEnvironment != nil {
		return applicationEnvironment, nil
	}
	return initEnvironment()
}
