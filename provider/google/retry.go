package google

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/cenkalti/backoff/v5"
	"google.golang.org/api/googleapi"
)

type RequestError struct {
	Status    int
	Delay     time.Duration
	Temporary bool
}

func (e *RequestError) Error() string {
	if e.Status == 0 {
		return "Google Health transport failure"
	}
	return fmt.Sprintf("Google Health HTTP %d", e.Status)
}

type SchemaError struct{ Payload []byte }

func (*SchemaError) Error() string { return "Google Health schema mismatch" }

func apiError(ctx context.Context, err error) error {
	if err == nil {
		return nil
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if response, ok := errors.AsType[*googleapi.Error](err); ok {
		switch response.Code {
		case http.StatusTooManyRequests, http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
			return &RequestError{Status: response.Code, Delay: retryDelay(response.Header.Get("Retry-After")), Temporary: true}
		default:
			return &RequestError{Status: response.Code}
		}
	}
	var network net.Error
	return &RequestError{Temporary: errors.As(err, &network) || errors.Is(err, io.ErrUnexpectedEOF)}
}

func retryDelay(header string) time.Duration {
	if secs, err := strconv.ParseInt(header, 10, 32); err == nil && secs > 0 {
		return time.Duration(secs) * time.Second
	}
	if date, err := http.ParseTime(header); err == nil {
		return max(0, time.Until(date))
	}
	return 0
}

func retryRequest[T any](ctx context.Context, request func() (T, error)) (T, error) {
	policy := backoff.NewExponentialBackOff()
	policy.InitialInterval = time.Second
	policy.MaxInterval = 5 * time.Minute
	var failure *RequestError
	value, err := backoff.Retry(ctx, func() (T, error) {
		value, err := request()
		if err == nil {
			return value, nil
		}
		if !errors.As(err, &failure) || !failure.Temporary {
			return value, backoff.Permanent(err)
		}
		if failure.Delay > 0 {
			return value, backoff.RetryAfter(int(math.Ceil(failure.Delay.Seconds())))
		}
		return value, err
	}, backoff.WithBackOff(policy), backoff.WithMaxTries(6), backoff.WithMaxElapsedTime(6*time.Minute))
	var delay *backoff.RetryAfterError
	if errors.As(err, &delay) && failure != nil {
		return value, failure
	}
	return value, err
}
