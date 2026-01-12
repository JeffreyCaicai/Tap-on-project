package handlers

import (
	"database/sql"
	"math/rand"
	"net/http"
	"strconv"
	"tapon-backend/db"
	"tapon-backend/models"
	"time"

	"github.com/gin-gonic/gin"
)

// GET /api/campaign/active - 获取当前活动
func CampaignActive(c *gin.Context) {
	var campaign models.Campaign
	err := db.DB.QueryRow(`
		SELECT id, name, description, start_time, end_time, daily_limit, win_limit, status
		FROM campaigns 
		WHERE status = 'active' AND start_time <= NOW() AND end_time >= NOW()
		ORDER BY created_at DESC LIMIT 1
	`).Scan(&campaign.ID, &campaign.Name, &campaign.Description, &campaign.StartTime,
		&campaign.EndTime, &campaign.DailyLimit, &campaign.WinLimit, &campaign.Status)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": "No active campaign"})
		return
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Server error"})
		return
	}

	// 获取奖品
	rows, _ := db.DB.Query(`
		SELECT id, name, type, probability, stock, image_url, description 
		FROM rewards WHERE campaign_id = $1 AND stock > 0 ORDER BY probability ASC
	`, campaign.ID)
	defer rows.Close()

	var rewards []models.Reward
	for rows.Next() {
		var r models.Reward
		rows.Scan(&r.ID, &r.Name, &r.Type, &r.Probability, &r.Stock, &r.ImageURL, &r.Description)
		if r.Type != "none" {
			rewards = append(rewards, r)
		}
	}
	campaign.Rewards = rewards

	c.JSON(http.StatusOK, gin.H{"success": true, "data": campaign})
}

// GET /api/campaign/eligibility - 检查参与资格
func CampaignEligibility(c *gin.Context) {
	userID := c.Query("user_id")
	campaignID := c.Query("campaign_id")
	if userID == "" || campaignID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "User ID and Campaign ID are required"})
		return
	}

	var dailyLimit, winLimit int
	err := db.DB.QueryRow(`SELECT daily_limit, win_limit FROM campaigns WHERE id = $1`, campaignID).
		Scan(&dailyLimit, &winLimit)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Campaign not found"})
		return
	}

	// 今日参与次数
	var todayCount int
	db.DB.QueryRow(`
		SELECT COUNT(*) FROM participation_logs 
		WHERE user_id = $1 AND campaign_id = $2 AND created_at >= CURRENT_DATE
	`, userID, campaignID).Scan(&todayCount)

	// 中奖次数
	var winCount int
	db.DB.QueryRow(`
		SELECT COUNT(*) FROM participation_logs 
		WHERE user_id = $1 AND campaign_id = $2 AND result = 'win'
	`, userID, campaignID).Scan(&winCount)

	remaining := dailyLimit - todayCount
	if remaining < 0 {
		remaining = 0
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"can_participate": remaining > 0,
			"remaining_today": remaining,
			"daily_limit":     dailyLimit,
			"can_win":         winCount < winLimit,
			"win_count":       winCount,
			"win_limit":       winLimit,
		},
	})
}

// POST /api/campaign/participate - 参与抽奖
func CampaignParticipate(c *gin.Context) {
	var req struct {
		UserID       int64  `json:"user_id" binding:"required"`
		CampaignID   int64  `json:"campaign_id" binding:"required"`
		SessionToken string `json:"session_token"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "User ID and Campaign ID are required"})
		return
	}

	// 获取活动
	var dailyLimit, winLimit int
	err := db.DB.QueryRow(`
		SELECT daily_limit, win_limit FROM campaigns WHERE id = $1 AND status = 'active'
	`, req.CampaignID).Scan(&dailyLimit, &winLimit)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Campaign not found or inactive"})
		return
	}

	// 今日参与次数
	var todayCount int
	db.DB.QueryRow(`
		SELECT COUNT(*) FROM participation_logs 
		WHERE user_id = $1 AND campaign_id = $2 AND created_at >= CURRENT_DATE
	`, req.UserID, req.CampaignID).Scan(&todayCount)

	if todayCount >= dailyLimit {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "今日参与次数已达上限（" + strconv.Itoa(dailyLimit) + "次）",
			"code":    "DAILY_LIMIT_REACHED",
		})
		return
	}

	// 中奖次数检查
	var winCount int
	db.DB.QueryRow(`
		SELECT COUNT(*) FROM participation_logs 
		WHERE user_id = $1 AND campaign_id = $2 AND result = 'win'
	`, req.UserID, req.CampaignID).Scan(&winCount)
	canWin := winCount < winLimit

	// 获取奖品
	rows, _ := db.DB.Query(`
		SELECT id, name, type, probability, stock FROM rewards 
		WHERE campaign_id = $1 AND stock > 0 ORDER BY probability ASC
	`, req.CampaignID)
	defer rows.Close()

	type rewardInfo struct {
		ID          int64
		Name        string
		Type        string
		Probability float64
		Stock       int
	}
	var rewards []rewardInfo
	for rows.Next() {
		var r rewardInfo
		rows.Scan(&r.ID, &r.Name, &r.Type, &r.Probability, &r.Stock)
		rewards = append(rewards, r)
	}

	// 抽奖
	result := "lose"
	var wonReward *rewardInfo

	if canWin && len(rewards) > 0 {
		rand.Seed(time.Now().UnixNano())
		random := rand.Float64()
		var cumulative float64

		for i := range rewards {
			cumulative += rewards[i].Probability
			if random <= cumulative && rewards[i].Stock > 0 {
				if rewards[i].Type != "none" {
					result = "win"
					wonReward = &rewards[i]
					// 扣减库存
					db.DB.Exec(`UPDATE rewards SET stock = stock - 1 WHERE id = $1`, rewards[i].ID)
					// 创建中奖记录
					db.DB.Exec(`
						INSERT INTO user_rewards (user_id, reward_id, campaign_id, status)
						VALUES ($1, $2, $3, 'pending')
					`, req.UserID, rewards[i].ID, req.CampaignID)
				}
				break
			}
		}
	}

	// 记录参与日志
	var rewardID *int64
	if wonReward != nil {
		rewardID = &wonReward.ID
	}
	db.DB.Exec(`
		INSERT INTO participation_logs (user_id, campaign_id, session_token, result, reward_id)
		VALUES ($1, $2, $3, $4, $5)
	`, req.UserID, req.CampaignID, req.SessionToken, result, rewardID)

	// 标记 session 已使用
	if req.SessionToken != "" {
		db.DB.Exec(`UPDATE nfc_sessions SET is_used = TRUE WHERE session_token = $1`, req.SessionToken)
	}

	response := gin.H{
		"result":          result,
		"remaining_today": dailyLimit - todayCount - 1,
	}
	if wonReward != nil {
		response["reward"] = gin.H{
			"id":   wonReward.ID,
			"name": wonReward.Name,
			"type": wonReward.Type,
		}
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "data": response})
}
