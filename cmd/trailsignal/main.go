package main

import (
	"example.com/trailsignal/internal/app"
	"fmt"
	"os"
)

func main() {
	if err := app.Execute(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
