package main

import (
	"log"

	"go-rbac-api/config"
	"go-rbac-api/models"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	config.InitDB()
	config.InitCasbin()

	// 1. Create Tenants
	tenantA := models.Tenant{Name: "TenantA", Description: "Organization A"}
	tenantB := models.Tenant{Name: "TenantB", Description: "Organization B"}
	config.DB.Where(models.Tenant{Name: "TenantA"}).FirstOrCreate(&tenantA)
	config.DB.Where(models.Tenant{Name: "TenantB"}).FirstOrCreate(&tenantB)

	// 2. Define Policies (RBAC)
	// TenantA Policies
	config.Enforcer.AddPolicy("admin", "TenantA", "doc", "read")
	config.Enforcer.AddPolicy("admin", "TenantA", "doc", "write")
	config.Enforcer.AddPolicy("admin", "TenantA", "doc", "delete")
	
	config.Enforcer.AddPolicy("editor", "TenantA", "doc", "read")
	config.Enforcer.AddPolicy("editor", "TenantA", "doc", "write")
	
	config.Enforcer.AddPolicy("viewer", "TenantA", "doc", "read")

	// TenantB Policies
	config.Enforcer.AddPolicy("admin", "TenantB", "doc", "*") // Admin in B can do everything

	log.Println("Seed completed successfully")
}
