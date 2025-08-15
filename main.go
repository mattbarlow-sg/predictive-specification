package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: specification-agent <command> [arguments]")
		fmt.Println("\nAvailable commands:")
		fmt.Println("  mpc     MPC (Model Predictive Control) validation and management")
		os.Exit(1)
	}

	switch os.Args[1] {
	case "mpc":
		// Build and run the mpc command
		mpcPath := filepath.Join("cmd", "mpc")
		cmd := exec.Command("go", append([]string{"run", mpcPath}, os.Args[2:]...)...)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.Stdin = os.Stdin
		if err := cmd.Run(); err != nil {
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", os.Args[1])
		os.Exit(1)
	}
}