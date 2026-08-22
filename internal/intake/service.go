package intake

import (
	"example.com/trailsignal/internal/domain"
	"example.com/trailsignal/internal/store"
	"example.com/trailsignal/internal/validate"
	"time"
)

type Service struct {
	Store *store.Store
	Now   func() time.Time
}

func New(s *store.Store) *Service {
	return &Service{Store: s, Now: func() time.Time { return time.Now().UTC() }}
}
func (s *Service) Record(title, location, details string, severity int) (domain.Observation, error) {
	draft := Draft{Title: title, Location: location, Details: details, Severity: severity}
	if err := ValidateDraft(draft); err != nil {
		return domain.Observation{}, err
	}
	title = NormalizeTitle(title)
	details = NormalizeDetails(details)
	if err := validate.NewObservation(title, location, details, severity); err != nil {
		return domain.Observation{}, err
	}
	id := s.Store.NextObservationID()
	o := domain.NewObservation(id, title, validate.NormalizeLocation(location), details, severity, s.Now())
	if err := o.Validate(); err != nil {
		return domain.Observation{}, err
	}
	if err := s.Store.AddObservation(o); err != nil {
		return domain.Observation{}, err
	}
	return o, nil
}
