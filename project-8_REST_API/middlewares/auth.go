package middlewares

import (
	"net/http"

	"example.com/rest_api/utils"
	"github.com/gin-gonic/gin"
)

func Auth(context *gin.Context) {

	token := context.Request.Header.Get("Authorization")

	if token == "" {
		context.AbortWithStatus(http.StatusUnauthorized)
		return
	}
	claims, err := utils.VerifyToken(token)

	if err != nil {
		context.AbortWithStatus(http.StatusUnauthorized)
       return
	}
	userId := int64(claims["userId"].(float64))
	context.Set("userId",userId)
   context.Next()
}
