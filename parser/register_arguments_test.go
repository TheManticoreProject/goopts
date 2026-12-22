package parser

import (
	"github.com/TheManticoreProject/goopts/arguments"
	"os"
	"testing"

	"github.com/TheManticoreProject/goopts/argumentgroup"
)

func TestRegisterBoolArgument(t *testing.T) {
	ap := &ArgumentsParser{}
	ap.Groups = make(map[string]*argumentgroup.ArgumentGroup)

	var boolArg bool
	err := ap.NewBoolArgument(&boolArg, "-b", "--bool", false, "A boolean argument")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(ap.Groups[""].Arguments) != 1 {
		t.Errorf("Expected 1 argument, got %d", len(ap.Groups[""].Arguments))
	}

	if _, exists := ap.Groups[""].ShortNameToArgument["-b"]; !exists {
		t.Errorf("Expected short name '-b' to be registered")
	}

	if _, exists := ap.Groups[""].LongNameToArgument["--bool"]; !exists {
		t.Errorf("Expected long name '--bool' to be registered")
	}

	// Test duplicate registration
	err = ap.NewBoolArgument(&boolArg, "-b", "--bool", true, "Another boolean argument")
	if err == nil {
		t.Fatalf("Expected an error for duplicate short name, got none")
	}
}

func TestRegisterStringArgument(t *testing.T) {
	ap := &ArgumentsParser{}
	ap.Groups = make(map[string]*argumentgroup.ArgumentGroup)

	var stringArg string
	err := ap.NewStringArgument(&stringArg, "-u", "--username", "defaultUser", false, "Username argument")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(ap.Groups[""].Arguments) != 1 {
		t.Errorf("Expected 1 argument, got %d", len(ap.Groups[""].Arguments))
	}

	if _, exists := ap.Groups[""].ShortNameToArgument["-u"]; !exists {
		t.Errorf("Expected short name '-u' to be registered")
	}

	if _, exists := ap.Groups[""].LongNameToArgument["--username"]; !exists {
		t.Errorf("Expected long name '--username' to be registered")
	}

	// Test duplicate registration
	err = ap.NewStringArgument(&stringArg, "-u", "--username", "newUser", false, "Another username argument")
	if err == nil {
		t.Fatalf("Expected an error for duplicate short name, got none")
	}
}

func TestRegisterIntArgument(t *testing.T) {
	ap := &ArgumentsParser{}
	ap.Groups = make(map[string]*argumentgroup.ArgumentGroup)

	var intArg int
	err := ap.NewIntArgument(&intArg, "-i", "--integer", 42, false, "Integer argument")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(ap.Groups[""].Arguments) != 1 {
		t.Errorf("Expected 1 argument, got %d", len(ap.Groups[""].Arguments))
	}

	if _, exists := ap.Groups[""].ShortNameToArgument["-i"]; !exists {
		t.Errorf("Expected short name '-i' to be registered")
	}

	if _, exists := ap.Groups[""].LongNameToArgument["--integer"]; !exists {
		t.Errorf("Expected long name '--integer' to be registered")
	}

	// Test duplicate registration
	err = ap.NewIntArgument(&intArg, "-i", "--integer", 99, false, "Another integer argument")
	if err == nil {
		t.Fatalf("Expected an error for duplicate short name, got none")
	}
}

func TestDuplicateLongAliasDoesNotReserveShortAlias(t *testing.T) {
	ap := NewParser("")
	group, err := ap.NewArgumentGroup("options")
	if err != nil {
		t.Fatal(err)
	}
	for name, register := range map[string]func(*string, string, string, string, bool, string) error{
		"default": ap.NewStringArgument,
		"named":   group.NewStringArgument,
	} {
		t.Run(name, func(t *testing.T) {
			var value string
			if err := register(&value, "a", "label", "", false, ""); err != nil {
				t.Fatal(err)
			}
			if err := register(&value, "b", "label", "", false, ""); err == nil {
				t.Fatal("duplicate long alias accepted")
			}
			if err := register(&value, "b", "other", "", false, ""); err != nil {
				t.Fatalf("short alias was reserved by rejected registration: %v", err)
			}
		})
	}
}

func TestRegisterDefaultOptionAfterEmptyParse(t *testing.T) {
	ap := NewParser("")
	ap.ParsingState.SetRawArguments([]string{"demo"})
	ap.ParseFrom(1, &ap.ParsingState)
	var label string
	if err := ap.NewStringArgument(&label, "l", "label", "", false, ""); err != nil {
		t.Fatal(err)
	}
	ap.ParsingState.SetRawArguments([]string{"demo", "--label", "blue"})
	ap.ParseFrom(1, &ap.ParsingState)
	if label != "blue" {
		t.Fatalf("got %q, want blue", label)
	}
}

func TestCrossGroupOptionCollision(t *testing.T) {
	const name = "TestCrossGroupOptionCollision"
	if os.Getenv("GOOPTS_TEST_PARSE_ERROR") != name {
		expectParseError(t, name, `Duplicate option alias "--label".`)
		return
	}
	ap := NewParser("")
	group, err := ap.NewArgumentGroup("named")
	if err != nil {
		t.Fatal(err)
	}
	var one, two string
	if err := ap.NewStringArgument(&one, "a", "label", "", false, ""); err != nil {
		t.Fatal(err)
	}
	if err := group.NewStringArgument(&two, "b", "label", "", false, ""); err != nil {
		t.Fatal(err)
	}
	ap.ParseFrom(1, &ParsingState{RawArguments: []string{"demo", "--label", "blue"}})
}

func TestBoundedOptionsRejectInvalidConfiguration(t *testing.T) {
	ap := NewParser("")
	group, err := ap.NewArgumentGroup("Options")
	if err != nil {
		t.Fatal(err)
	}
	var value int
	for _, err := range []error{
		ap.NewTcpPortArgument(&value, "", "port", 65536, false, ""),
		group.NewIntRangeArgument(&value, "", "depth", 0, 1, 10, false, ""),
		group.NewIntRangeArgument(&value, "", "depth", 5, 10, 1, true, ""),
	} {
		if err == nil {
			t.Fatal("invalid configuration registered")
		}
	}
	if err := group.NewIntRangeArgument(&value, "", "depth", 1, 1, 10, false, ""); err != nil {
		t.Fatal(err)
	}
	ap.ParseFrom(1, &ParsingState{RawArguments: []string{"demo"}})
	if value != 1 {
		t.Fatalf("got default %d, want minimum 1", value)
	}
}

func TestBoundedOptionRechecksMutatedConfiguration(t *testing.T) {
	const name = "TestBoundedOptionRechecksMutatedConfiguration"
	if os.Getenv("GOOPTS_TEST_PARSE_ERROR") != name {
		expectParseError(t, name, `Invalid configuration for option "--port": TCP port default -1 is outside range 0-65535`)
		return
	}
	ap := NewParser("")
	var value int
	arg := &arguments.TcpPortArgument{}
	arg.Init(&value, "", "port", 80, false, "")
	if err := ap.Register(arg); err != nil {
		t.Fatal(err)
	}
	arg.DefaultValue = -1
	ap.ParseFrom(1, &ParsingState{RawArguments: []string{"demo"}})
}
