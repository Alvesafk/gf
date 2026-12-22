package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/Alvesafk/gf/internal/config"
	"github.com/Alvesafk/gf/internal/errors"
)

func run(c *config.Config) error {
	list, err := listOnPath(c.Path)
	if err != nil {
		return err
	}

	printResult(list)

	return nil
}

func listOnPath(path string) ([]os.DirEntry, error) {
	fileInfo, err := os.Stat(path)
	if err != nil {
		return nil, err
	}

	if !fileInfo.IsDir() {
		return nil, errors.NotDir
	}

	return os.ReadDir(path)
}

func printResult(entries []os.DirEntry) {
	var sb strings.Builder
	for _, e := range entries {
		sb.WriteString(e.Name())

		if e.IsDir() {
			sb.WriteString("/")
		}

		sb.WriteString("\n")
	}

	fmt.Println("Files")
	fmt.Print(sb.String())
}
