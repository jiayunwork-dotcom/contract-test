package handlers

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"contract-test/models"
	"contract-test/services"
)

func SetupRoutes(r *gin.Engine) {
	api := r.Group("/api")
	{
		teams := api.Group("/teams")
		{
			teams.POST("", CreateTeam)
			teams.GET("", ListTeams)
		}

		services := api.Group("/services")
		{
			services.POST("", CreateService)
			services.GET("", ListServices)
			services.GET("/:id", GetService)
			services.PUT("/:id", UpdateService)
			services.DELETE("/:id", DeleteService)
		}

		contracts := api.Group("/contracts")
		{
			contracts.POST("", UploadContract)
			contracts.GET("", ListContracts)
			contracts.GET("/:id", GetContract)
			contracts.DELETE("/:id", DeleteContract)
		}

		verification := api.Group("/verification")
		{
			verification.POST("/tasks", CreateVerificationTask)
			verification.GET("/tasks", ListVerificationTasks)
			verification.GET("/tasks/:id", GetVerificationTask)
			verification.GET("/tasks/:id/results", GetTaskResults)
			verification.POST("/tasks/:id/cancel", CancelVerificationTask)
		}

		webhook := api.Group("/webhook")
		{
			webhook.POST("/deploy", HandleDeployWebhook)
		}

		matrix := api.Group("/matrix")
		{
			matrix.GET("", GetCompatibilityMatrix)
		}

		alerts := api.Group("/alerts")
		{
			alerts.GET("", ListAlerts)
			alerts.POST("/:id/read", MarkAlertAsRead)
		}

		topology := api.Group("/topology")
		{
			topology.GET("", GetTopology)
		}
	}
}

func CreateTeam(c *gin.Context) {
	var team models.Team
	if err := c.ShouldBindJSON(&team); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := services.CreateTeam(&team); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, team)
}

func ListTeams(c *gin.Context) {
	teams, err := services.ListTeams()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, teams)
}

func CreateService(c *gin.Context) {
	var service models.Service
	if err := c.ShouldBindJSON(&service); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := services.CreateService(&service); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, service)
}

func ListServices(c *gin.Context) {
	teamID := c.Query("team_id")
	servicesList, err := services.ListServices(teamID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, servicesList)
}

func GetService(c *gin.Context) {
	id := c.Param("id")
	service, err := services.GetService(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Service not found"})
		return
	}

	c.JSON(http.StatusOK, service)
}

func UpdateService(c *gin.Context) {
	id := c.Param("id")
	var service models.Service
	if err := c.ShouldBindJSON(&service); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := services.UpdateService(id, &service); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, service)
}

func DeleteService(c *gin.Context) {
	id := c.Param("id")
	if err := services.DeleteService(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}

func UploadContract(c *gin.Context) {
	var contract models.Contract
	if err := c.ShouldBindJSON(&contract); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := services.CreateContract(&contract); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, contract)
}

func ListContracts(c *gin.Context) {
	consumerName := c.Query("consumer")
	providerName := c.Query("provider")

	contracts, err := services.ListContracts(consumerName, providerName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, contracts)
}

func GetContract(c *gin.Context) {
	id := c.Param("id")
	contract, err := services.GetContract(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Contract not found"})
		return
	}

	c.JSON(http.StatusOK, contract)
}

func DeleteContract(c *gin.Context) {
	id := c.Param("id")
	if err := services.DeleteContract(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}

func CreateVerificationTask(c *gin.Context) {
	var req struct {
		ProviderName    string `json:"provider_name" binding:"required"`
		ProviderVersion string `json:"provider_version" binding:"required"`
		CallbackURL     string `json:"callback_url"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	task, err := services.CreateVerificationTask(req.ProviderName, req.ProviderVersion, req.CallbackURL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, task)
}

func ListVerificationTasks(c *gin.Context) {
	providerName := c.Query("provider")
	status := models.TaskStatus(c.Query("status"))
	limit, _ := strconv.Atoi(c.Query("limit"))

	tasks, err := services.ListVerificationTasks(providerName, status, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, tasks)
}

func GetVerificationTask(c *gin.Context) {
	id := c.Param("id")
	task, err := services.GetVerificationTask(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
		return
	}

	c.JSON(http.StatusOK, task)
}

func GetTaskResults(c *gin.Context) {
	taskID := c.Param("id")
	results, err := services.GetTaskResults(taskID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, results)
}

func CancelVerificationTask(c *gin.Context) {
	taskID := c.Param("id")
	if err := services.CancelVerificationTask(taskID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}

func HandleDeployWebhook(c *gin.Context) {
	signature := c.GetHeader("X-Webhook-Signature")
	serviceName := c.GetHeader("X-Service-Name")

	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to read request body"})
		return
	}

	service, err := services.GetServiceByName(serviceName)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Service not found"})
		return
	}

	if !services.VerifyWebhookSignature(service.WebhookSecret, body, signature) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid signature"})
		return
	}

	var payload struct {
		Version     string `json:"version"`
		CallbackURL string `json:"callback_url"`
	}

	if err := json.Unmarshal(body, &payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payload"})
		return
	}

	task, err := services.CreateVerificationTask(serviceName, payload.Version, payload.CallbackURL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusAccepted, task)
}

func GetCompatibilityMatrix(c *gin.Context) {
	providerName := c.Query("provider")
	consumerName := c.Query("consumer")

	var startDate, endDate time.Time
	if startStr := c.Query("start_date"); startStr != "" {
		startDate, _ = time.Parse(time.RFC3339, startStr)
	}
	if endStr := c.Query("end_date"); endStr != "" {
		endDate, _ = time.Parse(time.RFC3339, endStr)
	}

	matrix, err := services.GetCompatibilityMatrix(providerName, consumerName, startDate, endDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, matrix)
}

func ListAlerts(c *gin.Context) {
	teamID := c.Query("team_id")
	isReadStr := c.Query("is_read")

	var isRead *bool
	if isReadStr != "" {
		b, _ := strconv.ParseBool(isReadStr)
		isRead = &b
	}

	alerts, err := services.ListAlerts(teamID, isRead)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, alerts)
}

func MarkAlertAsRead(c *gin.Context) {
	alertID := c.Param("id")
	if err := services.MarkAlertAsRead(alertID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}

func GetTopology(c *gin.Context) {
	topology, err := services.GetTopology()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, topology)
}
