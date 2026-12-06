package main

import (
	"context"
	"errors"
	"net"
	"net/http"
	"syscall"
	"testing"
	"time"
)

const maxServeReturn = 2 * time.Second

func TestServe(t *testing.T) {
	testCases := []struct {
		name      string
		addr      func(t *testing.T) string
		cancelCtx bool
		wantErr   error
	}{
		{
			name:      "should return nil promptly when context is cancelled",
			addr:      func(t *testing.T) string { return "127.0.0.1:0" },
			cancelCtx: true,
			wantErr:   nil,
		},
		{
			name: "should return error promptly when address is already in use",
			addr: func(t *testing.T) string {
				l, err := net.Listen("tcp", "127.0.0.1:0")
				if err != nil {
					t.Fatalf("failed to reserve port: %v", err)
				}
				t.Cleanup(func() { _ = l.Close() })
				return l.Addr().String()
			},
			cancelCtx: false,
			wantErr:   syscall.EADDRINUSE,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx, cancel := context.WithCancel(context.Background())
			t.Cleanup(cancel)

			srv := &http.Server{
				Addr:              tc.addr(t),
				Handler:           http.NotFoundHandler(),
				ReadHeaderTimeout: time.Second,
			}

			done := make(chan error, 1)
			go func() { done <- serve(ctx, srv, 5*time.Second) }()

			if tc.cancelCtx {
				cancel()
			}

			select {
			case err := <-done:
				if tc.wantErr == nil && err != nil {
					t.Fatalf("expected nil error, got %v", err)
				}
				if tc.wantErr != nil && !errors.Is(err, tc.wantErr) {
					t.Fatalf("expected error %v, got %v", tc.wantErr, err)
				}
			case <-time.After(maxServeReturn):
				t.Fatalf("serve did not return within %s", maxServeReturn)
			}
		})
	}
}
