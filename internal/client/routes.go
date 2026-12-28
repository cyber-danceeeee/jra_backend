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
	client.POST("/odds/query", oddsQuery)
	client.POST("/bets/regular/quote", quoteRegular)
	client.POST("/bets/regular/submit", submitRegular)
	client.POST("/bets/odds/quote", quoteOdds)
	client.POST("/bets/win5/quote", quoteWin5)
	client.GET("/inquiry", inquiry)
	client.GET("/information/links", informationLinks)
}
