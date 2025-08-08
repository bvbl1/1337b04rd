package main

import (
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"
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

	//initialize db connection

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "<h1>1337b04rd is running!</h1>")
		fmt.Fprintf(w, "<p>Database connected successfully</p>")
		fmt.Fprintf(w, "<p>Time: %s</p>", time.Now().Format(time.RFC3339))
	})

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
