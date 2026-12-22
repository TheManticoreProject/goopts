package parser

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/TheManticoreProject/goopts/argumentgroup"
	"github.com/TheManticoreProject/goopts/arguments"
)

// programName returns the name to display at the start of the usage line.
//
// The raw arguments are supplied by the caller and may be empty, so the name of the running
// executable is used as a fallback, which is what the raw arguments would have carried had they
// come from os.Args.
//
// Parameters:
//   - parsingState: The parsing state holding the raw arguments.
//
// Returns:
//   - The base name of the first raw argument, of the running executable when there are no raw
//     arguments, or "program" when neither is available.
func programName(parsingState *ParsingState) string {
	if len(parsingState.RawArguments) != 0 {
		return filepath.Base(parsingState.RawArguments[0])
	}
	if len(os.Args) != 0 {
		return filepath.Base(os.Args[0])
	}

	return "program"
}

// Usage prints the usage information for the command-line arguments.
//
// The function first prints the banner, followed by the usage string, which includes the name of the executable.
// It then iterates through all the arguments in the DefaultGroup and prints their short name, long name, and help description.
// The arguments are formatted using the padding format calculated by the computePaddingFormat function.
//
// After printing the arguments in the DefaultGroup, the function iterates over the named subgroups in the Groups map.
// For each subgroup, it prints the group name and the arguments within that group, including their short name, long name, and help description.
// The subgroup arguments are also formatted using the padding format calculated by the computePaddingFormat function.
//
// The function ensures that the usage information is displayed in a clear and organized manner, making it easy for users to understand
// the available command-line arguments and their descriptions.
func (ap *ArgumentsParser) UsageFrom(index int, parsingState *ParsingState) {
	ap.usageFrom(usagePrefix(index, parsingState), parsingState, false)
}

func usagePrefix(index int, parsingState *ParsingState) []string {
	end := min(index, len(parsingState.RawArguments))
	if end <= 1 {
		return nil
	}
	return parsingState.RawArguments[1:end:end]
}

func (ap *ArgumentsParser) usageFrom(path []string, parsingState *ParsingState, bannerAlreadyShown bool) {
	usage := "Usage: " + programName(parsingState)
	if !bannerAlreadyShown && ap.Options.ShowBannerOnHelp && ap.Banner != "" {
		usage = ap.Banner + "\n\n" + usage
	}

	for _, command := range path {
		usage += " " + command
	}

	// Add subparsers
	if ap.SubParsers.active() {
		names := []string{}
		for name := range ap.SubParsers.Parsers {
			if !isHelpAlias(name) {
				names = append(names, name)
			}
		}
		sort.Strings(names)
		usage += ap.optionSynopsis() + " <" + strings.Join(names, "|") + ">"

		// Compute the maximum length of the subparser names
		maxLen := 0
		for _, name := range names {
			if len(name) > maxLen {
				maxLen = len(name)
			}
		}
		// Print the subparsers
		usage += "\n\n"
		fmtString := fmt.Sprintf("   %%-%ds  %%s\n", maxLen)
		for _, name := range names {
			usage += fmt.Sprintf(fmtString, name, ap.SubParsers.Parsers[name].Banner)
		}
		usage += ap.optionDetails()

	} else {
		// This is the usage line ============================================================
		// Add positional arguments
		for _, posarg := range ap.PositionalArguments {
			label := fmt.Sprintf("<%s>", posarg.GetName())
			if !posarg.IsRequired() {
				label = "[" + label + "]"
			}
			usage += " " + label
		}
		usage += ap.optionSynopsis()

		usage += "\n\n"

		if len(ap.PositionalArguments) != 0 {
			usage += "  Positional arguments:\n"
			for _, posarg := range ap.PositionalArguments {
				usage += fmt.Sprintf("    <%s>  %s\n", posarg.GetName(), posarg.GetHelp())
			}
			usage += "\n"
		}

		usage += ap.optionDetails()

	}

	// Finally print the usage
	fmt.Printf("%s\n", usage)
}

func (ap *ArgumentsParser) optionSynopsis() string {
	output := ""
	// Append arguments in groups
	for _, groupname := range ap.sortedGroupNames() {
		group := ap.Groups[groupname]
		if group == nil {
			continue
		}
		if isMutuallyExclusiveGroup(group.Type) {
			if len(group.Arguments) != 0 {
				choices := make([]string, 0, len(group.Arguments))
				for _, arg := range group.Arguments {
					choices = append(choices, usageOption(arg))
				}
				alternatives := strings.Join(choices, " | ")
				if group.Type == argumentgroup.ARGUMENT_GROUP_TYPE_REQUIRED_MUTUALLY_EXCLUSIVE {
					output += " (" + alternatives + ")"
				} else {
					output += " [" + alternatives + "]"
				}
			}
			continue
		}
		for _, argument := range group.Arguments {
			output += " " + generateArgumentForUsageLine(argument)
		}
	}
	return output
}

func (ap *ArgumentsParser) optionDetails() string {
	output := ""
	// This is the detailled help for each group ============================================================
	for _, groupname := range ap.sortedGroupNames() {
		group := ap.Groups[groupname]
		if group == nil {
			continue
		}

		// This is the default group, we want to print differently
		if groupname == "" {
			fmtString := fmt.Sprintf("  %s %%s\n", computePaddingFormat(ap.Groups[""].Arguments))
			for _, argument := range group.Arguments {
				output += generateArgumentLineInHelp(argument, fmtString)
			}
		} else {
			fmtString := fmt.Sprintf("    %s %%s\n", computePaddingFormat(group.Arguments))
			output += fmt.Sprintf("\n  %s:\n", group.Name)
			for _, argument := range group.Arguments {
				output += generateArgumentLineInHelp(argument, fmtString)
			}
		}

	}
	return output
}

// Usage prints the usage information for the command-line arguments.
func (ap *ArgumentsParser) Usage() {
	// We start printing from index 0 because the first argument (0)
	// is the program name and we need it in the usage
	parsingState := &ParsingState{
		RawArguments: os.Args,
	}
	ap.UsageFrom(0, parsingState)
}

// usageOption renders a single option without its optionality markers.
func usageOption(arg arguments.Argument) string {
	name := optionName(arg)
	switch arg.(type) {
	case *arguments.StringArgument, *arguments.ListOfStringsArgument:
		return name + " <string>"
	case *arguments.IntArgument, *arguments.IntRangeArgument, *arguments.ListOfIntsArgument:
		return name + " <int>"
	case *arguments.TcpPortArgument:
		return name + " <tcp port>"
	case *arguments.MapOfHttpHeadersArgument:
		return name + " <http header>"
	default:
		return name
	}
}

func generateArgumentForUsageLine(arg arguments.Argument) string {
	output := usageOption(arg)
	if !arg.IsRequired() {
		return "[" + output + "]"
	}
	return output
}

// printArgumentLineInHelp formats and prints a line in the help message for a given command-line argument.
//
// Parameters:
//
//	arg (arguments.Argument): The argument to be described in the help output.
//	fmtString (string): A format string specifying how to print the argument line.
//	                    It typically includes placeholders for the argument flags and the help message.
//
// Behavior:
//   - Retrieves the short and long names of the argument, then combines them into a flags string.
//   - Depending on the argument type, appends additional information to the flags string to indicate the expected type
//     (e.g., "<string>" or "<int>").
//   - If the argument is of type `BoolArgument`, the help message includes its default value.
//   - Outputs the formatted argument line using the provided format string.
func generateArgumentLineInHelp(arg arguments.Argument, fmtString string) string {
	shortName := arg.GetShortName()
	longName := arg.GetLongName()
	help := arg.GetHelp()

	// Prepare flags format
	flags_string := ""
	if (len(shortName) != 0) && (len(longName) != 0) {
		flags_string = fmt.Sprintf("%s, %s", shortName, longName)
	} else if (len(shortName) == 0) && (len(longName) != 0) {
		flags_string = longName
	} else if (len(shortName) != 0) && (len(longName) == 0) {
		flags_string = shortName
	}

	// Update flags with types
	if _, ok := arg.(*arguments.BoolArgument); ok {
		help = fmt.Sprintf("%s (default: %v)", help, arg.GetDefaultValue())
	} else if _, ok := arg.(*arguments.StringArgument); ok {
		flags_string = flags_string + " <string>"
	} else if _, ok := arg.(*arguments.ListOfStringsArgument); ok {
		flags_string = flags_string + " <string>"
	} else if _, ok := arg.(*arguments.IntArgument); ok {
		flags_string = flags_string + " <int>"
	} else if _, ok := arg.(*arguments.IntRangeArgument); ok {
		flags_string = flags_string + " <int>"
	} else if _, ok := arg.(*arguments.ListOfIntsArgument); ok {
		flags_string = flags_string + " <int>"
	} else if _, ok := arg.(*arguments.TcpPortArgument); ok {
		flags_string = flags_string + " <tcp port>"
	} else if _, ok := arg.(*arguments.MapOfHttpHeadersArgument); ok {
		flags_string = flags_string + " <http header>"
	}

	return fmt.Sprintf(fmtString, flags_string, help)
}

// computePaddingFormat calculates the format string for padding argument flags.
//
// The function iterates through all the arguments in the DefaultGroup and determines the maximum length
// of the combined short and long name strings. It then creates a format string that can be used to
// align the argument flags in the usage output.
//
// Returns:
// - A format string that can be used to pad the argument flags to the maximum length.
func computePaddingFormat(args []arguments.Argument) string {
	max_len_flags_string := 15
	for _, argument := range args {
		shortName := argument.GetShortName()
		longName := argument.GetLongName()

		flags_string := ""
		if (len(shortName) != 0) && (len(longName) != 0) {
			flags_string = fmt.Sprintf("%s, %s", shortName, longName)
		} else if (len(shortName) == 0) && (len(longName) != 0) {
			flags_string = longName
		} else if (len(shortName) != 0) && (len(longName) == 0) {
			flags_string = shortName
		}

		arg := argument
		if _, ok := arg.(*arguments.StringArgument); ok {
			flags_string = flags_string + " <string>"
		} else if _, ok := arg.(*arguments.ListOfStringsArgument); ok {
			flags_string = flags_string + " <string>"
		} else if _, ok := arg.(*arguments.IntArgument); ok {
			flags_string = flags_string + " <int>"
		} else if _, ok := arg.(*arguments.IntRangeArgument); ok {
			flags_string = flags_string + " <int>"
		} else if _, ok := arg.(*arguments.ListOfIntsArgument); ok {
			flags_string = flags_string + " <int>"
		} else if _, ok := arg.(*arguments.TcpPortArgument); ok {
			flags_string = flags_string + " <tcp port>"
		} else if _, ok := arg.(*arguments.MapOfHttpHeadersArgument); ok {
			flags_string = flags_string + " <http header>"
		}

		if len(flags_string) > max_len_flags_string {
			max_len_flags_string = len(flags_string)
		}
	}

	return fmt.Sprintf("%%-%ds", max_len_flags_string)
}
