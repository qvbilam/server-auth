package model

import "time"

// Account 对应 account 表
type Account struct {
	ID          int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Name        string    `gorm:"column:name;type:varchar(64);not null;uniqueIndex:uk_name;default:''" json:"name"`
	ExpiredAt   string    `gorm:"column:expired_at;type:varchar(64);default:''" json:"expired_at"`
	Token       string    `gorm:"column:token;type:varchar(128);default:''" json:"machine_id"`
	Remark      string    `gorm:"column:remark;type:varchar(255);default:''" json:"remark"`
	LastCheckAt string    `gorm:"column:last_check_at;type:varchar(64);default:''" json:"last_check_at"`
	LastCheckIP string    `gorm:"column:last_check_ip;type:varchar(64);default:''" json:"last_check_ip"`
	IsAllowed   bool      `gorm:"column:is_allowed;type:tinyint(1);not null;default:1" json:"is_allowed"`
	CreatedAt   time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

func (Account) TableName() string { return "account" }

// AccountLog 对应 account_log 表
type AccountLog struct {
	ID        int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Name      string    `gorm:"column:name;type:varchar(64);not null" json:"name"`
	Token     string    `gorm:"column:token;type:varchar(128);default:''" json:"machine_id"`
	CheckIP   string    `gorm:"column:check_ip;type:varchar(64);default:''" json:"check_ip"`
	Result    bool      `gorm:"column:result;type:tinyint(1);not null" json:"result"`
	Reason    string    `gorm:"column:reason;type:varchar(128);default:''" json:"reason"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
}

func (AccountLog) TableName() string { return "account_log" }
