// SPDX-License-Identifier: Apache-2.0
package main

import (
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestEditionEscapesText(t *testing.T) {
	payload := "<script>alert('unsafe')</script>"
	var out strings.Builder
	err := page.Execute(&out, Edition{
		Tag: payload, Commit: payload, Readme: payload,
		Guide: payload, Host: payload, Candidate: payload,
	})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "<script>") || !strings.Contains(out.String(), "&lt;script&gt;") {
		t.Fatal("edition text was not escaped")
	}
}

func TestRejectedRoutes(t *testing.T) {
	for _, tt := range []struct{ method, path string }{
		{"POST", "/"}, {"GET", "/book/current.json"}, {"GET", "/../app"},
	} {
		w := httptest.NewRecorder()
		serve(w, httptest.NewRequest(tt.method, tt.path, nil))
		if w.Code != http.StatusNotFound {
			t.Fatalf("%s %s returned %d", tt.method, tt.path, w.Code)
		}
	}
}

func TestBundle(t *testing.T) {
	dir := t.TempDir()
	data := []byte(`{"Tag":"v1.0.0","Commit":"1234567890123456789012345678901234567890","Readme":"<script>","Guide":"steps","Host":"{}","Candidate":"{}"}`)
	request := func(path string, code int, want string) {
		t.Helper()
		out := httptest.NewRecorder()
		render(dir, out, httptest.NewRequest("GET", path, nil))
		if out.Code != code || !strings.Contains(out.Body.String(), want) {
			t.Fatalf("%s returned %d, expected %d and %q", path, out.Code, code, want)
		}
	}
	write := func(file string, body []byte) {
		t.Helper()
		if err := os.WriteFile(dir+"/"+file+".json", body, 0600); err != nil {
			t.Fatal(err)
		}
	}
	request("/", 503, "unavailable")
	write("current", data)
	request("/", 200, "&lt;script&gt;")
	checksum := fmt.Sprintf("%x", sha256.Sum256(data))
	request("/ready", 200, checksum)
	request("/validate", 503, "unavailable")
	write("candidate", data)
	request("/validate", 200, checksum)
	for _, bad := range [][]byte{[]byte("{"), []byte("{}"), append(data, []byte(strings.Repeat(" ", 524288))...)} {
		write("candidate", bad)
		request("/validate", 503, "unavailable")
		request("/ready", 200, checksum)
	}
}
