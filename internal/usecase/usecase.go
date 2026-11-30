package usecase

import (
	"awesomeProject3/internal/models"
	"awesomeProject3/internal/repositorys"
)

type Usecase interface {
	GetUsers() ([]models.User, error)
	CreateUser(models.ReqUser) error
	UpdateUser(models.ReqUser) error
	DeleteUser(id int) error
}

type UC struct {
	repo repositorys.Repository
}

func (u *UC) GetUsers() ([]models.User, error) {

}

func (u *UC) CreateUser(models.ReqUser) error {

}

func (u *UC) UpdateUser(models.ReqUser) error {

}

func (u *UC) DeleteUser(id int) error {

}
