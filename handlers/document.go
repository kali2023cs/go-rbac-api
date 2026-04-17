package handlers

import (
	"net/http"

	"go-rbac-api/config"
	"go-rbac-api/models"
	"github.com/gin-gonic/gin"
)

func GetDocuments(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	var docs []models.Document
	config.DB.Where("tenant_id = ?", tenantID).Find(&docs)
	c.JSON(http.StatusOK, docs)
}

func CreateDocument(c *gin.Context) {
	var input models.Document
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, _ := c.Get("user_id")
	tenantID, _ := c.Get("tenant_id")

	input.OwnerID = userID.(uint)
	input.TenantID = tenantID.(uint)

	if err := config.DB.Create(&input).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not create document"})
		return
	}

	c.JSON(http.StatusOK, input)
}

func DeleteDocument(c *gin.Context) {
	id := c.Param("id")
	tenantID, _ := c.Get("tenant_id")

	var doc models.Document
	if err := config.DB.Where("id = ? AND tenant_id = ?", id, tenantID).First(&doc).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Document not found"})
		return
	}

	config.DB.Delete(&doc)
	c.JSON(http.StatusOK, gin.H{"message": "Document deleted"})
}
