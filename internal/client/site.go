package client

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func maintenanceEnabled(c *gin.Context) (bool, error) {
	var row struct {
		MaintenanceEnabled bool
	}
	err := db(c).Raw("SELECT maintenance_enabled FROM jra_site_settings WHERE id = 1 AND deleted_at IS NULL").Scan(&row).Error
	return row.MaintenanceEnabled, err
}

func siteStatus(c *gin.Context) {
	enabled, err := maintenanceEnabled(c)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "site status unavailable"})
		return
	}
	c.Header("Cache-Control", "no-store")
	c.Header("X-JRA-Config-Source", "nacos")
	c.JSON(http.StatusOK, gin.H{"maintenanceEnabled": enabled})
}

func requireSiteAvailable() gin.HandlerFunc {
	return func(c *gin.Context) {
		enabled, err := maintenanceEnabled(c)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{"error": "site status unavailable"})
			return
		}
		if enabled {
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{"error": "ただいまの時間は投票受付時間外です。", "maintenanceEnabled": true})
			return
		}
		c.Next()
	}
}
