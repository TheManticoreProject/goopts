package parser

import (
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/TheManticoreProject/goopts/arguments"
)

func TestStringOptionValuesAreOpaque(t *testing.T) {
	cases := []struct {
		name     string
		args     []string
		password string
		help     bool
	}{
		{name: "attached_help", args: []string{"--password=--help"}, password: "--help"},
		{name: "separate_help", args: []string{"-p", "-h"}, password: "-h"},
		{name: "attached_long_flag", args: []string{"--password=--domain", "other"}, password: "--domain"},
		{name: "separate_short_flag", args: []string{"--password", "-d", "other"}, password: "-d"},
		{name: "attached_equals", args: []string{"-p=--domain=other=more"}, password: "--domain=other=more"},
		{name: "separate_equals", args: []string{"--password", "--domain=other=more"}, password: "--domain=other=more"},
		{name: "empty_value", args: []string{"--password="}},
		{name: "standalone_help", args: []string{"--password=some-value", "--help"}, help: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// ParseFrom exits the process for help or errors. A passing value case
			// must return from ParseFrom and finish the subtest.
			if os.Getenv("GOOPTS_OPAQUE_VALUE_SUBPROCESS") != "1" {
				cmd := exec.Command(os.Args[0], "-test.v", "-test.run=^TestStringOptionValuesAreOpaque$/^"+tc.name+"$")
				cmd.Env = append(os.Environ(), "GOOPTS_OPAQUE_VALUE_SUBPROCESS=1")
				out, err := cmd.CombinedOutput()
				if err != nil {
					t.Fatalf("parser subprocess failed: %v\n%s", err, out)
				}
				if tc.help != strings.Contains(string(out), "Usage:") ||
					(!tc.help && !strings.Contains(string(out), "--- PASS:")) {
					t.Fatalf("unexpected parser output:\n%s", out)
				}
				return
			}

			var password, domain string
			var verbose bool
			ap := NewParser("test")
			ap.SetOptShowBannerOnRun(false)
			if err := ap.NewStringArgument(&password, "-p", "--password", "default", true, "password"); err != nil {
				t.Fatal(err)
			}
			if err := ap.NewStringArgument(&domain, "-d", "--domain", "", false, "domain"); err != nil {
				t.Fatal(err)
			}
			if err := ap.NewBoolArgument(&verbose, "-v", "--verbose", false, "verbose"); err != nil {
				t.Fatal(err)
			}
			args := append([]string{"test", "--domain", "original"}, tc.args...)
			ap.ParsingState.SetRawArguments(append(args, "--verbose"))
			ap.ParseFrom(1, &ap.ParsingState)
			if tc.help {
				t.Fatal("expected standalone help to exit")
			}
			if password != tc.password || domain != "original" || !verbose {
				t.Fatalf("got password %q, domain %q, verbose %t; want %q, original, true", password, domain, verbose, tc.password)
			}
		})
	}
}

type retainingArgument struct {
	arguments.StringArgument
	words []string
}

func (arg *retainingArgument) Consume(input []string) ([]string, error) {
	arg.words = input[1:3]
	return input[3:], nil
}

func TestAttachedValuePreservesEarlierConsumedSlice(t *testing.T) {
	ap := NewParser("")
	var ignored, label string
	words := &retainingArgument{}
	words.Init(&ignored, "", "--words", "", false, "")
	if err := ap.Register(words); err != nil {
		t.Fatal(err)
	}
	if err := ap.NewStringArgument(&label, "", "--label", "", false, ""); err != nil {
		t.Fatal(err)
	}
	ap.ParsingState.SetRawArguments([]string{"demo", "--words", "one", "two", "--label=blue"})
	ap.ParseFrom(1, &ap.ParsingState)
	if !slices.Equal(words.words, []string{"one", "two"}) || label != "blue" {
		t.Fatalf("got words %q and label %q", words.words, label)
	}
}

type rewritingArgument struct {
	arguments.StringArgument
}

func (arg *rewritingArgument) Consume(input []string) ([]string, error) {
	input[2] = "--label"
	return input[2:], nil
}

func TestAttachedValuePreservesConsumerEdits(t *testing.T) {
	ap := NewParser("")
	var ignored, label string
	rewrite := &rewritingArgument{}
	rewrite.Init(&ignored, "", "--rewrite", "", false, "")
	if err := ap.Register(rewrite); err != nil {
		t.Fatal(err)
	}
	if err := ap.NewStringArgument(&label, "", "--label", "", false, ""); err != nil {
		t.Fatal(err)
	}
	ap.ParsingState.SetRawArguments([]string{"demo", "--rewrite=x", "--alias", "blue"})
	ap.ParseFrom(1, &ap.ParsingState)
	if label != "blue" {
		t.Fatalf("got label %q, want blue", label)
	}
}
