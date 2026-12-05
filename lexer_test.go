package yql_elastic

import (
	"encoding/json"
	"math/rand/v2"
	"strings"
	"testing"
)

// source renders the parsed query as JSON so two parses can be compared.
func source(t *testing.T, q string) string {
	t.Helper()
	parsed, err := Parse(q, WithDefaultFields([]string{"events.summary"}))
	if err != nil {
		t.Fatalf("Parse(%q): %v", q, err)
	}
	src, err := parsed.Source()
	if err != nil {
		t.Fatalf("Source(%q): %v", q, err)
	}
	out, err := json.Marshal(src)
	if err != nil {
		t.Fatalf("Marshal(%q): %v", q, err)
	}
	return string(out)
}

// A newline before `+field:` must keep `+` as the Must operator.
func TestNewlineBeforeMustTerm(t *testing.T) {
	q := "+(country:\"Aruba\" country:\"Netherlands\")\n+plugin:MitelMiCollabPlugin"
	got := source(t, q)
	if strings.Contains(got, `"+plugin"`) {
		t.Fatalf("newline leaked into the field name: %s", got)
	}
	if strings.Contains(got, `"should":{"match":{"plugin"`) {
		t.Fatalf("plugin term became a Should clause: %s", got)
	}
	want := source(t, strings.ReplaceAll(q, "\n", " "))
	if got != want {
		t.Fatalf("newline query differs from space query\n got: %s\nwant: %s",
			got, want)
	}
}

func TestWhitespaceSeparators(t *testing.T) {
	terms := []string{
		`+plugin:MitelMiCollabPlugin`,
		`+(country:"Aruba" country:"The Netherlands")`,
		`-host:example.com`,
		`freetext`,
		`"quoted phrase"`,
		`port:>80`,
	}
	want := source(t, strings.Join(terms, " "))
	for name, sep := range map[string]string{
		"tab":     "\t",
		"newline": "\n",
		"crlf":    "\r\n",
		"mixed":   " \n\t  ",
		"nbsp":    " ",
	} {
		t.Run(name, func(t *testing.T) {
			if got := source(t, strings.Join(terms, sep)); got != want {
				t.Errorf("separator %q\n got: %s\nwant: %s", sep, got, want)
			}
		})
	}
}

func TestLeadingAndTrailingWhitespace(t *testing.T) {
	want := source(t, "+plugin:A -country:B")
	if got := source(t, "\n\t +plugin:A -country:B \r\n"); got != want {
		t.Fatalf("\n got: %s\nwant: %s", got, want)
	}
}

func TestNewlinesInsideGroup(t *testing.T) {
	want := source(t, `+(country:"Aruba" country:"Curacao") +plugin:A`)
	got := source(t, "+(\n\tcountry:\"Aruba\"\n\tcountry:\"Curacao\"\n)\n+plugin:A")
	if got != want {
		t.Fatalf("\n got: %s\nwant: %s", got, want)
	}
}

// Whitespace inside quotes belongs to the phrase and must not split it.
func TestQuotedPhraseKeepsSpaces(t *testing.T) {
	got := source(t, `+country:"Bonaire, Sint Eustatius, and Saba"`)
	if !strings.Contains(got, `"query":"Bonaire, Sint Eustatius, and Saba"`) {
		t.Fatalf("phrase was split: %s", got)
	}
}

// Property: the parse is invariant under the choice of whitespace run
// between terms, so it equals the parse of the single-space join.
func TestWhitespaceInvariance(t *testing.T) {
	pool := []string{
		`+plugin:A`, `-plugin:B`, `country:"The Netherlands"`, `word`,
		`+(a:1 b:2)`, `-(c:"x y" +d:3)`, `port:>10`, `ip:<5`, `host:=h`,
		`"a phrase"`, `field:~re.*`,
	}
	spaces := []string{" ", "\t", "\n", "\r\n", "\v", "\f", " ", " "}
	rng := rand.New(rand.NewPCG(1, 2))
	for i := 0; i < 500; i++ {
		n := 1 + rng.IntN(6)
		terms := make([]string, n)
		for j := range terms {
			terms[j] = pool[rng.IntN(len(pool))]
		}
		var b strings.Builder
		for j, term := range terms {
			if j > 0 {
				for k := 1 + rng.IntN(3); k > 0; k-- {
					b.WriteString(spaces[rng.IntN(len(spaces))])
				}
			}
			b.WriteString(term)
		}
		q := b.String()
		if got, want := source(t, q), source(t, strings.Join(terms, " ")); got != want {
			t.Fatalf("query %q\n got: %s\nwant: %s", q, got, want)
		}
	}
}
