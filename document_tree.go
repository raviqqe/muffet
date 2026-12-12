package main

import (
	"iter"
	"strings"

	"github.com/yhat/scrape"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// documentTree returns a node and its descendants in tree order without template contents.
// https://html.spec.whatwg.org/multipage/scripting.html#template-contents
func documentTree(n *html.Node) iter.Seq[*html.Node] {
	return func(yield func(*html.Node) bool) {
		walkTree(n, func(*html.Node) bool { return false }, yield)
	}
}

// shadowIncludingTree returns a node and its descendants in shadow-including tree order without template contents other than declarative shadow roots.
// https://dom.spec.whatwg.org/#concept-shadow-including-tree-order
func shadowIncludingTree(n *html.Node) iter.Seq[*html.Node] {
	return func(yield func(*html.Node) bool) {
		walkTree(n, isDeclarativeShadowRoot, yield)
	}
}

func walkTree(n *html.Node, enter func(*html.Node) bool, yield func(*html.Node) bool) bool {
	if !yield(n) {
		return false
	}

	if n.Namespace == "" && n.DataAtom == atom.Template && !enter(n) {
		return true
	}

	for n := range n.ChildNodes() {
		if !walkTree(n, enter, yield) {
			return false
		}
	}

	return true
}

// https://html.spec.whatwg.org/multipage/scripting.html#attr-template-shadowrootmode
func isDeclarativeShadowRoot(n *html.Node) bool {
	switch strings.ToLower(scrape.Attr(n, "shadowrootmode")) {
	case "open", "closed":
		return true
	}

	return false
}
