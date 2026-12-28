// Asks Go's rs/cors what it answers to random requests with random settings:
// one line of JSON for each, for tests/go_test.bx.
//
//	go run . > ../../tests/data/go.jsonl
package main

import (
	"encoding/json"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"

	"github.com/rs/cors"
)

type try struct {
	Origins     []string `json:"origins"`
	AnyOrigin   bool     `json:"any_origin"`
	Methods     []string `json:"methods"`
	Headers     []string `json:"headers"`
	Exposed     []string `json:"exposed"`
	Credentials bool     `json:"credentials"`
	MaxAge      int      `json:"max_age"`
	Private     bool     `json:"private_network"`

	Method      string `json:"method"`
	Origin      string `json:"origin"`
	AskMethod   string `json:"ask_method"`
	AskHeaders  string `json:"ask_headers"`
	AskPrivate  bool   `json:"ask_private"`

	Answer map[string]string `json:"answer"`
}

var r = rand.New(rand.NewSource(7))

func some(from []string, least int) []string {
	out := []string{}
	for _, one := range from {
		if r.Intn(2) == 0 {
			out = append(out, one)
		}
	}
	if len(out) < least {
		out = append(out, from[r.Intn(len(from))])
	}
	return out
}

func one(from ...string) string { return from[r.Intn(len(from))] }

func main() {
	out := json.NewEncoder(os.Stdout)
	origins := []string{"https://app.example.com", "https://*.example.com", "http://localhost:3000", "https://shop.example.ca:8443", "https://pay-*.example.ca"}
	came := []string{"https://app.example.com", "https://laval.example.com", "http://localhost:3000", "https://shop.example.ca:8443", "https://pay-1.example.ca",
		"https://example.com", "https://evil-example.com", "http://app.example.com", "https://shop.example.ca", "null", "https://app.example.com.evil.example", ""}
	names := []string{"accept", "content-type", "x-one", "x-shop", "x-two"}
	for i := 0; i < 5000; i++ {
		t := try{
			Methods: some([]string{"GET", "HEAD", "POST", "PUT", "PATCH", "DELETE"}, 1), Headers: some(names, 1),
			Exposed: some([]string{"Etag", "X-Total"}, 0), Credentials: r.Intn(2) == 0, MaxAge: r.Intn(1000) + 1, Private: r.Intn(3) == 0,
			Origin: one(came...), Method: one("GET", "POST", "PUT", "OPTIONS", "OPTIONS", "OPTIONS"),
		}
		if t.AnyOrigin = r.Intn(5) == 0; t.AnyOrigin {
			t.Credentials, t.Private, t.Origins = false, false, []string{}
		} else {
			t.Origins = some(origins, 1)
		}
		if t.Method == "OPTIONS" && r.Intn(10) > 0 {
			t.AskMethod = one("GET", "POST", "PUT", "PATCH", "DELETE", "PURGE")
			t.AskPrivate = r.Intn(3) == 0
			if r.Intn(3) > 0 {
				// A browser sends them sorted, in small letters.
				t.AskHeaders = strings.Join(some(names, 1)[:1], ",")
				if r.Intn(2) == 0 {
					t.AskHeaders = strings.Join(some(t.Headers, 1), ",")
				}
			}
		}

		given := t.Origins
		if t.AnyOrigin {
			given = []string{"*"}
		}
		c := cors.New(cors.Options{AllowedOrigins: given, AllowedMethods: t.Methods, AllowedHeaders: t.Headers, ExposedHeaders: t.Exposed,
			AllowCredentials: t.Credentials, MaxAge: t.MaxAge, AllowPrivateNetwork: t.Private})
		req := httptest.NewRequest(t.Method, "/menu", nil)
		set := func(name, value string) {
			if value != "" {
				req.Header.Set(name, value)
			}
		}
		set("Origin", t.Origin)
		set("Access-Control-Request-Method", t.AskMethod)
		set("Access-Control-Request-Headers", t.AskHeaders)
		if t.AskPrivate {
			set("Access-Control-Request-Private-Network", "true")
		}
		res := httptest.NewRecorder()
		c.Handler(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {})).ServeHTTP(res, req)
		t.Answer = map[string]string{}
		for name, values := range res.Header() {
			t.Answer[strings.ToLower(name)] = strings.Join(values, ", ")
		}
		if err := out.Encode(t); err != nil {
			panic(err)
		}
	}
}
