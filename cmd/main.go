package main

import (
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
)

func main() {
	var (
		port     = flag.Int("port", 8080, "Port number")
		showHelp = flag.Bool("help", false, "Show help information")
	)

	flag.Parse()

	if *showHelp {
		printHelp()
		os.Exit(0)
	}

	mux := http.NewServeMux()

	slog.Info("Server is running on port", slog.Int("port", *port))
	if err := http.ListenAndServe(":"+fmt.Sprint(*port), mux); err != nil {
		slog.Error("Failed to start server", "error", err)
		os.Exit(1)
	}
}

func printHelp() {
	fmt.Println(`
			hacker board

			Usage:
			1337b04rd [--port <N>]  
			1337b04rd --help

			Options:
			--help       Show this screen.
			--port N     Port number.
		`)
}
