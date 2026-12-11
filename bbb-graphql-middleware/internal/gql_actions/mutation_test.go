package gql_actions

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"bbb-graphql-middleware/internal/common"

	"golang.org/x/time/rate"
)

func resolve(t *testing.T, query, operationName string, variables map[string]interface{}) (mutationRequest, error) {
	t.Helper()
	return resolveMutation(common.DecideOperation(query, operationName), operationName, variables)
}

func asJSON(v interface{}) string {
	b, _ := json.Marshal(v)
	return string(b)
}

// The same mutation, however a GraphQL client writes it, asks for the same action with the same
// inputs.
func TestTheSameMutationWrittenEveryWayGivesTheSameRequest(t *testing.T) {
	vars := map[string]interface{}{"userId": "u1", "muted": true}
	cases := []struct{ name, query, operationName string }{
		{"variables", `mutation M($userId: String!, $muted: Boolean!) { userSetMuted(userId: $userId, muted: $muted) }`, ""},
		{"literals", `mutation { userSetMuted(userId: "u1", muted: true) }`, ""},
		{"one line, commas", `mutation M($userId:String!,$muted:Boolean!){userSetMuted(userId:$userId,muted:$muted)}`, ""},
		{"chosen by operationName", `query Q { user { userId } } mutation A { other(x: 1) } mutation B($userId: String!) { userSetMuted(userId: $userId, muted: true) }`, "B"},
		{"through a fragment", `mutation { ...F } fragment F on mutation_root { userSetMuted(userId: "u1", muted: $muted) }`, ""},
		{"inline fragment", `mutation { ... on mutation_root { userSetMuted(userId: "u1", muted: true) } }`, ""},
		{"default value", `mutation M($userId: String = "u1", $on: Boolean = true) { userSetMuted(userId: $userId, muted: $on) }`, ""},
		{"argument in parentheses of a string", `mutation { userSetMuted(muted: true, userId: "u1") }`, ""},
	}
	for _, c := range cases {
		used := vars
		if c.name == "default value" {
			used = nil
		}
		request, err := resolve(t, c.query, c.operationName, used)
		if err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		if request.Action != "userSetMuted" || asJSON(request.Inputs) != `{"muted":true,"userId":"u1"}` {
			t.Errorf("%s: %s %s, want userSetMuted {\"muted\":true,\"userId\":\"u1\"}", c.name, request.Action, asJSON(request.Inputs))
		}
	}
}

// Literals keep their GraphQL types, nested values included; the regular expressions passed them
// on as raw text, and broke on objects and parentheses.
func TestLiteralsKeepTheirTypes(t *testing.T) {
	request, err := resolve(t, `mutation { act(i: 3, f: 1.5, s: "a \"b\" (c), d", b: false, e: notes,
		l: [1, $v, $missing], o: {a: {b: $v, c: [true]}}) }`, "", map[string]interface{}{"v": "V"})
	if err != nil {
		t.Fatal(err)
	}
	want := `{"b":false,"e":"notes","f":1.5,"i":3,"l":[1,"V",null],"o":{"a":{"b":"V","c":[true]}},"s":"a \"b\" (c), d"}`
	if got := asJSON(request.Inputs); got != want {
		t.Errorf("inputs %s\nwant   %s", got, want)
	}
}

// What html5 sends is read as before: one mutation, variables, and one enum-style literal.
func TestTheHtml5FormsAreReadAsBefore(t *testing.T) {
	request, err := resolve(t, `
  mutation pinNotes($pinned: Boolean!) {
    sharedNotesSetPinned(
      sharedNotesExtId: notes,
      pinned: $pinned
    )
  }
`, "pinNotes", map[string]interface{}{"pinned": true})
	if err != nil {
		t.Fatal(err)
	}
	if request.Action != "sharedNotesSetPinned" || asJSON(request.Inputs) != `{"pinned":true,"sharedNotesExtId":"notes"}` {
		t.Errorf("got %s %s", request.Action, asJSON(request.Inputs))
	}

	// A variable that is not sent leaves its argument out, as the regular expressions did.
	request, err = resolve(t, `mutation M($a: String, $b: String) { act(a: $a, b: $b) }`, "", map[string]interface{}{"a": "x"})
	if err != nil || asJSON(request.Inputs) != `{"a":"x"}` {
		t.Errorf("got %s, %v; want {\"a\":\"x\"}", asJSON(request.Inputs), err)
	}
}

// The response key is the alias when there is one, and __typename beside the mutation is answered.
func TestAliasesAndTypename(t *testing.T) {
	request, err := resolve(t, `mutation { done: userSetMuted(muted: true) kind: __typename __typename }`, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if request.Action != "userSetMuted" || request.ResponseKey != "done" || strings.Join(request.Typenames, ",") != "kind,__typename" {
		t.Errorf("got action %s, key %s, typenames %v", request.Action, request.ResponseKey, request.Typenames)
	}
}

// @skip and @include decide which field runs.
func TestSkipAndInclude(t *testing.T) {
	query := `mutation M($first: Boolean!) { a(x: 1) @include(if: $first) b(x: 2) @skip(if: $first) }`
	for first, want := range map[bool]string{true: "a", false: "b"} {
		request, err := resolve(t, query, "", map[string]interface{}{"first": first})
		if err != nil || request.Action != want {
			t.Errorf("first=%v: got %s, %v; want %s", first, request.Action, err, want)
		}
	}
	if _, err := resolve(t, `mutation { a @skip(if: "yes") }`, "", nil); err == nil {
		t.Error("@skip with a String was accepted")
	}
}

// What the regular expressions got wrong without a word is now refused with a reason.
func TestOperationsThatCannotRunAreRefused(t *testing.T) {
	cases := []struct{ query, operationName, want string }{
		{`mutation { a(x: 1) b(x: 2) }`, "", "this one selects 2: a, b"},
		{`mutation { ...F b } fragment F on mutation_root { a }`, "", "this one selects 2: a, b"},
		{`mutation { __typename }`, "", "selects no mutation"},
		{`mutation { a(x: 1) `, "", "does not parse"},
		{`mutation A { a } mutation B { b }`, "", "several operations"},
		{`mutation A { a }`, "B", `no operation in the document is named "B"`},
		{`mutation { a(x: null) }`, "", "does not parse"}, // graphql-go v0.8.1 has no null literal
	}
	for _, c := range cases {
		if _, err := resolve(t, c.query, c.operationName, nil); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%q: got %v, want an error containing %q", c.query, err, c.want)
		}
	}
}

// recordActions points the client at a fake bbb-graphql-actions that records each request body.
func recordActions(t *testing.T) <-chan string {
	t.Helper()
	bodies := make(chan string, 10)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		bodies <- string(b)
	}))
	graphqlActionsUrl = server.URL
	t.Cleanup(server.Close)
	return bodies
}

func (c *runningClient) reply(t *testing.T, query, operationName string, variables map[string]interface{}) map[string]interface{} {
	t.Helper()
	message, _ := json.Marshal(map[string]interface{}{
		"id":      "m1",
		"type":    "subscribe",
		"payload": map[string]interface{}{"operationName": operationName, "query": query, "variables": variables},
	})
	c.browser.FromBrowserToGqlActionsChannel.SendWait(context.Background(), common.DecodeBrowserMessage(message).Decide())
	select {
	case raw := <-c.browser.FromHasuraToBrowserChannel.ReceiveChannel():
		var reply map[string]interface{}
		json.Unmarshal(raw, &reply)
		return reply
	case <-time.After(5 * time.Second):
		t.Fatal("no reply to the mutation")
	}
	return nil
}

// Through the client: the action gets the resolved inputs, and the browser gets its result under the
// response key, with __typename.
func TestTheClientSendsTheResolvedMutation(t *testing.T) {
	c := startClient(t, rate.NewLimiter(rate.Inf, 1))
	bodies := recordActions(t)

	reply := c.reply(t, `mutation Mute($on: Boolean!) { done: userSetMuted(userId: "u1", muted: $on) __typename }`,
		"Mute", map[string]interface{}{"on": true})
	if got := asJSON(reply["payload"]); got != `{"data":{"__typename":"mutation_root","done":true}}` {
		t.Errorf("reply payload %s", got)
	}
	select {
	case body := <-bodies:
		var sent struct {
			Action struct{ Name string }
			Input  map[string]interface{}
		}
		json.Unmarshal([]byte(body), &sent)
		if sent.Action.Name != "userSetMuted" || asJSON(sent.Input) != `{"muted":true,"userId":"u1"}` {
			t.Errorf("bbb-graphql-actions got %s", body)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("nothing reached bbb-graphql-actions")
	}
}

// Through the client: an operation with two mutations gets an error, and neither runs.
func TestTheClientRunsNothingForTwoMutations(t *testing.T) {
	c := startClient(t, rate.NewLimiter(rate.Inf, 1))
	bodies := recordActions(t)

	reply := c.reply(t, `mutation Two { userSetMuted(muted: true) chatSendMessage(text: "x") }`, "Two", nil)
	if reply["type"] != "error" || !strings.Contains(asJSON(reply["payload"]), "this one selects 2") {
		t.Errorf("got %s, want an error naming both mutations", asJSON(reply))
	}
	select {
	case body := <-bodies:
		t.Errorf("bbb-graphql-actions was called: %s", body)
	case <-time.After(300 * time.Millisecond):
	}
}
