package client

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func sourceSlot(stage, key string) (bet bool, valid bool) {
	if stage == "762" {
		if len(key) != 3 || key[0] != 'j' {
			return false, false
		}
		number, err := strconv.Atoi(key[1:])
		return true, err == nil && number >= 1 && number <= 50
	}
	if len(key) == 4 && key[0] == 's' && stage == "771" {
		number, err := strconv.Atoi(key[1:])
		return false, err == nil && number >= 1 && number <= 255
	}
	if len(key) == 3 {
		number, err := strconv.Atoi(key)
		return true, err == nil && number >= 1 && number <= 255
	}
	return false, false
}

// RegisterSourceStages accepts the request side of the saved CGI forms.
// The source response pages are not available yet, so no bet is accepted here.
func RegisterSourceStages(router *gin.Engine) {
	for _, stage := range []string{"741", "771", "762"} {
		stage := stage
		router.POST("/sp/pw_"+stage+"_i.cgi", RequireSession(), requireSiteAvailable(), requireCentralBetting(), func(c *gin.Context) {
			captureSourceStage(c, stage)
		})
	}
}

func captureSourceStage(c *gin.Context, stage string) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 128*1024)
	if err := c.Request.ParseForm(); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid form request"})
		return
	}
	fields := c.Request.PostForm
	if len(fields) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "empty form request"})
		return
	}
	business := map[string]string{}
	betFields := 0
	for key, values := range fields {
		if len(values) != 1 || len(values[0]) > 512 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid form field"})
			return
		}
		// Source session context is represented by our authenticated cookie.
		// Do not save opaque source tokens or user credentials.
		bet, valid := sourceSlot(stage, key)
		if valid && values[0] != "0" && values[0] != "" {
			business[key] = values[0]
			if bet {
				betFields++
			}
		}
		if (stage == "771" && key == "si") || (stage == "762" && (key == "ybcd" || key == "ts" || key == "pk" || key == "mn" || key == "jpy" || key == "hn")) {
			business[key] = values[0]
		}
	}
	if betFields == 0 && !(stage == "762" && business["mn"] != "" && business["jpy"] != "") {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "投票内容がありません。"})
		return
	}
	encoded, err := json.Marshal(business)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not save request"})
		return
	}
	if err := db(c).Exec("INSERT INTO jra_bet_stage_requests (user_id, stage, business_fields) VALUES (?, ?, ?)", currentUserID(c), stage, string(encoded)).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("could not save stage %s request", stage)})
		return
	}
	c.Header("X-Source-Response-Pending", "true")
	c.Status(http.StatusNoContent)
}
