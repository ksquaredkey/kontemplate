// Copyright (C) 2016-2019  Vincent Ambo <mail@tazj.in>
//
// This file is part of Kontemplate.
//
// Kontemplate is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.

package templater

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"text/template"
	"time"

	"github.com/ksquaredkey/kontemplate/context"
	"github.com/ksquaredkey/kontemplate/util"
)

const recorderJSON = `{"name":"hrr001","hrr_index":1000000,"services":{"a":{"hrr_id":"hrr001-a","port":8080}}}`

// setupFetchTest resets the memo and the tunables and restores them when the
// test ends.
func setupFetchTest(t *testing.T) {
	t.Helper()
	resetFetchCache()
	t.Setenv(fetchTimeoutEnv, "")
	oldTimeout, oldMax := fetchTimeout, fetchMaxBody
	t.Cleanup(func() {
		fetchTimeout, fetchMaxBody = oldTimeout, oldMax
		resetFetchCache()
	})
}

// serve starts a test server that always answers with the given status and
// body, and counts requests.
func serve(t *testing.T, status int, body string, hdr map[string]string) (*httptest.Server, *int32) {
	t.Helper()
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		for k, v := range hdr {
			w.Header().Set(k, v)
		}
		w.WriteHeader(status)
		w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv, &hits
}

func expectErr(t *testing.T, err error, parts ...string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected an error containing %q, got nil", parts)
	}
	for _, p := range parts {
		if !strings.Contains(err.Error(), p) {
			t.Errorf("error %q does not contain %q", err.Error(), p)
		}
	}
}

func TestFetchJSONObject(t *testing.T) {
	setupFetchTest(t)
	srv, _ := serve(t, 200, recorderJSON, map[string]string{"Content-Type": "application/json"})

	v, err := FetchJSON(srv.URL + "/api/v1/recorders/hrr001")
	if err != nil {
		t.Fatal(err)
	}

	m, ok := v.(map[string]interface{})
	if !ok {
		t.Fatalf("expected map[string]interface{}, got %T", v)
	}
	if _, ok := m["hrr_index"].(float64); !ok {
		t.Errorf("expected hrr_index to be float64, got %T", m["hrr_index"])
	}
	svc := m["services"].(map[string]interface{})["a"].(map[string]interface{})
	if svc["hrr_id"] != "hrr001-a" {
		t.Errorf("nested lookup gave %v", svc["hrr_id"])
	}
}

func TestFetchJSONSendsHeaders(t *testing.T) {
	setupFetchTest(t)
	var accept, ua string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		accept, ua = r.Header.Get("Accept"), r.Header.Get("User-Agent")
		w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	if _, err := FetchJSON(srv.URL); err != nil {
		t.Fatal(err)
	}
	if accept != "application/json" || ua != "kontemplate" {
		t.Errorf("unexpected headers: Accept=%q User-Agent=%q", accept, ua)
	}
}

// A number fetched as JSON must render exactly like the same number imported
// from a YAML values file, so that existing templates keep working.
func TestFetchJSONMatchesYAMLImport(t *testing.T) {
	setupFetchTest(t)
	srv, _ := serve(t, 200, recorderJSON, nil)

	yamlFile := filepath.Join(t.TempDir(), "recorders.yaml")
	if err := os.WriteFile(yamlFile, []byte("hrr001:\n  hrr_index: 1000000\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var imported map[string]interface{}
	if err := util.LoadData(yamlFile, &imported); err != nil {
		t.Fatal(err)
	}

	rs := context.ResourceSet{}
	tpl := template.Must(template.New("t").Funcs(templateFuncs(&context.Context{}, &rs)).Parse(
		`{{ $y := index .recorders "hrr001" }}{{ $j := fetchJSON .url }}` +
			`{{ toString $y.hrr_index }}|{{ toString $j.hrr_index }}`))

	var b bytes.Buffer
	err := tpl.Execute(&b, map[string]interface{}{"recorders": imported, "url": srv.URL})
	if err != nil {
		t.Fatal(err)
	}
	parts := strings.Split(b.String(), "|")
	if parts[0] != parts[1] {
		t.Errorf("YAML import renders %q, fetchJSON renders %q", parts[0], parts[1])
	}
}

func TestFetchJSONArray(t *testing.T) {
	setupFetchTest(t)
	srv, _ := serve(t, 200, `[1, "two", {"three": 3}]`, nil)

	v, err := FetchJSON(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	a, ok := v.([]interface{})
	if !ok || len(a) != 3 {
		t.Fatalf("expected a 3-element []interface{}, got %T %v", v, v)
	}
}

func TestFetchJSONNotFound(t *testing.T) {
	setupFetchTest(t)
	srv, _ := serve(t, 404, `{"detail":"no such recorder"}`, nil)

	u := srv.URL + "/api/v1/recorders/hrr999"
	_, err := FetchJSON(u)
	expectErr(t, err, u, "404", "no such recorder")
}

func TestFetchJSONRedirectNotFollowed(t *testing.T) {
	setupFetchTest(t)
	var targetHits int32
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&targetHits, 1)
		w.Write([]byte(`{}`))
	}))
	defer target.Close()
	loc := target.URL + "/oauth2/sign_in"
	srv, _ := serve(t, 302, "", map[string]string{"Location": loc})

	_, err := FetchJSON(srv.URL)
	expectErr(t, err, srv.URL, "302", loc)
	if atomic.LoadInt32(&targetHits) != 0 {
		t.Error("redirect was followed")
	}
}

func TestFetchJSONBadBodies(t *testing.T) {
	for name, body := range map[string]string{
		"non-JSON": "<html>login</html>",
		"empty":    "",
		"blank":    "  \n",
		"null":     "null",
	} {
		t.Run(name, func(t *testing.T) {
			setupFetchTest(t)
			srv, _ := serve(t, 200, body, nil)
			_, err := FetchJSON(srv.URL)
			expectErr(t, err, srv.URL)
		})
	}
}

func TestFetchJSONBodyLimit(t *testing.T) {
	setupFetchTest(t)
	fetchMaxBody = 16
	srv, _ := serve(t, 200, `{"a":"0123456789abcdef"}`, nil)

	_, err := FetchJSON(srv.URL)
	expectErr(t, err, srv.URL, "exceeds 16 bytes")

	// Exactly at the limit is fine.
	resetFetchCache()
	fetchMaxBody = int64(len(`{"a":"0123456789abcdef"}`))
	if _, err := FetchJSON(srv.URL); err != nil {
		t.Errorf("body at the limit failed: %v", err)
	}
}

func TestFetchJSONTimeout(t *testing.T) {
	setupFetchTest(t)
	fetchTimeout = 50 * time.Millisecond
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-time.After(2 * time.Second):
		}
		w.Write([]byte(`{}`))
	}))
	defer srv.Close()
	defer close(release)

	start := time.Now()
	_, err := FetchJSON(srv.URL)
	expectErr(t, err, srv.URL, "Timeout")
	if time.Since(start) > time.Second {
		t.Errorf("timeout took %v", time.Since(start))
	}
}

func TestFetchJSONTimeoutEnv(t *testing.T) {
	setupFetchTest(t)
	srv, hits := serve(t, 200, `{}`, nil)

	t.Setenv(fetchTimeoutEnv, "soon")
	_, err := FetchJSON(srv.URL)
	expectErr(t, err, fetchTimeoutEnv, "soon")
	if atomic.LoadInt32(hits) != 0 {
		t.Error("request made despite invalid timeout")
	}

	t.Setenv(fetchTimeoutEnv, "3s")
	if _, err := FetchJSON(srv.URL); err != nil {
		t.Errorf("valid %s failed: %v", fetchTimeoutEnv, err)
	}
}

func TestFetchJSONBadScheme(t *testing.T) {
	setupFetchTest(t)
	for _, u := range []string{"file:///etc/passwd", "ftp://example.com/x.json", "/relative/path"} {
		_, err := FetchJSON(u)
		expectErr(t, err, u)
	}
}

func TestFetchJSONConnectionError(t *testing.T) {
	setupFetchTest(t)
	srv := httptest.NewServer(http.NotFoundHandler())
	u := srv.URL + "/api/v1/recorders/hrr001"
	srv.Close()

	_, err := FetchJSON(u)
	expectErr(t, err, u)
}

func TestFetchJSONMemo(t *testing.T) {
	setupFetchTest(t)
	srv, hits := serve(t, 200, recorderJSON, nil)

	first, err := FetchJSON(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	first.(map[string]interface{})["name"] = "mutated"
	first.(map[string]interface{})["services"].(map[string]interface{})["a"] = "mutated"

	second, err := FetchJSON(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if n := atomic.LoadInt32(hits); n != 1 {
		t.Errorf("expected 1 request, got %d", n)
	}
	m := second.(map[string]interface{})
	if m["name"] != "hrr001" {
		t.Errorf("mutation leaked into second result: name=%v", m["name"])
	}
	if _, ok := m["services"].(map[string]interface{})["a"].(map[string]interface{}); !ok {
		t.Error("nested mutation leaked into second result")
	}
}

func TestFetchJSONFailuresNotCached(t *testing.T) {
	setupFetchTest(t)
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&hits, 1) == 1 {
			w.WriteHeader(503)
			return
		}
		w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	if _, err := FetchJSON(srv.URL); err == nil {
		t.Fatal("expected the first (503) call to fail")
	}
	if _, err := FetchJSON(srv.URL); err != nil {
		t.Fatalf("second call should have succeeded: %v", err)
	}
}

func TestFetchJSONTemplateFunction(t *testing.T) {
	setupFetchTest(t)
	srv, _ := serve(t, 200, recorderJSON, nil)

	ctx := context.Context{}
	resourceSet := context.ResourceSet{
		Path:   "testdata",
		Values: map[string]interface{}{"url": srv.URL + "/api/v1/recorders/hrr001"},
	}

	res, err := templateFile(&ctx, &resourceSet, "testdata/test-fetchJSON.txt")
	if err != nil {
		t.Fatal(err)
	}
	if res.Rendered != "hrr001-a\n" {
		t.Errorf("unexpected rendered output %q", res.Rendered)
	}
}
