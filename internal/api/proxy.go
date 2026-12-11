package api

import (
	"mime"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
)

// passThrough hands a request to the core unchanged.
//
// Specs and requirements are read and written in the browser exactly as the
// core serves them, so the agent adds nothing but the core's address.
//
// The core answers this machine without a sign in, so only this machine's
// pages may write through here: the address must be loopback, a browser
// asking from another site is refused by its Origin, and a write must carry
// JSON, which no page can send cross site without a preflight the agent never
// answers.
func (s *Server) passThrough() http.Handler {
	target, err := url.Parse(s.coreURL)
	if err != nil {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			write(w, http.StatusBadGateway, problem{Error: "the core address is not a URL"})
		})
	}
	proxy := httputil.NewSingleHostReverseProxy(target)
	proxy.FlushInterval = -1
	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		write(w, http.StatusBadGateway, problem{Error: "the core is not answering"})
	}
	forward := proxy.Director
	proxy.Director = func(r *http.Request) {
		forward(r)
		r.Host = target.Host
		r.Header.Del("Authorization")
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !loopbackHost(r.Host) {
			write(w, http.StatusForbidden, problem{Error: "only this machine can reach this"})
			return
		}
		if origin := r.Header.Get("Origin"); origin != "" {
			parsed, err := url.Parse(origin)
			if err != nil || parsed.Host != r.Host {
				write(w, http.StatusForbidden, problem{Error: "another site cannot change this"})
				return
			}
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			kind, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
			if kind != "application/json" {
				write(w, http.StatusUnsupportedMediaType, problem{Error: "send JSON"})
				return
			}
		}
		proxy.ServeHTTP(w, r)
	})
}

func loopbackHost(hostport string) bool {
	host, _, err := net.SplitHostPort(hostport)
	if err != nil {
		host = hostport
	}
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
