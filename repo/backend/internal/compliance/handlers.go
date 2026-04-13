package compliance

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes registers compliance routes
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	clients := router.Group("/clients")
	{
		clients.POST("", h.CreateClient)
		clients.GET("", h.ListClients)
		clients.GET("/:id", h.GetClient)
		clients.PUT("/:id", h.UpdateClient)
		clients.POST("/:id/deactivate", h.DeactivateClient)
	}

	suppliers := router.Group("/suppliers")
	{
		suppliers.POST("", h.CreateSupplier)
		suppliers.GET("", h.ListSuppliers)
		suppliers.GET("/:id", h.GetSupplier)
	}

	qualifications := router.Group("/qualifications")
	{
		qualifications.POST("", h.CreateQualificationProfile)
		qualifications.GET("/:entityType/:entityId", h.GetQualificationProfiles)
	}

	medications := router.Group("/medications")
	{
		medications.POST("/restrictions", h.CreateMedicationRestriction)
		medications.POST("/check-restriction", h.CheckMedicationRestriction)
	}

	prescriptions := router.Group("/prescriptions")
	{
		prescriptions.POST("", h.CreatePrescriptionRecord)
		prescriptions.PUT("/:id/validate", h.ValidatePrescription)
	}

	ledger := router.Group("/ledger")
	{
		ledger.POST("", h.CreatePurchaseLedgerEntry)
		ledger.GET("", h.SearchPurchaseLedger)
	}

	dashboard := router.Group("/dashboard")
	{
		dashboard.GET("/expiry", h.GetExpiryDashboard)
	}
}

// Client Handlers
func (h *Handler) CreateClient(c *gin.Context) {
	var req CreateClientRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	institutionID := c.GetUint64("institution_id")
	userID := c.GetUint64("user_id")

	client, err := h.service.CreateClient(&req, institutionID, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, client)
}

func (h *Handler) GetClient(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid client ID"})
		return
	}

	institutionID := c.GetUint64("institution_id")

	client, err := h.service.GetClient(id, institutionID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Client not found"})
		return
	}

	c.JSON(http.StatusOK, client)
}

func (h *Handler) ListClients(c *gin.Context) {
	institutionID := c.GetUint64("institution_id")
	
	var departmentID, teamID *uint64
	if deptID := c.Query("department_id"); deptID != "" {
		if id, err := strconv.ParseUint(deptID, 10, 64); err == nil {
			departmentID = &id
		}
	}
	if teamIDStr := c.Query("team_id"); teamIDStr != "" {
		if id, err := strconv.ParseUint(teamIDStr, 10, 64); err == nil {
			teamID = &id
		}
	}
	
	status := c.Query("status")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	clients, err := h.service.ListClients(institutionID, departmentID, teamID, status, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, clients)
}

func (h *Handler) UpdateClient(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid client ID"})
		return
	}

	var req CreateClientRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	institutionID := c.GetUint64("institution_id")
	userID := c.GetUint64("user_id")

	client, err := h.service.UpdateClient(id, &req, institutionID, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, client)
}

func (h *Handler) DeactivateClient(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid client ID"})
		return
	}

	institutionID := c.GetUint64("institution_id")
	userID := c.GetUint64("user_id")

	if err := h.service.DeactivateClient(id, institutionID, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Client deactivated successfully"})
}

// Supplier Handlers
func (h *Handler) CreateSupplier(c *gin.Context) {
	var req CreateSupplierRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	institutionID := c.GetUint64("institution_id")
	userID := c.GetUint64("user_id")

	supplier, err := h.service.CreateSupplier(&req, institutionID, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, supplier)
}

func (h *Handler) GetSupplier(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid supplier ID"})
		return
	}

	institutionID := c.GetUint64("institution_id")

	supplier, err := h.service.GetSupplier(id, institutionID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Supplier not found"})
		return
	}

	c.JSON(http.StatusOK, supplier)
}

func (h *Handler) ListSuppliers(c *gin.Context) {
	institutionID := c.GetUint64("institution_id")
	
	var departmentID, teamID *uint64
	if deptID := c.Query("department_id"); deptID != "" {
		if id, err := strconv.ParseUint(deptID, 10, 64); err == nil {
			departmentID = &id
		}
	}
	if teamIDStr := c.Query("team_id"); teamIDStr != "" {
		if id, err := strconv.ParseUint(teamIDStr, 10, 64); err == nil {
			teamID = &id
		}
	}
	
	status := c.Query("status")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	suppliers, err := h.service.ListSuppliers(institutionID, departmentID, teamID, status, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, suppliers)
}

// Qualification Handlers
func (h *Handler) CreateQualificationProfile(c *gin.Context) {
	var req CreateQualificationProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	institutionID := c.GetUint64("institution_id")
	userID := c.GetUint64("user_id")

	profile, err := h.service.CreateQualificationProfile(&req, institutionID, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, profile)
}

func (h *Handler) GetQualificationProfiles(c *gin.Context) {
	entityType := c.Param("entityType")
	entityID, err := strconv.ParseUint(c.Param("entityId"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid entity ID"})
		return
	}

	profiles, err := h.service.GetQualificationProfiles(entityType, entityID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, profiles)
}

// Medication Handlers
func (h *Handler) CreateMedicationRestriction(c *gin.Context) {
	var restriction MedicationRestriction
	if err := c.ShouldBindJSON(&restriction); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	restriction.InstitutionID = c.GetUint64("institution_id")
	restriction.CreatedBy = c.GetUint64("user_id")
	restriction.UpdatedBy = c.GetUint64("user_id")

	if err := h.service.CreateMedicationRestriction(&restriction); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, restriction)
}

func (h *Handler) CheckMedicationRestriction(c *gin.Context) {
	var req RestrictionCheckRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	institutionID := c.GetUint64("institution_id")

	response, err := h.service.CheckMedicationRestriction(&req, institutionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

// Prescription Handlers
func (h *Handler) CreatePrescriptionRecord(c *gin.Context) {
	var req CreatePrescriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	institutionID := c.GetUint64("institution_id")
	userID := c.GetUint64("user_id")

	record, err := h.service.CreatePrescriptionRecord(&req, institutionID, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, record)
}

func (h *Handler) ValidatePrescription(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid prescription ID"})
		return
	}

	var req ValidationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetUint64("user_id")

	if err := h.service.ValidatePrescription(id, &req, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Prescription validated successfully"})
}

// Purchase Ledger Handlers
func (h *Handler) CreatePurchaseLedgerEntry(c *gin.Context) {
	var req CreatePurchaseLedgerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	institutionID := c.GetUint64("institution_id")
	userID := c.GetUint64("user_id")

	entry, err := h.service.CreatePurchaseLedgerEntry(&req, institutionID, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, entry)
}

func (h *Handler) SearchPurchaseLedger(c *gin.Context) {
	institutionID := c.GetUint64("institution_id")
	
	var clientID, supplierID *uint64
	if clientIDStr := c.Query("client_id"); clientIDStr != "" {
		if id, err := strconv.ParseUint(clientIDStr, 10, 64); err == nil {
			clientID = &id
		}
	}
	if supplierIDStr := c.Query("supplier_id"); supplierIDStr != "" {
		if id, err := strconv.ParseUint(supplierIDStr, 10, 64); err == nil {
			supplierID = &id
		}
	}
	
	medicationName := c.Query("medication_name")
	status := c.Query("status")
	
	var startDate, endDate *time.Time
	if startDateStr := c.Query("start_date"); startDateStr != "" {
		if date, err := time.Parse("2006-01-02", startDateStr); err == nil {
			startDate = &date
		}
	}
	if endDateStr := c.Query("end_date"); endDateStr != "" {
		if date, err := time.Parse("2006-01-02", endDateStr); err == nil {
			endDate = &date
		}
	}
	
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	entries, err := h.service.SearchPurchaseLedger(institutionID, clientID, supplierID, medicationName, status, startDate, endDate, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, entries)
}

// Dashboard Handlers
func (h *Handler) GetExpiryDashboard(c *gin.Context) {
	institutionID := c.GetUint64("institution_id")

	dashboard, err := h.service.GetExpiryDashboard(institutionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, dashboard)
}
