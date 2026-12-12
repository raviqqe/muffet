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

	findFragments(n, frs)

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

func findFragments(n *html.Node, frs map[string]struct{}) {
	if s := scrape.Attr(n, "id"); s != "" {
		frs[s] = struct{}{}
	}

	if n.Namespace == "" {
		switch n.DataAtom {
		case atom.A:
			// https://html.spec.whatwg.org/multipage/browsing-the-web.html#find-a-potential-indicated-element
			if s := scrape.Attr(n, "name"); s != "" {
				frs[s] = struct{}{}
			}
		case atom.Template:
			return
		}
	}

	for n := range n.ChildNodes() {
		findFragments(n, frs)
	}
}

func findBase(n *html.Node) (*html.Node, bool) {
	if n.Namespace == "" {
		switch n.DataAtom {
		case atom.Base:
			if slices.ContainsFunc(n.Attr, func(a html.Attribute) bool {
				return a.Key == "href"
			}) {
				return n, true
			}
		case atom.Template:
			return nil, false
		}
	}

	for n := range n.ChildNodes() {
		if n, ok := findBase(n); ok {
			return n, true
		}
	}

	return nil, false
}
