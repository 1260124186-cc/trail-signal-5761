package httpapi

import (
	"example.com/trailsignal/internal/domain"
	"example.com/trailsignal/internal/intake"
	"fmt"
)

func recordCreate(g *createGate, service *intake.Service, in createRequest) (domain.Observation, error) {
	if g.Blocked() {
		return domain.Observation{}, fmt.Errorf("observation creation already running")
	}
	return service.Record(in.Title, in.Location, in.Details, in.Severity)
}
