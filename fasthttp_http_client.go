package main

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/valyala/fasthttp"
)

type fasthttpHttpClient struct {
	client  *fasthttp.Client
	timeout time.Duration
	header  http.Header
}

func newFasthttpHttpClient(c *fasthttp.Client, timeout time.Duration, header http.Header) httpClient {
	return &fasthttpHttpClient{c, timeout, header}
}

func (c *fasthttpHttpClient) Get(u *url.URL, header http.Header) (httpResponse, error) {
	req, res := fasthttp.Request{}, fasthttp.Response{}
	req.SetRequestURI(encodeQuery(u).String())
	req.SetConnectionClose()

	for k, vs := range c.header {
		for _, v := range vs {
			req.Header.Add(k, v)
		}
	}

	for k, vs := range header {
		for _, v := range vs {
			req.Header.Add(k, v)
		}
	}

	// Some HTTP servers require "Accept" headers set explicitly.
	if !includeHeader(c.header, "Accept") {
		req.Header.Add("Accept", "*/*")
	}

	err := c.client.DoTimeout(&req, &res, c.timeout)
	if err != nil {
		return nil, err
	}

	return newFasthttpHttpResponse(req.URI(), &res), nil
}

// encodeQuery returns a URL with its query percent-encoded like browsers because `url.URL` keeps queries as they are.
// https://url.spec.whatwg.org/#query-state
func encodeQuery(u *url.URL) *url.URL {
	b := strings.Builder{}

	for _, c := range []byte(u.RawQuery) {
		if c <= ' ' || c > '~' || strings.IndexByte("\"#<>'", c) >= 0 {
			fmt.Fprintf(&b, "%%%02X", c)
		} else {
			b.WriteByte(c)
		}
	}

	v := *u
	v.RawQuery = b.String()

	return &v
}

func includeHeader(h http.Header, k string) bool {
	for kk := range h {
		if strings.EqualFold(kk, k) {
			return true
		}
	}

	return false
}
