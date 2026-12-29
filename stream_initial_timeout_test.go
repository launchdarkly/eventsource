package eventsource

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/launchdarkly/go-test-helpers/v3/httphelpers"
)

// Exercise each phase without making the test depend on a TCP handshake
// completing before the startup timer fires.
type initialResponseTransport func(*http.Request) (*http.Response, error)

func (fn initialResponseTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return fn(req)
}

type stalledBody struct {
	ctx    context.Context
	closed bool
}

func (b *stalledBody) Read([]byte) (int, error) {
	<-b.ctx.Done()
	return 0, b.ctx.Err()
}

func (b *stalledBody) Close() error {
	b.closed = true
	return nil
}

func TestInitialTimeoutInterruptsRequest(t *testing.T) {
	for _, tc := range []struct {
		name          string
		retry         bool
		status        int
		callerCancels bool
	}{
		{name: "no headers"},
		{name: "retry without headers", retry: true},
		{name: "unfinished error body", status: http.StatusServiceUnavailable},
		{name: "late success", status: http.StatusOK},
		{name: "late success after caller cancellation", status: http.StatusOK, callerCancels: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			// Bound regressions separately. A guard firing must fail the test.
			guard := time.AfterFunc(5*time.Second, cancel)
			defer guard.Stop()
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://example.invalid", nil)
			require.NoError(t, err)
			var body *stalledBody
			attempts, callbacks := 0, 0
			client := &http.Client{Transport: initialResponseTransport(func(r *http.Request) (*http.Response, error) {
				attempts++
				if tc.retry && attempts == 1 {
					return &http.Response{StatusCode: http.StatusServiceUnavailable, Body: http.NoBody}, nil
				}
				if tc.callerCancels {
					cancel()
				}
				if tc.status == 0 {
					<-r.Context().Done()
					return nil, r.Context().Err()
				}
				if tc.status == http.StatusOK {
					// A transport may deliver a response as cancellation wins.
					<-r.Context().Done()
				}
				body = &stalledBody{ctx: r.Context()}
				return &http.Response{StatusCode: tc.status, Body: body}, nil
			})}
			stream, err := SubscribeWithRequestAndOptions(req,
				StreamOptionHTTPClient(client),
				StreamOptionCanRetryFirstConnection(150*time.Millisecond),
				StreamOptionInitialRetry(time.Millisecond),
				StreamOptionErrorHandler(func(error) StreamErrorHandlerResult {
					callbacks++
					return StreamErrorHandlerResult{}
				}))
			if stream != nil {
				stream.Close()
				t.Fatal("unexpected subscription")
			}
			if tc.callerCancels {
				require.True(t, errors.Is(err, context.Canceled), "got %v", err)
			} else {
				require.True(t, errors.Is(err, context.DeadlineExceeded), "got %v", err)
				require.NoError(t, ctx.Err())
			}
			want := 1
			if tc.retry {
				want = 2
			}
			require.Equal(t, want, attempts)
			require.Equal(t, want-1, callbacks)
			if tc.status != 0 {
				require.NotNil(t, body)
				require.True(t, body.closed, "response body was not closed")
			}
		})
	}
}

func TestInitialTimeoutLeavesEventBodyOpen(t *testing.T) {
	// Keep the body waiting for its first event after the startup budget.
	// This also verifies that Close releases the body whichever channel wins.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://example.invalid", nil)
	require.NoError(t, err)
	var body *stalledBody
	client := &http.Client{Transport: initialResponseTransport(func(r *http.Request) (*http.Response, error) {
		body = &stalledBody{ctx: r.Context()}
		return &http.Response{StatusCode: http.StatusOK, Body: body}, nil
	})}
	const timeout = 150 * time.Millisecond
	stream, err := SubscribeWithRequestAndOptions(req, StreamOptionHTTPClient(client),
		StreamOptionCanRetryFirstConnection(timeout))
	require.NoError(t, err)
	defer stream.Close()
	select {
	case <-body.ctx.Done():
		t.Fatal("startup timeout interrupted the established stream")
	case <-time.After(2 * timeout):
	}

	stream.Close()
	select {
	case _, ok := <-stream.Events:
		require.False(t, ok)
		require.True(t, body.closed)
		require.NoError(t, ctx.Err())
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for Close")
	}
}

func TestStreamCloseInterruptsPendingReconnect(t *testing.T) {
	// After handoff, Close owns cancellation even when a reconnect has
	// not returned a response body that the read loop can close.
	pending := make(chan struct{})
	handler, events := httphelpers.SSEHandler(nil)
	defer events.Close()
	server := httptest.NewServer(httphelpers.SequentialHandler(handler,
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			close(pending)
			<-r.Context().Done()
		})))
	defer server.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL, nil)
	require.NoError(t, err)
	stream, err := SubscribeWithRequestAndOptions(req, StreamOptionHTTPClient(newIsolatedClient(t)),
		StreamOptionInitialRetry(time.Millisecond))
	require.NoError(t, err)
	defer stream.Close()
	stream.Restart()
	select {
	case <-pending:
	case <-time.After(2 * time.Second):
		t.Fatal("expected a reconnect")
	}
	stream.Close()
	select {
	case _, ok := <-stream.Events:
		if ok || ctx.Err() != nil {
			t.Fatal("expected only the stream to close")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Close left a pending reconnect open")
	}
}
