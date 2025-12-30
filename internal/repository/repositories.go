package repository

import (
	"errors"
	"github.com/shamodhas/flashmart-pro/internal/domain"
	"github.com/shamodhas/flashmart-pro/pkg/constants"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(user *domain.User) error {
	return r.db.Create(user).Error
}

func (r *UserRepository) FindByEmail(email string) (*domain.User, error) {
	var user domain.User
	err := r.db.Where("email = ?", email).First(&user).Error
	return &user, err
}

func (r *UserRepository) EnsureAdmin(email, hash string) {
	var count int64
	r.db.Model(&domain.User{}).Where("role = ?", constants.RoleAdmin).Count(&count)
	if count == 0 {
		r.db.Create(&domain.User{Email: email, Password: hash, Role: constants.RoleAdmin})
	}
}

type ProductRepository struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

func (r *ProductRepository) GetAll() ([]domain.Product, error) {
	var products []domain.Product
	err := r.db.Find(&products).Error
	return products, err
}

func (r *ProductRepository) Create(p *domain.Product) error {
	return r.db.Create(p).Error
}

func (r *ProductRepository) Delete(id string) error {
	return r.db.Delete(&domain.Product{}, id).Error
}

func (r *ProductRepository) Purchase(id string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var p domain.Product
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&p, id).Error; err != nil {
			return err
		}
		if p.Stock < 1 {
			return errors.New("sold out")
		}
		p.Stock -= 1
		return tx.Save(&p).Error
	})
}