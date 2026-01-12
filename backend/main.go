package main

import (
	"log"
	"tapon-backend/config"
	"tapon-backend/db"
	"tapon-backend/handlers"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	// 初始化数据库
	if err := db.Init(cfg.DatabaseURL); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// 创建 Gin 引擎
	r := gin.Default()

	// CORS 配置
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: true,
	}))

	// 健康检查
	r.GET("/api/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "message": "TapOn NFC Platform Running"})
	})

	// NFC API
	nfc := r.Group("/api/nfc")
	{
		nfc.POST("/validate", handlers.NFCValidate)
		nfc.GET("/verify", handlers.NFCVerify)
		nfc.POST("/bind", handlers.NFCBind)
	}

	// User API
	user := r.Group("/api/user")
	{
		user.POST("/login", handlers.UserLogin)
		user.GET("/profile", handlers.UserProfile)
	}

	// Campaign API
	campaign := r.Group("/api/campaign")
	{
		campaign.GET("/active", handlers.CampaignActive)
		campaign.GET("/eligibility", handlers.CampaignEligibility)
		campaign.POST("/participate", handlers.CampaignParticipate)
	}

	// Reward API
	reward := r.Group("/api/reward")
	{
		reward.GET("/my", handlers.RewardMy)
		reward.POST("/claim/:id", handlers.RewardClaim)
	}

	// Admin API
	admin := r.Group("/api/admin")
	{
		admin.GET("/stats", handlers.AdminStats)
		admin.GET("/campaigns", handlers.AdminCampaigns)
		admin.POST("/campaigns", handlers.AdminCreateCampaign)
		admin.PUT("/campaigns/:id", handlers.AdminUpdateCampaign)
		admin.GET("/rewards", handlers.AdminRewards)
		admin.POST("/rewards", handlers.AdminCreateReward)
		admin.PUT("/rewards/:id", handlers.AdminUpdateReward)
		admin.GET("/users", handlers.AdminUsers)
		admin.GET("/participations", handlers.AdminParticipations)
	}

	// 启动服务器
	log.Printf(`
  ╔═══════════════════════════════════════════════╗
  ║     TapOn NFC Engagement Platform (Go)        ║
  ║     Server running on http://localhost:%s    ║
  ╠═══════════════════════════════════════════════╣
  ║  API:      http://localhost:%s/api           ║
  ╚═══════════════════════════════════════════════╝
	`, cfg.Port, cfg.Port)

	r.Run(":" + cfg.Port)
}
