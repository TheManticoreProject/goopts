package parser

import (
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/TheManticoreProject/goopts/arguments"
)

// TestAddSubParserWithoutSetupSubParsing verifies that registering a subparser on a parser that
// never went through SetupSubParsing works. Before the fix it panicked with "assignment to entry
// in nil map", because only SetupSubParsing allocated the map that AddSubParser writes to.
func TestAddSubParserWithoutSetupSubParsing(t *testing.T) {
	ap := NewParser("test")

	sub := ap.AddSubParser("scan", "scan things")

	if sub == nil {
		t.Fatalf("expected AddSubParser to return a parser")
	}
	if got := len(ap.SubParsers.Parsers); got != 1 {
		t.Fatalf("expected 1 registered subparser, got %d", got)
	}
	if ap.SubParsers.Parsers["scan"] != sub {
		t.Fatalf("expected the returned parser to be registered under \"scan\"")
	}
	if !ap.SubParsers.Enabled {
		t.Fatalf("expected registering a subparser to enable subparsing, otherwise the subparser is silently ignored while parsing")
	}
}

// TestAddSubParserNestedWithoutSetupSubParsing verifies the nesting case: the parsers created by
// AddSubParser never go through SetupSubParsing, so before the fix no subparser could ever have a
// subparser of its own.
func TestAddSubParserNestedWithoutSetupSubParsing(t *testing.T) {
	var chosen string
	ap := NewParser("test")
	ap.SetupSubParsing("mode", &chosen, true)

	sub := ap.AddSubParser("scan", "scan things")
	nested := sub.AddSubParser("deep", "deep scan")

	if nested == nil {
		t.Fatalf("expected AddSubParser to return a parser")
	}
	if got := len(sub.SubParsers.Parsers); got != 1 {
		t.Fatalf("expected 1 subparser nested under \"scan\", got %d", got)
	}
	if sub.SubParsers.Parsers["deep"] != nested {
		t.Fatalf("expected the returned parser to be registered under \"deep\"")
	}
	if !sub.SubParsers.Enabled {
		t.Fatalf("expected nesting a subparser to enable subparsing on the parent subparser")
	}
}

// TestParseFromDispatchesWithoutSetupSubParsing verifies that a subparser registered without
// SetupSubParsing is actually dispatched to, and that the missing name pointer — SetupSubParsing is
// what binds one — does not cause a nil pointer dereference in ParseFrom.
//
// ParseFrom calls os.Exit on error, so the parse runs in a subprocess.
func TestParseFromDispatchesWithoutSetupSubParsing(t *testing.T) {
	if os.Getenv("GOOPTS_SUBPARSER_REGISTRATION_SUBPROCESS") == "1" {
		var host string
		ap := NewParser("test")
		ap.SetOptShowBannerOnRun(false)

		sub := ap.AddSubParser("scan", "scan things")
		if err := sub.NewStringArgument(&host, "-H", "--host", "", true, "host"); err != nil {
			os.Exit(3)
		}

		ap.ParsingState.SetRawArguments([]string{"test", "scan", "--host", "h1"})
		ap.ParseFrom(1, &ap.ParsingState)

		if host != "h1" {
			os.Exit(4)
		}
		os.Exit(0)
	}

	cmd := exec.Command(os.Args[0], "-test.run=TestParseFromDispatchesWithoutSetupSubParsing")
	cmd.Env = append(os.Environ(), "GOOPTS_SUBPARSER_REGISTRATION_SUBPROCESS=1")
	err := cmd.Run()

	if err == nil {
		return
	}
	exitErr, ok := err.(*exec.ExitError)
	if !ok {
		t.Fatalf("running the parse in a subprocess failed: %s", err)
	}
	switch exitErr.ExitCode() {
	case 1:
		t.Fatalf("expected the parse to succeed, but the parser reported errors and exited 1")
	case 2:
		t.Fatalf("the parse panicked")
	case 3:
		t.Fatalf("registering the subparser argument failed")
	case 4:
		t.Fatalf("expected --host of the \"scan\" subparser to be set to \"h1\"")
	default:
		t.Fatalf("unexpected exit code %d", exitErr.ExitCode())
	}
}

// TestParseFromDispatchesToNestedSubParser verifies dispatch two levels deep, where the
// intermediate parser was registered by AddSubParser and never had SetupSubParsing called on it.
func TestParseFromDispatchesToNestedSubParser(t *testing.T) {
	if os.Getenv("GOOPTS_SUBPARSER_NESTED_SUBPROCESS") == "1" {
		var chosen, target string
		ap := NewParser("test")
		ap.SetOptShowBannerOnRun(false)
		ap.SetupSubParsing("mode", &chosen, true)

		sub := ap.AddSubParser("scan", "scan things")
		nested := sub.AddSubParser("deep", "deep scan")
		if err := nested.NewStringArgument(&target, "-t", "--target", "", true, "target"); err != nil {
			os.Exit(3)
		}

		ap.ParsingState.SetRawArguments([]string{"test", "scan", "deep", "--target", "t1"})
		ap.ParseFrom(1, &ap.ParsingState)

		if chosen != "scan" {
			os.Exit(4)
		}
		if target != "t1" {
			os.Exit(5)
		}
		os.Exit(0)
	}

	cmd := exec.Command(os.Args[0], "-test.run=TestParseFromDispatchesToNestedSubParser")
	cmd.Env = append(os.Environ(), "GOOPTS_SUBPARSER_NESTED_SUBPROCESS=1")
	err := cmd.Run()

	if err == nil {
		return
	}
	exitErr, ok := err.(*exec.ExitError)
	if !ok {
		t.Fatalf("running the parse in a subprocess failed: %s", err)
	}
	switch exitErr.ExitCode() {
	case 1:
		t.Fatalf("expected the parse to succeed, but the parser reported errors and exited 1")
	case 2:
		t.Fatalf("the parse panicked")
	case 3:
		t.Fatalf("registering the nested subparser argument failed")
	case 4:
		t.Fatalf("expected the root subparser name to be recorded as \"scan\"")
	case 5:
		t.Fatalf("expected --target of the nested \"deep\" subparser to be set to \"t1\"")
	default:
		t.Fatalf("unexpected exit code %d", exitErr.ExitCode())
	}
}

func TestDuplicateSubparserKeepsExistingConfiguration(t *testing.T) {
	root := NewParser("")
	first := root.AddSubParser("inspect", "Inspect")
	if duplicate := root.AddSubParser("inspect", "Another description"); duplicate != first {
		t.Fatal("duplicate registration replaced the original parser")
	}
	var label string
	if err := first.NewStringArgument(&label, "", "label", "", false, ""); err != nil {
		t.Fatal(err)
	}
	root.ParseFrom(1, &ParsingState{RawArguments: []string{"demo", "inspect", "--label", "blue"}})
	if first.Banner != "Inspect" || label != "blue" {
		t.Fatalf("original parser configuration was lost: %q, %q", first.Banner, label)
	}
}

func TestReservedHelpAliasDoesNotResolveToSubparser(t *testing.T) {
	ap := NewParser("")
	var selected string
	ap.SetupSubParsing("command", &selected, true)
	if ap.AddSubParser("--help", "") != nil {
		t.Fatal("registered a reserved help alias")
	}
	child := ap.AddSubParser("-H", "Uppercase command")
	if ap.SubParsers.GetSubParser("-h") != nil || ap.SubParsers.GetSubParser("-H") != child {
		t.Fatal("reserved help alias and uppercase command were not distinguished")
	}
	ap.ParseFrom(1, &ParsingState{RawArguments: []string{"demo", "-H"}})
	if selected != "-H" {
		t.Fatalf("got command %q, want -H", selected)
	}
}

func TestParentOptionsBeforeSubcommand(t *testing.T) {
	ap := NewParser("")
	child := ap.AddSubParser("inspect", "")
	var parentLabel, childLabel string
	if err := ap.NewStringArgument(&parentLabel, "l", "label", "", true, ""); err != nil {
		t.Fatal(err)
	}
	if err := child.NewStringArgument(&childLabel, "l", "label", "", true, ""); err != nil {
		t.Fatal(err)
	}
	ap.ParseFrom(1, &ParsingState{RawArguments: []string{"demo", "--label=inspect", "inspect", "-l", "child"}})
	if parentLabel != "inspect" || childLabel != "child" {
		t.Fatalf("got parent %q and child %q", parentLabel, childLabel)
	}
}

func TestSubcommandCannotBypassParentRequiredOption(t *testing.T) {
	const name = "TestSubcommandCannotBypassParentRequiredOption"
	if os.Getenv("GOOPTS_TEST_PARSE_ERROR") != name {
		expectParseError(t, name, `Missing required argument "--label"`)
		return
	}
	ap := NewParser("")
	child := ap.AddSubParser("inspect", "")
	var parentLabel, childLabel string
	if err := ap.NewStringArgument(&parentLabel, "l", "label", "", true, ""); err != nil {
		t.Fatal(err)
	}
	if err := child.NewStringArgument(&childLabel, "l", "label", "", true, ""); err != nil {
		t.Fatal(err)
	}
	ap.ParseFrom(1, &ParsingState{RawArguments: []string{"demo", "inspect", "--label", "child"}})
}

func TestParentOptionCannotSatisfyChildRequirement(t *testing.T) {
	const name = "TestParentOptionCannotSatisfyChildRequirement"
	if os.Getenv("GOOPTS_TEST_PARSE_ERROR") != name {
		expectParseError(t, name, `Missing required argument "--label"`)
		return
	}
	ap := NewParser("")
	child := ap.AddSubParser("inspect", "")
	var parentLabel, childLabel string
	if err := ap.NewStringArgument(&parentLabel, "l", "label", "", true, ""); err != nil {
		t.Fatal(err)
	}
	if err := child.NewStringArgument(&childLabel, "l", "label", "", true, ""); err != nil {
		t.Fatal(err)
	}
	ap.ParseFrom(1, &ParsingState{RawArguments: []string{"demo", "--label", "parent", "inspect"}})
}

func TestChildHelpOmitsParentOptionValues(t *testing.T) {
	const name = "TestChildHelpOmitsParentOptionValues"
	if os.Getenv("GOOPTS_TEST_OUTPUT") != name {
		cmd := exec.Command(os.Args[0], "-test.run=^"+name+"$")
		cmd.Env = append(os.Environ(), "GOOPTS_TEST_OUTPUT="+name)
		out, err := cmd.CombinedOutput()
		if err != nil || !strings.Contains(string(out), "Usage: demo inspect") || strings.Contains(string(out), "parent-value") {
			t.Fatalf("unexpected help output: %v\n%s", err, out)
		}
		return
	}
	ap := NewParser("")
	ap.AddSubParser("inspect", "")
	var label string
	if err := ap.NewStringArgument(&label, "l", "label", "", false, ""); err != nil {
		t.Fatal(err)
	}
	ap.ParseFrom(1, &ParsingState{RawArguments: []string{"demo", "--label", "parent-value", "inspect", "--help"}})
}

type commandRewriteOption struct{ arguments.StringArgument }

func (arg *commandRewriteOption) Consume(input []string) ([]string, error) {
	input[2], input[3] = "inspect", "--verbose"
	return input[2:], nil
}

func TestDispatchUsesRewrittenTailAndLocalPresence(t *testing.T) {
	ap := NewParser("")
	child := ap.AddSubParser("inspect", "")
	var rewritten string
	rewrite := &commandRewriteOption{}
	rewrite.Init(&rewritten, "", "rewrite", "", false, "")
	var rootDryRun, childDryRun, verbose bool
	for _, err := range []error{
		ap.Register(rewrite),
		ap.NewBoolArgument(&rootDryRun, "", "dry-run", false, ""),
		child.NewBoolArgument(&childDryRun, "", "dry-run", false, ""),
		child.NewBoolArgument(&verbose, "", "verbose", false, ""),
	} {
		if err != nil {
			t.Fatal(err)
		}
	}
	ap.ParseFrom(1, &ParsingState{RawArguments: []string{"demo", "--dry-run", "--rewrite=x", "command-alias", "--verbose-alias"}})
	if !verbose || !child.ArgumentIsPresent("--verbose") || childDryRun || child.ArgumentIsPresent("--dry-run") || !ap.ArgumentIsPresent("--dry-run") {
		t.Fatal("dispatch did not preserve the rewritten tail or option scope")
	}
}

func TestParentOptionCannotBeShadowedBySubcommand(t *testing.T) {
	const name = "TestParentOptionCannotBeShadowedBySubcommand"
	if os.Getenv("GOOPTS_TEST_PARSE_ERROR") != name {
		expectParseError(t, name, `Option alias "--select" conflicts with a subparser name.`)
		return
	}
	ap := NewParser("")
	ap.AddSubParser("--select", "")
	var selectMode bool
	if err := ap.NewBoolArgument(&selectMode, "", "select", false, ""); err != nil {
		t.Fatal(err)
	}
	ap.ParseFrom(1, &ParsingState{RawArguments: []string{"demo", "--select"}})
}

func TestSubparserDispatchPreservesRawArgumentsAtOffset(t *testing.T) {
	ap := NewParser("")
	ap.AddSubParser("inspect", "")
	var label string
	if err := ap.NewStringArgument(&label, "", "label", "", true, ""); err != nil {
		t.Fatal(err)
	}
	state := ParsingState{RawArguments: []string{"demo", "prefix", "--label", "value", "inspect"}}
	ap.ParseFrom(2, &state)
	if state.RawArguments[2] != "--label" || label != "value" {
		t.Fatalf("unexpected raw arguments or binding: %q, %q", state.RawArguments, label)
	}
}
