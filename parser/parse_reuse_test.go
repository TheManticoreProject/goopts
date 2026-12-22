package parser

import (
	"os"
	"testing"

	"github.com/TheManticoreProject/goopts/arguments"
)

func TestRequiredFlagDoesNotCarryOver(t *testing.T) {
	const name = "TestRequiredFlagDoesNotCarryOver"
	if os.Getenv("GOOPTS_TEST_PARSE_ERROR") != name {
		expectParseError(t, name, `Missing required argument "--label"`)
		return
	}
	ap := NewParser("")
	var label string
	if err := ap.NewStringArgument(&label, "l", "label", "fallback", true, ""); err != nil {
		t.Fatal(err)
	}
	ap.ParsingState.SetRawArguments([]string{"demo", "--label", "blue"})
	ap.ParseFrom(1, &ap.ParsingState)
	ap.ParsingState.SetRawArguments([]string{"demo"})
	ap.ParseFrom(1, &ap.ParsingState)
}

func TestParsedEntriesDoNotCarryOver(t *testing.T) {
	ap := NewParser("")
	var label string
	if err := ap.NewStringArgument(&label, "l", "label", "fallback", false, ""); err != nil {
		t.Fatal(err)
	}
	ap.ParsingState.SetRawArguments([]string{"demo", "--label", "blue"})
	ap.ParseFrom(1, &ap.ParsingState)
	ap.ParsingState.SetRawArguments([]string{"demo"})
	ap.ParseFrom(1, &ap.ParsingState)
	if label != "fallback" || ap.ArgumentIsPresent("--label") || len(ap.ParsingState.ParsedArguments.LongNameToArgument) != 0 {
		t.Fatalf("previous invocation left results behind: %#v", ap.ParsingState.ParsedArguments)
	}
}

type sentinelArgument struct {
	arguments.StringArgument
}

func (arg *sentinelArgument) IsPresent() bool {
	return arg.StringArgument.IsPresent() && arg.GetValue() != "auto"
}

func TestRequiredCustomOptionCanReportUnset(t *testing.T) {
	const name = "TestRequiredCustomOptionCanReportUnset"
	if os.Getenv("GOOPTS_TEST_PARSE_ERROR") != name {
		expectParseError(t, name, `Missing required argument "--label"`)
		return
	}
	ap := NewParser("")
	var label string
	arg := &sentinelArgument{}
	arg.Init(&label, "", "label", "", true, "")
	if err := ap.Register(arg); err != nil {
		t.Fatal(err)
	}
	ap.ParseFrom(1, &ParsingState{RawArguments: []string{"demo", "--label=auto"}})
}
