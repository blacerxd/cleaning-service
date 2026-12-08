package executor

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) GetAll(c *gin.Context) {
	executors, err := h.service.GetAll(c.Request.Context())

	if err != nil {
		c.JSON(500, gin.H{
			"error": "internal server error",
		})
		return
	}

	c.JSON(200, executors)
}

func (h *Handler) GetById(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{
			"err": "invalid id",
		})
		return
	}

	executor, err := h.service.GetById(c.Request.Context(), id)
	if err != nil {
		c.JSON(500, gin.H{
			"err": "internal server error",
		})
		return
	}
	c.JSON(200, executor)
}

func (h *Handler) Create (c *gin.Context){
	var req Executor

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{
			"err": "Bad Request",
		})
		return
	}
	user, err := h.service.Create(c.Request.Context(), req)
	if err != nil {
		c.JSON(500, gin.H{
			"err": err.Error(),
		})
		return
	}
	c.JSON(201, user)
}
