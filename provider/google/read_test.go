package google

import (
	"context"
	"encoding/json"
	"golang.org/x/time/rate"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestEmptyIntermediatePage(t *testing.T) {
	var filter string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("pageToken") == "" {
			filter = q.Get("filter")
			w.Write([]byte(`{"nextPageToken":"a/b +"}`))
			return
		}
		if q.Get("pageToken") != "a/b +" || filter == "" || filter != q.Get("filter") {
			t.Error("changed page parameters")
		}
		w.Write([]byte(`{"dataPoints":[{"steps":{"count":"9007199254740993"}}]}`))
	}))
	defer srv.Close()
	n := 0
	err := (Reader{srv.Client(), srv.URL, rate.NewLimiter(rate.Inf, 1)}).Read(context.Background(), Entry{Type: "steps", Shape: "I", Version: "v4"}, "raw", time.Now(), func(raw json.RawMessage) error { n++; return nil })
	if err != nil || n != 1 {
		t.Fatalf("received %d: %v", n, err)
	}
}
func TestSchemaDrift(t *testing.T) {
	if _, err := Projection("weight_measurements", json.RawMessage(`{"weightGrams":0,"future":1}`)); err == nil {
		t.Fatal("unknown field accepted")
	}
	if _, err := Projection("weight_measurements", json.RawMessage(`{"weightGrams":0}`)); err != nil {
		t.Fatal(err)
	}
}
