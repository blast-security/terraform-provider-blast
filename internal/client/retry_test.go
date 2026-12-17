package client

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func retryClient(t *testing.T, srv *httptest.Server, cfg Config) *Client {
	t.Helper()
	cfg.APIURL, cfg.TokenURL, cfg.ClientID, cfg.ClientSecret = srv.URL, srv.URL+"/token", "id", "secret"
	if cfg.RetryWaitMin == 0 {
		cfg.RetryWaitMin = time.Millisecond
	}
	c, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// failFirst answers status for the first n calls, then 200 with body.
func failFirst(n int32, status int, body string) (http.HandlerFunc, *int32) {
	var calls int32
	return func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&calls, 1) <= n {
			w.WriteHeader(status)
			_, _ = w.Write([]byte(`{"message":"Upstream service unavailable"}`))
			return
		}
		_, _ = w.Write([]byte(body))
	}, &calls
}

func TestGetRetries502And504(t *testing.T) {
	for _, status := range []int{502, 504, 503, 429} {
		h, calls := failFirst(2, status, `{"id":"exc-1","name":"n"}`)
		srv, _ := newTestServer(t, h)
		c := retryClient(t, srv, Config{})
		if _, err := c.GetExclusion(context.Background(), "", "exc-1"); err != nil {
			t.Fatalf("%d: %v", status, err)
		}
		if *calls != 3 {
			t.Fatalf("%d: %d calls, want 3", status, *calls)
		}
	}
}

func TestPostIsNotRetriedOn502(t *testing.T) {
	// A 502 after a POST may mean the object was created; retrying could create it twice.
	h, calls := failFirst(1, 502, `{"id":"exc-1"}`)
	srv, _ := newTestServer(t, h)
	c := retryClient(t, srv, Config{})
	err := c.Do(context.Background(), http.MethodPost, "/exclusions", RequestOptions{}, map[string]string{"name": "n"}, nil)
	if err == nil || *calls != 1 {
		t.Fatalf("err=%v calls=%d, want a 502 error after 1 call", err, *calls)
	}
}

func TestPostIsRetriedOn503WithSameBody(t *testing.T) {
	var bodies []string
	var mu sync.Mutex
	var calls int32
	srv, _ := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		b := make([]byte, 64)
		n, _ := r.Body.Read(b)
		mu.Lock()
		bodies = append(bodies, string(b[:n]))
		mu.Unlock()
		if atomic.AddInt32(&calls, 1) == 1 {
			w.WriteHeader(503)
			return
		}
		_, _ = w.Write([]byte(`{}`))
	})
	c := retryClient(t, srv, Config{})
	if err := c.Do(context.Background(), http.MethodPost, "/exclusions", RequestOptions{}, map[string]string{"name": "n"}, nil); err != nil {
		t.Fatal(err)
	}
	if len(bodies) != 2 || bodies[0] != bodies[1] || bodies[1] == "" {
		t.Fatalf("bodies = %q, want the same body twice", bodies)
	}
}

func TestRetriesGiveUpAndCanBeTurnedOff(t *testing.T) {
	h, calls := failFirst(100, 502, `{}`)
	srv, _ := newTestServer(t, h)
	c := retryClient(t, srv, Config{MaxRetries: 2})
	if _, err := c.GetExclusion(context.Background(), "", "x"); err == nil || *calls != 3 {
		t.Fatalf("err=%v calls=%d, want an error after 3 calls", err, *calls)
	}
	h2, calls2 := failFirst(100, 502, `{}`)
	srv2, _ := newTestServer(t, h2)
	off := retryClient(t, srv2, Config{MaxRetries: -1})
	if _, err := off.GetExclusion(context.Background(), "", "x"); err == nil || *calls2 != 1 {
		t.Fatalf("retries off: err=%v calls=%d, want 1 call", err, *calls2)
	}
}

func TestRetryAfterIsRespected(t *testing.T) {
	var calls int32
	srv, _ := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&calls, 1) == 1 {
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(429)
			return
		}
		_, _ = w.Write([]byte(`{"id":"x"}`))
	})
	c := retryClient(t, srv, Config{})
	start := time.Now()
	if _, err := c.GetExclusion(context.Background(), "", "x"); err != nil {
		t.Fatal(err)
	}
	if time.Since(start) < 900*time.Millisecond {
		t.Fatalf("retried after %s, want about 1s (Retry-After)", time.Since(start))
	}
}

func TestMaxParallelCapsConcurrentRequests(t *testing.T) {
	var inFlight, peak int32
	srv, _ := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt32(&inFlight, 1)
		for {
			p := atomic.LoadInt32(&peak)
			if n <= p || atomic.CompareAndSwapInt32(&peak, p, n) {
				break
			}
		}
		time.Sleep(20 * time.Millisecond)
		atomic.AddInt32(&inFlight, -1)
		_, _ = w.Write([]byte(`{"id":"x"}`))
	})
	c := retryClient(t, srv, Config{MaxParallel: 2})
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := c.GetExclusion(context.Background(), "", "x"); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if peak > 2 {
		t.Fatalf("peak concurrency %d, want at most 2", peak)
	}
}
