// Package repository contains the repo logic
package repository

import (
	"encoding/json"
	"fmt"
	"os"
)

// data format is map[string]string
// where key is shortened and value is url

type Repo struct {
	DataFile string
}

func NewRepo(dataFile string) *Repo {
	newRepo := &Repo{DataFile: dataFile}
	return newRepo
}

func (r Repo) LoadAll() (map[string]string, error) {
	file, err := os.Open(r.DataFile)
	if err != nil {
		return nil, err
	}
	dec := json.NewDecoder(file)

	defer func() { _ = file.Close() }()

	var data map[string]string
	err = dec.Decode(&data)

	return data, err
}

func (r Repo) WriteAll(data map[string]string) error {
	file, err := os.Create(r.DataFile)
	if err != nil {
		return err
	}

	defer func() { _ = file.Close() }()

	enc := json.NewEncoder(file)
	err = enc.Encode(data)
	return err
}

func (r Repo) GetByShort(short string) (string, error) {
	data, err := r.LoadAll()
	if err != nil {
		return "", err
	}

	url, ok := data[short]
	if !ok {
		return "", fmt.Errorf("could not find url")
	}
	return url, nil
}
