package websrv

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/coder/websocket"
)

// initOutcome is how the middleware ended a connection at its init: the close code and reason, and
// the messageIds of the id "-1" message sent before closing, if any.
type initOutcome struct {
	code       websocket.StatusCode
	reason     string
	messageIds []string
}

// connectionInitOutcome connects to ConnectionHandler, sends a connection_init and reads until the
// middleware closes the connection.
func connectionInitOutcome(t *testing.T) initOutcome {
	t.Helper()
	handled := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer close(handled)
		ConnectionHandler(w, r)
	}))
	defer server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	conn, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(server.URL, "http"),
		&websocket.DialOptions{Subprotocols: []string{"graphql-transport-ws"}})
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.CloseNow()
	init, _ := json.Marshal(map[string]interface{}{"type": "connection_init", "payload": map[string]interface{}{"headers": map[string]string{
		"X-Session-Token": "unavailable-token", "X-ClientSessionUUID": "unavailable-uuid", "X-ClientType": "HTML5", "X-ClientIsMobile": "false",
	}}})
	if err := conn.Write(ctx, websocket.MessageText, init); err != nil {
		t.Fatalf("write connection_init: %v", err)
	}

	var outcome initOutcome
	for {
		_, message, err := conn.Read(ctx)
		if err != nil {
			outcome.code = websocket.CloseStatus(err)
			var closeErr websocket.CloseError
			if errors.As(err, &closeErr) {
				outcome.reason = closeErr.Reason
			}
			break
		}
		var terminate struct {
			ID      string `json:"id"`
			Payload []struct {
				MessageId string `json:"messageId"`
			} `json:"payload"`
		}
		if json.Unmarshal(message, &terminate) == nil && terminate.ID == "-1" {
			for _, item := range terminate.Payload {
				outcome.messageIds = append(outcome.messageIds, item.MessageId)
			}
		}
	}

	select {
	case <-handled:
	case <-time.After(5 * time.Second):
		t.Fatal("the handler went on after closing the connection at its init")
	}
	return outcome
}

// requireNothingOn makes sure nothing listens on address, so the middleware's calls to it fail.
// Outside CI, an address in use (a BigBlueButton running on the machine) skips the test.
func requireNothingOn(t *testing.T, address string) {
	t.Helper()
	listener, err := net.Listen("tcp", address)
	if err != nil {
		if errors.Is(err, syscall.EADDRINUSE) && os.Getenv("CI") == "" {
			t.Skipf("listen on %s: %v (another service, such as BigBlueButton, uses the port)", address, err)
		}
		t.Fatalf("listen on %s: %v", address, err)
	}
	listener.Close()
}

func authorizingBBBWeb(t *testing.T) {
	serveOn(t, "127.0.0.1:8090", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"response":"authorized","X-MeetingId":"m1","X-UserId":"u1"}`))
	}))
}

func expectRetryable(t *testing.T, outcome initOutcome, messageId string) {
	t.Helper()
	if outcome.code != websocket.StatusTryAgainLater {
		t.Errorf("close code %d, want %d (Try Again Later)", outcome.code, websocket.StatusTryAgainLater)
	}
	if outcome.reason != messageId {
		t.Errorf("close reason %q, want %q", outcome.reason, messageId)
	}
	if len(outcome.messageIds) != 0 {
		t.Errorf("an id \"-1\" message was sent (%v); clients take it as the end of the session", outcome.messageIds)
	}
}

// While akka-apps cannot be reached (it restarts, for instance), the refusal is transient.
func TestUnreachableAkkaAppsIsRetryable(t *testing.T) {
	authorizingBBBWeb(t)
	requireNothingOn(t, "127.0.0.1:8901")
	expectRetryable(t, connectionInitOutcome(t), "internal_error")
}

// An answer from akka-apps that cannot be read (an error page from a proxy, for instance) is as
// transient as no answer.
func TestUnreadableAkkaAppsAnswerIsRetryable(t *testing.T) {
	authorizingBBBWeb(t)
	serveOn(t, "127.0.0.1:8901", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "<html>502 Bad Gateway</html>", http.StatusBadGateway)
	}))
	expectRetryable(t, connectionInitOutcome(t), "internal_error")
}

// While bbb-web cannot be reached, the refusal is transient too.
func TestUnreachableBBBWebIsRetryable(t *testing.T) {
	requireNothingOn(t, "127.0.0.1:8090")
	expectRetryable(t, connectionInitOutcome(t), "check_authorization_error")
}

// bbb-web refusing the session token is final, as before: the id "-1" message, then 4403.
func TestRefusalByBBBWebIsFinal(t *testing.T) {
	serveOn(t, "127.0.0.1:8090", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"response":"unauthorized"}`))
	}))
	outcome := connectionInitOutcome(t)
	if outcome.code != 4403 {
		t.Errorf("close code %d, want 4403", outcome.code)
	}
	if !slices.Contains(outcome.messageIds, "check_authorization_error") {
		t.Errorf("id \"-1\" messageIds %v, want check_authorization_error", outcome.messageIds)
	}
}

// akka-apps refusing the session is final, as before: the id "-1" message with its messageId, then
// 4403.
func TestRefusalByAkkaAppsIsFinal(t *testing.T) {
	authorizingBBBWeb(t)
	serveOn(t, "127.0.0.1:8901", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"response":"unauthorized","message":"user not found","message_id":"user_not_found"}`))
	}))
	outcome := connectionInitOutcome(t)
	if outcome.code != 4403 {
		t.Errorf("close code %d, want 4403", outcome.code)
	}
	if !slices.Contains(outcome.messageIds, "user_not_found") {
		t.Errorf("id \"-1\" messageIds %v, want user_not_found", outcome.messageIds)
	}
}
