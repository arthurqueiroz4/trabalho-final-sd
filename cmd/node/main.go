package main

import (
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/arthurqueiroz4/trabalho-final-sd/node"
)

func main() {
	n := node.New(node.Config{
		ID:             os.Getenv("NODE_ID"),
		Role:           os.Getenv("ROLE"),
		DataPath:       os.Getenv("DATA_PATH"),
		Peers:          strings.Split(os.Getenv("PEERS"), ","),
		CoordinatorURL: os.Getenv("COORDINATOR_URL"),
	})
	go n.Run()

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}
	log.Printf("nó %s (%s) ouvindo em %s", os.Getenv("NODE_ID"), os.Getenv("ROLE"), addr)
	log.Fatal(http.ListenAndServe(addr, n.Handler()))
}
