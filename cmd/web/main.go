package main

import (
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/arthurqueiroz4/trabalho-final-sd/web"
)

func main() {
	s := web.New(web.Config{
		ServerName: os.Getenv("SERVER_NAME"),
		Nodes:      strings.Split(os.Getenv("NODES"), ","),
	})

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}
	log.Printf("%s ouvindo em %s", os.Getenv("SERVER_NAME"), addr)
	log.Fatal(http.ListenAndServe(addr, s.Handler()))
}
