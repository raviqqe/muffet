package main

import (
	"iter"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// documentTree returns a node and its descendants in tree order without template contents.
// https://html.spec.whatwg.org/multipage/scripting.html#template-contents
func documentTree(n *html.Node) iter.Seq[*html.Node] {
	return func(yield func(*html.Node) bool) {
		walkDocumentTree(n, yield)
	}
}

func walkDocumentTree(n *html.Node, yield func(*html.Node) bool) bool {
	if !yield(n) {
		return false
	}

	if n.Namespace == "" && n.DataAtom == atom.Template {
		return true
	}

	for n := range n.ChildNodes() {
		if !walkDocumentTree(n, yield) {
			return false
		}
	}

	return true
}
