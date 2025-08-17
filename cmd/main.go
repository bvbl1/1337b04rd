package main

import (
	httpServer "1337b04rd/adapters/primary/http"
	"1337b04rd/adapters/secondary/postgres"
	"flag"
	"fmt"
	"log/slog"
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

	db, err := postgres.ConnectToDb()
	if err != nil {
		slog.Error("could not connect to db", slog.Any("error", err))
		os.Exit(1)
	}

	server := httpServer.NewServer(db, *port)
	if err := server.Start(); err != nil {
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
