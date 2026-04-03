package main

import (
	"log"
	"time"

	"github.com/ashprao/callsmith/internal/app"
	"github.com/ashprao/callsmith/internal/awsauth"
	"github.com/ashprao/callsmith/internal/persistence"
	"github.com/ashprao/callsmith/internal/transport"
	"github.com/ashprao/callsmith/internal/ui"
)

func main() {
	// 1. Load persisted config (non-fatal; defaults on error).
	cfg, err := persistence.LoadConfig()
	if err != nil {
		log.Printf("config load: %v (using defaults)", err)
	}

	// 2. Load persisted history (non-fatal; returns an empty store on error).
	histStore, err := persistence.NewHistoryStore()
	if err != nil {
		log.Printf("history load: %v (starting fresh)", err)
	}

	// 3. Resolve AWS profiles (best-effort; non-fatal).
	profiles, err := awsauth.ListProfiles()
	if err != nil {
		log.Printf("aws profiles: %v", err)
		profiles = nil
	}

	// 4. Build the SigV4 signer and transport client.
	signer := awsauth.NewSigner()
	client := transport.NewClient(30 * time.Second)

	// 5. Assemble application layer.
	executor := app.NewExecutor(client, signer)
	histMgr := app.NewHistoryManager(histStore)

	// 6. Build and run the UI.
	uiApp := ui.NewApp(executor, histMgr, cfg, profiles)
	uiApp.RestoreSession()
	uiApp.Run()
}
