package main

import (
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/arthurqueiroz4/trabalho-final-sd/web"
)

func main() {
	s, err := web.New(web.Config{
		ServerName: os.Getenv("SERVER_NAME"),
		Nodes:      list(os.Getenv("NODES")),
	})
	if err != nil {
		log.Fatal(err)
	}

	addr := env("ADDR", ":8080")
	log.Printf("%s ouvindo em %s", os.Getenv("SERVER_NAME"), addr)
	log.Fatal(http.ListenAndServe(addr, s.Handler()))
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func list(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(s, ",")
}
