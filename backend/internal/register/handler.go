package register

import (
	"errors"

	"github.com/gin-gonic/gin"
)

type Handler struct{
	service *Service
}

type RegisterReq struct{
	Email string `json:"email"`
	Pass string `json:"password"`
}

type RegisterRes struct{
	ID int32 `json:"id"`
	Email string `json:"email"`
	Role string `json:"role"`
}

func NewHandler(s *Service) *Handler{
	return &Handler{
		service: s,
	}
}

func (h *Handler) Register (c *gin.Context){
	account := RegisterReq{}
	if err := c.ShouldBindJSON(&account); err != nil{
		c.JSON(400, gin.H{
			"err": "Bad Request",
		})
		return
	}

	register, err := h.service.Register(c.Request.Context(), account.Email, account.Pass)
	if err != nil{
		if errors.Is(err, ErrAccountExist){
			c.JSON(409, gin.H{
				"err": "Conflict",
			})
			return
		}
		c.JSON(500, gin.H{
			"err": "Internal Server Error",
		})
		return
	}
	registerRes := RegisterRes{
		ID: register.ID,
		Email: register.Email,
		Role: string(register.Role),
	}
	c.JSON(201, registerRes)

}
