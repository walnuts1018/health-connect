package google

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"google.golang.org/api/googleapi"
	stable "google.golang.org/api/health/v4"
	beta "google.golang.org/api/health/v4beta"
	"google.golang.org/api/option"
)

type pageTransport struct {
	base http.RoundTripper
	data []byte
}

func (t *pageTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	response, err := t.base.RoundTrip(req)
	if err != nil {
		return nil, err
	}
	if response.StatusCode != http.StatusOK {
		return response, nil
	}
	defer response.Body.Close()
	const maxPageSize = 32 << 20
	t.data, err = io.ReadAll(io.LimitReader(response.Body, maxPageSize+1))
	if err != nil || len(t.data) > maxPageSize {
		return nil, errors.New("invalid page size")
	}
	response.Body = io.NopCloser(bytes.NewReader(t.data))
	return response, nil
}

func (r Reader) client(transport http.RoundTripper) []option.ClientOption {
	client := *r.HTTP
	if transport != nil {
		client.Transport = transport
	}
	return []option.ClientOption{option.WithHTTPClient(&client), option.WithEndpoint(r.Base + "/")}
}

func (r Reader) readPage(ctx context.Context, e Entry, rep, filter, token string, start, end time.Time) ([]byte, error) {
	if err := r.Limit.Wait(ctx); err != nil {
		return nil, err
	}
	transport := r.HTTP.Transport
	if transport == nil {
		transport = http.DefaultTransport
	}
	capture := &pageTransport{base: transport}
	opts := r.client(capture)
	parent := "users/me/dataTypes/" + e.Type
	var err error
	if e.Version == "v4beta" {
		if rep != "raw" {
			return nil, errors.New("unsupported beta method")
		}
		svc, err := beta.NewService(ctx, opts...)
		if err != nil {
			return nil, err
		}
		_, err = svc.Users.DataTypes.DataPoints.List(parent).Filter(filter).PageToken(token).Context(ctx).Do()
		return capture.data, apiError(ctx, err)
	}
	svc, err := stable.NewService(ctx, opts...)
	if err != nil {
		return nil, err
	}
	points := svc.Users.DataTypes.DataPoints
	switch rep {
	case "raw":
		_, err = points.List(parent).Filter(filter).PageToken(token).Context(ctx).Do()
	case "reconciled":
		_, err = points.Reconcile(parent).Filter(filter).PageToken(token).Context(ctx).Do()
	case "civil_rollup":
		civil := func(t time.Time) *stable.CivilDateTime {
			return &stable.CivilDateTime{Date: &stable.Date{Year: int64(t.Year()), Month: int64(t.Month()), Day: int64(t.Day())}}
		}
		_, err = points.DailyRollUp(parent, &stable.DailyRollUpDataPointsRequest{Range: &stable.CivilTimeInterval{Start: civil(start), End: civil(end)}, WindowSizeDays: 1, PageToken: token}).Context(ctx).Do()
	case "physical_rollup":
		window := "60s"
		if e.Type == "heart-rate" {
			window = "1s"
		}
		_, err = points.RollUp(parent, &stable.RollUpDataPointsRequest{Range: &stable.Interval{StartTime: start.Format(time.RFC3339), EndTime: end.Format(time.RFC3339)}, WindowSize: window, PageToken: token}).Context(ctx).Do()
	case "resource":
		switch e.Type {
		case "profile":
			_, err = svc.Users.GetProfile("users/me/profile").Context(ctx).Do()
		case "settings":
			_, err = svc.Users.GetSettings("users/me/settings").Context(ctx).Do()
		case "identity":
			_, err = svc.Users.GetIdentity("users/me/identity").Context(ctx).Do()
		case "irnProfile":
			_, err = svc.Users.GetIrnProfile("users/me/irnProfile").Context(ctx).Do()
		case "pairedDevices":
			_, err = svc.Users.PairedDevices.List("users/me").PageToken(token).Context(ctx).Do()
		default:
			return nil, errors.New("unknown resource")
		}
	default:
		return nil, errors.New("unknown representation")
	}
	return capture.data, apiError(ctx, err)
}

func apiError(ctx context.Context, err error) error {
	if err == nil {
		return nil
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	var api *googleapi.Error
	if errors.As(err, &api) {
		return fmt.Errorf("http_%d", api.Code)
	}
	return errors.New("google health request failed")
}
