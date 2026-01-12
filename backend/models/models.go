package models

import "time"

type User struct {
	ID        int64      `json:"id"`
	Phone     string     `json:"phone"`
	Nickname  string     `json:"nickname"`
	Status    string     `json:"status"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type Campaign struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	StartTime   time.Time `json:"start_time"`
	EndTime     time.Time `json:"end_time"`
	DailyLimit  int       `json:"daily_limit"`
	WinLimit    int       `json:"win_limit"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	
	// 关联数据
	Rewards            []Reward `json:"rewards,omitempty"`
	ParticipationCount int      `json:"participation_count,omitempty"`
	WinCount           int      `json:"win_count,omitempty"`
}

type Reward struct {
	ID          int64   `json:"id"`
	CampaignID  int64   `json:"campaign_id"`
	Name        string  `json:"name"`
	Type        string  `json:"type"`
	Probability float64 `json:"probability"`
	Stock       int     `json:"stock"`
	ImageURL    string  `json:"image_url"`
	Description string  `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	
	CampaignName string `json:"campaign_name,omitempty"`
	WonCount     int    `json:"won_count,omitempty"`
}

type UserReward struct {
	ID              int64      `json:"id"`
	UserID          int64      `json:"user_id"`
	RewardID        int64      `json:"reward_id"`
	CampaignID      int64      `json:"campaign_id"`
	Status          string     `json:"status"`
	ClaimInfo       string     `json:"claim_info"`
	CreatedAt       time.Time  `json:"created_at"`
	ClaimedAt       *time.Time `json:"claimed_at"`
	
	RewardName        string `json:"reward_name,omitempty"`
	RewardType        string `json:"reward_type,omitempty"`
	RewardDescription string `json:"reward_description,omitempty"`
	RewardImage       string `json:"reward_image,omitempty"`
	CampaignName      string `json:"campaign_name,omitempty"`
}

type NFCSession struct {
	ID           int64     `json:"id"`
	NFCID        string    `json:"nfc_id"`
	SessionToken string    `json:"session_token"`
	UserID       *int64    `json:"user_id"`
	IsUsed       bool      `json:"is_used"`
	ExpiresAt    time.Time `json:"expires_at"`
	CreatedAt    time.Time `json:"created_at"`
}

type ParticipationLog struct {
	ID           int64      `json:"id"`
	UserID       int64      `json:"user_id"`
	CampaignID   int64      `json:"campaign_id"`
	SessionToken string     `json:"session_token"`
	Result       string     `json:"result"`
	RewardID     *int64     `json:"reward_id"`
	CreatedAt    time.Time  `json:"created_at"`
	
	UserPhone    string `json:"user_phone,omitempty"`
	UserNickname string `json:"user_nickname,omitempty"`
	CampaignName string `json:"campaign_name,omitempty"`
	RewardName   string `json:"reward_name,omitempty"`
}
