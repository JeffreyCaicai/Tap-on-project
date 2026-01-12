package db

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func Init(databaseURL string) error {
	var err error
	DB, err = sql.Open("postgres", databaseURL)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}

	if err = DB.Ping(); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	if err = createTables(); err != nil {
		return fmt.Errorf("failed to create tables: %w", err)
	}

	log.Println("✅ Database connected successfully")
	return nil
}

func createTables() error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id SERIAL PRIMARY KEY,
			phone VARCHAR(20) UNIQUE NOT NULL,
			nickname VARCHAR(50),
			status VARCHAR(20) DEFAULT 'active',
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS campaigns (
			id SERIAL PRIMARY KEY,
			name VARCHAR(100) NOT NULL,
			description TEXT,
			start_time TIMESTAMP NOT NULL,
			end_time TIMESTAMP NOT NULL,
			daily_limit INTEGER DEFAULT 3,
			win_limit INTEGER DEFAULT 1,
			status VARCHAR(20) DEFAULT 'active',
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS rewards (
			id SERIAL PRIMARY KEY,
			campaign_id INTEGER NOT NULL REFERENCES campaigns(id),
			name VARCHAR(100) NOT NULL,
			type VARCHAR(20) DEFAULT 'physical',
			probability DECIMAL(5,4) NOT NULL,
			stock INTEGER DEFAULT 0,
			image_url VARCHAR(255),
			description TEXT,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS user_rewards (
			id SERIAL PRIMARY KEY,
			user_id INTEGER NOT NULL REFERENCES users(id),
			reward_id INTEGER NOT NULL REFERENCES rewards(id),
			campaign_id INTEGER NOT NULL REFERENCES campaigns(id),
			status VARCHAR(20) DEFAULT 'pending',
			claim_info TEXT,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			claimed_at TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS nfc_sessions (
			id SERIAL PRIMARY KEY,
			nfc_id VARCHAR(100) NOT NULL,
			session_token VARCHAR(100) UNIQUE NOT NULL,
			user_id INTEGER REFERENCES users(id),
			is_used BOOLEAN DEFAULT FALSE,
			expires_at TIMESTAMP NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS participation_logs (
			id SERIAL PRIMARY KEY,
			user_id INTEGER NOT NULL REFERENCES users(id),
			campaign_id INTEGER NOT NULL REFERENCES campaigns(id),
			session_token VARCHAR(100),
			result VARCHAR(20),
			reward_id INTEGER,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
	}

	for _, q := range queries {
		if _, err := DB.Exec(q); err != nil {
			return err
		}
	}

	// 插入示例数据
	insertSampleData()
	return nil
}

func insertSampleData() {
	var count int
	DB.QueryRow("SELECT COUNT(*) FROM campaigns").Scan(&count)
	if count > 0 {
		return
	}

	// 插入示例活动
	var campaignID int64
	err := DB.QueryRow(`
		INSERT INTO campaigns (name, description, start_time, end_time, daily_limit, win_limit, status)
		VALUES ($1, $2, NOW(), NOW() + INTERVAL '30 days', $3, $4, 'active')
		RETURNING id
	`, "新年幸运大转盘", "户外 NFC 互动活动，碰一碰即可参与抽奖", 3, 2).Scan(&campaignID)
	if err != nil {
		log.Printf("Insert sample campaign error: %v", err)
		return
	}

	rewards := []struct {
		Name        string
		Type        string
		Probability float64
		Stock       int
		Desc        string
	}{
		{"一等奖 - iPhone 15", "physical", 0.01, 5, "最新款 iPhone 15"},
		{"二等奖 - AirPods", "physical", 0.05, 20, "AirPods 第三代"},
		{"三等奖 - 50元优惠券", "digital", 0.15, 100, "可在指定商家使用"},
		{"四等奖 - 10元话费", "digital", 0.25, 500, "手机话费直充"},
		{"谢谢参与", "none", 0.54, 9999, "感谢参与，下次再来"},
	}

	for _, r := range rewards {
		_, err := DB.Exec(`
			INSERT INTO rewards (campaign_id, name, type, probability, stock, description)
			VALUES ($1, $2, $3, $4, $5, $6)
		`, campaignID, r.Name, r.Type, r.Probability, r.Stock, r.Desc)
		if err != nil {
			log.Printf("Insert sample reward error: %v", err)
		}
	}

	log.Println("✅ Sample data inserted")
}
