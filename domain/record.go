package domain

import "time"

type Record struct {
	ID                 int64
	Kind, TemporalKind string
	OriginID           *int64
	Start, End         Instant
	ObservedDate       *time.Time
}

type Instant struct {
	Physical, Civil *time.Time
	OffsetNS        *int64
}
