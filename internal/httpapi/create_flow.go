package httpapi

import (
	"example.com/trailsignal/internal/domain"
	"example.com/trailsignal/internal/intake"
)

func recordCreate(service *intake.Service, in createRequest) (domain.Observation, error) {
	return service.Record(in.Title, in.Location, in.Details, in.Severity)
}
