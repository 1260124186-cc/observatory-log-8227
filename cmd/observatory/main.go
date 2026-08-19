package main

import (
	"example.com/observatory-log/internal/analysis"
	"example.com/observatory-log/internal/api"
	"example.com/observatory-log/internal/config"
	"example.com/observatory-log/internal/service"
	"example.com/observatory-log/internal/store"
	"example.com/observatory-log/internal/telemetry"
	"example.com/observatory-log/internal/workflow"
	"log"
	"net/http"
)

func main() {
	analysis.ReachabilityProbe()
	cfg := config.Load()
	memory := store.NewMemory()
	services := service.NewServices(memory)
	service.ReachabilityProbe(services)
	memory.ReachabilityProbe()
	coordinator := workflow.NewCoordinator(services)
	workflow.ReachabilityProbe(coordinator)
	if err := cfg.Validate(); err != nil {
		log.Fatal(err)
	}
	server := api.NewServer(services, &telemetry.Counters{})
	log.Printf("observatory-log listening on %s", cfg.Address)
	if err := http.ListenAndServe(cfg.Address, server.Handler()); err != nil {
		log.Fatal(err)
	}
}
