package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/yhat/scrape"
	"golang.org/x/net/html"
)

func TestDocumentTree(t *testing.T) {
	assert.Equal(
		t,
		[]string{"foo", "bar", "baz"},
		documentTreeIDs(t, `<div id="foo"><p id="bar"></p></div><p id="baz"></p>`),
	)
}

func TestDocumentTreeYieldRoot(t *testing.T) {
	n, err := html.Parse(strings.NewReader(""))
	assert.Nil(t, err)

	assert.Equal(t, n, slices.Collect(documentTree(n))[0])
}

func TestDocumentTreeSkipTemplateContents(t *testing.T) {
	assert.Equal(
		t,
		[]string{"foo"},
		documentTreeIDs(t, `<template id="foo"><div id="bar"><p id="baz"></p></div></template>`),
	)
}

func TestDocumentTreeYieldSiblingsOfTemplate(t *testing.T) {
	assert.Equal(
		t,
		[]string{"foo", "baz"},
		documentTreeIDs(t, `<template id="foo"><p id="bar"></p></template><p id="baz"></p>`),
	)
}

func TestDocumentTreeYieldTemplateContentsInSVG(t *testing.T) {
	assert.Equal(
		t,
		[]string{"foo", "bar"},
		documentTreeIDs(t, `<svg><template id="foo"><g id="bar"></g></template></svg>`),
	)
}

func TestDocumentTreeYieldTemplateContentsInMathML(t *testing.T) {
	assert.Equal(
		t,
		[]string{"foo", "bar"},
		documentTreeIDs(t, `<math><template id="foo"><mi id="bar"></mi></template></math>`),
	)
}

func TestDocumentTreeStopEarly(t *testing.T) {
	n, err := html.Parse(strings.NewReader(htmlWithBody(`<div><p id="foo"></p><p id="bar"></p></div><p id="baz"></p>`)))
	assert.Nil(t, err)

	ss := []string{}

	for n := range documentTree(n) {
		if s := scrape.Attr(n, "id"); s != "" {
			ss = append(ss, s)
			break
		}
	}

	assert.Equal(t, []string{"foo"}, ss)
}

func documentTreeIDs(t *testing.T, s string) []string {
	n, err := html.Parse(strings.NewReader(htmlWithBody(s)))
	assert.Nil(t, err)

	ss := []string{}

	for n := range documentTree(n) {
		if s := scrape.Attr(n, "id"); s != "" {
			ss = append(ss, s)
		}
	}

	return ss
}
