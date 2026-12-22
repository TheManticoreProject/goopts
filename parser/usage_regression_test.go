package parser

import (
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/TheManticoreProject/goopts/arguments"
)

func expectOutput(t *testing.T, name string, wanted ...string) {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^"+name+"$")
	cmd.Env = append(os.Environ(), "GOOPTS_TEST_OUTPUT="+name)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("parser subprocess: %v\n%s", err, out)
	}
	for _, want := range wanted {
		if !strings.Contains(string(out), want) {
			t.Fatalf("missing %q in output:\n%s", want, out)
		}
	}
}

func TestUsageAndTreeWithoutDefaultGroup(t *testing.T) {
	const name = "TestUsageAndTreeWithoutDefaultGroup"
	if os.Getenv("GOOPTS_TEST_OUTPUT") != name {
		expectOutput(t, name, "<target>", "--named", "Arguments (0)")
		return
	}
	ap := NewParser("")
	var target string
	if err := ap.NewStringPositionalArgument(&target, "target", ""); err != nil {
		t.Fatal(err)
	}
	group, err := ap.NewArgumentGroup("Options")
	if err != nil {
		t.Fatal(err)
	}
	var named bool
	if err := group.NewBoolArgument(&named, "", "named", false, ""); err != nil {
		t.Fatal(err)
	}
	ap.UsageFrom(1, &ParsingState{RawArguments: []string{"demo"}})
	ap.PrintArgumentTree()
}

func TestUsageForEmptySubparserCollection(t *testing.T) {
	const name = "TestUsageForEmptySubparserCollection"
	if os.Getenv("GOOPTS_TEST_OUTPUT") != name {
		expectOutput(t, name, "Usage: demo [--verbose]")
		return
	}
	ap := NewParser("")
	var selected string
	ap.SetupSubParsing("command", &selected, false)
	var verbose bool
	if err := ap.NewBoolArgument(&verbose, "v", "verbose", false, ""); err != nil {
		t.Fatal(err)
	}
	ap.ParseFrom(1, &ParsingState{RawArguments: []string{"demo", "--help"}})
}

func TestHelpBannerWithoutRunBanner(t *testing.T) {
	const name = "TestHelpBannerWithoutRunBanner"
	if os.Getenv("GOOPTS_TEST_OUTPUT") != name {
		expectOutput(t, name, "Example banner\n\nUsage: demo")
		return
	}
	ap := NewParser("Example banner")
	ap.SetOptShowBannerOnHelp(true)
	ap.ParseFrom(1, &ParsingState{RawArguments: []string{"demo", "-h"}})
}

func TestUsageIncludesPositionalDescription(t *testing.T) {
	const name = "TestUsageIncludesPositionalDescription"
	if os.Getenv("GOOPTS_TEST_OUTPUT") != name {
		expectOutput(t, name, "<target>  destination hostname")
		return
	}
	ap := NewParser("")
	var target string
	if err := ap.NewStringPositionalArgument(&target, "target", "destination hostname"); err != nil {
		t.Fatal(err)
	}
	ap.UsageFrom(1, &ParsingState{RawArguments: []string{"demo"}})
}

func TestUsageIncludesCustomOptionAliases(t *testing.T) {
	type customOption struct{ arguments.StringArgument }
	var value string
	arg := &customOption{}
	arg.Init(&value, "l", "label", "", false, "")
	if got := generateArgumentForUsageLine(arg); got != "[--label]" {
		t.Fatalf("optional custom option: got %q", got)
	}
	arg.Init(&value, "l", "", "", true, "")
	if got := generateArgumentForUsageLine(arg); got != "-l" {
		t.Fatalf("required custom option: got %q", got)
	}
}

func TestUsageReflectsMutuallyExclusiveGroups(t *testing.T) {
	const name = "TestUsageReflectsMutuallyExclusiveGroups"
	if os.Getenv("GOOPTS_TEST_OUTPUT") != name {
		expectOutput(t, name, "Usage: demo (--a <string> | --b <string>) [--x | --y]")
		return
	}
	ap := NewParser("")
	choice, err := ap.NewRequiredMutuallyExclusiveArgumentGroup("")
	if err != nil {
		t.Fatal(err)
	}
	optional, err := ap.NewNotRequiredMutuallyExclusiveArgumentGroup("Output")
	if err != nil {
		t.Fatal(err)
	}
	var a, b string
	var x, y bool
	for _, err := range []error{
		choice.NewStringArgument(&a, "", "a", "", true, ""),
		choice.NewStringArgument(&b, "", "b", "", true, ""),
		optional.NewBoolArgument(&x, "", "x", false, ""),
		optional.NewBoolArgument(&y, "", "y", false, ""),
	} {
		if err != nil {
			t.Fatal(err)
		}
	}
	ap.UsageFrom(1, &ParsingState{RawArguments: []string{"demo"}})
}
