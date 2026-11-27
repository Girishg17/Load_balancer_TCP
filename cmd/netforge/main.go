package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"tcp_lb/internal/balancer"
	"tcp_lb/internal/proxy"
)

func main() {
	backend_address := flag.String("backend_address", "127.0.0.1:9001,127.0.0.1:9002", "ip of addresses")
	listen_address := flag.String("listen_address", "127.0.0.1:9000", "listen address")
	flag.Parse()

	addresses := strings.Split(*backend_address, ",")
	for addr := range addresses {
		addresses[addr] = strings.TrimSpace(addresses[addr])
	}
	balancer, err := balancer.NewRoundRobin(addresses)

	if err != nil {
		log.Fatalf("error creating balancer:%v", err)
		return
	}
	logger := log.New(
		os.Stdout,
		"[NETFORGE] ",
		log.LstdFlags|log.Lmicroseconds,
	)
	server := proxy.NewServer(*listen_address, balancer, logger)

	ctx, cancel := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer cancel()

	if err := server.Serve(ctx); err != nil {
		logger.Fatal(err)
	}

	logger.Println("NetForge stopped")
}
