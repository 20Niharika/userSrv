package database

import (
	"github.com/20Niharika/userSrv/models"
)

var DbI DbInterface

type DbInterface interface {
	InsertUser(models.User) error
	GetUserFromId(user_id string) (*models.User, error)
	GetAllUsers() (*[]models.User, error)
}
