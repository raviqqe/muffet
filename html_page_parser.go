package main

import (
	"bytes"
	"net/url"
	"slices"
	"strings"

	"github.com/yhat/scrape"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

type htmlPageParser struct {
	linkFinder linkFinder
}

func newHtmlPageParser(f linkFinder) *htmlPageParser {
	return &htmlPageParser{f}
}

func (p htmlPageParser) Parse(u *url.URL, typ string, body []byte) (page, error) {
	if typ != "text/html" {
		return nil, nil
	}

	n, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	u.Fragment = ""

	frs := map[string]struct{}{}

	for n := range documentTree(n) {
		if s := scrape.Attr(n, "id"); s != "" {
			frs[s] = struct{}{}
		}

		// https://html.spec.whatwg.org/multipage/browsing-the-web.html#find-a-potential-indicated-element
		if s := scrape.Attr(n, "name"); s != "" && n.Namespace == "" && n.DataAtom == atom.A {
			frs[s] = struct{}{}
		}
	}

	base := u

	if n, ok := findBase(n); ok {
		// https://html.spec.whatwg.org/multipage/semantics.html#set-the-frozen-base-url
		u, err := url.Parse(strings.TrimSpace(scrape.Attr(n, "href")))
		if err == nil && u.Scheme != "data" && u.Scheme != "javascript" {
			base = base.ResolveReference(u)
		}
	}

	return newHtmlPage(u, frs, p.linkFinder.Find(n, base)), nil
}

func findBase(n *html.Node) (*html.Node, bool) {
	for n := range documentTree(n) {
		if n.Namespace == "" && n.DataAtom == atom.Base && slices.ContainsFunc(n.Attr, func(a html.Attribute) bool {
			return a.Key == "href"
		}) {
			return n, true
		}
	}

	return nil, false
}
