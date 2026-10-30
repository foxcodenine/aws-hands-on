//go:build unit

package settings

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestCurrentReusesAndRefreshesSettings(t *testing.T) {
	cases := []struct {
		name      string
		elapsed   time.Duration
		want      Settings
		wantCalls int
	}{
		{
			name:      "within five minutes",
			elapsed:   5*time.Minute - time.Second,
			want:      Settings{CacheEnabled: false, ProductTTL: 10 * time.Minute},
			wantCalls: 1,
		},
		{
			name:      "exactly five minutes",
			elapsed:   5 * time.Minute,
			want:      Settings{CacheEnabled: true, ProductTTL: 2 * time.Minute},
			wantCalls: 2,
		},
		{
			name:      "after six minutes",
			elapsed:   6 * time.Minute,
			want:      Settings{CacheEnabled: true, ProductTTL: 2 * time.Minute},
			wantCalls: 2,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange
			reply := &parameterReply{
				StatusCode: http.StatusOK,
				Body: `{"Parameters":[
					{"Name":"/test/cache/enabled","Value":"false"},
					{"Name":"/test/cache/product-ttl-seconds","Value":"600"}
				]}`,
			}
			client := newTestClient(reply)
			refresher := NewRefresher(client, "/test")
			now := time.Now()

			if reply.Calls != 0 {
				t.Fatal("creating the refresher should not read Parameter Store")
			}

			// Act: load once, then change the reply before the next request.
			first := refresher.Current(context.Background(), now)
			reply.Body = `{"Parameters":[
				{"Name":"/test/cache/enabled","Value":"true"},
				{"Name":"/test/cache/product-ttl-seconds","Value":"120"}
			]}`
			got := refresher.Current(context.Background(), now.Add(tc.elapsed))

			// Assert
			wantFirst := Settings{CacheEnabled: false, ProductTTL: 10 * time.Minute}

			if first != wantFirst {
				t.Errorf("first read = %+v, want %+v", first, wantFirst)
			}

			if got != tc.want {
				t.Errorf("next read = %+v, want %+v", got, tc.want)
			}

			if reply.Calls != tc.wantCalls {
				t.Errorf("AWS calls = %d, want %d", reply.Calls, tc.wantCalls)
			}
		})
	}
}

// ---------------------------------------------------------------------

func TestCurrentKeepsValuesAfterFailedRefresh(t *testing.T) {
	// Arrange: capture the warning as JSON, as logging.Setup does in Lambda.
	var logs bytes.Buffer
	previousLogger := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, nil)))
	defer slog.SetDefault(previousLogger)

	reply := &parameterReply{
		StatusCode: http.StatusOK,
		Body: `{"Parameters":[
			{"Name":"/test/cache/enabled","Value":"false"},
			{"Name":"/test/cache/product-ttl-seconds","Value":"600"}
		]}`,
	}
	client := newTestClient(reply)
	refresher := NewRefresher(client, "/test")
	now := time.Now()
	refresher.Current(context.Background(), now)

	// Act: fail the refresh, then make AWS available before another five minutes.
	reply.StatusCode = http.StatusForbidden
	reply.Body = `{"__type":"AccessDeniedException","message":"access denied"}`
	failedAt := now.Add(6 * time.Minute)
	afterFailure := refresher.Current(context.Background(), failedAt)

	reply.StatusCode = http.StatusOK
	reply.Body = `{"Parameters":[{"Name":"/test/cache/product-ttl-seconds","Value":"120"}]}`
	beforeRetry := refresher.Current(context.Background(), failedAt.Add(5*time.Minute-time.Second))

	// Assert: the failed read kept both values and did not retry early.
	wantPrevious := Settings{CacheEnabled: false, ProductTTL: 10 * time.Minute}

	if afterFailure != wantPrevious || beforeRetry != wantPrevious {
		t.Errorf("after failure = %+v, before retry = %+v, want %+v", afterFailure, beforeRetry, wantPrevious)
	}

	if reply.Calls != 2 {
		t.Fatalf("AWS calls before retry = %d, want 2", reply.Calls)
	}

	var warning struct {
		Level string
		Msg   string
		Path  string
		Err   string
	}

	err := json.Unmarshal(logs.Bytes(), &warning)

	if err != nil {
		t.Fatalf("decode warning: %v", err)
	}

	if warning.Level != "WARN" || warning.Msg != "settings refresh failed" || warning.Path != "/test" {
		t.Errorf("unexpected warning: %+v", warning)
	}

	if !strings.Contains(warning.Err, "AccessDeniedException") {
		t.Errorf("warning should include the AWS error, got %q", warning.Err)
	}

	// Act: retry when five minutes have passed since the failed attempt.
	afterRetry := refresher.Current(context.Background(), failedAt.Add(5*time.Minute))

	// Assert
	wantUpdated := Settings{CacheEnabled: true, ProductTTL: 2 * time.Minute}

	if afterRetry != wantUpdated {
		t.Errorf("after retry = %+v, want %+v", afterRetry, wantUpdated)
	}

	if reply.Calls != 3 {
		t.Errorf("AWS calls after retry = %d, want 3", reply.Calls)
	}
}

// ---------------------------------------------------------------------

func TestCurrentUsesDefaultsAfterFirstFailure(t *testing.T) {
	// Arrange
	reply := &parameterReply{
		StatusCode: http.StatusForbidden,
		Body:       `{"__type":"AccessDeniedException","message":"access denied"}`,
	}
	client := newTestClient(reply)
	refresher := NewRefresher(client, "/test")
	now := time.Now()

	// Act
	first := refresher.Current(context.Background(), now)
	reused := refresher.Current(context.Background(), now.Add(time.Minute))

	// Assert
	want := Settings{CacheEnabled: true, ProductTTL: time.Hour}

	if first != want || reused != want {
		t.Errorf("first read = %+v, reused = %+v, want defaults %+v", first, reused, want)
	}

	if reply.Calls != 1 {
		t.Errorf("AWS calls = %d, want 1", reply.Calls)
	}
}

// ---------------------------------------------------------------------

func TestCurrentLimitsLoadToOneSecond(t *testing.T) {
	// Arrange: the HTTP reply waits for cancellation. The parent allows longer.
	reply := &parameterReply{WaitForCancel: true}
	client := newTestClient(reply)
	refresher := NewRefresher(client, "/test")
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	now := time.Now()

	// Act
	got := refresher.Current(ctx, now)
	reused := refresher.Current(context.Background(), now.Add(time.Minute))

	// Assert
	want := Settings{CacheEnabled: true, ProductTTL: time.Hour}

	if got != want || reused != want {
		t.Errorf("timed out read = %+v, reused = %+v, want defaults %+v", got, reused, want)
	}

	if reply.Calls != 1 {
		t.Errorf("AWS calls = %d, want 1", reply.Calls)
	}

	// Allow scheduling overhead when checking the one-second deadline.
	if reply.Deadline.IsZero() || reply.Deadline.After(now.Add(1500*time.Millisecond)) {
		t.Errorf("load deadline = %v, want about one second after %v", reply.Deadline, now)
	}
}

// ---------------------------------------------------------------------

func TestCurrentKeepsEarlierParentDeadline(t *testing.T) {
	// Arrange
	reply := &parameterReply{Body: `{"Parameters":[]}`, StatusCode: http.StatusOK}
	client := newTestClient(reply)
	refresher := NewRefresher(client, "/test")
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	wantDeadline, _ := ctx.Deadline()

	// Act
	refresher.Current(ctx, time.Now())

	// Assert
	if !reply.Deadline.Equal(wantDeadline) {
		t.Errorf("load deadline = %v, want parent's earlier deadline %v", reply.Deadline, wantDeadline)
	}
}
