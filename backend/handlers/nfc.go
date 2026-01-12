package handlers

import (
	"net/http"
	"tapon-backend/db"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// POST /api/nfc/validate - NFC 校验，生成会话 Token
func NFCValidate(c *gin.Context) {
	var req struct {
		NFCID string `json:"nfc_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "NFC ID is required"})
		return
	}

	sessionToken := uuid.New().String()
	expiresAt := time.Now().Add(5 * time.Minute)

	_, err := db.DB.Exec(`
		INSERT INTO nfc_sessions (nfc_id, session_token, expires_at)
		VALUES ($1, $2, $3)
	`, req.NFCID, sessionToken, expiresAt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Server error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"session_token": sessionToken,
			"expires_at":    expiresAt,
			"redirect_url":  "/?token=" + sessionToken,
		},
	})
}

// GET /api/nfc/verify - 验证会话 Token
func NFCVerify(c *gin.Context) {
	token := c.Query("token")
	if token == "" {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Token is required"})
		return
	}

	var expiresAt time.Time
	err := db.DB.QueryRow(`
		SELECT expires_at FROM nfc_sessions 
		WHERE session_token = $1 AND is_used = FALSE AND expires_at > NOW()
	`, token).Scan(&expiresAt)

	if err != nil {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": "Invalid or expired session"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"session_token": token,
			"expires_at":    expiresAt,
		},
	})
}

// POST /api/nfc/bind - 绑定会话到用户
func NFCBind(c *gin.Context) {
	var req struct {
		Token  string `json:"token" binding:"required"`
		UserID int64  `json:"user_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Token and user_id are required"})
		return
	}

	result, err := db.DB.Exec(`
		UPDATE nfc_sessions SET user_id = $1 
		WHERE session_token = $2 AND is_used = FALSE
	`, req.UserID, req.Token)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Server error"})
		return
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Session not found or already used"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Session bound to user"})
}
