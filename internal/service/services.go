package service

import (
	"errors"

	"github.com/shamodhas/flashmart-pro/internal/domain"
	"github.com/shamodhas/flashmart-pro/internal/repository"
	"github.com/shamodhas/flashmart-pro/pkg/constants"
	"github.com/shamodhas/flashmart-pro/pkg/utils" // <--- Import Utils
	"golang.org/x/crypto/bcrypt"
)

// --- AUTH SERVICE ---
type AuthService struct {
	userRepo *repository.UserRepository
}

func NewAuthService(repo *repository.UserRepository) *AuthService {
	return &AuthService{userRepo: repo}
}

func (s *AuthService) Register(req domain.RegisterRequest) error {
	hashed, _ := bcrypt.GenerateFromPassword([]byte(req.Password), 14)
	
	// Default role is Customer
	user := domain.User{
		Email:    req.Email,
		Password: string(hashed),
		Role:     constants.RoleCustomer,
	}
	return s.userRepo.Create(&user)
}

func (s *AuthService) Login(email, password string) (string, string, error) {
	// 1. Find User
	user, err := s.userRepo.FindByEmail(email)
	if err != nil {
		return "", "", errors.New("user not found")
	}

	// 2. Check Password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", "", errors.New("invalid password")
	}

	// 3. Generate Token (Using Utility)
	tokenStr, err := utils.GenerateToken(user.ID, user.Role.String())
	if err != nil {
		return "", "", errors.New("failed to generate token")
	}

	return tokenStr, user.Role.String(), nil
}

// --- PRODUCT SERVICE ---
type ProductService struct {
	repo *repository.ProductRepository
}

func NewProductService(repo *repository.ProductRepository) *ProductService {
	return &ProductService{repo: repo}
}

func (s *ProductService) List() ([]domain.Product, error) {
	return s.repo.GetAll()
}

func (s *ProductService) Add(req domain.ProductRequest) error {
	p := domain.Product{
		Name:  req.Name,
		Price: req.Price,
		Stock: req.Stock,
	}
	return s.repo.Create(&p)
}

func (s *ProductService) Remove(id string) error {
	return s.repo.Delete(id)
}

func (s *ProductService) Buy(id string) error {
	return s.repo.Purchase(id)
}