package handlers

import (
	"log"
	"net/http"
	"teftisistanMasterAPI/db"
	"teftisistanMasterAPI/models"

	"github.com/gin-gonic/gin"
)

type TenantDiscoveryResponse struct {
	ApiUrl string `json:"apiUrl"`
}

func TenantDiscoveryHandler(c *gin.Context) {
	code := c.Query("code")
	if code == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "code query parameter is required"})
		return
	}

	var tenant models.Tenant
	result := db.DB.Where("company_code = ? AND is_active = ?", code, true).First(&tenant)
	if result.Error != nil {
		log.Printf("Tenant not found or inactive for code %s: %v", code, result.Error)
		c.JSON(http.StatusNotFound, gin.H{"error": "tenant not found"})
		return
	}

	c.JSON(http.StatusOK, TenantDiscoveryResponse{
		ApiUrl: tenant.ApiUrl,
	})
}
