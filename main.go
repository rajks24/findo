package main

import (
	"errors"
	"os"
	"os/exec"

	"github.com/rajks24/findo/cmd"
)

func main() {
	if err := cmd.New().Execute(); err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) && exit.ExitCode() > 0 {
			os.Exit(exit.ExitCode())
		}
		os.Exit(1)
	}
}
