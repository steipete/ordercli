package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestInvalidScopeBeforeLoad(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	path := filepath.Join(home, "broken.json")
	if err := os.WriteFile(path, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"foodora", "config", "set", "--country", "AT", "--config", ""}, "--config"},
		{[]string{"foodora", "history", "--include", " "}, "--include"},
		{[]string{"foodora", "history", "--limit", "0"}, "--limit"},
		{[]string{"foodora", "history", "--page-size", "-1"}, "--page-size"},
		{[]string{"foodora", "order", " "}, "orderCode"},
		{[]string{"foodora", "reorder", "A1", "--confirm", "--address-id="}, "--address-id"},
		{[]string{"foodora", "reorder", "A1", "--address-id", "--confirm"}, "--address-id"},
		{[]string{"foodora", "cookies", "chrome", "--filter-name", `""`}, "--filter-name"},
		{[]string{"deliveroo", "history", "--state="}, "--state"},
		{[]string{"deliveroo", "history", "--market", "", "--market", "uk"}, "--market"},
		{[]string{"deliveroo", "active", "--status-url", " "}, "--status-url"},
		{[]string{"glovo", "config", "set", "--city-code", " ", "--language", "en"}, "--city-code"},
		{[]string{"glovo", "history", "--offset", "-1"}, "--offset"},
		{[]string{"glovo", "history", "--limit", "0"}, "--limit"},
	} {
		_, _, err := runCLI(path, tc.args, "")
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%q: expected %s error before config load, got %v", tc.args, tc.want, err)
		}
	}
}

func TestInvalidRangesDoNotSave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"glovo", "config", "set", "--lat", "NaN"}, "--lat"},
		{[]string{"glovo", "config", "set", "--lat", "91"}, "--lat"},
		{[]string{"glovo", "config", "set", "--lon", "-181"}, "--lon"},
		{[]string{"glovo", "orders", "--watch", "--interval", "0"}, "--interval"},
		{[]string{"deliveroo", "orders", "--interval", "-1s"}, "--interval"},
	} {
		_, _, err := runCLI(path, tc.args, "")
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%q: got %v", tc.args, err)
		}
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatalf("unexpected config file: %v", err)
		}
	}
}

func TestGlovoWatchJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"orders":[{"orderId":7,"layoutType":"ACTIVE_ORDER"}]}`))
	}))
	defer server.Close()
	path := filepath.Join(t.TempDir(), "config.json")
	if _, _, err := runCLI(path, []string{"glovo", "config", "set", "--base-url", server.URL}, ""); err != nil {
		t.Fatal(err)
	}
	if _, _, err := runCLI(path, []string{"glovo", "session", "fixture"}, ""); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	var output bytes.Buffer
	root := newRoot([]string{"--config", path, "glovo", "orders", "--watch", "--json"})
	root.SetOut(cancelWriter{&output, cancel})
	if err := root.ExecuteContext(ctx); err != nil {
		t.Fatal(err)
	}
	if !json.Valid(output.Bytes()) {
		t.Fatalf("invalid JSON: %q", output.String())
	}
}

type cancelWriter struct {
	out    *bytes.Buffer
	cancel context.CancelFunc
}

func (w cancelWriter) Write(p []byte) (int, error) {
	n, err := w.out.Write(p)
	w.cancel()
	return n, err
}

func TestCompletionAcceptsEmptyWord(t *testing.T) {
	for _, request := range []string{"__complete", "__completeNoDesc"} {
		root := newRoot([]string{request, "foodora", ""})
		var out, stderr bytes.Buffer
		root.SetOut(&out)
		root.SetErr(&stderr)
		if err := root.Execute(); err != nil || !strings.Contains(out.String(), "history") {
			t.Fatalf("%s: err=%v, output=%q, stderr=%q", request, err, out.String(), stderr.String())
		}
	}
}
