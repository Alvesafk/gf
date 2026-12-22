package main

import (
	"fmt"
	"os"

	"github.com/Alvesafk/gf/internal/config"
	"github.com/Alvesafk/gf/internal/errors"
)

func run(c *config.Config) error {
	list, err := listOnPath(c.Path)
	if err != nil {
		return err
	}

	for _, v := range list {
		fmt.Printf("%-12s\n", v)
	}

	return nil
}

func listOnPath(path string) ([]string, error) {
	fileInfo, err := os.Stat(path)
	if err != nil {
		return nil, err
	}

	if !fileInfo.IsDir() {
		return nil, errors.NotDir
	}

	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}

	var result []string
	for _, e := range entries {
		result = append(result, e.Name())
	}

	return result, nil
}
