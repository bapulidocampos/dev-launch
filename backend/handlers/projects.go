package handlers

import (
	"net/http"
	"strings"

	"dev-launch/core"
	"dev-launch/models"
	"github.com/gin-gonic/gin"
)

type ProjectHandler struct {
	store *core.Store
}

func NewProjectHandler(store *core.Store) *ProjectHandler {
	return &ProjectHandler{store: store}
}

func (h *ProjectHandler) GetAll(c *gin.Context) {
	c.JSON(http.StatusOK, h.store.GetAll())
}

func (h *ProjectHandler) GetOne(c *gin.Context) {
	name := c.Param("name")
	p, ok := h.store.GetByName(name)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}
	c.JSON(http.StatusOK, p)
}

func (h *ProjectHandler) Create(c *gin.Context) {
	var p models.Project
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.store.Add(p); err != nil {
		status := http.StatusInternalServerError
		if strings.Contains(err.Error(), "already exists") {
			status = http.StatusConflict
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, p)
}

func (h *ProjectHandler) Update(c *gin.Context) {
	name := c.Param("name")
	var p models.Project
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	found, err := h.store.Update(name, p)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if !found {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}
	c.JSON(http.StatusOK, p)
}

func (h *ProjectHandler) Delete(c *gin.Context) {
	name := c.Param("name")
	found, err := h.store.Delete(name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if !found {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}
	c.Status(http.StatusNoContent)
}
