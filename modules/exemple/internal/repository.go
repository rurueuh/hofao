package exemple

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Repository struct {
}

func NewRepository() *Repository {
	return &Repository{}
}

func (r *Repository) ConnectUser(username, password string) (map[string]any, int, error) {
	fmt.Printf("password: %s\n", password)
	if password == "password" {
		return gin.H{"user": "connected"}, http.StatusOK, nil
	} else {
		return gin.H{"user": "not connected"}, http.StatusForbidden, nil
	}

}
