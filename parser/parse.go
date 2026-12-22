package parser

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/TheManticoreProject/goopts/argumentgroup"
	"github.com/TheManticoreProject/goopts/arguments"
	"github.com/TheManticoreProject/goopts/positionals"
)

// isMutuallyExclusiveGroup reports whether a group type enforces mutual exclusivity between its
// members, in which case the group rule alone decides whether a member has to be set.
//
// Parameters:
//   - groupType: The type of the argument group.
//
// Returns:
// - true for the required and not required mutually exclusive group types, false otherwise.
func isMutuallyExclusiveGroup(groupType int) bool {
	return groupType == argumentgroup.ARGUMENT_GROUP_TYPE_REQUIRED_MUTUALLY_EXCLUSIVE ||
		groupType == argumentgroup.ARGUMENT_GROUP_TYPE_NOT_REQUIRED_MUTUALLY_EXCLUSIVE
}

// sortedGroupNames returns the names of all argument groups sorted alphabetically, including the
// empty name of the default group.
//
// Iterating groups through this method instead of ranging over the `Groups` map keeps every output
// derived from that iteration reproducible, since Go randomizes map iteration order. It also matches
// the alphabetical group ordering used by the usage message.
//
// Returns:
// - A slice of group names sorted alphabetically.
func (ap *ArgumentsParser) sortedGroupNames() []string {
	groupNames := make([]string, 0, len(ap.Groups))
	for groupName := range ap.Groups {
		groupNames = append(groupNames, groupName)
	}
	slices.Sort(groupNames)

	return groupNames
}

// formatGroupErrorMessage builds the error message reported for an unsatisfied argument group
// constraint, prefixed with the name of the group the constraint belongs to.
//
// A parser can declare several constraint groups, each producing a message of the same shape, so
// naming the group is what makes those lines distinguishable and lets them be matched with the
// named sections of the usage message.
//
// Parameters:
//   - groupName: The name of the argument group the constraint belongs to. It is empty for the
//     default group.
//   - message: The constraint message, written in lower case so it reads correctly after the
//     group name.
//
// Returns:
//   - The message prefixed with the group name, or the message alone with its first letter
//     capitalized when the group has no name.
func formatGroupErrorMessage(groupName, message string) string {
	if len(groupName) == 0 {
		if len(message) == 0 {
			return message
		}

		return strings.ToUpper(message[:1]) + message[1:]
	}

	return fmt.Sprintf("%s: %s", groupName, message)
}

// populateMaps initializes the maps that store the associations between short and long argument names
// and their corresponding argument structures. This method is called to prepare the parser for argument
// handling and validation.
//
// Behavior:
//   - It creates or resets the `shortNameToArgument` and `longNameToArgument` maps to ensure they
//     are up-to-date.
//   - Registers arguments from the default argument group, storing their short and long names in the
//     respective maps. If an argument is required, it adds it to the `requiredArguments` slice, unless
//     it belongs to a mutually exclusive group, where the group rule decides whether it has to be set.
//   - Registers arguments from all named subgroups in the `Groups` map, similarly storing their names
//     and tracking required arguments.
//   - Initializes the `ParsedArguments` maps of `parsingState`, which is the state parsing results are
//     recorded into and is not necessarily the parser's own `ParsingState`.
//
// Parameters:
//   - parsingState: The parsing state that will be populated during the parse.
//
// Note:
//
//	This method should be called before parsing command-line arguments to ensure that all arguments
//	are correctly registered and accessible for lookup during the parsing process.
func (ap *ArgumentsParser) populateMaps(parsingState *ParsingState) {
	// Reset lookup maps and per-parse slices so repeated calls stay consistent
	ap.shortNameToArgument = make(map[string]arguments.Argument)
	ap.longNameToArgument = make(map[string]arguments.Argument)
	ap.requiredArguments = ap.requiredArguments[:0]
	ap.allArguments = ap.allArguments[:0]

	if ap.Groups == nil {
		ap.Groups = make(map[string]*argumentgroup.ArgumentGroup)
	}

	// Ensure the default group exists so downstream code can rely on it
	if ap.Groups[""] == nil {
		ap.Groups[""] = &argumentgroup.ArgumentGroup{}
	}

	// Register arguments from every group exactly once (the default group is keyed by ""),
	// in a stable order so that error messages built from these slices are reproducible
	for _, groupName := range ap.sortedGroupNames() {
		group := ap.Groups[groupName]
		if group.Type == argumentgroup.ARGUMENT_GROUP_TYPE_REQUIRED_MUTUALLY_EXCLUSIVE && len(group.Arguments) == 0 {
			parsingState.AddErrorMessage(formatGroupErrorMessage(group.Name, "required mutually exclusive group has no options."))
		}
		for _, arg := range group.Arguments {
			if configurable, ok := arg.(interface{ ValidateConfiguration() error }); ok {
				if err := configurable.ValidateConfiguration(); err != nil {
					parsingState.AddErrorMessage(fmt.Sprintf("Invalid configuration for option %q: %s", optionName(arg), err))
				}
			}
			if ap.SubParsers.active() {
				for _, alias := range []string{arg.GetShortName(), arg.GetLongName()} {
					if alias != "" {
						if _, _, found := ap.SubParsers.resolve(alias); found {
							parsingState.AddErrorMessage(fmt.Sprintf("Option alias %q conflicts with a subparser name.", alias))
						}
					}
				}
			}
			if shortName := arg.GetShortName(); shortName != "" {
				if _, exists := ap.shortNameToArgument[shortName]; exists {
					parsingState.AddErrorMessage(fmt.Sprintf("Duplicate option alias %q.", shortName))
				} else {
					ap.shortNameToArgument[shortName] = arg
				}
			}
			if longName := arg.GetLongName(); longName != "" {
				if _, exists := ap.longNameToArgument[longName]; exists {
					parsingState.AddErrorMessage(fmt.Sprintf("Duplicate option alias %q.", longName))
				} else {
					ap.longNameToArgument[longName] = arg
				}
			}
			// In a mutually exclusive group, whether a member has to be set is decided by the
			// group rule, so its individual required flag is not enforced on its own: doing so
			// would contradict the group and make every other member unusable
			if arg.IsRequired() && !isMutuallyExclusiveGroup(group.Type) {
				ap.requiredArguments = append(ap.requiredArguments, arg)
			}
			ap.allArguments = append(ap.allArguments, arg)
		}
	}

	// Initialize the maps of the parsing state that will be written to during this parse,
	// which is not necessarily the parser's own ap.ParsingState
	if parsingState.ParsedArguments.PositionalArguments == nil {
		parsingState.ParsedArguments.PositionalArguments = make(map[string]*positionals.PositionalArgument)
	}
	if parsingState.ParsedArguments.LongNameToArgument == nil {
		parsingState.ParsedArguments.LongNameToArgument = make(map[string]*arguments.Argument)
	}
	if parsingState.ParsedArguments.ShortNameToArgument == nil {
		parsingState.ParsedArguments.ShortNameToArgument = make(map[string]*arguments.Argument)
	}
}

// Parse processes the command-line arguments and sets the values for the defined arguments.
// This method handles both positional and named arguments, supports flags with values
// specified using "=", and checks for missing or unexpected arguments. It also provides
// a usage message if the "-h" or "--help" flags are present.
//
// Behavior:
//   - Populates maps for quick lookup of arguments based on their short and long names.
//   - Supports attached values like "--key=value" and passes values intact to the argument.
//   - Displays usage when "-h" or "--help" is encountered as a flag.
//   - Separates positional arguments from named arguments based on the order of inputs.
//   - Validates that all required positional and named arguments are provided and parses them.
//   - Reports an error for any argument starting with "-" that matches no registered short or long name.
//   - Displays error messages for missing, unknown or extra arguments and exits if any errors are detected.
//
// Note:
//
//	This method terminates the program if it encounters errors or if help is requested.
//
// Example Usage:
//   - `./program positional1 positional2 --name=example`
//
// Errors:
//
//	If required arguments are missing, unknown flags are supplied, or extra positional arguments
//	are found, error messages will be displayed, and the program will exit with a non-zero status.
func (ap *ArgumentsParser) ParseFrom(index int, parsingState *ParsingState) {
	parsingState.ParsedArguments = ParsedArguments{}
	var rawArguments []string
	if index >= 0 && index < len(parsingState.RawArguments) {
		rawArguments = parsingState.RawArguments[index:]
	}
	ap.parseFrom(rawArguments, usagePrefix(index, parsingState), parsingState)
}

func (ap *ArgumentsParser) parseFrom(rawArguments, path []string, parsingState *ParsingState) {
	ap.populateMaps(parsingState)
	// Print the banner if it is set and the option is enabled.
	if ap.Options.ShowBannerOnRun && ap.Banner != "" {
		fmt.Printf("%s\n\n", ap.Banner)
	}
	if len(parsingState.ErrorMessages) != 0 {
		ap.exitWithParseErrors(path, parsingState)
	}

	for _, arg := range ap.allArguments {
		arg.ResetDefaultValue()
	}

	provided := make(map[string]arguments.Argument)
	if ap.SubParsers.active() {
		remaining := ap.parseOptions(rawArguments, path, parsingState, provided, true)
		ap.validateOptions(parsingState, provided)
		if len(remaining) != 0 {
			subparserName := remaining[0]
			if registeredName, child, found := ap.SubParsers.resolve(subparserName); found {
				if len(parsingState.ErrorMessages) != 0 {
					ap.exitWithParseErrors(path, parsingState)
				}
				if ap.SubParsers.Value != nil {
					*ap.SubParsers.Value = registeredName
				}
				ap.savePresence(provided)
				child.parseFrom(remaining[1:], append(path, subparserName), parsingState)
				maps.Copy(ap.lastPresentAliases, child.lastPresentAliases)
				return
			}
			parsingState.AddErrorMessage(fmt.Sprintf("No subparser with name %q was found.", subparserName))
		}
		ap.exitWithParseErrors(path, parsingState)
	}

	// Positional arguments precede the first flag.
	firstFlag := len(rawArguments)
	for k, arg := range rawArguments {
		if strings.HasPrefix(arg, "-") && !ap.isNegativeIntPositional(k, arg) {
			firstFlag = k
			break
		}
	}
	potentialPositionalArguments := rawArguments[:firstFlag]

	// Parse the positional arguments first
	missingPositionalArguments := []string{}
	for k, posarg := range ap.PositionalArguments {
		if k < len(potentialPositionalArguments) {
			_, err := posarg.Consume([]string{potentialPositionalArguments[k]})
			if err != nil {
				parsingState.AddErrorMessage(fmt.Sprintf("Error parsing positional argument <%s>: %s", posarg.GetName(), err))
			} else {
				parsingState.ParsedArguments.AddPositionalArgument(&posarg)
			}
		} else if posarg.IsRequired() {
			missingPositionalArguments = append(missingPositionalArguments, posarg.GetName())
		}
	}
	if len(missingPositionalArguments) != 0 {
		if len(missingPositionalArguments) == 1 {
			parsingState.ErrorMessages = append(parsingState.ErrorMessages, fmt.Sprintf("Missing %d positional argument: <%s>.", len(missingPositionalArguments), missingPositionalArguments[0]))
		} else {
			errmsg := fmt.Sprintf("Missing %d positional arguments:", len(missingPositionalArguments))
			for _, posarg := range missingPositionalArguments {
				errmsg = errmsg + fmt.Sprintf(" <%s>", posarg)
			}
			errmsg = errmsg + "."
			parsingState.AddErrorMessage(errmsg)
		}
	}
	if len(potentialPositionalArguments) > len(ap.PositionalArguments) {
		leftoverPositionalArguments := potentialPositionalArguments[len(ap.PositionalArguments):]
		if len(leftoverPositionalArguments) == 1 {
			parsingState.ErrorMessages = append(parsingState.ErrorMessages, fmt.Sprintf("Got %d more positional argument than expected: \"%s\".", len(leftoverPositionalArguments), leftoverPositionalArguments[0]))
		} else {
			errmsg := fmt.Sprintf("Got %d more positional argument than expected: ", len(leftoverPositionalArguments))
			for _, loposarg := range leftoverPositionalArguments {
				errmsg = errmsg + fmt.Sprintf(" \"%s\"", loposarg)
			}
			errmsg = errmsg + "."
			parsingState.AddErrorMessage(errmsg)
		}
	}

	ap.parseOptions(rawArguments[firstFlag:], path, parsingState, provided, false)
	ap.validateOptions(parsingState, provided)
	if len(parsingState.ErrorMessages) != 0 {
		ap.exitWithParseErrors(path, parsingState)
	}
	ap.savePresence(provided)
}

// parseOptions leaves the first possible command unconsumed in subcommand mode.
func (ap *ArgumentsParser) parseOptions(rawArguments, path []string, parsingState *ParsingState, provided map[string]arguments.Argument, subcommands bool) []string {

	otherArguments := slices.Clone(rawArguments)
	for len(otherArguments) != 0 {
		token := otherArguments[0]
		name, value, attached := strings.Cut(token, "=")
		if isHelpAlias(token) || (!subcommands && isHelpAlias(name)) {
			ap.usageFrom(path, parsingState, ap.Options.ShowBannerOnRun)
			os.Exit(0)
		}
		if subcommands {
			if _, _, found := ap.SubParsers.resolve(token); found {
				return otherArguments
			}
		}
		if !strings.HasPrefix(token, "-") {
			if subcommands {
				return otherArguments
			}
			parsingState.AddErrorMessage(fmt.Sprintf("Unexpected argument %q.", token))
			otherArguments = otherArguments[1:]
			continue
		}

		arg := ap.shortNameToArgument[name]
		if strings.HasPrefix(name, "--") {
			arg = ap.longNameToArgument[name]
		}
		if arg == nil {
			if subcommands {
				return otherArguments
			}
			parsingState.AddErrorMessage(fmt.Sprintf("Unknown argument \"%s\".", name))
			otherArguments = otherArguments[1:]
			continue
		}

		input := otherArguments
		attachedWithTail := false
		if attached {
			// Built-ins consume at most the flag and one value. A custom
			// consumer may need the tail, so give it an independent slice.
			if isBuiltInArgument(arg) {
				input = []string{name, value}
			} else {
				input = make([]string, len(input)+1)
				input[0], input[1] = name, value
				copy(input[2:], otherArguments[1:])
				attachedWithTail = true
			}
		}
		if _, isBool := arg.(*arguments.BoolArgument); isBool && attached {
			parsingState.AddErrorMessage(fmt.Sprintf("Boolean argument %q does not take a value.", name))
			otherArguments = otherArguments[1:]
			continue
		}
		remaining, err := arg.Consume(input)
		if err != nil {
			parsingState.AddErrorMessage(fmt.Sprintf("Error parsing argument: %s", err))
		} else if len(remaining) >= len(input) {
			parsingState.AddErrorMessage(fmt.Sprintf("Missing value for argument %q.", name))
		} else {
			parsingState.ParsedArguments.AddArgument(&arg)
			if short := arg.GetShortName(); short != "" {
				provided[short] = arg
			}
			if long := arg.GetLongName(); long != "" {
				provided[long] = arg
			}
		}
		consumed := len(input) - len(remaining)
		if attached {
			consumed--
		}
		if attachedWithTail {
			// Keep any edits a custom consumer made to the raw tail.
			otherArguments = input[1:]
		}
		otherArguments = otherArguments[max(1, consumed):]
	}

	return nil
}

func (ap *ArgumentsParser) validateOptions(parsingState *ParsingState, provided map[string]arguments.Argument) {

	isPresent := func(arg arguments.Argument) bool {
		return (provided[arg.GetShortName()] != nil || provided[arg.GetLongName()] != nil) && arg.IsPresent()
	}

	// Check if all required arguments have been parsed
	requiredArgumentsMissing := []string{}
	for _, arg := range ap.requiredArguments {
		if !isPresent(arg) {
			requiredArgumentsMissing = append(requiredArgumentsMissing, optionName(arg))
		}
	}
	if len(requiredArgumentsMissing) != 0 {
		if len(requiredArgumentsMissing) == 1 {
			parsingState.AddErrorMessage(fmt.Sprintf("Missing required argument \"%s\"", requiredArgumentsMissing[0]))
		} else {
			parsingState.AddErrorMessage(fmt.Sprintf("Missing required arguments \"%s\"", strings.Join(requiredArgumentsMissing, "\", \"")))
		}
	}

	// Check if all required arguments in groups have been parsed, in a stable order so that
	// the resulting error messages are always reported in the same sequence
	for _, groupName := range ap.sortedGroupNames() {
		group := ap.Groups[groupName]
		argumentsPresent := []string{}
		argumentsMissing := []string{}
		for _, arg := range group.Arguments {
			if isPresent(arg) {
				argumentsPresent = append(argumentsPresent, optionName(arg))
			} else {
				argumentsMissing = append(argumentsMissing, optionName(arg))
			}
		}

		if group.Type == argumentgroup.ARGUMENT_GROUP_TYPE_REQUIRED_MUTUALLY_EXCLUSIVE {
			// One needs to be set, and one only
			if len(argumentsPresent) == 0 {
				if len(argumentsMissing) == 1 {
					parsingState.AddErrorMessage(formatGroupErrorMessage(group.Name, fmt.Sprintf("the argument \"%s\" needs to be set.", argumentsMissing[0])))
				} else if len(argumentsMissing) > 1 {
					parsingState.AddErrorMessage(formatGroupErrorMessage(group.Name, fmt.Sprintf("at least one of the arguments \"%s\" needs to be set.", strings.Join(argumentsMissing, "\", \""))))
				}
			} else if len(argumentsPresent) > 1 {
				parsingState.AddErrorMessage(formatGroupErrorMessage(group.Name, fmt.Sprintf("arguments \"%s\" cannot be set together.", strings.Join(argumentsPresent, "\", \""))))
			}
		} else if group.Type == argumentgroup.ARGUMENT_GROUP_TYPE_NOT_REQUIRED_MUTUALLY_EXCLUSIVE {
			// None can be set but if one is set then only one has to be set
			if len(argumentsPresent) > 1 {
				parsingState.AddErrorMessage(formatGroupErrorMessage(group.Name, fmt.Sprintf("arguments \"%s\" cannot be set together.", strings.Join(argumentsPresent, "\", \""))))
			}
		} else if group.Type == argumentgroup.ARGUMENT_GROUP_TYPE_DEPENDENT {
			// If one is set, all need to be set
			if len(argumentsMissing) != 0 {
				if len(argumentsPresent) > 1 {
					parsingState.AddErrorMessage(formatGroupErrorMessage(group.Name, fmt.Sprintf("when arguments \"%s\" are set, \"%s\" need to be set too.", strings.Join(argumentsPresent, "\", \""), strings.Join(argumentsMissing, "\", \""))))
				} else if len(argumentsPresent) == 1 {
					parsingState.AddErrorMessage(formatGroupErrorMessage(group.Name, fmt.Sprintf("when argument \"%s\" is set, \"%s\" need to be set too.", argumentsPresent[0], strings.Join(argumentsMissing, "\", \""))))
				}
			}
		}
	}
}

func (ap *ArgumentsParser) savePresence(provided map[string]arguments.Argument) {
	ap.lastPresentAliases = make(map[string]bool, len(provided))
	for alias, arg := range provided {
		if arg.IsPresent() {
			ap.lastPresentAliases[alias] = true
		}
	}
}

func (ap *ArgumentsParser) exitWithParseErrors(path []string, parsingState *ParsingState) {
	ap.usageFrom(path, parsingState, ap.Options.ShowBannerOnRun)
	for _, errmsg := range parsingState.ErrorMessages {
		fmt.Printf("[!] %s\n", errmsg)
	}
	os.Exit(1)
}

func (ap *ArgumentsParser) isNegativeIntPositional(index int, token string) bool {
	if index >= len(ap.PositionalArguments) || ap.shortNameToArgument[token] != nil {
		return false
	}
	switch ap.PositionalArguments[index].(type) {
	case positionals.IntPositionalArgument, *positionals.IntPositionalArgument:
		_, err := strconv.Atoi(token)
		return err == nil || errors.Is(err, strconv.ErrRange)
	default:
		return false
	}
}

func optionName(arg arguments.Argument) string {
	if name := arg.GetLongName(); name != "" {
		return name
	}
	return arg.GetShortName()
}

func isBuiltInArgument(arg arguments.Argument) bool {
	switch arg.(type) {
	case *arguments.BoolArgument, *arguments.StringArgument, *arguments.IntArgument,
		*arguments.IntRangeArgument, *arguments.TcpPortArgument, *arguments.ListOfIntsArgument,
		*arguments.ListOfStringsArgument, *arguments.MapOfHttpHeadersArgument:
		return true
	default:
		return false
	}
}

// Parse parses the arguments and returns the parsed arguments.
//
// Returns:
// - A map of parsed arguments.
func (ap *ArgumentsParser) Parse() {
	ap.ParsingState.SetRawArguments(os.Args)
	ap.ParseFrom(1, &ap.ParsingState)
}
