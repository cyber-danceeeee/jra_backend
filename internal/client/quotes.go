package client

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func quoteOdds(c *gin.Context) {
	var request struct {
		Items []struct {
			BetType     string `json:"betType"`
			Combination string `json:"combination"`
			Units       int    `json:"units"`
		} `json:"items"`
	}
	if err := c.ShouldBindJSON(&request); err != nil || len(request.Items) == 0 || len(request.Items) > 500 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid odds vote"})
		return
	}
	total := 0
	for _, item := range request.Items {
		typeNumber, err := strconv.Atoi(item.BetType)
		if err != nil || typeNumber < 1 || typeNumber > 8 || len(item.Combination) == 0 || len(item.Combination) > 128 || item.Units < 1 || item.Units > 9999 {
			c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "invalid odds selection or amount"})
			return
		}
		total += item.Units * 100
	}
	c.JSON(http.StatusOK, gin.H{"itemCount": len(request.Items), "totalYen": total, "status": "preview"})
}

func quoteWin5(c *gin.Context) {
	var request struct {
		Items []struct {
			Mode   string  `json:"mode"`
			Groups [][]int `json:"groups"`
			Count  int     `json:"count"`
			Units  int     `json:"units"`
		} `json:"items"`
	}
	if err := c.ShouldBindJSON(&request); err != nil || len(request.Items) == 0 || len(request.Items) > 50 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid WIN5 vote"})
		return
	}
	total, combinations := 0, 0
	for _, item := range request.Items {
		if item.Mode != "1" && item.Mode != "2" && item.Mode != "3" || item.Units < 1 || item.Units > 9999 {
			c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "invalid WIN5 mode or amount"})
			return
		}
		count := item.Count
		if item.Mode == "1" {
			if len(item.Groups) != 5 {
				c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "select five WIN5 races"})
				return
			}
			count = 1
			for _, group := range item.Groups {
				if len(group) == 0 || len(group) > 18 {
					c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "invalid WIN5 horse group"})
					return
				}
				seen := map[int]bool{}
				for _, horse := range group {
					if horse < 1 || horse > 18 || seen[horse] {
						c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "invalid WIN5 horse"})
						return
					}
					seen[horse] = true
				}
				count *= len(group)
				if count > 100000 {
					c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "too many combinations"})
					return
				}
			}
		} else if count < 1 || count > 50 {
			c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "invalid WIN5 count"})
			return
		}
		total += count * item.Units * 100
		combinations += count
	}
	c.JSON(http.StatusOK, gin.H{"combinationCount": combinations, "totalYen": total, "status": "preview"})
}
