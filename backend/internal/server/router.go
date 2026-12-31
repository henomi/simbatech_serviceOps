package server

import (
	"log/slog"
	"net/http"

	"github.com/henomi/simbatech-serviceOps.git/internal/handler"
	"github.com/henomi/simbatech-serviceOps.git/internal/middleware"
	"github.com/henomi/simbatech-serviceOps.git/internal/service"
)

// NewRouter wires API routes with authentication, CORS, logging, and recovery middleware.
func NewRouter(
	authSvc *service.AuthService,
	authHandler *handler.AuthHandler,
	tenantHandler *handler.TenantHandler,
	userHandler *handler.UserHandler,
	customerHandler *handler.CustomerHandler,
	locationHandler *handler.LocationHandler,
	assetHandler *handler.AssetHandler,
	serviceRequestHandler *handler.ServiceRequestHandler,
	workOrderHandler *handler.WorkOrderHandler,
	technicianHandler *handler.TechnicianHandler,
	teamHandler *handler.TeamHandler,
	scheduleHandler *handler.ScheduleHandler,
	fieldOperationHandler *handler.FieldOperationHandler,
	healthHandler *handler.HealthHandler,
	corsOrigins []string,
	logger *slog.Logger,
) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", healthHandler.Health)
	mux.HandleFunc("GET /ready", healthHandler.Ready)

	authenticate := middleware.Authenticate(authSvc)

	mux.HandleFunc("POST /api/v1/auth/register", authHandler.Register)
	mux.HandleFunc("POST /api/v1/auth/verify-registration", authHandler.VerifyRegistration)
	mux.HandleFunc("POST /api/v1/auth/login", authHandler.Login)
	mux.HandleFunc("POST /api/v1/auth/logout", authHandler.Logout)
	mux.HandleFunc("POST /api/v1/auth/refresh", authHandler.Refresh)
	mux.Handle("GET /api/v1/auth/me", authenticate(http.HandlerFunc(authHandler.Me)))
	mux.HandleFunc("POST /api/v1/auth/forgot-password", authHandler.ForgotPassword)
	mux.HandleFunc("POST /api/v1/auth/reset-password", authHandler.ResetPassword)
	mux.Handle("POST /api/v1/auth/change-password", authenticate(http.HandlerFunc(authHandler.ChangePassword)))

	mux.Handle("POST /api/v1/tenants", authenticate(http.HandlerFunc(tenantHandler.CreateTenant)))
	mux.Handle("GET /api/v1/tenants", authenticate(http.HandlerFunc(tenantHandler.ListTenants)))
	mux.Handle("GET /api/v1/tenants/{tenantId}", authenticate(http.HandlerFunc(tenantHandler.GetTenant)))
	mux.Handle("PATCH /api/v1/tenants/{tenantId}", authenticate(http.HandlerFunc(tenantHandler.UpdateTenant)))
	mux.Handle("PATCH /api/v1/tenants/{tenantId}/status", authenticate(http.HandlerFunc(tenantHandler.UpdateTenantStatus)))
	mux.Handle("GET /api/v1/tenants/{tenantId}/settings", authenticate(http.HandlerFunc(tenantHandler.GetTenantSettings)))
	mux.Handle("PUT /api/v1/tenants/{tenantId}/settings", authenticate(http.HandlerFunc(tenantHandler.UpdateTenantSettings)))

	mux.Handle("GET /api/v1/users/me", authenticate(http.HandlerFunc(userHandler.GetOwnProfile)))
	mux.Handle("PATCH /api/v1/users/me", authenticate(http.HandlerFunc(userHandler.UpdateOwnProfile)))
	mux.Handle("POST /api/v1/users", authenticate(http.HandlerFunc(userHandler.CreateUser)))
	mux.Handle("GET /api/v1/users", authenticate(http.HandlerFunc(userHandler.ListUsers)))
	mux.Handle("GET /api/v1/users/{id}", authenticate(http.HandlerFunc(userHandler.GetUser)))
	mux.Handle("PATCH /api/v1/users/{id}", authenticate(http.HandlerFunc(userHandler.UpdateUser)))
	mux.Handle("DELETE /api/v1/users/{id}", authenticate(http.HandlerFunc(userHandler.DeleteUser)))
	mux.Handle("PATCH /api/v1/users/{id}/role", authenticate(http.HandlerFunc(userHandler.UpdateUserRole)))
	mux.Handle("PATCH /api/v1/users/{id}/status", authenticate(http.HandlerFunc(userHandler.UpdateUserStatus)))
	mux.Handle("POST /api/v1/users/{id}/invite", authenticate(http.HandlerFunc(userHandler.InviteUser)))

	mux.Handle("POST /api/v1/customers", authenticate(http.HandlerFunc(customerHandler.CreateCustomer)))
	mux.Handle("GET /api/v1/customers", authenticate(http.HandlerFunc(customerHandler.ListCustomers)))
	mux.Handle("GET /api/v1/customers/{id}", authenticate(http.HandlerFunc(customerHandler.GetCustomer)))
	mux.Handle("PATCH /api/v1/customers/{id}", authenticate(http.HandlerFunc(customerHandler.UpdateCustomer)))
	mux.Handle("DELETE /api/v1/customers/{id}", authenticate(http.HandlerFunc(customerHandler.ArchiveCustomer)))
	mux.Handle("GET /api/v1/customers/{id}/locations", authenticate(http.HandlerFunc(customerHandler.ListCustomerLocations)))
	mux.Handle("GET /api/v1/customers/{id}/assets", authenticate(http.HandlerFunc(customerHandler.ListCustomerAssets)))
	mux.Handle("GET /api/v1/customers/{id}/service-requests", authenticate(http.HandlerFunc(customerHandler.ListCustomerServiceRequests)))
	mux.Handle("GET /api/v1/customers/{id}/work-orders", authenticate(http.HandlerFunc(customerHandler.ListCustomerWorkOrders)))

	mux.Handle("POST /api/v1/locations", authenticate(http.HandlerFunc(locationHandler.CreateLocation)))
	mux.Handle("GET /api/v1/locations", authenticate(http.HandlerFunc(locationHandler.ListLocations)))
	mux.Handle("GET /api/v1/locations/{id}", authenticate(http.HandlerFunc(locationHandler.GetLocation)))
	mux.Handle("PATCH /api/v1/locations/{id}", authenticate(http.HandlerFunc(locationHandler.UpdateLocation)))
	mux.Handle("DELETE /api/v1/locations/{id}", authenticate(http.HandlerFunc(locationHandler.ArchiveLocation)))
	mux.Handle("GET /api/v1/locations/{id}/assets", authenticate(http.HandlerFunc(locationHandler.ListLocationAssets)))

	mux.Handle("POST /api/v1/assets", authenticate(http.HandlerFunc(assetHandler.CreateAsset)))
	mux.Handle("GET /api/v1/assets", authenticate(http.HandlerFunc(assetHandler.ListAssets)))
	mux.Handle("GET /api/v1/assets/{id}", authenticate(http.HandlerFunc(assetHandler.GetAsset)))
	mux.Handle("PATCH /api/v1/assets/{id}", authenticate(http.HandlerFunc(assetHandler.UpdateAsset)))
	mux.Handle("DELETE /api/v1/assets/{id}", authenticate(http.HandlerFunc(assetHandler.ArchiveAsset)))
	mux.Handle("GET /api/v1/assets/{id}/history", authenticate(http.HandlerFunc(assetHandler.ListAssetHistory)))
	mux.Handle("GET /api/v1/assets/{id}/work-orders", authenticate(http.HandlerFunc(assetHandler.ListAssetWorkOrders)))
	mux.Handle("GET /api/v1/assets/{id}/service-requests", authenticate(http.HandlerFunc(assetHandler.ListAssetServiceRequests)))
	mux.Handle("PATCH /api/v1/assets/{id}/status", authenticate(http.HandlerFunc(assetHandler.UpdateAssetStatus)))

	mux.Handle("POST /api/v1/service-requests", authenticate(http.HandlerFunc(serviceRequestHandler.CreateServiceRequest)))
	mux.Handle("GET /api/v1/service-requests", authenticate(http.HandlerFunc(serviceRequestHandler.ListServiceRequests)))
	mux.Handle("GET /api/v1/service-requests/{id}", authenticate(http.HandlerFunc(serviceRequestHandler.GetServiceRequest)))
	mux.Handle("PATCH /api/v1/service-requests/{id}", authenticate(http.HandlerFunc(serviceRequestHandler.UpdateServiceRequest)))
	mux.Handle("DELETE /api/v1/service-requests/{id}", authenticate(http.HandlerFunc(serviceRequestHandler.ArchiveServiceRequest)))
	mux.Handle("PATCH /api/v1/service-requests/{id}/status", authenticate(http.HandlerFunc(serviceRequestHandler.UpdateServiceRequestStatus)))
	mux.Handle("POST /api/v1/service-requests/{id}/approve", authenticate(http.HandlerFunc(serviceRequestHandler.ApproveServiceRequest)))
	mux.Handle("POST /api/v1/service-requests/{id}/reject", authenticate(http.HandlerFunc(serviceRequestHandler.RejectServiceRequest)))
	mux.Handle("POST /api/v1/service-requests/{id}/convert", authenticate(http.HandlerFunc(serviceRequestHandler.ConvertServiceRequest)))
	mux.Handle("GET /api/v1/service-requests/{id}/history", authenticate(http.HandlerFunc(serviceRequestHandler.ListServiceRequestHistory)))

	mux.Handle("POST /api/v1/work-orders", authenticate(http.HandlerFunc(workOrderHandler.CreateWorkOrder)))
	mux.Handle("GET /api/v1/work-orders", authenticate(http.HandlerFunc(workOrderHandler.ListWorkOrders)))
	mux.Handle("GET /api/v1/work-orders/{id}", authenticate(http.HandlerFunc(workOrderHandler.GetWorkOrder)))
	mux.Handle("PATCH /api/v1/work-orders/{id}", authenticate(http.HandlerFunc(workOrderHandler.UpdateWorkOrder)))
	mux.Handle("DELETE /api/v1/work-orders/{id}", authenticate(http.HandlerFunc(workOrderHandler.ArchiveWorkOrder)))
	mux.Handle("PATCH /api/v1/work-orders/{id}/status", authenticate(http.HandlerFunc(workOrderHandler.UpdateWorkOrderStatus)))
	mux.Handle("PATCH /api/v1/work-orders/{id}/priority", authenticate(http.HandlerFunc(workOrderHandler.UpdateWorkOrderPriority)))
	mux.Handle("POST /api/v1/work-orders/{id}/assignments", authenticate(http.HandlerFunc(workOrderHandler.AddAssignment)))
	mux.Handle("GET /api/v1/work-orders/{id}/assignments", authenticate(http.HandlerFunc(workOrderHandler.ListAssignments)))
	mux.Handle("DELETE /api/v1/work-orders/{id}/assignments/{assignmentId}", authenticate(http.HandlerFunc(workOrderHandler.RemoveAssignment)))
	mux.Handle("GET /api/v1/work-orders/{id}/history", authenticate(http.HandlerFunc(workOrderHandler.ListHistory)))
	mux.Handle("POST /api/v1/work-orders/{id}/attachments", authenticate(http.HandlerFunc(workOrderHandler.AddAttachment)))
	mux.Handle("GET /api/v1/work-orders/{id}/attachments", authenticate(http.HandlerFunc(workOrderHandler.ListAttachments)))

	if technicianHandler != nil {
		mux.Handle("POST /api/v1/technicians", authenticate(http.HandlerFunc(technicianHandler.CreateTechnician)))
		mux.Handle("GET /api/v1/technicians", authenticate(http.HandlerFunc(technicianHandler.ListTechnicians)))
		mux.Handle("GET /api/v1/technicians/{id}", authenticate(http.HandlerFunc(technicianHandler.GetTechnician)))
		mux.Handle("PATCH /api/v1/technicians/{id}", authenticate(http.HandlerFunc(technicianHandler.UpdateTechnician)))
		mux.Handle("DELETE /api/v1/technicians/{id}", authenticate(http.HandlerFunc(technicianHandler.DeactivateTechnician)))
		mux.Handle("GET /api/v1/technicians/{id}/work-orders", authenticate(http.HandlerFunc(technicianHandler.GetTechnicianWorkOrders)))
		mux.Handle("GET /api/v1/technicians/{id}/availability", authenticate(http.HandlerFunc(technicianHandler.GetAvailability)))
		mux.Handle("PUT /api/v1/technicians/{id}/availability", authenticate(http.HandlerFunc(technicianHandler.UpdateAvailability)))
		mux.Handle("GET /api/v1/technicians/{id}/performance", authenticate(http.HandlerFunc(technicianHandler.GetPerformance)))
		mux.Handle("PATCH /api/v1/technicians/{id}/location", authenticate(http.HandlerFunc(technicianHandler.UpdateLocation)))
	}
	if teamHandler != nil {
		mux.Handle("POST /api/v1/teams", authenticate(http.HandlerFunc(teamHandler.CreateTeam)))
		mux.Handle("GET /api/v1/teams", authenticate(http.HandlerFunc(teamHandler.ListTeams)))
		mux.Handle("GET /api/v1/teams/{id}", authenticate(http.HandlerFunc(teamHandler.GetTeam)))
		mux.Handle("PATCH /api/v1/teams/{id}", authenticate(http.HandlerFunc(teamHandler.UpdateTeam)))
		mux.Handle("DELETE /api/v1/teams/{id}", authenticate(http.HandlerFunc(teamHandler.DeleteTeam)))
		mux.Handle("POST /api/v1/teams/{id}/members", authenticate(http.HandlerFunc(teamHandler.AddMember)))
		mux.Handle("DELETE /api/v1/teams/{id}/members/{technicianId}", authenticate(http.HandlerFunc(teamHandler.RemoveMember)))
	}
	if scheduleHandler != nil {
		mux.Handle("POST /api/v1/schedules", authenticate(http.HandlerFunc(scheduleHandler.CreateSchedule)))
		mux.Handle("GET /api/v1/schedules", authenticate(http.HandlerFunc(scheduleHandler.ListSchedules)))
		mux.Handle("GET /api/v1/schedules/calendar", authenticate(http.HandlerFunc(scheduleHandler.Calendar)))
		mux.Handle("GET /api/v1/schedules/dispatch-board", authenticate(http.HandlerFunc(scheduleHandler.DispatchBoard)))
		mux.Handle("GET /api/v1/schedules/available-technicians", authenticate(http.HandlerFunc(scheduleHandler.AvailableTechnicians)))
		mux.Handle("GET /api/v1/schedules/{id}", authenticate(http.HandlerFunc(scheduleHandler.GetSchedule)))
		mux.Handle("PATCH /api/v1/schedules/{id}", authenticate(http.HandlerFunc(scheduleHandler.UpdateSchedule)))
		mux.Handle("DELETE /api/v1/schedules/{id}", authenticate(http.HandlerFunc(scheduleHandler.CancelSchedule)))
	}
	if fieldOperationHandler != nil {
		mux.Handle("POST /api/v1/field-operations/{workOrderId}/start", authenticate(http.HandlerFunc(fieldOperationHandler.Start)))
		mux.Handle("POST /api/v1/field-operations/{workOrderId}/pause", authenticate(http.HandlerFunc(fieldOperationHandler.Pause)))
		mux.Handle("POST /api/v1/field-operations/{workOrderId}/resume", authenticate(http.HandlerFunc(fieldOperationHandler.Resume)))
		mux.Handle("POST /api/v1/field-operations/{workOrderId}/complete", authenticate(http.HandlerFunc(fieldOperationHandler.Complete)))
		mux.Handle("POST /api/v1/field-operations/{workOrderId}/notes", authenticate(http.HandlerFunc(fieldOperationHandler.AddNote)))
		mux.Handle("POST /api/v1/field-operations/{workOrderId}/checklists", authenticate(http.HandlerFunc(fieldOperationHandler.SubmitChecklist)))
		mux.Handle("POST /api/v1/field-operations/{workOrderId}/photos", authenticate(http.HandlerFunc(fieldOperationHandler.UploadPhoto)))
		mux.Handle("POST /api/v1/field-operations/{workOrderId}/parts", authenticate(http.HandlerFunc(fieldOperationHandler.RecordPart)))
		mux.Handle("POST /api/v1/field-operations/{workOrderId}/signatures", authenticate(http.HandlerFunc(fieldOperationHandler.SubmitSignature)))
	}

	var root http.Handler = mux
	root = middleware.CORS(corsOrigins)(root)
	root = middleware.Logging(logger)(root)
	root = middleware.Recover(logger)(root)
	return root
}
