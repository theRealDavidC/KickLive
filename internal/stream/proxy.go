package stream

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
)

type Proxy struct {
	getURL func(matchID string) (string, bool)
}

func NewProxy(fn func(string) (string, bool)) *Proxy {
	return &Proxy{getURL: fn}
}

func (p *Proxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	matchID := r.PathValue("matchID")
	seg := r.PathValue("seg")

	streamURL, ok := p.getURL(matchID)
	if !ok {
		http.Error(w, "stream not found", http.StatusNotFound)
		return
	}

	target := streamURL
	if seg != "" {
		base, err := url.Parse(streamURL)
		if err != nil {
			http.Error(w, "invalid stream URL", http.StatusBadGateway)
			return
		}
		base.Path = path.Join(path.Dir(base.Path), seg)
		target = base.String()
	}

	p.forward(w, r, target, matchID)
}

func (p *Proxy) forward(w http.ResponseWriter, r *http.Request, target, matchID string) {
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, target, nil)
	if err != nil {
		http.Error(w, "request error", http.StatusBadGateway)
		return
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		http.Error(w, "upstream unavailable", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	ct := resp.Header.Get("Content-Type")
	w.Header().Set("Content-Type", ct)
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.WriteHeader(resp.StatusCode)

	if strings.Contains(ct, "mpegurl") || strings.HasSuffix(target, ".m3u8") {
		rewritePlaylist(w, matchID, target, resp.Body)
		return
	}
	io.Copy(w, resp.Body)
}

func rewritePlaylist(w io.Writer, matchID, baseURL string, r io.Reader) {
	base, _ := url.Parse(baseURL)
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" || strings.HasPrefix(line, "#") {
			fmt.Fprintln(w, line)
			continue
		}
		if strings.HasPrefix(line, "http") {
			u, _ := url.Parse(line)
			fmt.Fprintf(w, "/stream/%s/%s\n", matchID, path.Base(u.Path))
		} else {
			_ = base
			fmt.Fprintf(w, "/stream/%s/%s\n", matchID, strings.TrimLeft(line, "/"))
		}
	}
}
