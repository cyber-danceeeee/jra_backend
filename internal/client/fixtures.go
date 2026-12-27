package client

import (
	"embed"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// These are the saved source-page snapshots. They are demo data, not live JRA prices.
//
//go:embed fixtures/*.json
var fixtures embed.FS

type oddsRequest struct {
	SelectionMode string `json:"selectionMode" binding:"required"`
	BetType       string `json:"betType" binding:"required"`
	Horses        []int  `json:"horses"`
}

func fixture(name string, value any) error {
	data, err := fixtures.ReadFile("fixtures/" + name + ".json")
	if err != nil {
		return err
	}
	return json.Unmarshal(data, value)
}

func catalog(c *gin.Context) {
	var data map[string]any
	if err := fixture("catalog", &data); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "catalog unavailable"})
		return
	}
	c.JSON(http.StatusOK, data)
}

func oddsQuery(c *gin.Context) {
	var request oddsRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid odds query"})
		return
	}
	if request.SelectionMode != "styles" && request.SelectionMode != "popular" && request.SelectionMode != "horses" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid selection mode"})
		return
	}
	var data map[string]map[string]json.RawMessage
	if err := fixture("odds", &data); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "odds unavailable"})
		return
	}
	encoded, found := data[request.SelectionMode][request.BetType]
	if !found {
		c.JSON(http.StatusBadRequest, gin.H{"error": "unsupported bet type"})
		return
	}
	var result struct {
		Value     string           `json:"value"`
		Label     string           `json:"label"`
		Kind      string           `json:"kind"`
		ListClass string           `json:"listClass"`
		SortLabel string           `json:"sortLabel"`
		UpdatedAt string           `json:"updatedAt"`
		TieNote   string           `json:"tieNote,omitempty"`
		Rows      []map[string]any `json:"rows"`
	}
	if err := json.Unmarshal(encoded, &result); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "odds unavailable"})
		return
	}
	if request.SelectionMode == "horses" {
		if len(request.Horses) < 3 || len(request.Horses) > 7 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "select 3 to 7 horses"})
			return
		}
		selected := map[int]bool{}
		for _, horse := range request.Horses {
			if horse < 1 || horse > 18 || selected[horse] {
				c.JSON(http.StatusBadRequest, gin.H{"error": "invalid horse selection"})
				return
			}
			selected[horse] = true
		}
		rows := make([]map[string]any, 0)
		for _, row := range result.Rows {
			horses := []int{}
			if members, ok := row["horses"].([]any); ok {
				for _, value := range members {
					horses = append(horses, int(value.(float64)))
				}
			} else if number, ok := row["number"].(string); ok {
				horse, _ := strconv.Atoi(number)
				horses = append(horses, horse)
			}
			include := len(horses) > 0
			for _, horse := range horses {
				include = include && selected[horse]
			}
			if include {
				row["order"] = "(" + strconv.Itoa(len(rows)+1) + ")"
				rows = append(rows, row)
			}
		}
		result.Rows = rows
	}
	c.JSON(http.StatusOK, result)
}

func informationLinks(c *gin.Context) {
	type link struct {
		SectionKey  string `json:"sectionKey"`
		LinkKey     string `json:"linkKey"`
		Label       string `json:"label"`
		TargetURL   string `json:"targetUrl"`
		OpensNewTab bool   `json:"opensNewTab"`
	}
	var links []link
	err := db(c).Table("jra_information_links").Select("section_key, link_key, label, target_url, opens_new_tab").Where("deleted_at IS NULL AND (active_from IS NULL OR active_from <= NOW()) AND (active_to IS NULL OR active_to >= NOW())").Order("section_key, sort_order, id").Scan(&links).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "information links unavailable"})
		return
	}
	if links == nil {
		links = []link{}
	}
	c.JSON(http.StatusOK, gin.H{"links": links})
}
