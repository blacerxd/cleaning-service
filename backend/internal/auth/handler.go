package auth

import "github.com/gin-gonic/gin"

type Handler struct{
	service *Service
}

type LoginReq struct{
	Email string `json:"email"`
	Password string `json:"password"`
}

func NewHandler(s *Service) *Handler{
	return &Handler{
		service: s,
	}
}


func (h *Handler) Login (c *gin.Context){
	req := LoginReq{}
	if err := c.ShouldBindJSON(&req); err != nil{
		c.JSON(400, gin.H{
			"err": err.Error(),
		})
		return
	}

	tokens, err := h.service.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil{
		c.JSON(401, gin.H{
			"err": err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{
		"access_token": tokens.AccessToken,
		"refresh_token": tokens.RefreshToken,
	})
}
type RefreshReq struct{
	RefreshToken string `json:"refresh_token"`
}

func (h *Handler) Refresh(c *gin.Context){
	req := RefreshReq{}

	if err := c.ShouldBindJSON(&req); err != nil{
		c.JSON(400, gin.H{
			"err": "Bad request",
		})
		return
	}
	if req.RefreshToken == ""{
		c.JSON(400, gin.H{
			"err": "Bad request",
		})
		return
	}
	getRefresh, err := h.service.Refresh(c.Request.Context(), req.RefreshToken)
	if err != nil{
		c.JSON(401, gin.H{
			"err": err.Error(),
		})
		return
	}
	c.JSON(200, gin.H{
		"access_token": getRefresh.AccessToken,
		"refresh_token": getRefresh.RefreshToken,
	})
}
