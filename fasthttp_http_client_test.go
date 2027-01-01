package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestFasthttpHttpClientEncodeQuery(t *testing.T) {
	uri := ""
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		uri = r.RequestURI
	}))
	defer s.Close()

	c := newFasthttpHttpClientFactory().Create(httpClientOptions{Timeout: 5 * time.Second})

	for _, x := range []struct {
		uri      string
		expected string
	}{
		{"/", "/"},
		{"/?", "/?"},
		{"/?foo=bar&baz=a+b%20c%2f", "/?foo=bar&baz=a+b%20c%2f"},
		{"/?a:b,c|d[e]{f}`/?@", "/?a:b,c|d[e]{f}`/?@"},
		{"/?family=Open Sans:400,700", "/?family=Open%20Sans:400,700"},
		{"/?q=\"<'>\"", "/?q=%22%3C%27%3E%22"},
		{"/?q=\u00e9", "/?q=%C3%A9"},
		{"/?q=100%", "/?q=100%"},
	} {
		t.Run(x.uri, func(t *testing.T) {
			u, err := url.Parse(s.URL + x.uri)
			assert.Nil(t, err)

			r, err := c.Get(u, nil)
			assert.Nil(t, err)
			assert.Equal(t, 200, r.StatusCode())
			assert.Equal(t, x.expected, uri)
			assert.Equal(t, s.URL+x.expected, r.URL())
		})
	}
}
