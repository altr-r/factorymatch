package main

import (
	"log"
	"net"
	"net/http"

	"factorymatch/internal/config"
	"factorymatch/internal/db"
	"factorymatch/internal/handlers"
)

func main() {
	cfg := config.Load()
	if err := cfg.ValidateEmail(); err != nil {
		log.Fatal(err)
	}

	database, err := db.Open(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database: %v", err)
	}

	if database != nil {
		if err := db.Migrate(database); err != nil {
			log.Fatalf("migrate: %v", err)
		}
		promoted, err := db.BootstrapInitialAdmin(database, cfg.InitialAdminEmail)
		if err != nil {
			log.Fatalf("initial admin bootstrap: %v", err)
		}
		if promoted {
			log.Printf("promoted %s to initial admin", cfg.InitialAdminEmail)
		}
	} else {
		log.Println("DATABASE_URL not set - running without a database (DB routes return 503)")
	}

	mux := http.NewServeMux()
	handlers.RegisterRoutes(mux, database, cfg)
	address := net.JoinHostPort(cfg.ListenHost, cfg.Port)
	log.Printf("listening on %s", address)
	log.Fatal(http.ListenAndServe(address, mux))
}
