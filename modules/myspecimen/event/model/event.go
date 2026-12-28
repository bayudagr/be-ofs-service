package model

import "time"

type Event struct {
	MySpecCode    string          `json:"MYSPEC_CODE" db:"myspec_code"`
	EventCode     string          `json:"EVENT_CODE" db:"event_code"`
	EventType     string          `json:"EVENT_TYPE" db:"event_type"`
	EventDate     time.Time       `json:"EVENT_DATE" db:"event_date"`
	Notes         string          `json:"NOTES" db:"notes"`
	UpcomingEvent []UpcomingEvent `json:"UPCOMING_EVENT"`
}

type UpcomingEvent struct {
	EventCode         string    `json:"EVENT_CODE" db:"event_code"`
	UpcomingEventCode string    `json:"UPCOMINGEVENT_CODE" db:"upcomingevent_code"`
	EventType         string    `json:"EVENT_TYPE" db:"event_type"`
	EventDate         time.Time `json:"EVENT_DATE" db:"event_date"`
	Notes             string    `json:"NOTES" db:"notes"`
	Status            int       `json:"STATUS" db:"status"`
}

type GetPayload struct {
	MySpecCode string `json:"MYSPEC_CODE"`
}
