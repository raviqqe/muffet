package main

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"golang.org/x/net/html"
)

func newTestLinkFinder() linkFinder {
	return newLinkFinder(newTestLinkFilterer())
}

func TestLinkFinderFindLinks(t *testing.T) {
	b, err := url.Parse("https://localhost")
	assert.Nil(t, err)

	for _, c := range []struct {
		html      string
		linkCount int
	}{
		{``, 0},
		{`<a href="" />`, 0},
		{`<a href="/" />`, 1},
		{`<a href="/foo" />`, 1},
		// TODO: Test <frame> tag.
		{`<iframe src="/iframe"></iframe>`, 1},
		{`<img src="/foo.jpg" />`, 1},
		{`<img srcset="/foo.png" />`, 1},
		{`<img src="/foo.png" srcset="/bar.png" />`, 2},
		{`<link href="/link" />`, 1},
		{`<script src="/foo.js"></script>`, 1},
		{`<source src="/foo.png" />`, 1},
		{`<source srcset="/foo.png" />`, 1},
		{`<source src="/foo.png" srcset="/bar.png" />`, 2},
		{`<track src="/foo.vtt" />`, 1},
		{`<a href="/"><img src="/foo.png" /></a>`, 2},
		{`<a href="/" /><a href="/" />`, 1},
		{`<!-- <a href="/" /> -->`, 0},
	} {
		n, err := html.Parse(strings.NewReader(htmlWithBody(c.html)))
		assert.Nil(t, err)

		s, e := 0, 0

		for _, err := range newTestLinkFinder().Find(n, b) {
			if err == nil {
				s++
			} else {
				e++
			}
		}

		assert.Equal(t, c.linkCount, s)
		assert.Equal(t, 0, e)
	}
}

func TestLinkFinderFindLinkWithoutEncodedSpaces(t *testing.T) {
	b, err := url.Parse("http://foo.com")
	assert.Nil(t, err)

	n, err := html.Parse(strings.NewReader(
		htmlWithBody(`<a href="http://foo.com/a%20b" />`)),
	)
	assert.Nil(t, err)

	ls := newTestLinkFinder().Find(n, b)

	err, ok := ls["http://foo.com/a%20b"]
	assert.True(t, ok)
	assert.Nil(t, err)
}

func TestLinkFinderFindLinkWithoutSpacesNotEncoded(t *testing.T) {
	b, err := url.Parse("http://foo.com")
	assert.Nil(t, err)

	n, err := html.Parse(strings.NewReader(
		htmlWithBody(`<a href="http://foo.com/a b" />`)),
	)
	assert.Nil(t, err)

	ls := newTestLinkFinder().Find(n, b)

	err, ok := ls["http://foo.com/a%20b"]
	assert.True(t, ok)
	assert.Nil(t, err)
}

func TestLinkFinderFindLinkWithLeadingAndTrailingSpaces(t *testing.T) {
	b, err := url.Parse("http://foo.com")
	assert.Nil(t, err)

	n, err := html.Parse(strings.NewReader(
		htmlWithBody(`<a href=" http://foo.com " />`)),
	)
	assert.Nil(t, err)

	ls := newTestLinkFinder().Find(n, b)

	err, ok := ls["http://foo.com"]
	assert.True(t, ok)
	assert.Nil(t, err)
}

func TestLinkFinderFailWithInvalidURL(t *testing.T) {
	b, err := url.Parse("http://foo.com")
	assert.Nil(t, err)

	n, err := html.Parse(strings.NewReader(htmlWithBody(`<a href=":" />`)))
	assert.Nil(t, err)

	ls := newTestLinkFinder().Find(n, b)

	assert.Equal(t, 1, len(ls))
	assert.NotNil(t, ls[":"])
}

func TestLinkFinderFindLinkInSrcSet(t *testing.T) {
	b, err := url.Parse("http://foo.com")
	assert.Nil(t, err)

	n, err := html.Parse(strings.NewReader(
		htmlWithBody(`<source srcset="foo.png" />`)),
	)
	assert.Nil(t, err)

	ls := newTestLinkFinder().Find(n, b)

	err, ok := ls["http://foo.com/foo.png"]
	assert.True(t, ok)
	assert.Nil(t, err)
}

func TestLinkFinderFindMultipleLinksInSrcSet(t *testing.T) {
	b, err := url.Parse("http://foo.com")
	assert.Nil(t, err)

	n, err := html.Parse(strings.NewReader(
		htmlWithBody(`<source srcset="foo.png, bar.png" />`)),
	)
	assert.Nil(t, err)

	ls := newTestLinkFinder().Find(n, b)

	err, ok := ls["http://foo.com/foo.png"]
	assert.True(t, ok)
	assert.Nil(t, err)

	err, ok = ls["http://foo.com/bar.png"]
	assert.True(t, ok)
	assert.Nil(t, err)
}

func TestLinkFinderFindEmbeddedImageInSrcSet(t *testing.T) {
	b, err := url.Parse("http://foo.com")
	assert.Nil(t, err)

	n, err := html.Parse(strings.NewReader(
		// spell-checker: disable-next-line
		htmlWithBody(`<source srcset="data:svg+xml,%3Csvg%3E%3C%2Fsvg%3E, http://foo.com/foo.png" />`)),
	)
	assert.Nil(t, err)

	ls := newTestLinkFinder().Find(n, b)

	err, ok := ls["http://foo.com/foo.png"]
	assert.True(t, ok)
	assert.Nil(t, err)
}

func TestLinkFinderFindMultipleLinksInSrcSetWithDescriptors(t *testing.T) {
	b, err := url.Parse("http://foo.com")
	assert.Nil(t, err)

	n, err := html.Parse(strings.NewReader(
		htmlWithBody(`<source srcset="foo.png 100w, bar.png 200w" />`)),
	)
	assert.Nil(t, err)

	ls := newTestLinkFinder().Find(n, b)

	err, ok := ls["http://foo.com/foo.png"]
	assert.True(t, ok)
	assert.Nil(t, err)

	err, ok = ls["http://foo.com/bar.png"]
	assert.True(t, ok)
	assert.Nil(t, err)
}

func TestLinkFinderFindLinksInMultilineSrcSet(t *testing.T) {
	b, err := url.Parse("http://foo.com")
	assert.Nil(t, err)

	for _, srcset := range []string{
		"foo.png 100w,\n            bar.png 200w",
		"foo.png 100w,\n\t\t\tbar.png 200w",
		"foo.png 100w,    bar.png 200w",
	} {
		n, err := html.Parse(strings.NewReader(
			htmlWithBody(fmt.Sprintf(`<source srcset="%s" />`, srcset))),
		)
		assert.Nil(t, err)

		assert.Equal(t, map[string]error{
			"http://foo.com/foo.png": nil,
			"http://foo.com/bar.png": nil,
		}, newTestLinkFinder().Find(n, b))
	}
}

func TestLinkFinderFindLinksInSrcSetWithoutSpaceAfterComma(t *testing.T) {
	b, err := url.Parse("http://foo.com")
	assert.Nil(t, err)

	for _, srcset := range []string{
		"foo.png 100w,bar.png 200w",
		"foo.png 1x ,bar.png 2x",
		"foo.png 1x , bar.png 2x",
		"foo.png, bar.png 2x,",
	} {
		n, err := html.Parse(strings.NewReader(
			htmlWithBody(fmt.Sprintf(`<source srcset="%s" />`, srcset))),
		)
		assert.Nil(t, err)

		assert.Equal(t, map[string]error{
			"http://foo.com/foo.png": nil,
			"http://foo.com/bar.png": nil,
		}, newTestLinkFinder().Find(n, b), srcset)
	}
}

func TestLinkFinderFindLinkWithCommaInSrcSet(t *testing.T) {
	b, err := url.Parse("http://foo.com")
	assert.Nil(t, err)

	n, err := html.Parse(strings.NewReader(
		htmlWithBody(`<source srcset="/image/w=640,q=75/foo.png 640w,/image/w=750,q=75/foo.png 750w" />`)),
	)
	assert.Nil(t, err)

	assert.Equal(t, map[string]error{
		"http://foo.com/image/w=640,q=75/foo.png": nil,
		"http://foo.com/image/w=750,q=75/foo.png": nil,
	}, newTestLinkFinder().Find(n, b))
}

func TestLinkFinderFindMetaTags(t *testing.T) {
	b, err := url.Parse("http://foo.com")
	assert.Nil(t, err)

	n, err := html.Parse(strings.NewReader(
		htmlWithHead(`<meta property="og:image" content="foo.png" />`)),
	)
	assert.Nil(t, err)

	ls := newTestLinkFinder().Find(n, b)

	err, ok := ls["http://foo.com/foo.png"]
	assert.True(t, ok)
	assert.Nil(t, err)
}

func TestLinkFinderFindDataSchemeLinkWithSpaces(t *testing.T) {
	b, err := url.Parse("http://foo.com")
	assert.Nil(t, err)

	n, err := html.Parse(strings.NewReader(
		htmlWithBody(`<a href="data:text/plain, Hello,%20world! " />`)),
	)
	assert.Nil(t, err)

	ls := newTestLinkFinder().Find(n, b)

	assert.Len(t, ls, 0)
}

func TestLinkFinderFindLinkInTemplateInSVG(t *testing.T) {
	b, err := url.Parse("http://foo.com")
	assert.Nil(t, err)

	n, err := html.Parse(strings.NewReader(
		htmlWithBody(`<svg><template><a href="/foo"></a></template></svg>`)),
	)
	assert.Nil(t, err)

	assert.Equal(t, map[string]error{"http://foo.com/foo": nil}, newTestLinkFinder().Find(n, b))
}

func TestLinkFinderFindLinkInShadowRoot(t *testing.T) {
	b, err := url.Parse("http://foo.com")
	assert.Nil(t, err)

	n, err := html.Parse(strings.NewReader(
		htmlWithBody(`<div><template shadowrootmode="open"><a href="/foo"></a></template></div><a href="/bar"></a>`)),
	)
	assert.Nil(t, err)

	assert.Equal(
		t,
		map[string]error{"http://foo.com/foo": nil, "http://foo.com/bar": nil},
		newTestLinkFinder().Find(n, b),
	)
}

func TestLinkFinderIgnoreMetaTags(t *testing.T) {
	b, err := url.Parse("http://foo.com")
	assert.Nil(t, err)

	n, err := html.Parse(strings.NewReader(
		htmlWithHead(`<meta property="og:title" content="title" />`)),
	)
	assert.Nil(t, err)

	ls := newTestLinkFinder().Find(n, b)

	assert.Len(t, ls, 0)
}

func TestLinkFinderIgnorePreconnect(t *testing.T) {
	b, err := url.Parse("https://localhost")
	assert.Nil(t, err)

	for _, c := range []struct {
		html      string
		linkCount int
	}{
		{`<link rel="preconnect" href="https://foo.com">`, 0},
		{`<link rel="dns-prefetch" href="https://foo.com">`, 0},
		{`<link rel="dns-prefetch" href="https://foo.com"><link href="https://bar.com/baz.css" rel="stylesheet">`, 1},
	} {
		n, err := html.Parse(strings.NewReader(htmlWithBody(c.html)))
		assert.Nil(t, err)

		s, e := 0, 0

		for _, err := range newTestLinkFinder().Find(n, b) {
			if err == nil {
				s++
			} else {
				e++
			}
		}

		assert.Equal(t, c.linkCount, s)
		assert.Equal(t, 0, e)
	}
}

func TestLinkFinderIgnoreLinkInTemplate(t *testing.T) {
	b, err := url.Parse("http://foo.com")
	assert.Nil(t, err)

	n, err := html.Parse(strings.NewReader(
		htmlWithBody(`<template><div><a href="/foo"></a></div></template><a href="/bar"></a>`)),
	)
	assert.Nil(t, err)

	assert.Equal(t, map[string]error{"http://foo.com/bar": nil}, newTestLinkFinder().Find(n, b))
}

func TestLinkFinderIgnoreLinkInTemplateWithInvalidShadowRootMode(t *testing.T) {
	b, err := url.Parse("http://foo.com")
	assert.Nil(t, err)

	n, err := html.Parse(strings.NewReader(
		htmlWithBody(`<div><template shadowrootmode="bogus"><a href="/foo"></a></template></div><a href="/bar"></a>`)),
	)
	assert.Nil(t, err)

	assert.Equal(t, map[string]error{"http://foo.com/bar": nil}, newTestLinkFinder().Find(n, b))
}

func htmlWithBody(b string) string {
	return fmt.Sprintf(`<html><body>%v</body></html>`, b)
}

func htmlWithHead(b string) string {
	return fmt.Sprintf(`<html><head>%v</head><body><p>hi</p></body></html>`, b)
}
