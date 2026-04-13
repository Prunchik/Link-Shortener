package user

import (
	"demo1/pkg/db"
)

type Repository struct {
	DataBase *db.Db
}

func NewUserRepository(dataBase *db.Db) *Repository {
	return &Repository{
		DataBase: dataBase,
	}
}

func (repo *Repository) Create(user *User) (*User, error) {
	result := repo.DataBase.Create(user)
	if result.Error != nil {
		return nil, result.Error
	}
	return user, nil
}
func (repo *Repository) FindByEmail(email string) (*User, error) {
	var user *User
	result := repo.DataBase.DB.First(&user, "email = ?", email)
	if result.Error != nil {
		return nil, result.Error
	}
	return user, nil
}
