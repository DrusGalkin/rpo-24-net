package repositorys

import (
	"awesomeProject3/internal/models"
	"database/sql"
)

type Repository interface {
	Get() ([]models.User, error)
	Create(models.ReqUser) error
	Update(models.ReqUser) error
	Delete(id int) error
}

type Repo struct {
	db *sql.DB
}

func New(db *sql.DB) Repository {
	return Repo{db: db}
}

func (r Repo) Get() ([]models.User, error) {

}

func (r Repo) Create(models.ReqUser) error {
	return nil
}
func (r Repo) Update(models.ReqUser) error {
	return nil
}
func (r Repo) Delete(id int) error {
	return nil
}
