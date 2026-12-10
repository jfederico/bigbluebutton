package config

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// Before joining, an operation may be sent only if every field it selects at its root is allowed.
func TestAllowedBeforeJoining(t *testing.T) {
	cases := []struct {
		rootFields []string
		want       bool
	}{
		{[]string{"user_current"}, true},
		{[]string{"plugin"}, true},
		{[]string{"user_current", "plugin", "__typename"}, true},
		{[]string{"user_current", "user"}, false}, // one field not allowed is enough
		{[]string{"meeting"}, false},
		{[]string{"user_current_stream"}, false},
		{[]string{"__typename"}, true},
		{[]string{}, false}, // nothing selected, or a document that did not parse
		{nil, false},
	}
	for _, c := range cases {
		if got := AllowedBeforeJoining(c.rootFields); got != c.want {
			t.Errorf("AllowedBeforeJoining(%v) = %v, want %v", c.rootFields, got, c.want)
		}
	}
}

// What the html5 client reads before joining must stay allowed: user_current (userCurrentSubscription,
// getGuestLobbyInfo, getMeetingEndData) and plugin (PluginConfigurationQuery).
func TestTheHtml5ClientsReadsBeforeJoiningAreAllowed(t *testing.T) {
	for _, field := range []string{"user_current", "plugin"} {
		if !slices.Contains(AllowedRootFieldsBeforeJoining, field) {
			t.Errorf("%s is read by the html5 client before joining and must be allowed", field)
		}
	}
}

// The cap on the operationName label values is read from prometheus_operation_name_limit, which
// the shipped file sets to the default.
func TestThePrometheusOperationNameLimitKeyIsRead(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yml")
	if err := os.WriteFile(path, []byte("prometheus_operation_name_limit: 7\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	configured, err := loadConfigFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if configured.PrometheusOperationNameLimit != 7 {
		t.Errorf("prometheus_operation_name_limit: 7 was read as %d", configured.PrometheusOperationNameLimit)
	}

	shipped, err := loadConfigFile("config.yml")
	if err != nil {
		t.Fatal(err)
	}
	if shipped.PrometheusOperationNameLimit != 500 {
		t.Errorf("the shipped config.yml sets %d, want 500", shipped.PrometheusOperationNameLimit)
	}
	if want := "/usr/share/bbb-graphql-middleware/client-operation-names.txt"; shipped.PrometheusClientOperationNamesFile != want {
		t.Errorf("the shipped config.yml sets prometheus_client_operation_names_file %q, want %q, where the package installs the list", shipped.PrometheusClientOperationNamesFile, want)
	}
}
