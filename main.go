package main

import (
	"log"
	"net/http"

	"ledgerkit/ledgerkit"
)

func main() {
	log.Fatal(http.ListenAndServe(":8080", ledgerkit.NewApp()))
}
