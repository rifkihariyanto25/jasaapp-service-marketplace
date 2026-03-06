package controllers

import (
	"jasaapp/middleware"
	"jasaapp/services"
	"jasaapp/utils"

	"github.com/gin-gonic/gin"
)

type UserController struct {
	userService services.UserService
}

func NewUserController(userService services.UserService) *UserController {
	return &UserController{userService: userService}
}

func (ctrl *UserController) GetProfile(c *gin.Context) {
	userID, exists := c.Get(middleware.UserIDKey)
	if !exists {
		utils.UnauthorizedResponse(c, "Unauthorized")
		return
	}

	user, err := ctrl.userService.GetProfile(userID.(uint))
	if err != nil {
		utils.NotFoundResponse(c, "User not found")
		return
	}

	utils.SuccessResponse(c, "Profile retrieved successfully", user)
}
