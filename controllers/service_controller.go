package controllers

import (
	"errors"
	"jasaapp/middleware"
	"jasaapp/repository"
	"jasaapp/services"
	"jasaapp/utils"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type ServiceController struct {
	serviceService services.ServiceService
}

func NewServiceController(serviceService services.ServiceService) *ServiceController {
	return &ServiceController{serviceService: serviceService}
}

const maxPage = 100000

// queryInt membaca angka 1 sampai highest dari query. Nilai yang tidak valid diganti fallback.
func queryInt(c *gin.Context, name string, fallback, highest int) int {
	n, err := strconv.Atoi(c.Query(name))
	if err != nil || n < 1 {
		return fallback
	}
	return min(n, highest)
}

func (ctrl *ServiceController) GetAll(c *gin.Context) {
	filter := repository.ServiceFilter{
		Category: c.Query("category"),
		Search:   utils.SanitizeString(c.Query("search")),
		Page:     queryInt(c, "page", 1, maxPage),
		Limit:    queryInt(c, "limit", 12, 50),
	}
	serviceList, total, err := ctrl.serviceService.GetAll(filter)
	if err != nil {
		utils.InternalServerErrorResponse(c, "Failed to fetch services")
		return
	}
	utils.PaginatedSuccessResponse(c, "Services retrieved successfully", serviceList, total, filter.Page, filter.Limit)
}

func (ctrl *ServiceController) GetMine(c *gin.Context) {
	userID, exists := c.Get(middleware.UserIDKey)
	if !exists {
		utils.UnauthorizedResponse(c, "Unauthorized")
		return
	}

	serviceList, err := ctrl.serviceService.GetByUser(userID.(uint))
	if err != nil {
		utils.InternalServerErrorResponse(c, "Failed to fetch services")
		return
	}
	utils.SuccessResponse(c, "Services retrieved successfully", serviceList)
}

func (ctrl *ServiceController) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.ValidationErrorResponse(c, "Invalid service ID")
		return
	}

	service, err := ctrl.serviceService.GetByID(uint(id))
	if err != nil {
		utils.NotFoundResponse(c, err.Error())
		return
	}

	utils.SuccessResponse(c, "Service retrieved successfully", service)
}

func (ctrl *ServiceController) Create(c *gin.Context) {
	userID, exists := c.Get(middleware.UserIDKey)
	if !exists {
		utils.UnauthorizedResponse(c, "Unauthorized")
		return
	}

	var input services.CreateServiceInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	service, err := ctrl.serviceService.Create(userID.(uint), input)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	utils.CreatedResponse(c, "Service created successfully", service)
}

func (ctrl *ServiceController) Update(c *gin.Context) {
	userID, exists := c.Get(middleware.UserIDKey)
	if !exists {
		utils.UnauthorizedResponse(c, "Unauthorized")
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.ValidationErrorResponse(c, "Invalid service ID")
		return
	}

	var input services.UpdateServiceInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	service, err := ctrl.serviceService.Update(uint(id), userID.(uint), input)
	if err != nil {
		if err.Error() == "service not found" {
			utils.NotFoundResponse(c, err.Error())
			return
		}
		status := http.StatusBadRequest
		if strings.HasPrefix(err.Error(), "unauthorized") {
			status = http.StatusForbidden
		}
		utils.ErrorResponse(c, status, err.Error())
		return
	}

	utils.SuccessResponse(c, "Service updated successfully", service)
}

func (ctrl *ServiceController) Delete(c *gin.Context) {
	userID, exists := c.Get(middleware.UserIDKey)
	if !exists {
		utils.UnauthorizedResponse(c, "Unauthorized")
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.ValidationErrorResponse(c, "Invalid service ID")
		return
	}

	if err := ctrl.serviceService.Delete(uint(id), userID.(uint)); err != nil {
		if err.Error() == "service not found" {
			utils.NotFoundResponse(c, err.Error())
			return
		}
		if errors.Is(err, repository.ErrServiceHasActiveBookings) {
			utils.ErrorResponse(c, http.StatusConflict, err.Error())
			return
		}
		utils.ErrorResponse(c, http.StatusForbidden, err.Error())
		return
	}

	utils.SuccessResponse(c, "Service deleted successfully", nil)
}
