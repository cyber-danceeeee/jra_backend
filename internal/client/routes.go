package client

import "github.com/gin-gonic/gin"

// Register exposes the page-oriented contract used by the five current menus.
// The generated table CRUD handlers remain in the codebase for reference only.
func Register(group *gin.RouterGroup) {
	group.GET("/site/status", siteStatus)
	auth := group.Group("/auth")
	auth.POST("/login", requireSiteAvailable(), login)
	auth.GET("/session", RequireSession(), session)
	auth.POST("/logout", RequireSession(), logout)
	client := group.Group("/client", RequireSession(), requireSiteAvailable())
	client.GET("/catalog", catalog)
	client.GET("/wallet", walletBalance)
	client.GET("/wallet/movements", walletMovements)
	client.POST("/deposits", createDeposit)
	client.GET("/deposits", clientDeposits)
	client.POST("/odds/query", requireCentralBetting(), oddsQuery)
	client.POST("/bets/regular/quote", requireCentralBetting(), quoteRegular)
	client.POST("/bets/regular/submit", requireCentralBetting(), submitRegular)
	client.POST("/bets/local/submit", requireLocalBetting(), submitLocal)
	client.POST("/bets/odds/quote", requireCentralBetting(), quoteOdds)
	client.POST("/bets/win5/quote", requireCentralBetting(), quoteWin5)
	client.GET("/inquiry", inquiry)
	client.GET("/information/links", informationLinks)
}
