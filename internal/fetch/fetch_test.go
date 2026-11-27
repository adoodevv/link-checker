package fetch

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestHead_FallsBackToGetOnErrorStatus(t *testing.T) {
	// A server that rejects HEAD but serves GET fine.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	res, err := New(time.Second).Head(context.Background(), srv.URL)
	if err != nil {
		t.Fatalf("Head returned error: %v", err)
	}
	if res.StatusCode != http.StatusOK {
		t.Errorf("status = %d, want 200 from the GET fallback", res.StatusCode)
	}
}

func TestHead_SkipsGetWhenHeadSucceeds(t *testing.T) {
	var gets atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			gets.Add(1)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	if _, err := New(time.Second).Head(context.Background(), srv.URL); err != nil {
		t.Fatalf("Head returned error: %v", err)
	}
	if n := gets.Load(); n != 0 {
		t.Errorf("server received %d GETs, want 0", n)
	}
}

func TestHead_ReportsRealBrokenLink(t *testing.T) {
	// Both HEAD and GET say 404: the link really is broken.
	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close()

	res, err := New(time.Second).Head(context.Background(), srv.URL)
	if err != nil {
		t.Fatalf("Head returned error: %v", err)
	}
	if res.StatusCode != http.StatusNotFound {
		t.Errorf("status = %d, want 404", res.StatusCode)
	}
}
