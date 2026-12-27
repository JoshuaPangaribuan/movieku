package domain

import "slices"

type Status string

const (
	StatusDraft      Status = "draft"
	StatusComingSoon Status = "coming_soon"
	StatusNowShowing Status = "now_showing"
	StatusEnded      Status = "ended"
)

var nextStatuses = map[Status][]Status{
	StatusDraft:      {StatusComingSoon, StatusNowShowing},
	StatusComingSoon: {StatusDraft, StatusNowShowing},
	StatusNowShowing: {StatusEnded},
	StatusEnded:      {StatusNowShowing},
}

func ParseStatus(raw string) (Status, error) {
	status := Status(raw)
	if _, known := nextStatuses[status]; !known {
		return "", ErrInvalidStatus
	}
	return status, nil
}

func (s Status) CanMoveTo(next Status) bool {
	return s == next || slices.Contains(nextStatuses[s], next)
}
