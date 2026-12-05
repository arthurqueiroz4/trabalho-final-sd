package main

import (
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/arthurqueiroz4/trabalho-final-sd/node"
)

func main() {
	n, err := node.New(node.Config{
		ID:             os.Getenv("NODE_ID"),
		Role:           node.Role(os.Getenv("ROLE")),
		DataPath:       os.Getenv("DATA_PATH"),
		Peers:          list(os.Getenv("PEERS")),
		CoordinatorURL: os.Getenv("COORDINATOR_URL"),
	})
	if err != nil {
		log.Fatal(err)
	}
	go n.Run()

	addr := env("ADDR", ":8080")
	log.Printf("nó %s (%s) ouvindo em %s", os.Getenv("NODE_ID"), os.Getenv("ROLE"), addr)
	log.Fatal(http.ListenAndServe(addr, n.Handler()))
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
