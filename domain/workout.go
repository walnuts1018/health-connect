package domain

import (
	"time"

	"github.com/shopspring/decimal"
)

type Activity struct {
	Sport *string `xml:"Sport,attr"`
	ID    *string `xml:"Id"`
	Notes *string
	Laps  []Lap `xml:"Lap"`
}
type Lap struct {
	Start                            *time.Time `xml:"StartTime,attr"`
	TotalTimeSeconds, DistanceMeters *decimal.Decimal
	Calories                         *int32
	Intensity, TriggerMethod         *string
	Tracks                           []Track `xml:"Track"`
}
type Track struct {
	Points []RoutePoint `xml:"Trackpoint"`
}
type RoutePoint struct {
	Time                           *time.Time
	Latitude                       *decimal.Decimal `xml:"Position>LatitudeDegrees"`
	Longitude                      *decimal.Decimal `xml:"Position>LongitudeDegrees"`
	AltitudeMeters, DistanceMeters *decimal.Decimal
	HeartRate                      *int32 `xml:"HeartRateBpm>Value"`
	Cadence                        *int32
	Speed                          *decimal.Decimal `xml:"Extensions>TPX>Speed"`
	Watts                          *decimal.Decimal `xml:"Extensions>TPX>Watts"`
	RunCadence                     *int32           `xml:"Extensions>TPX>RunCadence"`
}
