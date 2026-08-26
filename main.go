package main

import (
	"fmt"
	"os"

	"abrams-fc/internal/api"
	"abrams-fc/internal/cli"
)

func main() {
	if len(os.Args) < 2 {
		runServe()
		return
	}
	if os.Args[1] == "serve" {
		runServe()
		return
	}
	os.Exit(cli.Main(os.Args[1:], os.Stdout, os.Stderr))
}

func runServe() {
	srv := api.New(api.DefaultConfig())
	fmt.Fprintf(os.Stdout, "abrams-fc server listening on %s\n", srv.Addr())
	if err := srv.ListenAndServe(); err != nil {
		fmt.Fprintf(os.Stderr, "server error: %v\n", err)
		os.Exit(1)
	}
}
