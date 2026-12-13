package handler_test

import (
	"net/http"
	"testing"

	"github.com/henomi/simbatech-serviceOps.git/internal/domain"
)

func TestScheduleEndpointsLifecycle(t *testing.T) {
	router, _ := setupTenantTestServer(t)
	registration := registerTestOrganization(t, router, domain.RegisterRequest{
		CompanyName: "Schedule Tenant",
		FirstName:   "Schedule",
		LastName:    "Owner",
		Email:       "schedule-owner@example.test",
		Password:    "OwnerPass123!",
	})
	token := decodeBody[domain.AuthResponse](t, registration).Tokens.AccessToken

	technicianUserResponse := doJSON(t, router, http.MethodPost, "/api/v1/users", domain.CreateUserRequest{
		FirstName: "Casey", LastName: "Technician", Email: "schedule-tech@example.test",
		Password: "TechPass123!", Role: domain.RoleTechnician,
	}, token)
	if technicianUserResponse.Code != http.StatusCreated {
		t.Fatalf("create technician user returned %d: %s", technicianUserResponse.Code, technicianUserResponse.Body.String())
	}
	technicianUser := decodeBody[domain.User](t, technicianUserResponse)
	technicianResponse := doJSON(t, router, http.MethodPost, "/api/v1/technicians", domain.CreateTechnicianRequest{
		UserID: technicianUser.ID.String(), Availability: "Available",
	}, token)
	if technicianResponse.Code != http.StatusCreated {
		t.Fatalf("create technician profile returned %d: %s", technicianResponse.Code, technicianResponse.Body.String())
	}

	customerResponse := doJSON(t, router, http.MethodPost, "/api/v1/customers", domain.CreateCustomerRequest{
		Name: "Schedule Customer", Type: "Business", PrimaryContact: "Dispatch", Phone: "+251911000001",
	}, token)
	customer := decodeBody[domain.Customer](t, customerResponse)
	locationResponse := doJSON(t, router, http.MethodPost, "/api/v1/locations", domain.CreateLocationRequest{
		CustomerID: customer.ID.String(), Name: "Schedule Site", Tag: "Site",
	}, token)
	location := decodeBody[domain.Location](t, locationResponse)
	workOrderResponse := doJSON(t, router, http.MethodPost, "/api/v1/work-orders", domain.CreateWorkOrderRequest{
		Title: "Scheduled repair", Description: "Repair unit", Type: "Corrective", Category: "Mechanical",
		CustomerID: customer.ID.String(), LocationID: location.ID.String(), Priority: "High",
		ScheduledDate: "2026-12-15", ScheduledStart: "09:00", EstimatedDurationHours: 2,
	}, token)
	workOrder := decodeBody[domain.WorkOrder](t, workOrderResponse)

	availableResponse := doJSON(t, router, http.MethodGet,
		"/api/v1/schedules/available-technicians?date=2026-12-15&start_time=09:00&end_time=11:00", nil, token)
	if availableResponse.Code != http.StatusOK {
		t.Fatalf("available technicians returned %d: %s", availableResponse.Code, availableResponse.Body.String())
	}
	available := decodeBody[domain.AvailableTechniciansResponse](t, availableResponse)
	if available.Total != 1 || !available.Technicians[0].Available {
		t.Fatalf("unexpected available technicians: %+v", available)
	}

	createResponse := doJSON(t, router, http.MethodPost, "/api/v1/schedules", domain.CreateScheduleRequest{
		WorkOrderID: workOrder.ID.String(), TechnicianID: technicianUser.ID.String(),
		ScheduledDate: "2026-12-15", StartTime: "09:00", EndTime: "11:00",
	}, token)
	if createResponse.Code != http.StatusCreated {
		t.Fatalf("create schedule returned %d: %s", createResponse.Code, createResponse.Body.String())
	}
	schedule := decodeBody[domain.Schedule](t, createResponse)
	getResponse := doJSON(t, router, http.MethodGet, "/api/v1/schedules/"+schedule.ID.String(), nil, token)
	if getResponse.Code != http.StatusOK || decodeBody[domain.Schedule](t, getResponse).ID != schedule.ID {
		t.Fatalf("get schedule returned %d: %s", getResponse.Code, getResponse.Body.String())
	}
	duplicateResponse := doJSON(t, router, http.MethodPost, "/api/v1/schedules", domain.CreateScheduleRequest{
		WorkOrderID: workOrder.ID.String(), ScheduledDate: "2026-12-17", StartTime: "09:00", EndTime: "10:00",
	}, token)
	if duplicateResponse.Code != http.StatusConflict {
		t.Fatalf("duplicate schedule returned %d: %s; want conflict", duplicateResponse.Code, duplicateResponse.Body.String())
	}
	conflictResponse := doJSON(t, router, http.MethodGet,
		"/api/v1/schedules/available-technicians?date=2026-12-15&start_time=10:00&end_time=12:00", nil, token)
	if conflictResponse.Code != http.StatusOK || decodeBody[domain.AvailableTechniciansResponse](t, conflictResponse).Technicians[0].Available {
		t.Fatalf("availability during existing schedule returned %d: %s", conflictResponse.Code, conflictResponse.Body.String())
	}

	listResponse := doJSON(t, router, http.MethodGet, "/api/v1/schedules?start_date=2026-12-15&end_date=2026-12-15", nil, token)
	if listResponse.Code != http.StatusOK {
		t.Fatalf("list schedules returned %d: %s", listResponse.Code, listResponse.Body.String())
	}
	list := decodeBody[domain.ScheduleListResponse](t, listResponse)
	if list.Total != 1 || len(list.Schedules) != 1 {
		t.Fatalf("unexpected schedule list: %+v", list)
	}

	updateResponse := doJSON(t, router, http.MethodPatch, "/api/v1/schedules/"+schedule.ID.String(), domain.UpdateScheduleRequest{
		ScheduledDate: stringPointer("2026-12-16"), StartTime: stringPointer("13:00"), EndTime: stringPointer("15:00"),
	}, token)
	updatedSchedule := decodeBody[domain.Schedule](t, updateResponse)
	if updateResponse.Code != http.StatusOK || updatedSchedule.Status != "Rescheduled" {
		t.Fatalf("update schedule returned %d: %s", updateResponse.Code, updateResponse.Body.String())
	}
	updatedWorkOrderResponse := doJSON(t, router, http.MethodGet, "/api/v1/work-orders/"+workOrder.ID.String(), nil, token)
	updatedWorkOrder := decodeBody[domain.WorkOrder](t, updatedWorkOrderResponse)
	if updatedWorkOrder.ScheduledDate != "2026-12-16" || updatedWorkOrder.ScheduledStart != "13:00" ||
		updatedWorkOrder.ScheduledEnd != "15:00" || updatedWorkOrder.AssignedTechID != technicianUser.ID.String() {
		t.Fatalf("work order after reschedule = %+v; schedule and assignment should stay synchronized", updatedWorkOrder)
	}

	calendarResponse := doJSON(t, router, http.MethodGet, "/api/v1/schedules/calendar?start_date=2026-12-16&end_date=2026-12-16", nil, token)
	if calendarResponse.Code != http.StatusOK {
		t.Fatalf("calendar returned %d: %s", calendarResponse.Code, calendarResponse.Body.String())
	}
	calendar := decodeBody[struct {
		Events []domain.CalendarEvent `json:"events"`
		Total  int                    `json:"total"`
	}](t, calendarResponse)
	if calendar.Total != 1 || len(calendar.Events) != 1 || calendar.Events[0].Title != "Scheduled repair" {
		t.Fatalf("unexpected schedule calendar: %+v", calendar)
	}
	boardResponse := doJSON(t, router, http.MethodGet, "/api/v1/schedules/dispatch-board?date=2026-12-16", nil, token)
	if boardResponse.Code != http.StatusOK {
		t.Fatalf("dispatch board returned %d: %s", boardResponse.Code, boardResponse.Body.String())
	}
	board := decodeBody[struct {
		DispatchBoard []domain.DispatchBoardItem `json:"dispatch_board"`
		Total         int                        `json:"total"`
	}](t, boardResponse)
	if board.Total != 1 || len(board.DispatchBoard[0].Schedules) != 1 {
		t.Fatalf("unexpected dispatch board: %+v", board)
	}

	cancelResponse := doJSON(t, router, http.MethodDelete, "/api/v1/schedules/"+schedule.ID.String(), nil, token)
	if cancelResponse.Code != http.StatusOK || decodeBody[domain.Schedule](t, cancelResponse).Status != "Cancelled" {
		t.Fatalf("cancel schedule returned %d: %s", cancelResponse.Code, cancelResponse.Body.String())
	}
	workOrderAfterCancel := doJSON(t, router, http.MethodGet, "/api/v1/work-orders/"+workOrder.ID.String(), nil, token)
	reopenedWorkOrder := decodeBody[domain.WorkOrder](t, workOrderAfterCancel)
	if reopenedWorkOrder.Status != "Open" || reopenedWorkOrder.AssignedTechID != "" {
		t.Fatalf("work order after schedule cancellation = %+v; want reopened and unassigned", reopenedWorkOrder)
	}

	secondScheduleResponse := doJSON(t, router, http.MethodPost, "/api/v1/schedules", domain.CreateScheduleRequest{
		WorkOrderID: workOrder.ID.String(), TechnicianID: technicianUser.ID.String(),
		ScheduledDate: "2026-12-17", StartTime: "09:00", EndTime: "11:00",
	}, token)
	if secondScheduleResponse.Code != http.StatusCreated {
		t.Fatalf("create second schedule returned %d: %s", secondScheduleResponse.Code, secondScheduleResponse.Body.String())
	}
	secondSchedule := decodeBody[domain.Schedule](t, secondScheduleResponse)
	statusResponse := doJSON(t, router, http.MethodPatch,
		"/api/v1/work-orders/"+workOrder.ID.String()+"/status",
		domain.UpdateWorkOrderStatusRequest{Status: "Completed"}, token)
	if statusResponse.Code != http.StatusOK {
		t.Fatalf("complete work order returned %d: %s", statusResponse.Code, statusResponse.Body.String())
	}
	cancelCompletedSchedule := doJSON(t, router, http.MethodDelete,
		"/api/v1/schedules/"+secondSchedule.ID.String(), nil, token)
	if cancelCompletedSchedule.Code != http.StatusOK {
		t.Fatalf("cancel completed work order schedule returned %d: %s",
			cancelCompletedSchedule.Code, cancelCompletedSchedule.Body.String())
	}
	completedWorkOrderResponse := doJSON(t, router, http.MethodGet,
		"/api/v1/work-orders/"+workOrder.ID.String(), nil, token)
	completedWorkOrder := decodeBody[domain.WorkOrder](t, completedWorkOrderResponse)
	if completedWorkOrder.Status != "Completed" || completedWorkOrder.ScheduledDate != "2026-12-17" {
		t.Fatalf("completed work order after schedule cancellation = %+v; its lifecycle state should be preserved", completedWorkOrder)
	}
}

func stringPointer(value string) *string {
	return &value
}
