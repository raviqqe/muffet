package main

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
)

const (
	SITEMAP_MIME_TYPE       = "application/xml"
	SITEMAP_MIME_TYPE_ALIAS = "text/xml"
)

func TestSitemapPageParserParsePage(t *testing.T) {
	p, err := newSitemapPageParser(newTestLinkFilterer()).Parse(parseURL(t, "https://foo.com/sitemap.xml"), SITEMAP_MIME_TYPE, []byte(`
		<?xml version="1.0" encoding="UTF-8"?>
		<urlset
			xmlns="http://www.sitemaps.org/schemas/sitemap/0.9"
			xmlns:news="http://www.google.com/schemas/sitemap-news/0.9"
			xmlns:xhtml="http://www.w3.org/1999/xhtml"
			xmlns:image="http://www.google.com/schemas/sitemap-image/1.1"
			xmlns:video="http://www.google.com/schemas/sitemap-video/1.1"
		>
			<url>
				<loc>https://foo.com/</loc>
			</url>
		</urlset>
	`))

	assert.Nil(t, err)
	assert.Equal(t, "https://foo.com/sitemap.xml", p.URL().String())
	assert.Equal(t, map[string]error{"https://foo.com/": nil}, p.Links())
	assert.Equal(t, map[string]struct{}(nil), p.Fragments())
}

func TestSitemapPageParserParsePageMimeTypeAlias(t *testing.T) {
	p, err := newSitemapPageParser(newTestLinkFilterer()).Parse(parseURL(t, "https://foo.com/sitemap.xml"), SITEMAP_MIME_TYPE_ALIAS, []byte(`
		<?xml version="1.0" encoding="UTF-8"?>
		<urlset
			xmlns="http://www.sitemaps.org/schemas/sitemap/0.9"
			xmlns:news="http://www.google.com/schemas/sitemap-news/0.9"
			xmlns:xhtml="http://www.w3.org/1999/xhtml"
			xmlns:image="http://www.google.com/schemas/sitemap-image/1.1"
			xmlns:video="http://www.google.com/schemas/sitemap-video/1.1"
		>
			<url>
				<loc>https://foo.com/</loc>
			</url>
		</urlset>
	`))

	assert.Nil(t, err)
	assert.NotNil(t, p)
	assert.Equal(t, "https://foo.com/sitemap.xml", p.URL().String())
	assert.Equal(t, map[string]error{"https://foo.com/": nil}, p.Links())
	assert.Equal(t, map[string]struct{}(nil), p.Fragments())
}

func TestSitemapPageParserParseIndexPage(t *testing.T) {
	p, err := newSitemapPageParser(newTestLinkFilterer()).Parse(parseURL(t, "https://foo.com/sitemap.xml"), SITEMAP_MIME_TYPE, []byte(`
		<?xml version="1.0" encoding="UTF-8"?>
		<sitemapindex xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
			<sitemap>
				<loc>https://foo.com/sitemap-0.xml</loc>
			</sitemap>
		</sitemapindex>
	`))

	assert.Nil(t, err)
	assert.Equal(t, "https://foo.com/sitemap.xml", p.URL().String())
	assert.Equal(t, map[string]error{"https://foo.com/sitemap-0.xml": nil}, p.Links())
	assert.Equal(t, map[string]struct{}(nil), p.Fragments())
}

func TestSitemapPageParserExcludeLink(t *testing.T) {
	p, err := newSitemapPageParser(
		newLinkFilterer([]*regexp.Regexp{regexp.MustCompile("private")}, nil),
	).Parse(parseURL(t, "https://foo.com/sitemap.xml"), SITEMAP_MIME_TYPE, []byte(`
		<?xml version="1.0" encoding="UTF-8"?>
		<sitemapindex xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
			<sitemap>
				<loc>https://foo.com/private-sitemap.xml</loc>
			</sitemap>
			<sitemap>
				<loc>https://foo.com/public-sitemap.xml</loc>
			</sitemap>
		</sitemapindex>
	`))

	assert.Nil(t, err)
	assert.Equal(t, "https://foo.com/sitemap.xml", p.URL().String())
	assert.Equal(t, map[string]error{"https://foo.com/public-sitemap.xml": nil}, p.Links())
	assert.Equal(t, map[string]struct{}(nil), p.Fragments())
}

func TestSitemapPageParserFailToParseXML(t *testing.T) {
	p, err := newSitemapPageParser(newTestLinkFilterer()).Parse(parseURL(t, "https://foo.com/sitemap.xml"), SITEMAP_MIME_TYPE, []byte(""))

	assert.Nil(t, err)
	assert.Nil(t, p)
}

func TestSitemapPageParserFailToParseHTML(t *testing.T) {
	p, err := newSitemapPageParser(newTestLinkFilterer()).Parse(parseURL(t, "https://foo.com/sitemap.xml"), "text/html", []byte(""))

	assert.Nil(t, err)
	assert.Nil(t, p)
}

func TestSitemapPageParserTrimSpacesInLink(t *testing.T) {
	for _, s := range []string{
		" https://foo.com/",
		"https://foo.com/ ",
		"\n\t\t\t\thttps://foo.com/\n\t\t\t",
	} {
		t.Run(s, func(t *testing.T) {
			p, err := newSitemapPageParser(newTestLinkFilterer()).Parse(parseURL(t, "https://foo.com/sitemap.xml"), SITEMAP_MIME_TYPE, []byte(fmt.Sprintf(`
				<?xml version="1.0" encoding="UTF-8"?>
				<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
					<url>
						<loc>%s</loc>
					</url>
				</urlset>
			`, s)))

			assert.Nil(t, err)
			assert.NotNil(t, p)
			assert.Equal(t, map[string]error{"https://foo.com/": nil}, p.Links())
		})
	}
}

func TestSitemapPageParserParseInvalidLink(t *testing.T) {
	p, err := newSitemapPageParser(newTestLinkFilterer()).Parse(parseURL(t, "https://foo.com/sitemap.xml"), SITEMAP_MIME_TYPE, []byte(`
		<?xml version="1.0" encoding="UTF-8"?>
		<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
			<url>
				<loc>https://foo.com/100%</loc>
			</url>
			<url>
				<loc>https://foo.com/</loc>
			</url>
		</urlset>
	`))

	assert.Nil(t, err)
	assert.NotNil(t, p)

	ls := p.Links()

	assert.Len(t, ls, 2)
	assert.NotNil(t, ls["https://foo.com/100%"])
	assert.Contains(t, ls, "https://foo.com/")
	assert.Nil(t, ls["https://foo.com/"])
}

func TestSitemapPageParserParseInvalidIndexLink(t *testing.T) {
	p, err := newSitemapPageParser(newTestLinkFilterer()).Parse(parseURL(t, "https://foo.com/sitemap.xml"), SITEMAP_MIME_TYPE, []byte(`
		<?xml version="1.0" encoding="UTF-8"?>
		<sitemapindex xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
			<sitemap>
				<loc>https://foo.com/100%</loc>
			</sitemap>
		</sitemapindex>
	`))

	assert.Nil(t, err)
	assert.NotNil(t, p)
	assert.NotNil(t, p.Links()["https://foo.com/100%"])
}
