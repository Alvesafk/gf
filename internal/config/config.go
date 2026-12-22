package config

import (
	"github.com/Alvesafk/gf/internal/utils"
)

type Config struct {
	Path string
}

func Build(args []string) (*Config, error) {
	path, err := utils.GetPath(args)
	if err != nil {
		return nil, err
	}

	return &Config{
		path,
	}, nil
}
