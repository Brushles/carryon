//go:build !windows

package main

import (
	"fmt"
	"os"

	"carryon/internal/shell"
)

// On other systems the program only serves the interface, for development.
func run(s *shell.Shell, _ bool) error {
	url, err := s.Listen()
	if err != nil {
		return err
	}
	fmt.Println(url)
	select {}
}

func showError(err error) { fmt.Fprintln(os.Stderr, err) }
