package fetch_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"example.com/ctxhttp/internal/fetch"
)

// TestGetBodyPreCanceledContext verifies that GetBody honors an
// already-canceled context and returns without waiting on the server.
// Regression guard for the ctx-not-bound-to-request bug: before the
// fix the request was created via http.NewRequest (bound to
// context.Background), so a canceled ctx was ignored and GetBody
// blocked until the server replied.
func TestGetBodyPreCanceledContext(t *testing.T) {
	// Handler that hangs until release is closed. If GetBody honors the
	// canceled context, the request is never made (or is torn down
	// immediately) and this handler never blocks the test.
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-release
	}))
	t.Cleanup(func() {
		close(release)
		srv.CloseClientConnections()
		srv.Close()
	})

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	done := make(chan error, 1)
	go func() {
		_, err := fetch.GetBody(ctx, srv.Client(), srv.URL)
		done <- err
	}()

	select {
	case err := <-done:
		if err == nil {
			t.Fatal("want error for canceled context, got nil")
		}
	case <-time.After(time.Second):
		t.Fatal("GetBody did not return promptly for canceled context")
	}
}
