package stat

import (
	"time"

	"gorm.io/gorm"
)

type Stat struct {
	gorm.Model
	LinkId uint      `json:"link_id"`
	Clicks int       `json:"clicks"`
	Date   time.Time `json:"date" gorm:"type:date"`
}
