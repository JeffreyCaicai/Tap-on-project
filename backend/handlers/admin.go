package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"tapon-backend/db"

	"github.com/gin-gonic/gin"
)

// GET /api/admin/stats - 获取总体统计
func AdminStats(c *gin.Context) {
	var totalUsers, activeCampaigns, totalPart, totalWins, totalClaims int
	db.DB.QueryRow("SELECT COUNT(*) FROM users").Scan(&totalUsers)
	db.DB.QueryRow("SELECT COUNT(*) FROM campaigns WHERE status = 'active'").Scan(&activeCampaigns)
	db.DB.QueryRow("SELECT COUNT(*) FROM participation_logs").Scan(&totalPart)
	db.DB.QueryRow("SELECT COUNT(*) FROM participation_logs WHERE result = 'win'").Scan(&totalWins)
	db.DB.QueryRow("SELECT COUNT(*) FROM user_rewards WHERE status = 'claimed'").Scan(&totalClaims)

	winRate := "0%"
	claimRate := "0%"
	if totalPart > 0 {
		winRate = fmt.Sprintf("%.2f%%", float64(totalWins)/float64(totalPart)*100)
	}
	if totalWins > 0 {
		claimRate = fmt.Sprintf("%.2f%%", float64(totalClaims)/float64(totalWins)*100)
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"total_users":         totalUsers,
			"active_campaigns":    activeCampaigns,
			"total_participations": totalPart,
			"total_wins":          totalWins,
			"total_claims":        totalClaims,
			"win_rate":            winRate,
			"claim_rate":          claimRate,
		},
	})
}

// GET /api/admin/campaigns - 获取所有活动
func AdminCampaigns(c *gin.Context) {
	rows, _ := db.DB.Query(`
		SELECT c.id, c.name, c.description, c.start_time, c.end_time, c.daily_limit, c.win_limit, c.status, c.created_at,
			(SELECT COUNT(*) FROM participation_logs WHERE campaign_id = c.id) as part_count,
			(SELECT COUNT(*) FROM participation_logs WHERE campaign_id = c.id AND result = 'win') as win_count
		FROM campaigns c ORDER BY created_at DESC
	`)
	defer rows.Close()

	var campaigns []gin.H
	for rows.Next() {
		var id, dailyLimit, winLimit, partCount, winCount int
		var name, description, status string
		var startTime, endTime, createdAt interface{}
		rows.Scan(&id, &name, &description, &startTime, &endTime, &dailyLimit, &winLimit, &status, &createdAt, &partCount, &winCount)
		campaigns = append(campaigns, gin.H{
			"id": id, "name": name, "description": description, "start_time": startTime, "end_time": endTime,
			"daily_limit": dailyLimit, "win_limit": winLimit, "status": status, "created_at": createdAt,
			"participation_count": partCount, "win_count": winCount,
		})
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": campaigns})
}

// POST /api/admin/campaigns - 创建活动
func AdminCreateCampaign(c *gin.Context) {
	var req struct {
		Name        string `json:"name" binding:"required"`
		Description string `json:"description"`
		StartTime   string `json:"start_time" binding:"required"`
		EndTime     string `json:"end_time" binding:"required"`
		DailyLimit  int    `json:"daily_limit"`
		WinLimit    int    `json:"win_limit"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	if req.DailyLimit == 0 { req.DailyLimit = 3 }
	if req.WinLimit == 0 { req.WinLimit = 1 }

	var id int64
	err := db.DB.QueryRow(`
		INSERT INTO campaigns (name, description, start_time, end_time, daily_limit, win_limit, status)
		VALUES ($1, $2, $3, $4, $5, $6, 'active') RETURNING id
	`, req.Name, req.Description, req.StartTime, req.EndTime, req.DailyLimit, req.WinLimit).Scan(&id)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Server error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": gin.H{"id": id}})
}

// PUT /api/admin/campaigns/:id - 更新活动
func AdminUpdateCampaign(c *gin.Context) {
	id := c.Param("id")
	var req map[string]interface{}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	// 动态构建 UPDATE 语句
	query := "UPDATE campaigns SET "
	args := []interface{}{}
	i := 1
	for k, v := range req {
		if i > 1 { query += ", " }
		query += k + " = $" + strconv.Itoa(i)
		args = append(args, v)
		i++
	}
	query += " WHERE id = $" + strconv.Itoa(i)
	args = append(args, id)

	db.DB.Exec(query, args...)
	c.JSON(http.StatusOK, gin.H{"success": true})
}

// GET /api/admin/rewards - 获取所有奖品
func AdminRewards(c *gin.Context) {
	campaignID := c.Query("campaign_id")
	query := `
		SELECT r.id, r.campaign_id, r.name, r.type, r.probability, r.stock, r.description, c.name,
			(SELECT COUNT(*) FROM user_rewards WHERE reward_id = r.id) as won_count
		FROM rewards r JOIN campaigns c ON r.campaign_id = c.id
	`
	if campaignID != "" {
		query += " WHERE r.campaign_id = " + campaignID
	}
	query += " ORDER BY r.campaign_id, r.probability ASC"

	rows, _ := db.DB.Query(query)
	defer rows.Close()

	var rewards []gin.H
	for rows.Next() {
		var id, campID, stock, wonCount int
		var name, rtype, desc, campName string
		var prob float64
		rows.Scan(&id, &campID, &name, &rtype, &prob, &stock, &desc, &campName, &wonCount)
		rewards = append(rewards, gin.H{
			"id": id, "campaign_id": campID, "name": name, "type": rtype,
			"probability": prob, "stock": stock, "description": desc,
			"campaign_name": campName, "won_count": wonCount,
		})
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": rewards})
}

// POST /api/admin/rewards - 创建奖品
func AdminCreateReward(c *gin.Context) {
	var req struct {
		CampaignID  int64   `json:"campaign_id" binding:"required"`
		Name        string  `json:"name" binding:"required"`
		Type        string  `json:"type"`
		Probability float64 `json:"probability" binding:"required"`
		Stock       int     `json:"stock"`
		Description string  `json:"description"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	if req.Type == "" { req.Type = "digital" }

	var id int64
	err := db.DB.QueryRow(`
		INSERT INTO rewards (campaign_id, name, type, probability, stock, description)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING id
	`, req.CampaignID, req.Name, req.Type, req.Probability, req.Stock, req.Description).Scan(&id)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Server error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": gin.H{"id": id}})
}

// PUT /api/admin/rewards/:id - 更新奖品
func AdminUpdateReward(c *gin.Context) {
	id := c.Param("id")
	var req map[string]interface{}
	c.ShouldBindJSON(&req)

	query := "UPDATE rewards SET "
	args := []interface{}{}
	i := 1
	for k, v := range req {
		if i > 1 { query += ", " }
		query += k + " = $" + strconv.Itoa(i)
		args = append(args, v)
		i++
	}
	query += " WHERE id = $" + strconv.Itoa(i)
	args = append(args, id)

	db.DB.Exec(query, args...)
	c.JSON(http.StatusOK, gin.H{"success": true})
}

// GET /api/admin/users - 获取用户列表
func AdminUsers(c *gin.Context) {
	rows, _ := db.DB.Query(`
		SELECT u.id, u.phone, u.nickname, u.status, u.created_at,
			(SELECT COUNT(*) FROM participation_logs WHERE user_id = u.id) as part_count,
			(SELECT COUNT(*) FROM user_rewards WHERE user_id = u.id) as win_count
		FROM users u ORDER BY created_at DESC LIMIT 100
	`)
	defer rows.Close()

	var users []gin.H
	for rows.Next() {
		var id, partCount, winCount int
		var phone, nickname, status string
		var createdAt interface{}
		rows.Scan(&id, &phone, &nickname, &status, &createdAt, &partCount, &winCount)
		users = append(users, gin.H{
			"id": id, "phone": phone, "nickname": nickname, "status": status,
			"created_at": createdAt, "participation_count": partCount, "win_count": winCount,
		})
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": users})
}

// GET /api/admin/participations - 获取参与记录
func AdminParticipations(c *gin.Context) {
	rows, _ := db.DB.Query(`
		SELECT p.id, u.phone, u.nickname, c.name, p.result, COALESCE(r.name, ''), p.created_at
		FROM participation_logs p
		JOIN users u ON p.user_id = u.id
		JOIN campaigns c ON p.campaign_id = c.id
		LEFT JOIN rewards r ON p.reward_id = r.id
		ORDER BY p.created_at DESC LIMIT 100
	`)
	defer rows.Close()

	var logs []gin.H
	for rows.Next() {
		var id int
		var phone, nickname, campName, result, rewardName string
		var createdAt interface{}
		rows.Scan(&id, &phone, &nickname, &campName, &result, &rewardName, &createdAt)
		logs = append(logs, gin.H{
			"id": id, "user_phone": phone, "user_nickname": nickname,
			"campaign_name": campName, "result": result, "reward_name": rewardName, "created_at": createdAt,
		})
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": logs})
}
