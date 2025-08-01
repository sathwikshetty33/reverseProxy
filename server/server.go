package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync/atomic"
)

// Backend This interface here stores the url along with the reverse proxy implementation of it.
type Backend struct {
	URL          *url.URL
	ReverseProxy *httputil.ReverseProxy // This handles the process of forwarding the request to destination and returns the response to the client in an efficient way.
}

// LoadBalancer This is the struct used for having the count of all urls requests.
type LoadBalancer struct {
	Backends []*Backend
	Counter  uint64
}

// GetNextBackend Implements round-robin based counter value.
func (lb *LoadBalancer) GetNextBackend() *Backend {
	idx := atomic.AddUint64(&lb.Counter, 1)
	return lb.Backends[idx%uint64(len(lb.Backends))]
}

// lb implements the handler of net/http so that loadBalancer can also be used as a handler.
func (lb *LoadBalancer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	backend := lb.GetNextBackend()
	backend.ReverseProxy.ServeHTTP(w, r)
}

func main() {
	backends := []string{
		"http://localhost:8081",
		"http://localhost:8082",
		"http://localhost:8083",
	}

	var servers []*Backend
	for _, backend := range backends {
		urls, _ := url.Parse(backend)
		servers = append(servers, &Backend{
			URL:          urls,
			ReverseProxy: httputil.NewSingleHostReverseProxy(urls),
		})
	}

	lb := &LoadBalancer{Backends: servers}
	log.Println("Starting load balancer on :8080")
	err := http.ListenAndServe(":8080", lb)
	if err != nil {
		log.Fatal("ListenAndServe: ", err)
	}
}
