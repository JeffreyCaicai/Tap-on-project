package handlers

import (
	"database/sql"
	"net/http"
	"tapon-backend/db"
	"tapon-backend/models"
	"time"

	"github.com/gin-gonic/gin"
)

// GET /api/reward/my - 获取我的奖励列表
func RewardMy(c *gin.Context) {
	userID := c.Query("user_id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "User ID is required"})
		return
	}

	rows, err := db.DB.Query(`
		SELECT ur.id, ur.status, ur.claim_info, ur.created_at, ur.claimed_at,
			   r.name, r.type, r.description, r.image_url, c.name
		FROM user_rewards ur
		JOIN rewards r ON ur.reward_id = r.id
		JOIN campaigns c ON ur.campaign_id = c.id
		WHERE ur.user_id = $1
		ORDER BY ur.created_at DESC
	`, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Server error"})
		return
	}
	defer rows.Close()

	var rewards []models.UserReward
	for rows.Next() {
		var r models.UserReward
		var claimInfo sql.NullString
		var claimedAt sql.NullTime
		rows.Scan(&r.ID, &r.Status, &claimInfo, &r.CreatedAt, &claimedAt,
			&r.RewardName, &r.RewardType, &r.RewardDescription, &r.RewardImage, &r.CampaignName)
		if claimInfo.Valid {
			r.ClaimInfo = claimInfo.String
		}
		if claimedAt.Valid {
			r.ClaimedAt = &claimedAt.Time
		}
		rewards = append(rewards, r)
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "data": rewards})
}

// POST /api/reward/claim/:id - 领取奖励
func RewardClaim(c *gin.Context) {
	rewardID := c.Param("id")
	var req struct {
		UserID    int64                  `json:"user_id" binding:"required"`
		ClaimInfo map[string]interface{} `json:"claim_info"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "User ID is required"})
		return
	}

	// 获取奖励记录
	var status, rewardType string
	err := db.DB.QueryRow(`
		SELECT ur.status, r.type
		FROM user_rewards ur
		JOIN rewards r ON ur.reward_id = r.id
		WHERE ur.id = $1 AND ur.user_id = $2
	`, rewardID, req.UserID).Scan(&status, &rewardType)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Reward not found"})
		return
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Server error"})
		return
	}

	if status != "pending" {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Reward already claimed or expired"})
		return
	}

	// 实物奖励需要收货信息
	if rewardType == "physical" && req.ClaimInfo == nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Claim info is required for physical rewards"})
		return
	}

	// 更新领取状态
	now := time.Now()
	_, err = db.DB.Exec(`
		UPDATE user_rewards SET status = 'claimed', claim_info = $1, claimed_at = $2 WHERE id = $3
	`, req.ClaimInfo, now, rewardID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Server error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Reward claimed successfully"})
}
