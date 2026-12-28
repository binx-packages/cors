// The same requests as speed.bx, with rs/cors.
package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/rs/cors"
)

type writer struct{ h http.Header }

func (w writer) Header() http.Header         { return w.h }
func (w writer) Write(b []byte) (int, error) { return len(b), nil }
func (w writer) WriteHeader(int)             {}

func main() {
	c := cors.New(cors.Options{
		AllowedOrigins: []string{"https://app.example.com", "https://admin.example.com", "https://*.shops.example.com"},
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE"}, AllowedHeaders: []string{"Content-Type", "X-Shop"},
		ExposedHeaders: []string{"X-Total"}, AllowCredentials: true, MaxAge: 600,
	})
	server := c.Handler(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {}))
	measure := func(name, method, origin string) {
		req, _ := http.NewRequest(method, "/menu", nil)
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		if method == "OPTIONS" {
			req.Header.Set("Access-Control-Request-Method", "PUT")
			req.Header.Set("Access-Control-Request-Headers", "content-type,x-shop")
		}
		best := time.Hour
		for round := 0; round < 40; round++ {
			start := time.Now()
			for i := 0; i < 5000; i++ {
				w := writer{http.Header{}}
				server.ServeHTTP(w, req)
			}
			best = min(best, time.Since(start))
		}
		fmt.Printf("go\t%s\t%d\n", name, best.Nanoseconds()/5000)
	}
	measure("The site's own page (no Origin)", "GET", "")
	measure("An allowed site", "GET", "https://app.example.com")
	measure("An allowed site, by a pattern", "GET", "https://laval.shops.example.com")
	measure("Another site", "GET", "https://evil.example")
	measure("A preflight", "OPTIONS", "https://app.example.com")
}
