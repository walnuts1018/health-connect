package google

import (
	"context"
	"encoding/xml"
	"errors"
	"io"
	"net/http"
	"regexp"

	"github.com/walnuts1018/health-connect/domain"
	stable "google.golang.org/api/health/v4"
)

var exercisePath = regexp.MustCompile(`^users/[a-zA-Z0-9_-]+/dataTypes/exercise/dataPoints/[a-zA-Z0-9_-]+$`)

func (r Reader) Export(ctx context.Context, name string, partial bool) ([]byte, string, error) {
	if !exercisePath.MatchString(name) {
		return nil, "", errors.New("invalid workout path")
	}

	svc, err := stable.NewService(ctx, r.client(nil)...)
	if err != nil {
		return nil, "", err
	}
	res, err := retryRequest(ctx, func() (*http.Response, error) {
		if err := r.Limit.Wait(ctx); err != nil {
			return nil, err
		}
		response, err := svc.Users.DataTypes.DataPoints.ExportExerciseTcx(name).PartialData(partial).Context(ctx).Download()
		return response, apiError(ctx, err)
	})
	if err != nil {
		return nil, "", err
	}
	defer res.Body.Close()
	const maxSize = 16 << 20
	b, err := io.ReadAll(io.LimitReader(res.Body, maxSize+1))
	if err != nil || len(b) > maxSize {
		return nil, "", errors.New("invalid export size")
	}
	return b, res.Header.Get("Content-Type"), nil
}
func DecodeTCX(b []byte) ([]domain.Activity, error) {
	var doc struct {
		XMLName    xml.Name          `xml:"TrainingCenterDatabase"`
		Activities []domain.Activity `xml:"Activities>Activity"`
	}
	if xml.Unmarshal(b, &doc) != nil || len(doc.Activities) == 0 {
		return nil, errors.New("invalid TCX")
	}
	return doc.Activities, nil
}
