package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"go-backsanta/matches"
)

func main() {
	f, err := os.OpenFile("backsanta.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	log.SetOutput(io.MultiWriter(os.Stdout, f))
	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)

	mux := http.NewServeMux()
	handler := corsMiddleware(mux)

	ctrl := matches.NewController(matches.NewService())
	ctrl.RegisterRoutes(mux)

	port := 7070
	log.Printf("backsanta server starting on :%d\n", port)
	if err := http.ListenAndServe(fmt.Sprintf(":%d", port), handler); err != nil {
		log.Fatal(err)
	}
}
