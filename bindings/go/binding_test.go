package tree_sitter_re2c_test

import (
	"testing"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
	tree_sitter_re2c "github.com/tree-sitter-grammars/tree-sitter-re2c/bindings/go"
)

func TestCanLoadGrammar(t *testing.T) {
	language := tree_sitter.NewLanguage(tree_sitter_re2c.Language())
	if language == nil {
		t.Errorf("Error loading re2c grammar")
	}
}
