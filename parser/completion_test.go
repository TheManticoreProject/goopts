package parser

import (
	"bytes"
	"errors"
	"io"
	"os/exec"
	"strings"
	"testing"
)

func completionTestParser(t *testing.T) *ArgumentsParser {
	t.Helper()
	root := NewParser("")
	root.SetSubparserNameCaseSensitive(false)
	child := root.AddSubParser("Inspect", "")
	deep := child.AddSubParser("deep", "")
	root.SubParsers.Parsers["with space"] = child
	root.SubParsers.Parsers["x:y"] = child
	group, err := child.NewArgumentGroup("Options")
	if err != nil {
		t.Fatal(err)
	}
	var label string
	var verbose, force bool
	for _, err := range []error{
		root.NewStringArgument(&label, "l", "label", "", false, ""),
		group.NewBoolArgument(&verbose, "v", "verbose", false, ""),
		deep.NewBoolArgument(&force, "", "force", false, ""),
	} {
		if err != nil {
			t.Fatal(err)
		}
	}
	root.AddSubParser("name'$(exit 99)", "")
	return root
}

func TestWriteBashCompletion(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("Bash is unavailable")
	}
	var script bytes.Buffer
	if err := completionTestParser(t).WriteBashCompletion("demo", &script); err != nil {
		t.Fatal(err)
	}
	script.WriteString(`
set -eu
COMP_WORDS=(demo "'with s")
COMP_CWORD=1
COMP_LINE="demo 'with s"
COMP_POINT=${#COMP_LINE}
_goopts_64656d6f demo "'with s" demo
[[ ${#COMPREPLY[@]} == 1 && ${COMPREPLY[0]} == 'with space' ]]

COMP_WORDS=(demo in)
COMP_CWORD=1
COMP_LINE='demo in'
COMP_POINT=${#COMP_LINE}
_goopts_64656d6f
[[ ${COMPREPLY[*]} == Inspect ]]

COMP_WORDS=(demo 'with\ space' --v)
COMP_CWORD=2
COMP_LINE='demo with\ space --v'
COMP_POINT=${#COMP_LINE}
_goopts_64656d6f
[[ ${COMPREPLY[*]} == --verbose ]]

COMP_WORDS=(demo x :)
COMP_CWORD=2
COMP_LINE='demo x:'
COMP_POINT=${#COMP_LINE}
_goopts_64656d6f demo '' x
[[ ${COMPREPLY[*]} == y ]]

COMP_WORDS=(demo --label = a : b inspect --v)
COMP_CWORD=7
COMP_LINE='demo --label=a:b inspect --v'
COMP_POINT=${#COMP_LINE}
_goopts_64656d6f
[[ ${COMPREPLY[*]} == --verbose ]]

COMP_WORDS=(demo --label Inspect --l)
COMP_CWORD=3
COMP_LINE='demo --label Inspect --l'
COMP_POINT=${#COMP_LINE}
_goopts_64656d6f
[[ ${COMPREPLY[*]} == --label ]]

COMP_WORDS=(demo --label --v)
COMP_CWORD=2
COMP_LINE='demo --label --v'
COMP_POINT=${#COMP_LINE}
_goopts_64656d6f
[[ ${#COMPREPLY[@]} == 0 ]]
`)
	cmd := exec.Command(bash, "--noprofile", "--norc")
	cmd.Stdin = &script
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("Bash completion failed: %v\n%s", err, out)
	}
}

func TestWriteZshCompletion(t *testing.T) {
	zsh, err := exec.LookPath("zsh")
	if err != nil {
		t.Skip("Zsh is unavailable")
	}
	var script bytes.Buffer
	script.WriteString(`
set -e
compdef() { [[ $1 == _goopts_64656d6f && $2 == demo ]]; }
compadd() { printf '%s\n' "${candidates[@]}"; }
`)
	if err := completionTestParser(t).WriteZshCompletion("demo", &script); err != nil {
		t.Fatal(err)
	}
	script.WriteString(`
words=(demo --label=blue 'with\ space' deep '')
CURRENT=5
_goopts_64656d6f
`)
	cmd := exec.Command(zsh, "-f")
	cmd.Stdin = &script
	out, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(out), "--force\n") || strings.Contains(string(out), "--verbose\n") {
		t.Fatalf("unexpected Zsh completion: %v\n%s", err, out)
	}
}

type failingCompletionWriter struct{}

func (failingCompletionWriter) Write([]byte) (int, error) {
	return 0, io.ErrClosedPipe
}

func TestCompletionWritesDeterministicScripts(t *testing.T) {
	ap := completionTestParser(t)
	for _, write := range []func(string, io.Writer) error{ap.WriteBashCompletion, ap.WriteZshCompletion} {
		var first, second bytes.Buffer
		if err := write("demo", &first); err != nil {
			t.Fatal(err)
		}
		if err := write("demo", &second); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(first.Bytes(), second.Bytes()) {
			t.Fatal("completion generation changed for the same parser")
		}
		if !strings.Contains(first.String(), shellQuote("name'$(exit 99)")) {
			t.Fatal("command name was not encoded as a shell literal")
		}
		if err := write("demo", failingCompletionWriter{}); !errors.Is(err, io.ErrClosedPipe) {
			t.Fatalf("got %v, want writer error", err)
		}
	}
}
