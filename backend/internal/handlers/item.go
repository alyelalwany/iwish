package handlers

import (
	"iwish/backend/internal/db"
	"iwish/backend/internal/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ItemHandler struct{}

func (h *ItemHandler) GetAll(c *gin.Context) {
	var items []models.Item
	db.DB.Find(&items)
	c.JSON(http.StatusOK, items)
}

func (h *ItemHandler) Create(c *gin.Context) {
	var item models.Item
	if err := c.BindJSON(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}
	db.DB.Create(&item)
	c.JSON(http.StatusOK, item)
}

func (h *ItemHandler) Update(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var item models.Item
	if err := db.DB.First(&item, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Item not found"})
	}
	if err := c.BindJSON(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}
	db.DB.Save(&item)
	c.JSON(http.StatusOK, item)
}

func (h *ItemHandler) Delete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := db.DB.Delete(&models.Item{}, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Item not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Deleted"})
}

func RegisterItemRoutes(g *gin.RouterGroup) {
	var h = &ItemHandler{}
	g.GET("/items", h.GetAll)
	g.POST("/items", h.Create)
	g.PUT("/items/:id", h.Update)
	g.DELETE("/items/:id", h.Delete)
}
