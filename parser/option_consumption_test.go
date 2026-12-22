package parser

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

func expectParseError(t *testing.T, name, want string) {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^"+name+"$")
	cmd.Env = append(os.Environ(), "GOOPTS_TEST_PARSE_ERROR="+name)
	out, err := cmd.CombinedOutput()
	if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 1 || !strings.Contains(string(out), want) {
		t.Fatalf("want exit 1 with %q, got %v and %s", want, err, out)
	}
}

func TestMissingOptionValue(t *testing.T) {
	const name = "TestMissingOptionValue"
	if os.Getenv("GOOPTS_TEST_PARSE_ERROR") != name {
		expectParseError(t, name, `Missing value for argument "--label".`)
		return
	}
	ap := NewParser("")
	var label string
	if err := ap.NewStringArgument(&label, "", "--label", "fallback", false, ""); err != nil {
		t.Fatal(err)
	}
	ap.ParsingState.SetRawArguments([]string{"demo", "--label"})
	ap.ParseFrom(1, &ap.ParsingState)
}

func TestUnclaimedOptionOperand(t *testing.T) {
	const name = "TestUnclaimedOptionOperand"
	if os.Getenv("GOOPTS_TEST_PARSE_ERROR") != name {
		expectParseError(t, name, `Unexpected argument "extra".`)
		return
	}
	ap := NewParser("")
	var verbose bool
	if err := ap.NewBoolArgument(&verbose, "-v", "--verbose", false, ""); err != nil {
		t.Fatal(err)
	}
	ap.ParsingState.SetRawArguments([]string{"demo", "--verbose", "extra"})
	ap.ParseFrom(1, &ap.ParsingState)
}

func TestAttachedBooleanValueIsRejected(t *testing.T) {
	const name = "TestAttachedBooleanValueIsRejected"
	if os.Getenv("GOOPTS_TEST_PARSE_ERROR") != name {
		expectParseError(t, name, `Boolean argument "--verbose" does not take a value.`)
		return
	}
	ap := NewParser("")
	var verbose bool
	if err := ap.NewBoolArgument(&verbose, "-v", "--verbose", false, ""); err != nil {
		t.Fatal(err)
	}
	ap.ParsingState.SetRawArguments([]string{"demo", "--verbose=false"})
	ap.ParseFrom(1, &ap.ParsingState)
}
