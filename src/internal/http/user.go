package http

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type User struct {
	Name     string `json:"name"`
	Password string `json:"password"`
}

func (h *Handlers) RegisterUser(c *gin.Context) {
	var user User
	if err := c.BindJSON(&user); err != nil {
		return
	}

	if strings.Contains(user.Name, "@") || strings.Contains(user.Name, ".") || user.Name == "" {
		c.JSON(http.StatusUnprocessableEntity, nil)
		return
	}

	err := h.API.Register(user.Name, []byte(user.Password))

	if err != nil {
		c.JSON(http.StatusInternalServerError, err)
	}

	c.JSON(http.StatusCreated, nil)
}

func (h *Handlers) DeleteUser(c *gin.Context) {
	var user User
	if err := c.BindJSON(&user); err != nil {
		return
	}

	if strings.Contains(user.Name, "@") || strings.Contains(user.Name, ".") || user.Name == "" {
		c.JSON(http.StatusUnprocessableEntity, nil)
		return
	}

	userID, err := h.API.Login(user.Name, []byte(user.Password))

	if err != nil {
		c.JSON(http.StatusNotFound, "User not found")
	}

	err = h.API.DeleteUser(userID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, err)
	}

	c.JSON(http.StatusCreated, nil)
}
