// Copyright (C) 2016-2019  Vincent Ambo <mail@tazj.in>
//
// This file is part of Kontemplate.
//
// Kontemplate is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This file contains the implementation of a template function for fetching
// a JSON document over HTTP(S) and returning it as template data.

package templater

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"sync"
	"time"
)

// fetchTimeoutEnv names the environment variable that overrides the
// per-request timeout of fetchJSON (a Go duration such as "3s").
const fetchTimeoutEnv = "KONTEMPLATE_FETCH_TIMEOUT"

// Package variables so that tests can shorten and reset them.
var (
	// fetchTimeout is the total time allowed for one request, body included.
	fetchTimeout = 10 * time.Second

	// fetchMaxBody is the largest response body fetchJSON accepts, in bytes.
	fetchMaxBody int64 = 10 << 20

	// fetchCache holds the raw response bytes of successful fetches by URL
	// for the life of the process. Values are decoded afresh on every call,
	// so a template that mutates its result (e.g. sprig's `set`) cannot
	// affect another call.
	fetchCache   = map[string][]byte{}
	fetchCacheMu sync.Mutex
)

// resetFetchCache empties the per-process memo (used by tests).
func resetFetchCache() {
	fetchCacheMu.Lock()
	defer fetchCacheMu.Unlock()
	fetchCache = map[string][]byte{}
}

// fetchRequestTimeout returns the timeout to use, honouring the
// KONTEMPLATE_FETCH_TIMEOUT override.
func fetchRequestTimeout() (time.Duration, error) {
	v := os.Getenv(fetchTimeoutEnv)
	if v == "" {
		return fetchTimeout, nil
	}

	d, err := time.ParseDuration(v)
	if err != nil {
		return 0, fmt.Errorf("invalid %s %q: %v", fetchTimeoutEnv, v, err)
	}
	if d <= 0 {
		return 0, fmt.Errorf("invalid %s %q: must be positive", fetchTimeoutEnv, v)
	}

	return d, nil
}

// FetchJSON performs a GET request against the given http(s) URL and returns
// the decoded JSON body. Only a 200 response is accepted; redirects are not
// followed. Numbers decode as float64, objects as map[string]interface{},
// matching data imported from YAML or JSON value files.
func FetchJSON(rawURL string) (interface{}, error) {
	body, err := fetchJSONBytes(rawURL)
	if err != nil {
		return nil, err
	}

	return decodeFetchedJSON(rawURL, body)
}

func fetchJSONBytes(rawURL string) ([]byte, error) {
	fetchCacheMu.Lock()
	cached, ok := fetchCache[rawURL]
	fetchCacheMu.Unlock()
	if ok {
		return cached, nil
	}

	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, fmt.Errorf("fetchJSON: invalid URL %q: %v", rawURL, err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, fmt.Errorf("fetchJSON: unsupported URL scheme %q in %q (only http and https)", u.Scheme, rawURL)
	}
	if u.Host == "" {
		return nil, fmt.Errorf("fetchJSON: URL %q has no host", rawURL)
	}

	timeout, err := fetchRequestTimeout()
	if err != nil {
		return nil, fmt.Errorf("fetchJSON: %v", err)
	}

	client := &http.Client{
		Timeout: timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, fmt.Errorf("fetchJSON: GET %s: %v", rawURL, err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "kontemplate")

	resp, err := client.Do(req)
	if err != nil {
		// *url.Error repeats the method and URL; report only its cause.
		var uerr *url.Error
		if errors.As(err, &uerr) {
			err = uerr.Err
		}
		return nil, fmt.Errorf("fetchJSON: GET %s: %v", rawURL, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, fetchMaxBody+1))
	if err != nil {
		return nil, fmt.Errorf("fetchJSON: GET %s: reading body: %v", rawURL, err)
	}

	if resp.StatusCode != http.StatusOK {
		status := resp.Status
		if loc := resp.Header.Get("Location"); loc != "" {
			status = fmt.Sprintf("%s (redirect to %s, not followed)", status, loc)
		}
		return nil, fmt.Errorf("fetchJSON: GET %s: %s: %s", rawURL, status, bodySnippet(body))
	}

	if int64(len(body)) > fetchMaxBody {
		return nil, fmt.Errorf("fetchJSON: GET %s: response body exceeds %d bytes", rawURL, fetchMaxBody)
	}

	// Validate before caching so that failures are never memoised.
	if _, err := decodeFetchedJSON(rawURL, body); err != nil {
		return nil, err
	}

	fetchCacheMu.Lock()
	fetchCache[rawURL] = body
	fetchCacheMu.Unlock()

	return body, nil
}

func decodeFetchedJSON(rawURL string, body []byte) (interface{}, error) {
	if len(bytes.TrimSpace(body)) == 0 {
		return nil, fmt.Errorf("fetchJSON: GET %s: empty response body", rawURL)
	}

	var v interface{}
	if err := json.Unmarshal(body, &v); err != nil {
		return nil, fmt.Errorf("fetchJSON: GET %s: invalid JSON: %v: %s", rawURL, err, bodySnippet(body))
	}
	if v == nil {
		return nil, fmt.Errorf("fetchJSON: GET %s: response body is JSON null", rawURL)
	}

	return v, nil
}

// bodySnippet returns at most the first 200 bytes of a body for error text.
func bodySnippet(body []byte) string {
	const max = 200
	if len(body) > max {
		return string(body[:max]) + "..."
	}
	return string(body)
}
