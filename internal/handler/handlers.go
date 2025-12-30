package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/shamodhas/flashmart-pro/internal/domain"
	"github.com/shamodhas/flashmart-pro/internal/service"
)

type MasterHandler struct {
	Auth    *service.AuthService
	Product *service.ProductService
}

func NewMasterHandler(auth *service.AuthService, prod *service.ProductService) *MasterHandler {
	return &MasterHandler{Auth: auth, Product: prod}
}

func (h *MasterHandler) Register(c *gin.Context) {
	var req domain.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	if err := h.Auth.Register(req); err != nil {
		c.JSON(400, gin.H{"error": "Failed"})
		return
	}
	c.JSON(201, gin.H{"message": "User created"})
}

func (h *MasterHandler) Login(c *gin.Context) {
	var req domain.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	token, role, err := h.Auth.Login(req.Email, req.Password)
	if err != nil {
		c.JSON(401, gin.H{"error": "Invalid"})
		return
	}
	c.JSON(200, gin.H{"token": token, "role": role})
}

func (h *MasterHandler) GetAll(c *gin.Context) {
	p, _ := h.Product.List()
	c.JSON(200, p)
}

func (h *MasterHandler) Create(c *gin.Context) {
	var req domain.ProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	h.Product.Add(req)
	c.JSON(201, gin.H{"message": "Created"})
}

func (h *MasterHandler) Delete(c *gin.Context) {
	h.Product.Remove(c.Param("id"))
	c.JSON(200, gin.H{"message": "Deleted"})
}

func (h *MasterHandler) Buy(c *gin.Context) {
	if err := h.Product.Buy(c.Param("id")); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"message": "Success"})
}