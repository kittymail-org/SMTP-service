package http

import (
	"github.com/gin-gonic/gin"
	"kittymail.org/imap-smtp/internal/api"
)

type Handlers struct {
	API *api.APIClient
}

func NewHandlers(client *api.APIClient) *Handlers {
	return &Handlers{API: client}
}

func (h *Handlers) Load(router *gin.Engine) {
	router.POST("/register", h.RegisterUser)
	router.DELETE("/delete", h.DeleteUser)
}
