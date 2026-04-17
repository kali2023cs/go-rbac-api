package config

import (
	"log"

	"github.com/casbin/casbin/v3"
	gormadapter "github.com/casbin/gorm-adapter/v3"
)

var Enforcer *casbin.Enforcer

func InitCasbin() {
	// Initialize GORM adapter
	adapter, err := gormadapter.NewAdapterByDB(DB)
	if err != nil {
		log.Fatalf("Failed to initialize Casbin adapter: %v", err)
	}

	// Load model and adapter
	Enforcer, err = casbin.NewEnforcer("rbac_model.conf", adapter)
	if err != nil {
		log.Fatalf("Failed to initialize Casbin enforcer: %v", err)
	}

	// Load policies from DB
	err = Enforcer.LoadPolicy()
	if err != nil {
		log.Fatalf("Failed to load Casbin policies: %v", err)
	}

	log.Println("Casbin enforcer initialized")
}
