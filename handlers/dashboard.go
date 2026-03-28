package handlers

import (
	"log"
	"net/http"
	"teftisistanMasterAPI/db"
	"teftisistanMasterAPI/models"

	"github.com/gin-gonic/gin"
)

// List Tenants
func DashboardIndex(c *gin.Context) {
	var tenants []models.Tenant
	result := db.DB.Find(&tenants)
	if result.Error != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{"error": "Failed to fetch tenants"})
		return
	}

	c.HTML(http.StatusOK, "dashboard.html", gin.H{
		"Tenants": tenants,
	})
}

// Add Tenant
func DashboardAddTenant(c *gin.Context) {
	companyCode := c.PostForm("companyCode")
	apiUrl := c.PostForm("apiUrl")
	isActiveStr := c.PostForm("isActive")
	isActive := isActiveStr == "on" || isActiveStr == "true" || isActiveStr == "1"

	if companyCode == "" || apiUrl == "" {
		c.Redirect(http.StatusFound, "/admin")
		return
	}

	tenant := models.Tenant{
		CompanyCode: companyCode,
		ApiUrl:      apiUrl,
		IsActive:    isActive,
	}

	result := db.DB.Create(&tenant)
	if result.Error != nil {
		log.Printf("Failed to create tenant: %v", result.Error)
	}

	c.Redirect(http.StatusFound, "/admin")
}

// Delete Tenant
func DashboardDeleteTenant(c *gin.Context) {
	id := c.Param("id")

	result := db.DB.Delete(&models.Tenant{}, id)
	if result.Error != nil {
		log.Printf("Failed to delete tenant %s: %v", id, result.Error)
	}

	c.Redirect(http.StatusFound, "/admin")
}
