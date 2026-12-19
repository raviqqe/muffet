package main

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
)

const HTML_MIME_TYPE = "text/html"

func parseURL(t *testing.T, s string) *url.URL {
	u, err := url.Parse(s)

	assert.Nil(t, err)

	return u
}

func TestHtmlPageParserParsePage(t *testing.T) {
	_, err := newHtmlPageParser(newTestLinkFinder()).Parse(parseURL(t, "http://foo.com"), HTML_MIME_TYPE, nil)
	assert.Nil(t, err)
}

func TestHtmlPageParserSetCorrectURL(t *testing.T) {
	u := parseURL(t, "http://foo.com")

	p, err := newHtmlPageParser(newTestLinkFinder()).Parse(u, HTML_MIME_TYPE, nil)
	assert.Nil(t, err)
	assert.Equal(t, u.String(), p.URL().String())
}

func TestHtmlPageParserIgnorePageURLFragment(t *testing.T) {
	p, err := newHtmlPageParser(newTestLinkFinder()).Parse(parseURL(t, "http://foo.com#id"), HTML_MIME_TYPE, nil)
	assert.Nil(t, err)
	assert.Equal(t, "http://foo.com", p.URL().String())
}

func TestHtmlPageParserKeepQuery(t *testing.T) {
	s := "http://foo.com?bar=baz"

	p, err := newHtmlPageParser(newTestLinkFinder()).Parse(parseURL(t, s), HTML_MIME_TYPE, nil)
	assert.Nil(t, err)
	assert.Equal(t, s, p.URL().String())
}

func TestHtmlPageParserResolveLinksWithBaseTag(t *testing.T) {
	p, err := newHtmlPageParser(newTestLinkFinder()).Parse(
		parseURL(t, "http://foo.com"),
		HTML_MIME_TYPE,
		[]byte(`
			<html>
			  <head>
					<base href="foo/" />
				</head>
				<body>
				  <a href="bar" />
				</body>
			</html>
		`),
	)
	assert.Nil(t, err)
	assert.Equal(t, map[string]error{"http://foo.com/foo/bar": nil}, p.Links())
}

func TestHtmlPageParserResolveLinksWithBlankBaseTag(t *testing.T) {
	p, err := newHtmlPageParser(newTestLinkFinder()).Parse(
		parseURL(t, "http://foo.com"),
		HTML_MIME_TYPE,
		[]byte(`
			<html>
			  <head>
					<base href="_blank" />
				</head>
				<body>
				  <a href="bar" />
				</body>
			</html>
		`),
	)
	assert.Nil(t, err)
	assert.Equal(t, map[string]error{"http://foo.com/bar": nil}, p.Links())
}

func TestHtmlPageParserResolveLinksWithBaseHrefAfterTarget(t *testing.T) {
	p, err := newHtmlPageParser(newTestLinkFinder()).Parse(
		parseURL(t, "http://foo.com"),
		HTML_MIME_TYPE,
		[]byte(`<head><base target="_blank"><base href="/foo/"></head><body><a href="bar">bar</a></body>`),
	)
	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, map[string]error{"http://foo.com/foo/bar": nil}, p.Links())
}

func TestHtmlPageParserResolveLinksWithBaseTagInForeignObject(t *testing.T) {
	p, err := newHtmlPageParser(newTestLinkFinder()).Parse(
		parseURL(t, "http://foo.com"),
		HTML_MIME_TYPE,
		[]byte(`
			<html>
				<body>
					<svg>
						<foreignObject>
							<base href="/foo/" />
						</foreignObject>
					</svg>
					<a href="bar" />
				</body>
			</html>
		`),
	)
	assert.Nil(t, err)
	assert.Equal(t, map[string]error{"http://foo.com/foo/bar": nil}, p.Links())
}

func TestHtmlPageParserResolveLinksWithBaseTagInContentPatch(t *testing.T) {
	p, err := newHtmlPageParser(newTestLinkFinder()).Parse(
		parseURL(t, "http://foo.com"),
		HTML_MIME_TYPE,
		[]byte(`
			<html>
				<body>
					<div>
						<?marker name="foo">
					</div>
					<template for="foo">
						<base href="/foo/" />
					</template>
					<a href="bar" />
				</body>
			</html>
		`),
	)
	assert.Nil(t, err)
	assert.Equal(t, map[string]error{"http://foo.com/foo/bar": nil}, p.Links())
}

func TestHtmlPageParserIgnoreBaseTagInSVG(t *testing.T) {
	p, err := newHtmlPageParser(newTestLinkFinder()).Parse(
		parseURL(t, "http://foo.com"),
		HTML_MIME_TYPE,
		[]byte(`
			<html>
				<body>
					<svg>
						<base href="/baz/" />
					</svg>
					<base href="/foo/" />
					<a href="bar" />
				</body>
			</html>
		`),
	)
	assert.Nil(t, err)
	assert.Equal(t, map[string]error{"http://foo.com/foo/bar": nil}, p.Links())
}

func TestHtmlPageParserIgnoreBaseTagInMathML(t *testing.T) {
	p, err := newHtmlPageParser(newTestLinkFinder()).Parse(
		parseURL(t, "http://foo.com"),
		HTML_MIME_TYPE,
		[]byte(`
			<html>
				<body>
					<math>
						<base href="/baz/" />
					</math>
					<base href="/foo/" />
					<a href="bar" />
				</body>
			</html>
		`),
	)
	assert.Nil(t, err)
	assert.Equal(t, map[string]error{"http://foo.com/foo/bar": nil}, p.Links())
}

func TestHtmlPageParserIgnoreBaseTagInTemplate(t *testing.T) {
	p, err := newHtmlPageParser(newTestLinkFinder()).Parse(
		parseURL(t, "http://foo.com"),
		HTML_MIME_TYPE,
		[]byte(`
			<html>
				<head>
					<template>
						<base href="/baz/" />
					</template>
					<base href="/foo/" />
				</head>
				<body>
					<a href="bar" />
				</body>
			</html>
		`),
	)
	assert.Nil(t, err)
	assert.Equal(t, map[string]error{"http://foo.com/foo/bar": nil}, p.Links())
}

func TestHtmlPageParserIgnoreBaseTagInShadowRoot(t *testing.T) {
	p, err := newHtmlPageParser(newTestLinkFinder()).Parse(
		parseURL(t, "http://foo.com"),
		HTML_MIME_TYPE,
		[]byte(`
			<html>
				<body>
					<div>
						<template shadowrootmode="open">
							<base href="/baz/" />
						</template>
					</div>
					<base href="/foo/" />
					<a href="bar" />
				</body>
			</html>
		`),
	)
	assert.Nil(t, err)
	assert.Equal(t, map[string]error{"http://foo.com/foo/bar": nil}, p.Links())
}

func TestHtmlPageParserTrimBaseHref(t *testing.T) {
	p, err := newHtmlPageParser(newTestLinkFinder()).Parse(
		parseURL(t, "http://foo.com"),
		HTML_MIME_TYPE,
		[]byte(`
			<html>
				<head>
					<base href=" &#9;&#10;/foo/&#10;&#9; " />
				</head>
				<body>
					<a href="bar" />
				</body>
			</html>
		`),
	)
	assert.Nil(t, err)
	assert.Equal(t, map[string]error{"http://foo.com/foo/bar": nil}, p.Links())
}

func TestHtmlPageParserResolveLinksWithInvalidBaseHref(t *testing.T) {
	p, err := newHtmlPageParser(newTestLinkFinder()).Parse(
		parseURL(t, "http://foo.com"),
		HTML_MIME_TYPE,
		[]byte(`
			<html>
				<head>
					<base href="http://foo.com:port/" />
				</head>
				<body>
					<a href="bar" />
				</body>
			</html>
		`),
	)
	assert.Nil(t, err)
	assert.Equal(t, map[string]error{"http://foo.com/bar": nil}, p.Links())
}

func TestHtmlPageParserResolveLinksWithBaseHrefAfterInvalidBaseHref(t *testing.T) {
	p, err := newHtmlPageParser(newTestLinkFinder()).Parse(
		parseURL(t, "http://foo.com"),
		HTML_MIME_TYPE,
		[]byte(`
			<html>
				<head>
					<base href="http://foo.com:port/" />
					<base href="/foo/" />
				</head>
				<body>
					<a href="bar" />
				</body>
			</html>
		`),
	)
	assert.Nil(t, err)
	assert.Equal(t, map[string]error{"http://foo.com/bar": nil}, p.Links())
}

func TestHtmlPageParserResolveLinksWithDataSchemeBaseHref(t *testing.T) {
	p, err := newHtmlPageParser(newTestLinkFinder()).Parse(
		parseURL(t, "http://foo.com"),
		HTML_MIME_TYPE,
		[]byte(`
			<html>
				<head>
					<base href="data:text/html,foo" />
				</head>
				<body>
					<a href="bar" />
				</body>
			</html>
		`),
	)
	assert.Nil(t, err)
	assert.Equal(t, map[string]error{"http://foo.com/bar": nil}, p.Links())
}

func TestHtmlPageParserResolveLinksWithJavaScriptSchemeBaseHref(t *testing.T) {
	p, err := newHtmlPageParser(newTestLinkFinder()).Parse(
		parseURL(t, "http://foo.com"),
		HTML_MIME_TYPE,
		[]byte(`
			<html>
				<head>
					<base href="javascript:void(0)" />
				</head>
				<body>
					<a href="bar" />
				</body>
			</html>
		`),
	)
	assert.Nil(t, err)
	assert.Equal(t, map[string]error{"http://foo.com/bar": nil}, p.Links())
}

func TestHtmlPageParserParseID(t *testing.T) {
	p, err := newHtmlPageParser(newTestLinkFinder()).Parse(
		parseURL(t, "http://foo.com"),
		HTML_MIME_TYPE,
		[]byte(`<p id="foo" />`),
	)
	assert.Nil(t, err)
	assert.Equal(t, map[string]struct{}{"foo": {}}, p.Fragments())
}

func TestHtmlPageParserParseName(t *testing.T) {
	p, err := newHtmlPageParser(newTestLinkFinder()).Parse(
		parseURL(t, "http://foo.com"),
		HTML_MIME_TYPE,
		[]byte(`<a name="foo" />`),
	)
	assert.Nil(t, err)
	assert.Equal(t, map[string]struct{}{"foo": {}}, p.Fragments())
}

func TestHtmlPageParserParseIDAndName(t *testing.T) {
	p, err := newHtmlPageParser(newTestLinkFinder()).Parse(
		parseURL(t, "http://foo.com"),
		HTML_MIME_TYPE,
		[]byte(`<a id="foo" name="bar" />`),
	)
	assert.Nil(t, err)
	assert.Equal(t, map[string]struct{}{"foo": {}, "bar": {}}, p.Fragments())
}

func TestHtmlPageParserParseNameInForeignObject(t *testing.T) {
	p, err := newHtmlPageParser(newTestLinkFinder()).Parse(
		parseURL(t, "http://foo.com"),
		HTML_MIME_TYPE,
		[]byte(`<svg><foreignObject><a name="foo" /></foreignObject></svg>`),
	)
	assert.Nil(t, err)
	assert.Equal(t, map[string]struct{}{"foo": {}}, p.Fragments())
}

func TestHtmlPageParserParseIDOfTemplateTag(t *testing.T) {
	p, err := newHtmlPageParser(newTestLinkFinder()).Parse(
		parseURL(t, "http://foo.com"),
		HTML_MIME_TYPE,
		[]byte(`<template id="foo"></template>`),
	)
	assert.Nil(t, err)
	assert.Equal(t, map[string]struct{}{"foo": {}}, p.Fragments())
}

func TestHtmlPageParserParseIDInTemplateInSVG(t *testing.T) {
	p, err := newHtmlPageParser(newTestLinkFinder()).Parse(
		parseURL(t, "http://foo.com"),
		HTML_MIME_TYPE,
		[]byte(`<svg><template><g id="foo" /></template></svg>`),
	)
	assert.Nil(t, err)
	assert.Equal(t, map[string]struct{}{"foo": {}}, p.Fragments())
}

func TestHtmlPageParserParseIDInContentPatch(t *testing.T) {
	p, err := newHtmlPageParser(newTestLinkFinder()).Parse(
		parseURL(t, "http://foo.com"),
		HTML_MIME_TYPE,
		[]byte(`<div><?marker name="foo"><template for="foo"><p id="bar"></p></template></div>`),
	)
	assert.Nil(t, err)
	assert.Equal(t, map[string]struct{}{"bar": {}}, p.Fragments())
}

func TestHtmlPageParserIgnoreNameOfNonAnchorTag(t *testing.T) {
	p, err := newHtmlPageParser(newTestLinkFinder()).Parse(
		parseURL(t, "http://foo.com"),
		HTML_MIME_TYPE,
		[]byte(`<p name="foo" />`),
	)
	assert.Nil(t, err)
	assert.Equal(t, map[string]struct{}{}, p.Fragments())
}

func TestHtmlPageParserIgnoreNameInSVG(t *testing.T) {
	p, err := newHtmlPageParser(newTestLinkFinder()).Parse(
		parseURL(t, "http://foo.com"),
		HTML_MIME_TYPE,
		[]byte(`<svg><a name="foo" /></svg><a name="bar" />`),
	)
	assert.Nil(t, err)
	assert.Equal(t, map[string]struct{}{"bar": {}}, p.Fragments())
}

func TestHtmlPageParserIgnoreNameInMathML(t *testing.T) {
	p, err := newHtmlPageParser(newTestLinkFinder()).Parse(
		parseURL(t, "http://foo.com"),
		HTML_MIME_TYPE,
		[]byte(`<math><a name="foo" /></math><a name="bar" />`),
	)
	assert.Nil(t, err)
	assert.Equal(t, map[string]struct{}{"bar": {}}, p.Fragments())
}

func TestHtmlPageParserIgnoreIDInTemplate(t *testing.T) {
	p, err := newHtmlPageParser(newTestLinkFinder()).Parse(
		parseURL(t, "http://foo.com"),
		HTML_MIME_TYPE,
		[]byte(`<body><template><div><p id="foo"></p></div></template><p id="bar"></p></body>`),
	)
	assert.Nil(t, err)
	assert.Equal(t, map[string]struct{}{"bar": {}}, p.Fragments())
}

func TestHtmlPageParserIgnoreNameInTemplate(t *testing.T) {
	p, err := newHtmlPageParser(newTestLinkFinder()).Parse(
		parseURL(t, "http://foo.com"),
		HTML_MIME_TYPE,
		[]byte(`<body><template><div><a name="foo"></a></div></template><a name="bar"></a></body>`),
	)
	assert.Nil(t, err)
	assert.Equal(t, map[string]struct{}{"bar": {}}, p.Fragments())
}

func TestHtmlPageParserIgnoreIDInShadowRoot(t *testing.T) {
	p, err := newHtmlPageParser(newTestLinkFinder()).Parse(
		parseURL(t, "http://foo.com"),
		HTML_MIME_TYPE,
		[]byte(`<body><div><template shadowrootmode="open"><p id="foo"></p></template></div><p id="bar"></p></body>`),
	)
	assert.Nil(t, err)
	assert.Equal(t, map[string]struct{}{"bar": {}}, p.Fragments())
}

func TestHtmlPageParserParseLinks(t *testing.T) {
	for _, ss := range [][2]string{
		{
			`<a href="foo">bar</a>`,
			"http://foo.com/foo",
		},
		{
			`<img src="foo.img" />`,
			"http://foo.com/foo.img",
		},
	} {
		p, err := newHtmlPageParser(newTestLinkFinder()).Parse(
			parseURL(t, "http://foo.com"),
			HTML_MIME_TYPE,
			[]byte(ss[0]),
		)

		assert.Nil(t, err)
		assert.Equal(t, 1, len(p.Links()))
		_, ok := p.Links()[ss[1]]
		assert.True(t, ok)
	}
}
