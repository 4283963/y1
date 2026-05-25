package handler

import (
	"bee-service/internal/model"
	"bee-service/internal/repository"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type HiveHandler struct {
	repo *repository.HiveRepository
}

func NewHiveHandler(repo *repository.HiveRepository) *HiveHandler {
	return &HiveHandler{repo: repo}
}

func (h *HiveHandler) ReceiveData(c *gin.Context) {
	var input model.HiveDataInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ts, err := time.Parse(time.RFC3339, input.Timestamp)
	if err != nil {
		ts = time.Now().UTC()
	}

	data := &model.HiveData{
		HiveID:      input.HiveID,
		Temperature: input.Temperature,
		Humidity:    input.Humidity,
		Weight:      input.Weight,
		Alert:       input.Alert,
		Timestamp:   ts,
	}

	if err := h.repo.Save(data); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "保存失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *HiveHandler) GetLatest(c *gin.Context) {
	results, err := h.repo.GetLatestAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	valid := make([]model.HiveLatest, 0, len(results))
	for _, r := range results {
		if r.HiveID != "" {
			valid = append(valid, r)
		}
	}
	c.JSON(http.StatusOK, gin.H{"data": valid})
}

func (h *HiveHandler) GetHistory(c *gin.Context) {
	hiveID := c.Param("hive_id")
	limitStr := c.DefaultQuery("limit", "100")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 1 || limit > 1000 {
		limit = 100
	}

	results, err := h.repo.GetHistory(hiveID, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": results})
}

func (h *HiveHandler) ExtractHoney(c *gin.Context) {
	var input model.HoneyExtractionInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	latest, err := h.repo.GetLatestHiveData(input.HiveID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "未找到该蜂箱的数据"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "查询蜂箱数据失败"})
		}
		return
	}

	if latest.Weight <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "当前蜂箱重量为 0，无需摇蜜"})
		return
	}

	operator := input.Operator
	if operator == "" {
		operator = "未指定"
	}

	if err := h.repo.RecordHoneyExtraction(input.HiveID, latest.Weight, operator); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "摇蜜记录失败"})
		return
	}

	if err := h.repo.ResetHiveWeight(input.HiveID, latest.Temperature, latest.Humidity); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "重量清零失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":          "ok",
		"hive_id":         input.HiveID,
		"honey_weight_kg": latest.Weight,
		"operator":        operator,
		"message":         "摇蜜登记成功，重量已清零",
	})
}
