package models

import (
	"gorm.io/gorm"
)

// Tenant represents a multi-tenant organization
type Tenant struct {
	gorm.Model
	Name        string `gorm:"uniqueIndex;not null" json:"name"`
	Description string `json:"description"`
}

// User represents a system user belonging to a tenant
type User struct {
	gorm.Model
	Username string `gorm:"uniqueIndex;not null" json:"username"`
	Password string `gorm:"not null" json:"-"`
	TenantID uint   `gorm:"not null" json:"tenant_id"`
	Tenant   Tenant `gorm:"foreignKey:TenantID" json:"tenant"`
}

// Document is a sample resource to test RBAC/ABAC
type Document struct {
	gorm.Model
	Title    string `json:"title"`
	Content  string `json:"content"`
	OwnerID  uint   `json:"owner_id"` // Used for ABAC (Owner-only access)
	TenantID uint   `json:"tenant_id"`
	Status   string `json:"status"` // e.g., "draft", "published"
}

// Role and Permission data is managed via Casbin (casbin_rule table)
// but we can define structs if we want to return them in the Permission Matrix.
type PermissionMatrix struct {
	Role       string   `json:"role"`
	Permissions []string `json:"permissions"`
}
