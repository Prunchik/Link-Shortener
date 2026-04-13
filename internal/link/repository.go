package link

import (
	"demo1/pkg/db"

	"gorm.io/gorm/clause"
)

type Repository struct {
	DataBase *db.Db
}

func NewLinkRepository(dataBase *db.Db) *Repository {
	return &Repository{
		DataBase: dataBase,
	}
}

func (repo *Repository) Create(link *Link) (*Link, error) {
	result := repo.DataBase.DB.Create(link)
	if result.Error != nil {
		return nil, result.Error
	}
	return link, nil
}

func (repo *Repository) Update(link *Link) (*Link, error) {
	result := repo.DataBase.DB.Clauses(clause.Returning{}).Updates(link)
	if result.Error != nil {
		return nil, result.Error
	}
	return link, nil
}

func (repo *Repository) Delete(id uint) error {
	result := repo.DataBase.DB.Delete(&Link{}, id)
	if result.Error != nil {
		return result.Error
	}
	return nil
}
func (repo *Repository) GetByHash(hash string) (*Link, error) {
	var link Link
	result := repo.DataBase.DB.First(&link, "hash = ?", hash)
	if result.Error != nil {
		return nil, result.Error
	}
	return &link, nil
}
func (repo *Repository) GetByID(id uint) (*Link, error) {
	var link Link
	result := repo.DataBase.DB.First(&link, "id = ?", id)
	if result.Error != nil {
		return nil, result.Error
	}
	return &link, nil
}

func (repo *Repository) Count() int64 {
	var count int64
	repo.DataBase.
		Table("links").
		Where("deleted_at is null").
		Count(&count)
	return count
}

func (repo *Repository) GetLinks(limit, offset int) []Link {
	var links []Link

	repo.DataBase.Table("links").
		Where("deleted_at is null").
		Order("id asc").
		Limit(limit).
		Offset(offset).
		Scan(&links)
	return links
}
