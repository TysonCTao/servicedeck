package app

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"sync"
	"time"
)

// outboundHTTPClient is the single client every internet request in this
// package goes through, so proxy handling, deadlines and retry behavior stay in
// one place.
//
// The proxy comes from proxyForRequest, which understands both the environment
// and the Windows system proxy. The handshake and header deadlines are
// generous because a local proxy on a slow machine adds latency, and the
// overall timeout is sized for the largest update download rather than for the
// small JSON release lookup: callers that must return quickly bound their own
// request with a context instead.
var (
	outboundClientOnce sync.Once
	outboundClient     *http.Client
)

func outboundHTTPClient() *http.Client {
	outboundClientOnce.Do(func() {
		outboundClient = &http.Client{
			Transport: &http.Transport{
				Proxy:                 proxyForRequest,
				TLSHandshakeTimeout:   30 * time.Second,
				ResponseHeaderTimeout: 30 * time.Second,
				DialContext:           (&net.Dialer{Timeout: 15 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
				ForceAttemptHTTP2:     true,
				IdleConnTimeout:       90 * time.Second,
			},
			Timeout: updateDownloadTimeout,
		}
	})
	return outboundClient
}

// isRetryableStatus reports whether an HTTP status is worth repeating the
// request for. Client errors (4xx) mean the request itself is wrong, so a retry
// only wastes the user's time; server errors (5xx) are usually transient.
func isRetryableStatus(status int) bool {
	return status >= http.StatusInternalServerError
}

// isTransientRequestError reports whether a failed round trip is a network
// problem that may go away on the next attempt: timeouts, refused or reset
// connections, DNS failures and TLS handshake timeouts all satisfy net.Error.
func isTransientRequestError(err error) bool {
	if err == nil {
		return false
	}
	var netErr net.Error
	if errors.As(err, &netErr) {
		return true
	}
	return errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, io.EOF)
}

// doWithRetry performs request up to attempts times, waiting delay, 2*delay,
// 4*delay, ... between attempts. Only transient network failures and 5xx
// responses are repeated. The last attempt always returns whatever it got, so
// callers keep their existing status handling. The retry loop stops early when
// ctx expires.
//
// request is cloned for every attempt because http.Client may modify the
// request it sends (and closes its body), so sending the same value twice is
// not safe.
func doWithRetry(ctx context.Context, client *http.Client, request *http.Request, attempts int, delay time.Duration) (*http.Response, error) {
	if attempts < 1 {
		attempts = 1
	}
	var lastErr error
	for attempt := 1; attempt <= attempts; attempt++ {
		response, err := client.Do(request.Clone(ctx))
		if err == nil {
			if attempt >= attempts || !isRetryableStatus(response.StatusCode) {
				return response, nil
			}
			// Drain a bounded amount so the connection can be reused, then let
			// the next attempt open a fresh response.
			_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 64<<10))
			_ = response.Body.Close()
			// The next attempt reports its own failure; this status is gone.
			lastErr = nil
		} else {
			if attempt >= attempts || !isTransientRequestError(err) {
				return nil, err
			}
			lastErr = err
		}

		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			if lastErr != nil {
				return nil, lastErr
			}
			return nil, ctx.Err()
		case <-timer.C:
		}
		delay *= 2
	}
	return nil, lastErr
}
