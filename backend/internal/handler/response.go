package handler

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/henomi/simbatech-serviceOps.git/internal/domain"
)

const maxRequestBodyBytes = 1 << 20 // 1 MB

type errorEnvelope struct {
	Error errorBody `json:"error"`
}

type errorBody struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, code, message string, fields map[string]string) {
	writeJSON(w, status, errorEnvelope{
		Error: errorBody{
			Code:    code,
			Message: message,
			Fields:  fields,
		},
	})
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any, allowEmpty bool) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	err := dec.Decode(dst)
	if err != nil {
		if allowEmpty && errors.Is(err, io.EOF) {
			return nil
		}
		return err
	}

	// Ensure there is no trailing non-whitespace data after the JSON object.
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("request body must contain a single JSON object")
	}
	return nil
}

func writeServiceError(w http.ResponseWriter, logger *slog.Logger, err error) {
	var valErr *domain.ValidationError
	if errors.As(err, &valErr) {
		writeError(w, http.StatusBadRequest, "validation_error", valErr.Message, valErr.Fields)
		return
	}

	switch {
	case errors.Is(err, domain.ErrEmailAlreadyExists):
		writeError(w, http.StatusConflict, "email_exists", "an account with this email already exists", nil)
	case errors.Is(err, domain.ErrCompanySlugExists):
		writeError(w, http.StatusConflict, "company_slug_exists", "a company with this slug already exists", nil)
	case errors.Is(err, domain.ErrInvalidCredentials):
		writeError(w, http.StatusUnauthorized, "invalid_credentials", "invalid email or password", nil)
	case errors.Is(err, domain.ErrUserInactive):
		writeError(w, http.StatusForbidden, "user_inactive", "user account is inactive", nil)
	case errors.Is(err, domain.ErrInvalidRefreshToken), errors.Is(err, domain.ErrRefreshTokenReused):
		writeError(w, http.StatusUnauthorized, "invalid_refresh_token", "invalid or expired refresh token", nil)
	case errors.Is(err, domain.ErrInvalidResetToken):
		writeError(w, http.StatusBadRequest, "invalid_reset_token", "invalid or expired password reset token", nil)
	case errors.Is(err, domain.ErrInvalidRegistrationOTP):
		writeError(w, http.StatusBadRequest, "invalid_registration_code", "invalid or expired registration verification code", nil)
	case errors.Is(err, domain.ErrRegistrationOTPRateLimited):
		writeError(w, http.StatusTooManyRequests, "registration_code_rate_limited", "a verification code was recently sent; please wait before requesting another", nil)
	case errors.Is(err, domain.ErrInvalidCurrentPass):
		writeError(w, http.StatusUnauthorized, "invalid_current_password", "current password is incorrect", nil)
	case errors.Is(err, domain.ErrSamePassword):
		writeError(w, http.StatusBadRequest, "same_password", "new password must differ from current password", nil)
	case errors.Is(err, domain.ErrUserNotFound):
		writeError(w, http.StatusNotFound, "user_not_found", "user not found", nil)
	case errors.Is(err, domain.ErrTenantNotFound):
		writeError(w, http.StatusNotFound, "tenant_not_found", "company not found", nil)
	case errors.Is(err, domain.ErrCustomerNotFound):
		writeError(w, http.StatusNotFound, "customer_not_found", "customer not found", nil)
	case errors.Is(err, domain.ErrLocationNotFound):
		writeError(w, http.StatusNotFound, "location_not_found", "location not found", nil)
	case errors.Is(err, domain.ErrAssetNotFound):
		writeError(w, http.StatusNotFound, "asset_not_found", "asset not found", nil)
	case errors.Is(err, domain.ErrServiceRequestNotFound):
		writeError(w, http.StatusNotFound, "service_request_not_found", "service request not found", nil)
	case errors.Is(err, domain.ErrServiceRequestAlreadyConverted):
		writeError(w, http.StatusConflict, "service_request_already_converted", "service request has already been converted", nil)
	case errors.Is(err, domain.ErrWorkOrderNotFound):
		writeError(w, http.StatusNotFound, "work_order_not_found", "work order not found", nil)
	case errors.Is(err, domain.ErrWorkOrderAssignmentExists):
		writeError(w, http.StatusConflict, "work_order_assignment_exists", "technician is already assigned", nil)
	case errors.Is(err, domain.ErrTechnicianNotFound):
		writeError(w, http.StatusNotFound, "technician_not_found", "technician not found", nil)
	case errors.Is(err, domain.ErrTechnicianExists):
		writeError(w, http.StatusConflict, "technician_exists", "technician profile already exists", nil)
	case errors.Is(err, domain.ErrScheduleNotFound):
		writeError(w, http.StatusNotFound, "schedule_not_found", "schedule not found", nil)
	case errors.Is(err, domain.ErrScheduleConflict):
		writeError(w, http.StatusConflict, "schedule_conflict", "technician has a conflicting schedule", nil)
	case errors.Is(err, domain.ErrScheduleWorkOrder):
		writeError(w, http.StatusConflict, "schedule_work_order", "work order cannot be scheduled", nil)
	case errors.Is(err, domain.ErrAssetSerialNumberExists):
		writeError(w, http.StatusConflict, "asset_serial_number_exists", "an asset with this serial number already exists", nil)
	case errors.Is(err, domain.ErrTenantInactive):
		writeError(w, http.StatusForbidden, "tenant_inactive", "company account is suspended or deactivated", nil)
	case errors.Is(err, domain.ErrForbidden):
		writeError(w, http.StatusForbidden, "forbidden", "you do not have permission to perform this action", nil)
	case errors.Is(err, domain.ErrTeamNotFound):
		writeError(w, http.StatusNotFound, "team_not_found", "team not found", nil)
	case errors.Is(err, domain.ErrTeamExists):
		writeError(w, http.StatusConflict, "team_exists", "a team with this name already exists", nil)
	default:
		if logger != nil {
			logger.Error("unhandled service error", "error", err)
		}
		writeError(w, http.StatusInternalServerError, "internal_error", "internal server error", nil)
	}
}
