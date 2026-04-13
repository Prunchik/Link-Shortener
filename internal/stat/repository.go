package stat

import (
	"demo1/pkg/db"
	"errors"
	"time"

	"gorm.io/gorm"
)

type StatRepository struct {
	*db.Db
}

func NewStatRepository(db *db.Db) *StatRepository {
	return &StatRepository{db}
}

func (repo *StatRepository) AddClick(linkId uint) {
	today := time.Now().Truncate(24 * time.Hour)
	var stat Stat
	result := repo.Db.Where("link_id = ? AND date = ?", linkId, today).First(&stat)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		repo.Db.Create(&Stat{
			LinkId: linkId,
			Clicks: 1,
			Date:   today,
		})
		return
	}
	stat.Clicks++
	repo.Db.Save(&stat)
}
func (repo *StatRepository) GetStats(by string, from, to time.Time) []GetStatResponse {
	var stats []GetStatResponse
	var selectQuery string

	switch by {
	case GroupByDay:
		selectQuery = "to_char(date,'YYYY-MM-DD') as period, sum(clicks)"
	case GroupByMonth:
		selectQuery = "to_char(date,'YYYY-MM') as period, sum(clicks)"
	}

	repo.Db.Table("stats").
		Select(selectQuery).
		Where("date BETWEEN ? AND ?", from, to).
		Group("period").
		Order("period").
		Scan(&stats)
	return stats
}
