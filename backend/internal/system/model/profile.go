package model

// AccountProfile 保存用户可自行维护的资料。头像只在读取个人信息时加载。
type AccountProfile struct {
	AccountID    uint64 `gorm:"primaryKey;autoIncrement:false;not null" json:"-"`
	Email        string `gorm:"size:254;not null" json:"email"`
	Introduction string `gorm:"size:500;not null" json:"introduction"`
	Avatar       string `gorm:"type:text;not null" json:"avatar"`
}

func (AccountProfile) TableName() string { return "system_account_profile" }
