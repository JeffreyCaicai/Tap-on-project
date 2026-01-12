package handlers

import (
	"database/sql"
	"net/http"
	"regexp"
	"tapon-backend/db"

	"github.com/gin-gonic/gin"
)

var phoneRegex = regexp.MustCompile(`^1[3-9]\d{9}$`)

// POST /api/user/login - 用户登录（自动注册）
func UserLogin(c *gin.Context) {
	var req struct {
		Phone string `json:"phone" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Phone number is required"})
		return
	}

	if !phoneRegex.MatchString(req.Phone) {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Invalid phone number format"})
		return
	}

	// 查找用户
	var id int64
	var phone, nickname, status string
	err := db.DB.QueryRow(`SELECT id, phone, nickname, status FROM users WHERE phone = $1`, req.Phone).
		Scan(&id, &phone, &nickname, &status)

	if err == sql.ErrNoRows {
		// 自动注册
		nickname = "用户" + req.Phone[len(req.Phone)-4:]
		err = db.DB.QueryRow(`
			INSERT INTO users (phone, nickname) VALUES ($1, $2) RETURNING id
		`, req.Phone, nickname).Scan(&id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Server error"})
			return
		}
		phone = req.Phone
		status = "active"
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Server error"})
		return
	}

	if status != "active" {
		c.JSON(http.StatusForbidden, gin.H{"success": false, "message": "Account is disabled"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"id":       id,
			"phone":    phone,
			"nickname": nickname,
			"status":   status,
		},
	})
}

// GET /api/user/profile - 获取用户信息
func UserProfile(c *gin.Context) {
	userID := c.Query("user_id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "User ID is required"})
		return
	}

	var id int64
	var phone, nickname, status string
	err := db.DB.QueryRow(`SELECT id, phone, nickname, status FROM users WHERE id = $1`, userID).
		Scan(&id, &phone, &nickname, &status)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "User not found"})
		return
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Server error"})
		return
	}

	// 获取统计
	var totalPart, totalWins int
	db.DB.QueryRow(`
		SELECT COUNT(*), COALESCE(SUM(CASE WHEN result = 'win' THEN 1 ELSE 0 END), 0)
		FROM participation_logs WHERE user_id = $1
	`, userID).Scan(&totalPart, &totalWins)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"id":       id,
			"phone":    phone,
			"nickname": nickname,
			"status":   status,
			"stats": gin.H{
				"total_participations": totalPart,
				"total_wins":           totalWins,
			},
		},
	})
}
