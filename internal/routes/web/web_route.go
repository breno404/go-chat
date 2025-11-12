package web

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func IndexHandler(c *gin.Context) {

	c.HTML(http.StatusOK, "page/home", nil)
}
