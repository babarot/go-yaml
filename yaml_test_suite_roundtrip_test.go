//go:build !windows

package yaml_test

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"testing"

	"github.com/goccy/go-yaml"
	"github.com/goccy/go-yaml/parser"
	"github.com/goccy/go-yaml/testdata/yaml-test-suite"
)

// The yaml-test-suite inputs that do not round-trip today, in each parse mode.
// Keep the lists exact: a fix that makes an input round-trip removes it, and
// an input missing from a list must keep round-tripping.
var (
	// roundTripValueFailures lists the inputs whose value changes when the
	// parsed file is written back with String.
	roundTripValueFailures = []string{
		"aliases-in-implicit-block-mapping",
		"literal-modifers/02",
		"literal-modifers/03",
		"multiline-scalar-at-top-level",
		"multiline-scalar-at-top-level-1-3",
		"spec-example-6-1-indentation-spaces",
		"spec-example-6-11-multi-line-comments",
		"spec-example-6-9-separated-comment",
		"spec-example-7-12-plain-lines",
		"spec-example-7-9-single-quoted-lines",
		"spec-example-7-9-single-quoted-lines-1-3",
		"spec-example-8-1-block-scalar-header",
		"spec-example-8-17-explicit-block-mapping-entries",
		"spec-example-9-5-directives-documents",
		"trailing-line-of-spaces/01",
		"trailing-whitespace-in-streams/00",
		"various-empty-or-newline-only-quoted-strings",
		"whitespace-around-colon-in-mappings",
		"zero-indented-block-scalar",
		"zero-indented-block-scalar-with-line-that-looks-like-a-comment",
	}

	// roundTripNotIdempotent lists the inputs for which writing the parsed
	// file back is not idempotent: parsing the output and writing it again
	// gives a different text.
	roundTripNotIdempotent = []string{
		"aliases-in-implicit-block-mapping",
		"document-end-marker",
		"literal-modifers/02",
		"literal-modifers/03",
		"multiline-scalar-at-top-level",
		"multiline-scalar-at-top-level-1-3",
		"spec-example-2-24-global-tags",
		"spec-example-6-1-indentation-spaces",
		"spec-example-7-11-plain-implicit-keys",
		"spec-example-7-12-plain-lines",
		"spec-example-7-14-flow-sequence-entries",
		"spec-example-7-19-single-pair-flow-mappings",
		"spec-example-7-20-single-pair-explicit-entry",
		"spec-example-7-4-double-quoted-implicit-keys",
		"spec-example-7-8-single-quoted-implicit-keys",
		"spec-example-7-9-single-quoted-lines",
		"spec-example-7-9-single-quoted-lines-1-3",
		"spec-example-8-17-explicit-block-mapping-entries",
		"spec-example-8-20-block-node-types",
		"spec-example-8-22-block-collection-nodes",
		"spec-example-9-5-directives-documents",
		"tags-for-block-objects",
		"various-empty-or-newline-only-quoted-strings",
		"various-location-of-anchors-in-flow-sequence",
		"whitespace-around-colon-in-mappings",
		"zero-indented-block-scalar",
		"zero-indented-block-scalar-with-line-that-looks-like-a-comment",
	}

	// roundTripValueFailuresWithoutComments and
	// roundTripNotIdempotentWithoutComments are the same lists for files
	// parsed without parser.ParseComments.
	roundTripValueFailuresWithoutComments = []string{
		"aliases-in-implicit-block-mapping",
		"literal-modifers/02",
		"literal-modifers/03",
		"multiline-scalar-at-top-level",
		"multiline-scalar-at-top-level-1-3",
		"spec-example-7-12-plain-lines",
		"spec-example-7-9-single-quoted-lines",
		"spec-example-7-9-single-quoted-lines-1-3",
		"spec-example-8-1-block-scalar-header",
		"spec-example-8-17-explicit-block-mapping-entries",
		"spec-example-8-5-chomping-trailing-lines",
		"spec-example-9-5-directives-documents",
		"trailing-line-of-spaces/01",
		"trailing-whitespace-in-streams/00",
		"various-empty-or-newline-only-quoted-strings",
		"whitespace-around-colon-in-mappings",
		"zero-indented-block-scalar",
		"zero-indented-block-scalar-with-line-that-looks-like-a-comment",
	}

	roundTripNotIdempotentWithoutComments = []string{
		"aliases-in-implicit-block-mapping",
		"comment-and-document-end-marker",
		"document-end-marker",
		"literal-modifers/02",
		"literal-modifers/03",
		"multiline-scalar-at-top-level",
		"multiline-scalar-at-top-level-1-3",
		"spec-example-2-24-global-tags",
		"spec-example-6-1-indentation-spaces",
		"spec-example-7-11-plain-implicit-keys",
		"spec-example-7-12-plain-lines",
		"spec-example-7-14-flow-sequence-entries",
		"spec-example-7-19-single-pair-flow-mappings",
		"spec-example-7-20-single-pair-explicit-entry",
		"spec-example-7-4-double-quoted-implicit-keys",
		"spec-example-7-8-single-quoted-implicit-keys",
		"spec-example-7-9-single-quoted-lines",
		"spec-example-7-9-single-quoted-lines-1-3",
		"spec-example-8-17-explicit-block-mapping-entries",
		"spec-example-8-20-block-node-types",
		"spec-example-8-22-block-collection-nodes",
		"spec-example-9-5-directives-documents",
		"tags-for-block-objects",
		"various-empty-or-newline-only-quoted-strings",
		"various-location-of-anchors-in-flow-sequence",
		"whitespace-around-colon-in-mappings",
		"zero-indented-block-scalar",
		"zero-indented-block-scalar-with-line-that-looks-like-a-comment",
	}
)

// TestYAMLTestSuiteRoundTrip checks that parsing a document and writing it back
// with String keeps its value, and that doing it again changes nothing.
func TestYAMLTestSuiteRoundTrip(t *testing.T) {
	tests, err := yamltestsuite.TestSuites()
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []struct {
		name          string
		mode          parser.Mode
		valueFailures []string
		notIdempotent []string
	}{
		{"with comments", parser.ParseComments, roundTripValueFailures, roundTripNotIdempotent},
		{"without comments", 0, roundTripValueFailuresWithoutComments, roundTripNotIdempotentWithoutComments},
	} {
		t.Run(mode.name, func(t *testing.T) {
			testRoundTrip(t, tests, mode.mode, nameSet(mode.valueFailures), nameSet(mode.notIdempotent))
		})
	}
}

func testRoundTrip(t *testing.T, tests []*yamltestsuite.TestSuite, mode parser.Mode, valueFailures, notIdempotent map[string]struct{}) {
	var checked int
	for _, test := range tests {
		if test.Error {
			continue
		}
		f, err := parser.ParseBytes(test.InYAML, mode)
		if err != nil {
			continue
		}
		want, err := decodeAll(test.InYAML)
		if err != nil {
			continue
		}
		checked++
		t.Run(test.Name, func(t *testing.T) {
			out := f.String()

			got, err := decodeAll([]byte(out))
			keeps := err == nil && got == want
			if _, known := valueFailures[test.Name]; known {
				if keeps {
					t.Errorf("the value now round-trips: remove %q from the list of value failures", test.Name)
				}
			} else if !keeps {
				t.Errorf("the value changed when written back\n[input]\n%s\n[output]\n%s\n[want]\n%s\n[got]\n%s\n[err]\n%v", test.InYAML, out, want, got, err)
			}

			idempotent := false
			if f2, err := parser.ParseBytes([]byte(out), mode); err == nil {
				idempotent = f2.String() == out
			}
			if _, known := notIdempotent[test.Name]; known {
				if idempotent {
					t.Errorf("writing back is now idempotent: remove %q from the list of inputs that are not", test.Name)
				}
			} else if !idempotent {
				t.Errorf("writing back is not idempotent\n[input]\n%s\n[output]\n%s", test.InYAML, out)
			}
		})
	}
	t.Logf("checked %d inputs", checked)
}

func nameSet(names []string) map[string]struct{} {
	m := make(map[string]struct{}, len(names))
	for _, name := range names {
		m[name] = struct{}{}
	}
	return m
}

// decodeAll decodes every document in src and formats the values, so that two
// streams can be compared as strings (NaN included).
func decodeAll(src []byte) (string, error) {
	dec := yaml.NewDecoder(bytes.NewReader(src))
	var docs []any
	for {
		var v any
		if err := dec.Decode(&v); err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return "", err
		}
		docs = append(docs, v)
	}
	return fmt.Sprintf("%#v", docs), nil
}
