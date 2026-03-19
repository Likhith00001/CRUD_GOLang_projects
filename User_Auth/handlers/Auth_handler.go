package handlers

import (
	"User_Auth/config"
	"User_Auth/models"
	"User_Auth/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

type RegisterInput struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func Register(c *gin.Context) {

	var input RegisterInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid input",
		})
		return
	}

	hashedPassword, _ := utils.PasswordHashing(input.Password)

	user := models.User{
		Username: input.Username,
		Email:    input.Email,
		Password: hashedPassword,
	}

	result := config.DB.Create(&user)

	if result.Error != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "User could not be created",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"User":    user.Username,
		"message": "User registered successfully",
	})
}

func Login(c *gin.Context) {

	var input RegisterInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid input",
		})
		return
	}

	var user models.User

	result := config.DB.Where("email = ?", input.Email).First(&user)

	if result.Error != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Invalid email or password",
		})
		return
	}

	if !utils.HashToPassword(input.Password, user.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Invalid email or password",
		})
		return
	}

	token, _ := utils.GenerateToken(user.ID)

	c.JSON(http.StatusOK, gin.H{
		"UserName": user.Username,
		"token":    token,
	})
}

func ForgetId(c *gin.Context) {

	var input struct {
		Email string `json:"email"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid input",
		})
		return
	}

	var user models.User

	result := config.DB.Where("email = ?", input.Email).First(&user)

	if result.Error != nil {
		c.JSON(404, gin.H{
			"error": "User not found",
		})
		return
	}

	c.JSON(200, gin.H{
		"username": user.Username,
	})

}

func ForgetPassword(c *gin.Context) {
	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid input",
		})
		return
	}

	var user models.User

	result := config.DB.Where("email = ?", input.Email).First(&user)

	if result.Error != nil {
		c.JSON(404, gin.H{
			"error": "User not found",
		})
		return
	}
	data, err := utils.PasswordHashing(input.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"Message": "Hashing password error",
		})
	}
	user.Password = data
	config.DB.Save(&user)
	c.JSON(http.StatusOK, gin.H{
		"Message": "Password updated",
	})
}
