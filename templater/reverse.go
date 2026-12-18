// Copyright (C) 2026  Ken Key
//
// This file is part of Kontemplate.
//
// Kontemplate is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This file contains the helpers that put rendered resources into reverse
// order for 'kontemplate delete', so that resources are removed in the
// opposite order to the one in which they were created.

package templater

import (
	"regexp"
	"strings"
)

// documentSeparator matches a YAML document start marker: "---" at the start
// of a line, followed by whitespace or the end of the line.  A "---" at column
// 0 cannot occur inside a YAML scalar, and block scalar content is always
// indented, so a match is always a real document boundary.
var documentSeparator = regexp.MustCompile(`^---(\s|$)`)

// SplitDocuments splits a rendered template into its YAML documents.
//
// Each returned document ends in a newline.  A document that was preceded by a
// separator line keeps that line (for example "--- # comment") at its start;
// the first document of a file that has no leading separator has none.
// Documents with nothing but blank lines and comments are dropped, as kubectl
// ignores them anyway.  Input without any separator (a JSON file, or a single
// YAML document) comes back as one document.
func SplitDocuments(rendered string) []string {
	lines := strings.SplitAfter(rendered, "\n")
	documents := make([]string, 0)
	var current strings.Builder

	flush := func() {
		if hasContent(current.String()) {
			doc := current.String()
			if !strings.HasSuffix(doc, "\n") {
				doc += "\n"
			}
			documents = append(documents, doc)
		}
		current.Reset()
	}

	for _, line := range lines {
		if line == "" {
			continue
		}
		if documentSeparator.MatchString(line) {
			flush()
		}
		current.WriteString(line)
	}
	flush()

	return documents
}

// hasContent reports whether a document contains anything other than blank
// lines, comments, and its own leading separator line.
func hasContent(doc string) bool {
	for i, line := range strings.Split(doc, "\n") {
		trimmed := strings.TrimSpace(line)
		if i == 0 && documentSeparator.MatchString(line) {
			continue
		}
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		return true
	}
	return false
}

// joinDocuments joins documents into one YAML stream, putting an explicit
// separator line in front of every document that does not already start
// with one.
func joinDocuments(documents []string) string {
	var b strings.Builder
	for _, doc := range documents {
		if !documentSeparator.MatchString(doc) {
			b.WriteString("---\n")
		}
		b.WriteString(doc)
	}
	return b.String()
}

// ReverseForDelete returns a copy of the rendered resource sets in reverse
// order at all three levels: the resource sets themselves, the files in each
// set, and the YAML documents in each file.  The input is not modified.  The
// Name and Args of each set are carried over unchanged, and empty resource
// sets are kept so that the usual warning for them is still printed.
func ReverseForDelete(sets []RenderedResourceSet) []RenderedResourceSet {
	reversed := make([]RenderedResourceSet, 0, len(sets))

	for i := len(sets) - 1; i >= 0; i-- {
		set := sets[i]
		resources := make([]RenderedResource, 0, len(set.Resources))

		for j := len(set.Resources) - 1; j >= 0; j-- {
			r := set.Resources[j]
			documents := SplitDocuments(r.Rendered)
			for a, b := 0, len(documents)-1; a < b; a, b = a+1, b-1 {
				documents[a], documents[b] = documents[b], documents[a]
			}
			resources = append(resources, RenderedResource{
				Filename: r.Filename,
				Rendered: joinDocuments(documents),
			})
		}

		var args []string
		if set.Args != nil {
			args = append([]string{}, set.Args...)
		}

		reversed = append(reversed, RenderedResourceSet{
			Name:      set.Name,
			Resources: resources,
			Args:      args,
		})
	}

	return reversed
}
