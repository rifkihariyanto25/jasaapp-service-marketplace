package controllers

import (
	"fmt"
	"jasaapp/services"
	"jasaapp/utils"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type AuthController struct {
	userService  services.UserService
	loginLimiter *utils.LoginLimiter
}

func NewAuthController(userService services.UserService) *AuthController {
	return &AuthController{userService: userService, loginLimiter: utils.NewLoginLimiter()}
}

func (ctrl *AuthController) Register(c *gin.Context) {
	var input services.RegisterInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	result, err := ctrl.userService.Register(input)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	utils.CreatedResponse(c, "Registration successful", result)
}

func (ctrl *AuthController) Login(c *gin.Context) {
	var input services.LoginInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	key := c.ClientIP() + " " + strings.ToLower(input.Email)
	if wait := ctrl.loginLimiter.Take(key, time.Now()); wait > 0 {
		c.Header("Retry-After", strconv.Itoa(int(math.Ceil(wait.Seconds()))))
		utils.ErrorResponse(c, http.StatusTooManyRequests,
			fmt.Sprintf("terlalu banyak percobaan masuk, coba lagi dalam %d menit", int(math.Ceil(wait.Minutes()))))
		return
	}

	result, err := ctrl.userService.Login(input)
	if err != nil {
		utils.UnauthorizedResponse(c, err.Error())
		return
	}

	ctrl.loginLimiter.Reset(key)
	utils.SuccessResponse(c, "Login successful", result)
}
