// SPDX-License-Identifier: Apache-2.0
package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"time"
)

type Edition struct {
	Tag       string
	Commit    string
	Readme    string
	Guide     string
	Host      string
	Candidate string
}

var page = template.Must(template.New("book").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>Anchorholt reference · {{.Tag}}</title>
<style>body{max-width:55rem;margin:3rem auto;padding:0 6%;font:1rem/1.6 system-ui;color:#143034;background:#f6f8f5}small{letter-spacing:.1em}h1{font-size:2.3rem;line-height:1.1}pre{white-space:pre-wrap;overflow-wrap:anywhere;background:white;border-left:4px solid #007962;padding:1.4rem}a{color:#006250;margin-right:1rem}code{overflow-wrap:anywhere}</style>
<main><small>ANCHORHOLT / {{.Tag}}</small><h1>Deployment reference</h1>
<nav><a href="#usage">Usage</a><a href="#guide">Single-host guide</a><a href="#examples">Example inputs</a></nav>
<h2 id="usage">Usage</h2><pre>{{.Readme}}</pre><h2 id="guide">Single-host guide</h2><pre>{{.Guide}}</pre>
<h2 id="examples">Example inputs</h2>Host snapshot<pre>{{.Host}}</pre>Replacement<pre>{{.Candidate}}</pre>
Source commit <code>{{.Commit}}</code></main></html>`))

func serve(w http.ResponseWriter, r *http.Request) {
	render("/book", w, r)
}
func render(dir string, w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != "GET" || (r.URL.Path != "/" && r.URL.Path != "/ready" && r.URL.Path != "/validate") {
		http.NotFound(w, r)
		return
	}
	path := dir + "/current.json"
	if r.URL.Path == "/validate" {
		path = dir + "/candidate.json"
	}
	file, err := os.Open(path)
	if err != nil {
		http.Error(w, "unavailable", 503)
		return
	}
	defer file.Close()
	b, err := io.ReadAll(io.LimitReader(file, 524289))
	var d Edition
	if err != nil || len(b) > 524288 || json.Unmarshal(b, &d) != nil || len(d.Commit) != 40 || d.Tag == "" || d.Readme == "" || d.Guide == "" || d.Host == "" || d.Candidate == "" {
		http.Error(w, "unavailable", 503)
		return
	}
	if r.URL.Path == "/ready" || r.URL.Path == "/validate" {
		if err := page.Execute(io.Discard, d); err != nil {
			http.Error(w, "unavailable", 503)
			return
		}
		fmt.Fprintf(w, "%x\n", sha256.Sum256(b))
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := page.Execute(w, d); err != nil {
		log.Print("template write failed")
	}
}
func main() {
	if os.Geteuid() != 65532 || os.Getegid() != 65532 {
		log.Fatal("bad user")
	}
	l, err := net.Listen("unix", "/endpoint/http.sock")
	if err != nil {
		log.Fatal(err)
	}
	if err = os.Chmod("/endpoint/http.sock", 0666); err != nil {
		log.Fatal(err)
	}
	s := http.Server{Handler: http.HandlerFunc(serve), ReadHeaderTimeout: time.Second, WriteTimeout: 3 * time.Second, IdleTimeout: 5 * time.Second, MaxHeaderBytes: 8192}
	log.Fatal(s.Serve(l))
}
