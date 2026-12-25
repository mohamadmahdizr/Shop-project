package repositories

import (
	"github.com/mohamadmahdizr/RestAPIProject/internal/models"
	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

func (u *UserRepository) GetByEmail(email string) (*models.User, error) {
	return nil, nil
}
func (u *UserRepository) GetByID(id int) (*models.User, error) {
	return nil, nil
}
func (u *UserRepository) GetByEmailAndActive(email string, isActive bool) (*models.User, error) {
	return nil, nil
}
func (u *UserRepository) Create(user *models.User) (*models.User, error) {
	return nil, nil
}
func (u *UserRepository) Update(user *models.User) (*models.User, error) {
	return nil, nil
}
func (u *UserRepository) Delete(id uint) error {
	return nil
}

func (u *UserRepository) CreateRefreshToken(token *models.RefreshToken) error {
	return nil
}
func (u *UserRepository) GetValidRefreshToken(token string) (*models.RefreshToken, error) {
	return nil, nil
}
func (u *UserRepository) DeleteRefreshToken(token string) error {
	return nil
}
func (u *UserRepository) DeleteRefreshTokenByID(ID uint) error {
	return nil
}
