// Copyright (C) 2026  Ken Key
//
// This file is part of Kontemplate.
//
// Kontemplate is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.

package templater

import (
	"reflect"
	"testing"
)

func checkDocuments(t *testing.T, input string, expected []string) {
	t.Helper()
	result := SplitDocuments(input)
	if !reflect.DeepEqual(expected, result) {
		t.Errorf("SplitDocuments(%q)\nExpected: %q\nResult:   %q", input, expected, result)
	}
}

func TestSplitSingleDocument(t *testing.T) {
	checkDocuments(t, "kind: A\nname: a\n", []string{"kind: A\nname: a\n"})
}

func TestSplitLeadingSeparator(t *testing.T) {
	checkDocuments(t, "---\nkind: A\n---\nkind: B\n",
		[]string{"---\nkind: A\n", "---\nkind: B\n"})
}

func TestSplitNoLeadingSeparator(t *testing.T) {
	checkDocuments(t, "kind: A\n---\nkind: B\n",
		[]string{"kind: A\n", "---\nkind: B\n"})
}

func TestSplitTrailingSeparator(t *testing.T) {
	checkDocuments(t, "---\nkind: A\n---\nkind: B\n---\n",
		[]string{"---\nkind: A\n", "---\nkind: B\n"})
}

func TestSplitMissingFinalNewline(t *testing.T) {
	checkDocuments(t, "kind: A\n---\nkind: B",
		[]string{"kind: A\n", "---\nkind: B\n"})
}

func TestSplitSeparatorWithComment(t *testing.T) {
	checkDocuments(t, "--- # first\nkind: A\n---\t# second\nkind: B\n",
		[]string{"--- # first\nkind: A\n", "---\t# second\nkind: B\n"})
}

func TestSplitCRLF(t *testing.T) {
	checkDocuments(t, "---\r\nkind: A\r\n---\r\nkind: B\r\n",
		[]string{"---\r\nkind: A\r\n", "---\r\nkind: B\r\n"})
}

func TestSplitIgnoresIndentedSeparator(t *testing.T) {
	input := "---\nkind: ConfigMap\ndata:\n  file.yaml: |\n    a: 1\n    ---\n    b: 2\n---\nkind: B\n"
	checkDocuments(t, input, []string{
		"---\nkind: ConfigMap\ndata:\n  file.yaml: |\n    a: 1\n    ---\n    b: 2\n",
		"---\nkind: B\n",
	})
}

func TestSplitIgnoresLongerDashes(t *testing.T) {
	checkDocuments(t, "kind: A\n----\n---x\n", []string{"kind: A\n----\n---x\n"})
}

func TestSplitDropsEmptyAndCommentOnlyDocuments(t *testing.T) {
	input := "# header comment\n\n---\n\n---\n# only a comment\n  # indented comment\n---\nkind: A\n---\n---\n"
	checkDocuments(t, input, []string{"---\nkind: A\n"})
}

func TestSplitEmptyInput(t *testing.T) {
	checkDocuments(t, "", []string{})
	checkDocuments(t, "\n\n", []string{})
}

func TestSplitJSONPassesThrough(t *testing.T) {
	input := "{\n  \"kind\": \"ConfigMap\",\n  \"data\": {\"a\": \"---\"}\n}\n"
	checkDocuments(t, input, []string{input})
}

func TestReverseForDeleteAllLevels(t *testing.T) {
	input := []RenderedResourceSet{
		{
			Name: "first",
			Args: []string{"--namespace=one"},
			Resources: []RenderedResource{
				{Filename: "a.yaml", Rendered: "---\nkind: A1\n---\nkind: A2\n"},
				{Filename: "b.yaml", Rendered: "kind: B1\n"},
			},
		},
		{
			Name: "parent/second",
			Resources: []RenderedResource{
				{Filename: "c.yaml", Rendered: "kind: C1\n---\nkind: C2\n---\nkind: C3"},
			},
		},
		{
			Name:      "parent/empty",
			Resources: []RenderedResource{},
		},
	}

	expected := []RenderedResourceSet{
		{
			Name:      "parent/empty",
			Resources: []RenderedResource{},
		},
		{
			Name: "parent/second",
			Resources: []RenderedResource{
				{Filename: "c.yaml", Rendered: "---\nkind: C3\n---\nkind: C2\n---\nkind: C1\n"},
			},
		},
		{
			Name: "first",
			Args: []string{"--namespace=one"},
			Resources: []RenderedResource{
				{Filename: "b.yaml", Rendered: "---\nkind: B1\n"},
				{Filename: "a.yaml", Rendered: "---\nkind: A2\n---\nkind: A1\n"},
			},
		},
	}

	result := ReverseForDelete(input)
	if !reflect.DeepEqual(expected, result) {
		t.Errorf("ReverseForDelete\nExpected: %+v\nResult:   %+v", expected, result)
	}
}

func TestReverseForDeleteDoesNotModifyInput(t *testing.T) {
	input := []RenderedResourceSet{
		{
			Name: "one",
			Args: []string{"--x"},
			Resources: []RenderedResource{
				{Filename: "a.yaml", Rendered: "kind: A1\n---\nkind: A2\n"},
				{Filename: "b.yaml", Rendered: "kind: B1\n"},
			},
		},
		{Name: "two", Resources: []RenderedResource{{Filename: "c.yaml", Rendered: "kind: C\n"}}},
	}
	snapshot := []RenderedResourceSet{
		{
			Name: "one",
			Args: []string{"--x"},
			Resources: []RenderedResource{
				{Filename: "a.yaml", Rendered: "kind: A1\n---\nkind: A2\n"},
				{Filename: "b.yaml", Rendered: "kind: B1\n"},
			},
		},
		{Name: "two", Resources: []RenderedResource{{Filename: "c.yaml", Rendered: "kind: C\n"}}},
	}

	result := ReverseForDelete(input)
	if !reflect.DeepEqual(snapshot, input) {
		t.Errorf("ReverseForDelete modified its input: %+v", input)
	}

	// The result must not share Args storage with the input.
	result[1].Args[0] = "--changed"
	if input[0].Args[0] != "--x" {
		t.Errorf("ReverseForDelete result shares Args with its input")
	}
}

func TestReverseForDeleteJSONFile(t *testing.T) {
	json := "{\"kind\": \"ConfigMap\"}\n"
	input := []RenderedResourceSet{
		{Name: "j", Resources: []RenderedResource{{Filename: "cm.json", Rendered: json}}},
	}
	result := ReverseForDelete(input)
	if result[0].Resources[0].Rendered != "---\n"+json {
		t.Errorf("JSON file changed: %q", result[0].Resources[0].Rendered)
	}
}

func TestReverseForDeleteEmpty(t *testing.T) {
	result := ReverseForDelete([]RenderedResourceSet{})
	if len(result) != 0 {
		t.Errorf("Expected empty result, got %+v", result)
	}
}
