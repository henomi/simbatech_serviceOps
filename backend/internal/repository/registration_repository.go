package repository

import (
	"context"
	"time"

	"github.com/henomi/simbatech-serviceOps.git/internal/domain"
)

type RegistrationRepository interface {
	CreatePendingRegistration(context.Context, domain.PendingRegistration, time.Time) error
	CompletePendingRegistration(context.Context, string, string, time.Time, int) (domain.Company, domain.User, error)
	DeletePendingRegistration(context.Context, string) error
}
