package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

func main() {
	exePath, err := os.Executable()
	if err != nil {
		fmt.Fprintln(os.Stderr, "cannot determine executable path:", err)
		os.Exit(1)
	}

	script := filepath.Join(filepath.Dir(exePath), "dispatch.mjs")
	script, err = filepath.Abs(script)
	if err != nil {
		fmt.Fprintln(os.Stderr, "cannot resolve dispatch.mjs path:", err)
		os.Exit(1)
	}

	node, err := exec.LookPath("node")
	if err != nil {
		fmt.Fprintln(os.Stderr, "node not found in PATH:", err)
		os.Exit(1)
	}

	cmd := exec.Command(node, script)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			os.Exit(exitErr.ExitCode())
		}
		fmt.Fprintln(os.Stderr, "failed to run node:", err)
		os.Exit(1)
	}
}