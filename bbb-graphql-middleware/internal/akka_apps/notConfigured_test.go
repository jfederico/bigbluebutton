package akka_apps

import "testing"

// Without session_vars_hook.url, akka-apps cannot be asked at all. That does not pass by itself, so it is
// not reported as the transient internalError, which closes the connection with a code clients retry.
func TestMissingHookUrlIsNotTransient(t *testing.T) {
	saved := sessionVarsHookUrl
	t.Cleanup(func() { sessionVarsHookUrl = saved })
	sessionVarsHookUrl = ""

	_, err, id := AkkaAppsGetSessionVariablesFrom("BC1", "token", "uuid")
	if err == nil {
		t.Fatal("no error without session_vars_hook.url")
	}
	if IsInternalError(err) {
		t.Error("a missing session_vars_hook.url is reported as transient")
	}
	if id != "internal_error" {
		t.Errorf("messageId %q, want internal_error", id)
	}
}
