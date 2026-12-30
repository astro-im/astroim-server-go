package astroim

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

const goldenSecret = "sk_test_golden_vector_secret_01"

func TestGoldenSignatureVectors(t *testing.T) {
	sig1, err := SignRequest(
		goldenSecret,
		"GET",
		"/v1/users",
		"keyword=alice%20wang&page=1&size=20",
		"1700000000",
		"nonce-golden-0001",
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	if sig1 != "70e1404c595297e89e779cfcbe0eed5522c1b158555d8f4f555bac2c0690467f" {
		t.Fatalf("vector 1 mismatch: %s", sig1)
	}

	body2 := []byte(`{"senderUserId":"bot_1","targetId":"U1000001","conversationType":"SINGLE","content":"你好，AstroIM!"}`)
	sig2, err := SignRequest(
		goldenSecret,
		"POST",
		"/v1/messages/send",
		"",
		"1700000100",
		"nonce-golden-0002",
		body2,
	)
	if err != nil {
		t.Fatal(err)
	}
	if sig2 != "b6da1a9c4d574e1d4686535a5d72114362b018c318090062af5c46a0b8f16a74" {
		t.Fatalf("vector 2 mismatch: %s", sig2)
	}

	sig3, err := SignRequest(
		goldenSecret,
		"DELETE",
		"/v1/bans/42",
		"reason=expired",
		"1700000200",
		"nonce-golden-0003",
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	if sig3 != "a410b730609fcac58e216df6a687a0c78a4204694d5aa46b6e7774ed23befd3e" {
		t.Fatalf("vector 3 mismatch: %s", sig3)
	}
}

func TestClientEndToEndRetryGuardsAndRedaction(t *testing.T) {
	appKey := "ak_go_test"
	secret := "sk_go_super_secret_987654"
	var seenNonces sync.Map
	var listHits atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/healthz" {
			_, _ = w.Write([]byte(`{"status":"UP","service":"im-open-api"}`))
			return
		}

		rawBody, _ := io.ReadAll(r.Body)
		gotKey := r.Header.Get(HeaderAppKey)
		ts := r.Header.Get(HeaderTimestamp)
		nonce := r.Header.Get(HeaderNonce)
		sig := r.Header.Get(HeaderSignature)

		if gotKey != appKey || ts == "" || nonce == "" || sig == "" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"code":40101,"errorCode":"AUTH_HEADER_MISSING","message":"missing header"}`))
			return
		}
		if _, loaded := seenNonces.LoadOrStore(nonce, true); loaded {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"code":40103,"errorCode":"NONCE_REPLAYED","message":"nonce replayed"}`))
			return
		}
		expected, _ := SignRequest(secret, r.Method, r.URL.EscapedPath(), r.URL.RawQuery, ts, nonce, rawBody)
		if expected != sig {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"code":40104,"errorCode":"SIGNATURE_MISMATCH","message":"bad sig"}`))
			return
		}

		if r.URL.Path == "/v1/users" && r.Method == http.MethodGet {
			if listHits.Add(1) == 1 {
				w.Header().Set("Retry-After", "0.05")
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = w.Write([]byte(`{"code":42901,"errorCode":"RATE_LIMITED","message":"slow down"}`))
				return
			}
			_, _ = w.Write([]byte(`{"code":0,"message":"ok","requestId":"req-go-1","data":{"items":[{"userId":"U1","accountId":"alice","nickname":"Alice","status":"NORMAL","onlineStatus":"ONLINE","friendCount":1,"groupCount":2}],"page":1,"size":20,"totalCount":1,"totalPages":1}}`))
			return
		}

		if r.URL.Path == "/v1/users/U1/token" {
			_, _ = w.Write([]byte(`{"code":0,"message":"ok","requestId":"req-go-2","data":{"userId":"U1","nickname":"Alice","accessToken":"at_go","refreshToken":"rt_go","accessExpiresAt":1800000000,"refreshExpiresAt":1800600000}}`))
			return
		}

		if r.URL.Path == "/v1/bans" && r.Method == http.MethodPost {
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"code":40302,"errorCode":"APP_FROZEN","message":"Application is frozen","requestId":"req-frozen"}`))
			return
		}

		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"code":40400,"errorCode":"NOT_FOUND","message":"not found"}`))
	}))
	defer srv.Close()

	client, err := NewClient(Config{
		BaseURL:         srv.URL + "/",
		AppKey:          appKey,
		ServerSecret:    secret,
		MaxRetriesOn429: 2,
	})
	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(fmt.Sprintf("%s %#v", client, client), secret) {
		t.Fatal("secret leaked in client string representation")
	}

	ctx := context.Background()
	health, err := client.Healthz(ctx)
	if err != nil || health["status"] != "UP" {
		t.Fatalf("unexpected healthz: %v, err=%v", health, err)
	}

	users, err := client.Users.List(ctx, ListUsersQuery{Keyword: "alice wang", Page: 1, Size: 20})
	if err != nil {
		t.Fatalf("users list failed: %v", err)
	}
	if users.TotalCount != 1 || users.Items[0].Nickname != "Alice" || listHits.Load() != 2 {
		t.Fatalf("unexpected users response or retry count: %+v, hits=%d", users, listHits.Load())
	}

	ttl := 3600
	tok, err := client.Users.IssueToken(ctx, "U1", &IssueTokenReq{DeviceID: "srv-go", TTLSeconds: &ttl})
	if err != nil || tok.AccessToken != "at_go" {
		t.Fatalf("issue token failed: %+v, err=%v", tok, err)
	}

	_, err = client.Bans.Create(ctx, CreateBanReq{UserID: "U2", DurationSeconds: 60, Reason: "spam"})
	var apiErr *ApiError
	if !errors.As(err, &apiErr) || apiErr.Code != 40302 || apiErr.ErrorCode != "APP_FROZEN" || apiErr.RequestID != "req-frozen" {
		t.Fatalf("expected APP_FROZEN ApiError, got: %v", err)
	}

	// E2EE pre-flight guards
	_, err = client.Groups.Get(ctx, "encg_private_01")
	if !errors.As(err, &apiErr) || apiErr.Code != 40003 || apiErr.ErrorCode != "E2EE_OPERATION_FORBIDDEN" {
		t.Fatalf("expected E2EE_OPERATION_FORBIDDEN on encg_, got: %v", err)
	}

	_, err = client.Messages.Recall(ctx, "e2ee-msg-99", RecallMessageReq{TargetID: "U2", ConversationType: "SINGLE"})
	if !errors.As(err, &apiErr) || apiErr.Code != 40003 {
		t.Fatalf("expected E2EE_OPERATION_FORBIDDEN on e2ee-, got: %v", err)
	}

	// Route smuggling guards
	for _, bad := range []string{"../admin", "u1+wild", "u1#hash", "u1?admin=1", "u1%2fadmin"} {
		if _, err := client.Users.Get(ctx, bad); err == nil {
			t.Fatalf("expected smuggling rejection for %q", bad)
		}
	}
}
