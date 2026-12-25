package google

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"golang.org/x/time/rate"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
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
	end := start.AddDate(0, 0, 1)
	base := r.Base + "/" + e.Version + "/users/me/dataTypes/" + e.Type + "/dataPoints"
	if rep == "resource" {
		base = r.Base + "/v4/users/me/" + e.Type
	}
	q := url.Values{}
	method := "GET"
	body := map[string]any{}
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
	if rep == "reconciled" {
		base += ":reconcile"
	}
	if rep == "civil_rollup" || rep == "physical_rollup" {
		method = "POST"
		if rep == "civil_rollup" {
			base += ":dailyRollUp"
			civil := func(t time.Time) any {
				return map[string]any{"date": map[string]int{"year": t.Year(), "month": int(t.Month()), "day": t.Day()}, "time": struct{}{}}
			}
			body["range"] = map[string]any{"start": civil(start), "end": civil(end)}
			body["windowSizeDays"] = 1
		} else {
			base += ":rollUp"
			body["range"] = map[string]any{"startTime": start, "endTime": end}
			body["windowSize"] = "60s"
			if e.Type == "heart-rate" {
				body["windowSize"] = "1s"
			}
		}
	} else if suffix != "" && e.Type != "irregular-rhythm-notification" {
		q.Set("filter", fmt.Sprintf("%[1]s.%[2]s >= \"%[3]s\" AND %[1]s.%[2]s < \"%[4]s\"", field, suffix, start.Format(layout), end.Format(layout)))
	}
	seen := map[string]bool{}
	for page := 0; page < 100000; page++ {
		var input io.Reader
		if method == "POST" {
			b, _ := json.Marshal(body)
			input = strings.NewReader(string(b))
		}
		req, err := http.NewRequestWithContext(ctx, method, base+"?"+q.Encode(), input)
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", "application/json")
		if err = r.Limit.Wait(ctx); err != nil {
			return err
		}
		res, err := r.HTTP.Do(req)
		if err != nil {
			return errors.New("transport")
		}
		var p struct {
			DataPoints, RollupDataPoints, PairedDevices []json.RawMessage
			NextPageToken                               string
		}
		data, err := io.ReadAll(io.LimitReader(res.Body, 32<<20))
		res.Body.Close()
		if res.StatusCode != 200 {
			return fmt.Errorf("http_%d", res.StatusCode)
		}
		if rep == "resource" && e.Type != "pairedDevices" {
			if err != nil || len(data) >= 32<<20 || !json.Valid(data) {
				return errors.New("invalid resource")
			}
			return visit(data)
		}
		decoder := json.NewDecoder(strings.NewReader(string(data)))
		decoder.DisallowUnknownFields()
		if err != nil || len(data) >= 32<<20 || !json.Valid(data) || decoder.Decode(&p) != nil || (method == "GET" && p.RollupDataPoints != nil) || (method == "POST" && p.DataPoints != nil) || !strings.HasPrefix(strings.TrimSpace(string(data)), "{") {
			return errors.New("invalid page")
		}
		if rep == "resource" {
			if p.DataPoints != nil || p.RollupDataPoints != nil {
				return errors.New("unexpected page")
			}
			p.DataPoints = p.PairedDevices
		} else if p.PairedDevices != nil {
			return errors.New("unexpected devices")
		}
		for _, raw := range append(p.DataPoints, p.RollupDataPoints...) {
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
		if method == "POST" {
			body["pageToken"] = t
		} else {
			q.Set("pageToken", t)
		}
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
