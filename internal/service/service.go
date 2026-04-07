// Package service contains the service logic
package service

import (
	"fmt"
	"os"
	"os/exec"
)

type RepoURLShort interface {
	LoadAll() (map[string]string, error)
	WriteAll(data map[string]string) error
	GetByShort(short string) (string, error)
}

type Service struct {
	Repo RepoURLShort
}

func NewService(repo RepoURLShort) *Service {
	newService := &Service{Repo: repo}
	return newService
}

func (s Service) FetchURL(short string) (string, error) {
	url, err := s.Repo.GetByShort(short)
	if err != nil {
		return "", err
	}

	return url, nil
}

func (s Service) ListAll() (map[string]string, error) {
	urlShort, err := s.Repo.LoadAll()
	if err != nil {
		return nil, err
	}

	return urlShort, nil
}

func (s Service) AddURLShort(short, url string) error {
	data, err := s.Repo.LoadAll()
	if err != nil {
		return err
	}

	data[short] = url

	err = s.Repo.WriteAll(data)
	if err != nil {
		return err
	}

	return nil
}

func (s Service) RemoveURL(short string) error {
	data, err := s.Repo.LoadAll()
	if err != nil {
		return err
	}

	delete(data, short)

	err = s.Repo.WriteAll(data)
	if err != nil {
		return err
	}

	return nil
}

func (s Service) GotoURL(short string) error {
	url, err := s.Repo.GetByShort(short)
	if err != nil {
		return err
	}
	cmd := exec.Command("xdg-open", url)

	cmd.Stderr = os.Stderr

	err = cmd.Start()
	if err != nil {
		return err
	}

	fmt.Println("sucessfully started server")
	return nil
}
