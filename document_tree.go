package main

import (
	"iter"
	"strings"

	"github.com/yhat/scrape"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// documentTree returns a node and its descendants in tree order without template contents except content patches.
// https://html.spec.whatwg.org/multipage/scripting.html#template-contents
// https://html.spec.whatwg.org/multipage/scripting.html#prepare-content-patching
func documentTree(n *html.Node) iter.Seq[*html.Node] {
	return func(yield func(*html.Node) bool) {
		walkTree(n, isContentPatch, yield)
	}
}

// shadowIncludingTree returns the document tree of a node plus contents of declarative shadow roots.
// https://dom.spec.whatwg.org/#concept-shadow-including-tree-order
func shadowIncludingTree(n *html.Node) iter.Seq[*html.Node] {
	return func(yield func(*html.Node) bool) {
		walkTree(n, func(n *html.Node) bool {
			return isDeclarativeShadowRoot(n) || isContentPatch(n)
		}, yield)
	}
}

func walkTree(n *html.Node, enterTemplate func(*html.Node) bool, yield func(*html.Node) bool) bool {
	if !yield(n) {
		return false
	}

	if n.Namespace == "" && n.DataAtom == atom.Template && !enterTemplate(n) {
		return true
	}

	for n := range n.ChildNodes() {
		if !walkTree(n, enterTemplate, yield) {
			return false
		}
	}

	return true
}

func isDeclarativeShadowRoot(n *html.Node) bool {
	// https://html.spec.whatwg.org/multipage/scripting.html#attr-template-shadowrootmode
	switch strings.ToLower(scrape.Attr(n, "shadowrootmode")) {
	case "open", "closed":
		return true
	}

	return false
}

func isContentPatch(n *html.Node) bool {
	// https://html.spec.whatwg.org/multipage/scripting.html#attr-template-for
	return scrape.Attr(n, "for") != "" && !isDeclarativeShadowRoot(n)
}
