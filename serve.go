package main

import (
	"fmt"
	"log"
	"os"

	"euler-col/internal/report"
	"euler-col/internal/server"
)

func runServe(args []string) {
	addr := ":8080"
	if len(args) > 0 {
		addr = args[0]
	}
	log.Printf("euler-col listening on %s", server.FormatAddr(addr))
	if err := server.ListenAndServe(server.Config{Addr: addr}); err != nil {
		fmt.Fprint(os.Stderr, report.FormatError(err), "\n")
		os.Exit(1)
	}
}
