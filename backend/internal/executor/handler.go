package executor

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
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

func (h *Handler) GetByID(c *gin.Context) {
	parsedID, err := strconv.ParseInt(c.Param("id"),10, 32)
	if err != nil {
		c.JSON(400, gin.H{
			"err": "invalid id",
		})
		return
	}
	id := int32(parsedID)
	executor, err := h.service.GetById(c.Request.Context(), id)
	if errors.Is(err, pgx.ErrNoRows){
		c.JSON(404, gin.H{
			"err": "Page Not Found",
		})
		return
	}
	if err != nil{
		c.JSON(500, gin.H{
			"err": "Internal Server Error",
		})
		return
	}
	if err == nil{
		c.JSON(200, executor)
	}
}
/*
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
*/
