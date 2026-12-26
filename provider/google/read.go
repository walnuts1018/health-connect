package google

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"golang.org/x/time/rate"
)

type Entry struct{ Type, Field, Shape, Methods, Version, Table, Aggregate string }
type Reader struct {
	HTTP  *http.Client
	Base  string
	Limit *rate.Limiter
}
type Date struct{ Year, Month, Day int }
type Civil struct {
	Date Date
	Time struct{ Hours, Minutes, Seconds, Nanos int }
}

func (c Civil) Value() *time.Time {
	d := c.Date
	t := c.Time
	if d.Year == 0 {
		return nil
	}
	v := time.Date(d.Year, time.Month(d.Month), d.Day, t.Hours, t.Minutes, t.Seconds, t.Nanos, time.UTC)
	if v.Day() != d.Day || int(v.Month()) != d.Month {
		return nil
	}
	return &v
}

type Times struct {
	StartUtcOffset, EndUtcOffset, UtcOffset *string
	StartTime, EndTime, PhysicalTime        *time.Time
	CivilStartTime, CivilEndTime, CivilTime Civil
}
type Point struct {
	Name, DataPointName string
	DataSource          json.RawMessage
	Times
	SampleTime, Interval Times
	Date                 Date
}

func (r Reader) Read(ctx context.Context, e Entry, rep string, start time.Time, visit func(json.RawMessage) error) error {
	return r.ReadRange(ctx, e, rep, start, start.AddDate(0, 0, 1), visit)
}

func (r Reader) ReadRange(ctx context.Context, e Entry, rep string, start, end time.Time, visit func(json.RawMessage) error) error {
	field := strings.ReplaceAll(e.Type, "-", "_")
	suffix := map[string]string{"S": "sample_time.physical_time", "I": "interval.start_time", "D": "date", "E": "interval.civil_start_time"}[e.Shape]
	layout := time.RFC3339
	if e.Shape == "D" {
		layout = time.DateOnly
	}
	if e.Shape == "E" {
		layout = "2006-01-02T15:04:05"
	}
	if e.Type == "sleep" {
		suffix = "interval.end_time"
		layout = time.RFC3339
	}
	if e.Type == "electrocardiogram" {
		suffix = "interval.start_time"
		layout = time.RFC3339
	}
	filter := ""
	aggregate := rep == "civil_rollup" || rep == "physical_rollup"
	if !aggregate && suffix != "" && e.Type != "irregular-rhythm-notification" {
		path := field + "." + suffix
		filter = fmt.Sprintf("%s >= %q", path, start.Format(layout))
		if e.Type != "electrocardiogram" {
			filter += fmt.Sprintf(" AND %s < %q", path, end.Format(layout))
		}
	}
	seen := map[string]bool{}
	token := ""
	for range 100000 {
		data, err := retryRequest(ctx, func() ([]byte, error) { return r.readPage(ctx, e, rep, filter, token, start, end) })
		if err != nil {
			return err
		}
		var p struct {
			DataPoints, RollupDataPoints, PairedDevices []json.RawMessage
			NextPageToken                               string
		}
		if rep == "resource" && e.Type != "pairedDevices" {
			if len(data) >= 32<<20 || !json.Valid(data) {
				return &SchemaError{Payload: data}
			}
			return visit(data)
		}
		decoder := json.NewDecoder(strings.NewReader(string(data)))
		decoder.DisallowUnknownFields()
		if len(data) >= 32<<20 || !json.Valid(data) || decoder.Decode(&p) != nil || (!aggregate && p.RollupDataPoints != nil) || (aggregate && p.DataPoints != nil) || !strings.HasPrefix(strings.TrimSpace(string(data)), "{") {
			return &SchemaError{Payload: data}
		}
		if rep == "resource" {
			if p.DataPoints != nil || p.RollupDataPoints != nil {
				return &SchemaError{Payload: data}
			}
			p.DataPoints = p.PairedDevices
		} else if p.PairedDevices != nil {
			return &SchemaError{Payload: data}
		}
		for _, raw := range append(p.DataPoints, p.RollupDataPoints...) {
			if e.Type == "electrocardiogram" {
				var ecg struct{ Electrocardiogram struct{ Interval Times } }
				if json.Unmarshal(raw, &ecg) != nil || ecg.Electrocardiogram.Interval.StartTime == nil {
					return &SchemaError{Payload: raw}
				}
				observed := *ecg.Electrocardiogram.Interval.StartTime
				if observed.Before(start) || !observed.Before(end) {
					continue
				}
			}
			if err = visit(raw); err != nil {
				return err
			}
		}
		t := p.NextPageToken
		if t == "" {
			return nil
		}
		if seen[t] {
			return errors.New("token cycle")
		}
		seen[t] = true
		token = t
	}
	return errors.New("page limit")
}

var Resources = []Entry{
	{Type: "profile", Table: "google_profile", Shape: "C", Version: "v4"},
	{Type: "identity", Table: "google_identity", Shape: "C", Version: "v4"},
	{Type: "settings", Table: "google_settings", Shape: "C", Version: "v4"},
	{Type: "irnProfile", Table: "google_irn_profile", Shape: "C", Version: "v4"},
	{Type: "pairedDevices", Table: "google_paired_device", Shape: "C", Version: "v4"},
}
