//go:build windows

package utils

import "syscall"

func GetPath(args []string) (string, error) {
	if len(args) < 2 {
		return syscall.Getwd()
	}

	return args[1], nil
}
