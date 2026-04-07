package main

import (
	"log"
	"os"
	"path/filepath"

	"github.com/adrr-dev/url-shortener-cli/cmd"
	"github.com/adrr-dev/url-shortener-cli/internal/repository"
	"github.com/adrr-dev/url-shortener-cli/internal/service"
)

func main() {
	dataFile, err := pathSetup()
	if err != nil {
		log.Fatal(err)
	}
	myRepo := repository.NewRepo(dataFile)
	myService := service.NewService(myRepo)

	cmd.SetService(myService)
	cmd.Execute()
}

func pathSetup() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	dataPath := filepath.Join(home, ".local", "share", "urlshort")

	err = os.MkdirAll(dataPath, 0o755)
	if err != nil {
		return "", err
	}

	dbPath := "data.json"
	dataFile := filepath.Join(dataPath, dbPath)

	_, err = os.Stat(dataFile)
	if os.IsNotExist(err) {
		//  File doesn't exist, create it with an empty JSON map
		err = os.WriteFile(dataFile, []byte("{}"), 0o644)
		if err != nil {
			return "", err
		}
	}

	return dataFile, nil
}
