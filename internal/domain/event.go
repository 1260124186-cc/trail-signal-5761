package domain

import "time"

type Event struct {
	ID            string    `json:"id"`
	ObservationID string    `json:"observation_id"`
	Kind          string    `json:"kind"`
	From          string    `json:"from"`
	To            string    `json:"to"`
	Actor         string    `json:"actor"`
	Note          string    `json:"note"`
	At            time.Time `json:"at"`
}

func NewEvent(id, obs, kind, from, to, actor, note string, at time.Time) Event {
	return Event{ID: id, ObservationID: obs, Kind: kind, From: from, To: to, Actor: actor, Note: note, At: at}
}
func (e Event) IsTransition() bool { return e.From != "" || e.To != "" }
func (e Event) Summary() string    { return e.Kind + " " + e.ObservationID + " " + e.From + "->" + e.To }
