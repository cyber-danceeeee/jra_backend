package client

import (
	"jra/internal/maintenance"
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
	var channels struct {
		CentralEnabled bool `json:"centralEnabled"`
		LocalEnabled   bool `json:"localEnabled"`
	}
	if err := db(c).Raw("SELECT central_enabled, local_enabled FROM jra_racing_channels WHERE id = 1 AND deleted_at IS NULL").Scan(&channels).Error; err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "site status unavailable"})
		return
	}
	var notice struct {
		MaintenanceNoticeHTML string `gorm:"column:maintenance_notice_html"`
	}
	if err := db(c).Raw("SELECT COALESCE(maintenance_notice_html, '') AS maintenance_notice_html FROM jra_site_settings WHERE id = 1 AND deleted_at IS NULL").Scan(&notice).Error; err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "site status unavailable"})
		return
	}
	c.Header("Cache-Control", "no-store")
	c.Header("X-JRA-Config-Source", "nacos")
	c.JSON(http.StatusOK, gin.H{"maintenanceEnabled": enabled, "centralEnabled": channels.CentralEnabled, "localEnabled": channels.LocalEnabled, "maintenanceNoticeHtml": maintenance.SanitizeNotice(notice.MaintenanceNoticeHTML)})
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

func requireCentralBetting() gin.HandlerFunc {
	return func(c *gin.Context) {
		var row struct {
			CentralEnabled bool
		}
		if err := db(c).Raw("SELECT central_enabled FROM jra_racing_channels WHERE id=1 AND deleted_at IS NULL").Scan(&row).Error; err != nil {
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{"error": "betting status unavailable"})
			return
		}
		if !row.CentralEnabled {
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{"error": "中央競馬の投票受付時間外です。"})
			return
		}
		c.Next()
	}
}

func requireLocalBetting() gin.HandlerFunc {
	return func(c *gin.Context) {
		var row struct{ LocalEnabled bool }
		if err := db(c).Raw("SELECT local_enabled FROM jra_racing_channels WHERE id=1 AND deleted_at IS NULL").Scan(&row).Error; err != nil || !row.LocalEnabled {
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{"error": "地方競馬の投票受付時間外です。"})
			return
		}
		c.Next()
	}
}
