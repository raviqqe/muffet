package main

import (
	"fmt"
	"iter"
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
		treeIDs(t, documentTree, `<div id="foo"><p id="bar"></p></div><p id="baz"></p>`),
	)
}

func TestDocumentTreeYieldRoot(t *testing.T) {
	n, err := html.Parse(strings.NewReader(""))
	assert.Nil(t, err)

	assert.Same(t, n, slices.Collect(documentTree(n))[0])
}

func TestDocumentTreeSkipTemplateContents(t *testing.T) {
	assert.Equal(
		t,
		[]string{"foo"},
		treeIDs(t, documentTree, `<template id="foo"><div id="bar"><p id="baz"></p></div></template>`),
	)
}

func TestDocumentTreeYieldSiblingsOfTemplate(t *testing.T) {
	assert.Equal(
		t,
		[]string{"foo", "baz"},
		treeIDs(t, documentTree, `<template id="foo"><p id="bar"></p></template><p id="baz"></p>`),
	)
}

func TestDocumentTreeYieldTemplateContentsInSVG(t *testing.T) {
	assert.Equal(
		t,
		[]string{"foo", "bar"},
		treeIDs(t, documentTree, `<svg><template id="foo"><g id="bar"></g></template></svg>`),
	)
}

func TestDocumentTreeYieldTemplateContentsInMathML(t *testing.T) {
	assert.Equal(
		t,
		[]string{"foo", "bar"},
		treeIDs(t, documentTree, `<math><template id="foo"><mi id="bar"></mi></template></math>`),
	)
}

func TestDocumentTreeSkipShadowRoot(t *testing.T) {
	assert.Equal(
		t,
		[]string{"foo", "baz"},
		treeIDs(t, documentTree, `<div><template id="foo" shadowrootmode="open"><p id="bar"></p></template></div><p id="baz"></p>`),
	)
}

func TestDocumentTreeEnterContentPatch(t *testing.T) {
	for _, x := range []struct {
		name, attribute string
	}{
		{"no mode", ``},
		{"empty mode", `shadowrootmode=""`},
		{"invalid mode", `shadowrootmode="bogus"`},
	} {
		t.Run(x.name, func(t *testing.T) {
			assert.Equal(
				t,
				[]string{"bar", "baz"},
				treeIDs(
					t,
					documentTree,
					fmt.Sprintf(`<div><?marker name="foo"><template id="bar" for="foo" %s><p id="baz"></p></template></div>`, x.attribute),
				),
			)
		})
	}
}

func TestDocumentTreeEnterContentPatchWithoutMarker(t *testing.T) {
	assert.Equal(
		t,
		[]string{"bar", "baz"},
		treeIDs(t, documentTree, `<div><template id="bar" for="foo"><p id="baz"></p></template></div>`),
	)
}

func TestDocumentTreeSkipTemplateContentsWithEmptyForAttribute(t *testing.T) {
	assert.Equal(
		t,
		[]string{"bar"},
		treeIDs(t, documentTree, `<div><?marker name=""><template id="bar" for=""><p id="baz"></p></template></div>`),
	)
}

func TestDocumentTreeSkipShadowRootWithForAttribute(t *testing.T) {
	for _, mode := range []string{"open", "closed", "OPEN"} {
		t.Run(mode, func(t *testing.T) {
			assert.Equal(
				t,
				[]string{"bar"},
				treeIDs(
					t,
					documentTree,
					fmt.Sprintf(`<div><?marker name="foo"><template id="bar" for="foo" shadowrootmode="%s"><p id="baz"></p></template></div>`, mode),
				),
			)
		})
	}
}

func TestDocumentTreeSkipContentPatchInTemplate(t *testing.T) {
	assert.Equal(
		t,
		[]string{"foo"},
		treeIDs(t, documentTree, `<template id="foo"><?marker name="bar"><template id="baz" for="bar"><p id="qux"></p></template></template>`),
	)
}

func TestDocumentTreeSkipContentPatchInShadowRoot(t *testing.T) {
	assert.Equal(
		t,
		[]string{"foo"},
		treeIDs(
			t,
			documentTree,
			`<div><template id="foo" shadowrootmode="open"><?marker name="bar"><template id="baz" for="bar"><p id="qux"></p></template></template></div>`,
		),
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

func TestShadowIncludingTreeEnterShadowRoot(t *testing.T) {
	for _, mode := range []string{"open", "closed", "OPEN"} {
		t.Run(mode, func(t *testing.T) {
			assert.Equal(
				t,
				[]string{"foo", "bar", "baz"},
				treeIDs(
					t,
					shadowIncludingTree,
					fmt.Sprintf(`<div><template id="foo" shadowrootmode="%s"><p id="bar"></p></template></div><p id="baz"></p>`, mode),
				),
			)
		})
	}
}

func TestShadowIncludingTreeSkipTemplateContents(t *testing.T) {
	for _, x := range []struct {
		name, attribute string
	}{
		{"no mode", ``},
		{"empty mode", `shadowrootmode=""`},
		{"invalid mode", `shadowrootmode="bogus"`},
	} {
		t.Run(x.name, func(t *testing.T) {
			assert.Equal(
				t,
				[]string{"foo", "baz"},
				treeIDs(
					t,
					shadowIncludingTree,
					fmt.Sprintf(`<div><template id="foo" %s><p id="bar"></p></template></div><p id="baz"></p>`, x.attribute),
				),
			)
		})
	}
}

func TestShadowIncludingTreeSkipTemplateContentsInShadowRoot(t *testing.T) {
	assert.Equal(
		t,
		[]string{"foo", "bar", "qux"},
		treeIDs(
			t,
			shadowIncludingTree,
			`<div><template id="foo" shadowrootmode="open"><template id="bar"><p id="baz"></p></template><p id="qux"></p></template></div>`,
		),
	)
}

func TestShadowIncludingTreeEnterShadowRootInShadowRoot(t *testing.T) {
	assert.Equal(
		t,
		[]string{"foo", "bar", "baz", "qux"},
		treeIDs(
			t,
			shadowIncludingTree,
			`<div><template id="foo" shadowrootmode="open"><div><template id="bar" shadowrootmode="open"><p id="baz"></p></template></div></template></div><p id="qux"></p>`,
		),
	)
}

func TestShadowIncludingTreeEnterContentPatch(t *testing.T) {
	assert.Equal(
		t,
		[]string{"bar", "baz"},
		treeIDs(
			t,
			shadowIncludingTree,
			`<div><?marker name="foo"><template id="bar" for="foo"><p id="baz"></p></template></div>`,
		),
	)
}

func TestShadowIncludingTreeEnterShadowRootWithForAttribute(t *testing.T) {
	for _, mode := range []string{"open", "closed", "OPEN"} {
		t.Run(mode, func(t *testing.T) {
			assert.Equal(
				t,
				[]string{"bar", "baz"},
				treeIDs(
					t,
					shadowIncludingTree,
					fmt.Sprintf(`<div><?marker name="foo"><template id="bar" for="foo" shadowrootmode="%s"><p id="baz"></p></template></div>`, mode),
				),
			)
		})
	}
}

func TestShadowIncludingTreeEnterContentPatchInShadowRoot(t *testing.T) {
	assert.Equal(
		t,
		[]string{"foo", "baz", "qux"},
		treeIDs(
			t,
			shadowIncludingTree,
			`<div><template id="foo" shadowrootmode="open"><?marker name="bar"><template id="baz" for="bar"><p id="qux"></p></template></template></div>`,
		),
	)
}

func treeIDs(t *testing.T, tree func(*html.Node) iter.Seq[*html.Node], s string) []string {
	n, err := html.Parse(strings.NewReader(htmlWithBody(s)))
	assert.Nil(t, err)

	ss := []string{}

	for n := range tree(n) {
		if s := scrape.Attr(n, "id"); s != "" {
			ss = append(ss, s)
		}
	}

	return ss
}
