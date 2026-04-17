package handlers

import (
	"net/http"

	"go-rbac-api/config"
	"github.com/gin-gonic/gin"
)

// AddPolicy adds a new permission rule
func AddPolicy(c *gin.Context) {
	var input struct {
		Role   string `json:"role" binding:"required"`
		Tenant string `json:"tenant" binding:"required"`
		Object string `json:"object" binding:"required"`
		Action string `json:"action" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Casbin: AddPolicy(sub, dom, obj, act)
	success, err := config.Enforcer.AddPolicy(input.Role, input.Tenant, input.Object, input.Action)
	if err != nil || !success {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add policy"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Policy added successfully"})
}

// GetPermissionMatrix returns all policies for a tenant
func GetPermissionMatrix(c *gin.Context) {
	tenantName, _ := c.Get("tenant_name")
	
	// Get all policies for this domain (tenant)
	policies, _ := config.Enforcer.GetFilteredPolicy(1, tenantName.(string))

	c.JSON(http.StatusOK, gin.H{
		"tenant":   tenantName,
		"policies": policies,
	})
}

// AssignRole assigns a role to a user
func AssignRole(c *gin.Context) {
	var input struct {
		Username string `json:"username" binding:"required"`
		Role     string `json:"role" binding:"required"`
		Tenant   string `json:"tenant" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Casbin: AddGroupingPolicy(user, role, dom)
	success, err := config.Enforcer.AddGroupingPolicy(input.Username, input.Role, input.Tenant)
	if err != nil || !success {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to assign role"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Role assigned successfully"})
}
