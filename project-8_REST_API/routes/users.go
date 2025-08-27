package routes

import (
	"fmt"
	"net/http"
	"example.com/rest_api/models"
	"example.com/rest_api/utils"
	"github.com/gin-gonic/gin"
)

func signUp(context *gin.Context) {
	var user models.User
	err := context.ShouldBindJSON(&user)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "Could not parse requested Data"})
		return
	}
	err = user.Save()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "couldnt register user"})
		return
	}
	context.JSON(http.StatusOK, gin.H{"message": "user created succussfuly"})

}

func logIn(context *gin.Context) {
	var user models.User
	err := context.ShouldBindJSON(&user)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "Could not parse requested Data"})
		return
	}
    err  = user.GetUserByEmail()
	if err != nil {
		context.JSON(http.StatusUnauthorized, gin.H{"message": fmt.Sprint(err)})
		return
	}
	token, err := utils.GenerateToken(user.Email, user.Id)
	if err != nil {
		context.JSON(http.StatusUnauthorized, gin.H{"message": fmt.Sprint(err)})
		return
	}
	context.JSON(http.StatusOK, gin.H{"message": "LOGGED IN","token":token})

}
