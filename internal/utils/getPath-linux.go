//go:build !windows

package utils

import "os"

func GetPath(args []string) (string, error) {
	if len(args) < 2 {
		return os.Getwd()
	}

	return args[1], nil
}
