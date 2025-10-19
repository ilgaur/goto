package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"goto/internal/core"
)

const defaultWorkspace = "default"

// Run executes the CLI with provided arguments and IO streams.
func Run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintln(stderr, "failed to determine home directory:", err)
		return 1
	}

	base := os.Getenv("GOTO_BASE")
	if base == "" {
		base = filepath.Join(home, "goto")
	}
	manager := core.Manager{BaseDir: base}

	if len(args) == 0 {
		printHelp(stdout)
		return 0
	}

	switch args[0] {
	case "help", "--help", "-h":
		printHelp(stdout)
		return 0
	case "init":
		printInit(stdout)
		return 0
	case "list", "ls":
		return runList(args[1:], manager, stdout, stderr)
	case "create":
		return runCreate(args[1:], manager, stdout, stderr)
	case "rm":
		return runRemove(args[1:], manager, stdin, stdout, stderr)
	case "__complete":
		return runComplete(args[1:], manager, stdout, stderr)
	default:
		return runNavigate(args, manager, stdout, stderr)
	}
}

func runNavigate(args []string, manager core.Manager, stdout, stderr io.Writer) int {
	var target string
	var workspace string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch arg {
		case "--workspace", "-w":
			if workspace != "" {
				fmt.Fprintln(stderr, "workspace specified more than once")
				return 1
			}
			if i+1 >= len(args) {
				fmt.Fprintln(stderr, "workspace flag requires a value")
				return 1
			}
			i++
			workspace = args[i]
		case "--help", "-h", "help":
			printHelp(stdout)
			return 0
		default:
			if target != "" {
				fmt.Fprintln(stderr, "unexpected argument:", arg)
				return 1
			}
			target = arg
		}
	}

	if target == "" && workspace == "" {
		printHelp(stdout)
		return 0
	}

	if workspace != "" && !core.ValidateName(workspace) {
		fmt.Fprintln(stderr, "invalid workspace name")
		return 1
	}

	if target == "" {
		// navigating to workspace via --workspace flag
		exists, err := manager.WorkspaceExists(workspace)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		if !exists {
			fmt.Fprintf(stderr, "workspace %q does not exist\n", workspace)
			return 1
		}
		fmt.Fprintln(stdout, manager.ResolveWorkspace(workspace))
		return 0
	}

	if !core.ValidateName(target) {
		fmt.Fprintln(stderr, "invalid project or workspace name")
		return 1
	}

	if workspace != "" {
		exists, err := manager.ProjectExists(workspace, target)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		if !exists {
			fmt.Fprintf(stderr, "project %q does not exist in workspace %q\n", target, workspace)
			return 1
		}
		fmt.Fprintln(stdout, manager.ResolveProject(workspace, target))
		return 0
	}

	// No workspace flag: first check if target is a workspace.
	if wsExists, err := manager.WorkspaceExists(target); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	} else if wsExists {
		fmt.Fprintln(stdout, manager.ResolveWorkspace(target))
		return 0
	}

	if exists, err := manager.ProjectExists(defaultWorkspace, target); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	} else if !exists {
		fmt.Fprintf(stderr, "project %q does not exist in workspace %q\n", target, defaultWorkspace)
		return 1
	}
	fmt.Fprintln(stdout, manager.ResolveProject(defaultWorkspace, target))
	return 0
}

func runList(args []string, manager core.Manager, stdout, stderr io.Writer) int {
	var workspace string
	var listWorkspaces bool
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch arg {
		case "--workspace", "-w":
			if listWorkspaces {
				fmt.Fprintln(stderr, "--workspace cannot be used with --workspaces")
				return 1
			}
			if workspace != "" {
				fmt.Fprintln(stderr, "workspace specified more than once")
				return 1
			}
			if i+1 >= len(args) {
				fmt.Fprintln(stderr, "workspace flag requires a value")
				return 1
			}
			i++
			workspace = args[i]
		case "--workspaces":
			if workspace != "" {
				fmt.Fprintln(stderr, "--workspaces cannot be used with --workspace")
				return 1
			}
			listWorkspaces = true
		default:
			fmt.Fprintln(stderr, "unexpected argument:", arg)
			return 1
		}
	}

	switch {
	case listWorkspaces:
		items, err := manager.ListWorkspaces()
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		printLines(stdout, items)
	case workspace != "":
		if !core.ValidateName(workspace) {
			fmt.Fprintln(stderr, "invalid workspace name")
			return 1
		}
		items, err := manager.ListProjects(workspace)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		printLines(stdout, items)
	default:
		items, err := manager.ListProjects(defaultWorkspace)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		printLines(stdout, items)
	}
	return 0
}

func runCreate(args []string, manager core.Manager, stdout, stderr io.Writer) int {
	var workspace string
	var target string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch arg {
		case "--workspace", "-w":
			if workspace != "" {
				fmt.Fprintln(stderr, "workspace specified more than once")
				return 1
			}
			if i+1 >= len(args) {
				fmt.Fprintln(stderr, "workspace flag requires a value")
				return 1
			}
			i++
			workspace = args[i]
		default:
			if target != "" {
				fmt.Fprintln(stderr, "unexpected argument:", arg)
				return 1
			}
			target = arg
		}
	}

	if workspace == "" {
		workspace = defaultWorkspace
	}

	if workspace != "" && !core.ValidateName(workspace) {
		fmt.Fprintln(stderr, "invalid workspace name")
		return 1
	}

	if target == "" {
		if workspace == defaultWorkspace {
			fmt.Fprintln(stderr, "project name required")
			return 1
		}
		if err := manager.CreateWorkspace(workspace); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		fmt.Fprintf(stdout, "created workspace %q\n", workspace)
		return 0
	}

	if !core.ValidateName(target) {
		fmt.Fprintln(stderr, "invalid project name")
		return 1
	}

	if err := manager.CreateProject(workspace, target); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	fmt.Fprintf(stdout, "created %s/%s\n", workspace, target)
	return 0
}

func runRemove(args []string, manager core.Manager, stdin io.Reader, stdout, stderr io.Writer) int {
	var workspace string
	var target string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch arg {
		case "--workspace", "-w":
			if workspace != "" {
				fmt.Fprintln(stderr, "workspace specified more than once")
				return 1
			}
			if i+1 >= len(args) {
				fmt.Fprintln(stderr, "workspace flag requires a value")
				return 1
			}
			i++
			workspace = args[i]
		default:
			if target != "" {
				fmt.Fprintln(stderr, "unexpected argument:", arg)
				return 1
			}
			target = arg
		}
	}

	if workspace == "" {
		workspace = defaultWorkspace
	}

	if workspace != "" && !core.ValidateName(workspace) {
		fmt.Fprintln(stderr, "invalid workspace name")
		return 1
	}

	reader := bufio.NewReader(stdin)

	if target == "" {
		if workspace == defaultWorkspace {
			fmt.Fprintln(stderr, "workspace name required for workspace removal")
			return 1
		}
		if ok, err := confirm(reader, stdout, workspace); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		} else if !ok {
			fmt.Fprintln(stderr, "aborted")
			return 1
		}
		if err := manager.RemoveWorkspace(workspace); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		fmt.Fprintf(stdout, "removed workspace %q\n", workspace)
		return 0
	}

	if !core.ValidateName(target) {
		fmt.Fprintln(stderr, "invalid project name")
		return 1
	}

	confirmKey := workspace + "/" + target
	if ok, err := confirm(reader, stdout, confirmKey); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	} else if !ok {
		fmt.Fprintln(stderr, "aborted")
		return 1
	}

	if err := manager.RemoveProject(workspace, target); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	fmt.Fprintf(stdout, "removed %s/%s\n", workspace, target)
	return 0
}

func runComplete(args []string, manager core.Manager, stdout, stderr io.Writer) int {
	if len(args) < 2 {
		return 1
	}

	index, err := strconv.Atoi(args[0])
	if err != nil || index < 0 {
		return 1
	}

	words := args[1:]
	if index > len(words) {
		index = len(words)
	}

	current := ""
	if index < len(words) {
		current = words[index]
	}

	prev := ""
	if index > 0 && index-1 < len(words) {
		prev = words[index-1]
	}

	workspaceExpecting := prev == "--workspace" || prev == "-w"

	workspace := defaultWorkspace
	for i := 1; i < len(words); i++ {
		token := words[i]
		if token == "--workspace" || token == "-w" {
			if i+1 < len(words) {
				if i+1 == index {
					break
				}
				val := words[i+1]
				if core.ValidateName(val) {
					workspace = val
				}
			}
			i++
			continue
		}
	}

	tokensUntilCurrent := words[1:]
	if index < len(words) {
		tokensUntilCurrent = words[1:index]
	}

	subcommand := ""
	for _, token := range tokensUntilCurrent {
		switch token {
		case "create", "rm", "list", "ls", "init", "help":
			subcommand = token
			break
		}
		if subcommand != "" {
			break
		}
	}

	suggestions := completeSuggestions(subcommand, workspace, workspaceExpecting, current, manager)
	for _, item := range suggestions {
		fmt.Fprintln(stdout, item)
	}
	return 0
}

func completeSuggestions(subcommand, workspace string, workspaceExpecting bool, current string, manager core.Manager) []string {
	if subcommand == "ls" {
		subcommand = "list"
	}

	accumulator := make(map[string]struct{})
	addMatches := func(items []string) {
		for _, item := range items {
			if strings.HasPrefix(item, current) {
				accumulator[item] = struct{}{}
			}
		}
	}

	workspaces := safeListWorkspaces(manager)

	if workspaceExpecting {
		addMatches(workspaces)
		return mapKeys(accumulator)
	}

	defaultProjects := safeListProjects(manager, workspace)

	switch subcommand {
	case "":
		addMatches([]string{"create", "list", "ls", "rm", "help", "init", "--help", "-h"})
		addMatches(workspaces)
		addMatches(defaultProjects)
	case "create":
		addMatches([]string{"--workspace", "-w"})
		addMatches(defaultProjects)
	case "rm":
		addMatches([]string{"--workspace", "-w"})
		addMatches(defaultProjects)
	case "list":
		addMatches([]string{"--workspace", "-w", "--workspaces"})
		addMatches(defaultProjects)
	}

	return mapKeys(accumulator)
}

func safeListWorkspaces(manager core.Manager) []string {
	items, err := manager.ListWorkspaces()
	if err != nil {
		return []string{}
	}
	return items
}

func safeListProjects(manager core.Manager, workspace string) []string {
	if !core.ValidateName(workspace) {
		return []string{}
	}
	items, err := manager.ListProjects(workspace)
	if err != nil {
		return []string{}
	}
	return items
}

func mapKeys(m map[string]struct{}) []string {
	if len(m) == 0 {
		return []string{}
	}
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func confirm(reader *bufio.Reader, stdout io.Writer, key string) (bool, error) {
	fmt.Fprintf(stdout, "Type %q to confirm: ", key)
	text, err := reader.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return false, err
	}
	text = strings.TrimSpace(text)
	return text == key, nil
}

func printLines(w io.Writer, lines []string) {
	for _, line := range lines {
		fmt.Fprintln(w, line)
	}
}

func printHelp(w io.Writer) {
	_, _ = io.WriteString(w, `goto - fast directory switching

Usage:
  goto <project> [--workspace|-w <name>]   Navigate to a project
  goto <workspace>                         Navigate to a workspace
  goto list|ls [--workspace|-w <name>]     List projects
  goto list|ls --workspaces                List workspaces
  goto create <project> [--workspace <name>] Create project
  goto create --workspace|-w <name>        Create workspace
  goto rm <project> [--workspace <name>]   Remove project (requires confirmation)
  goto rm --workspace|-w <name>            Remove workspace (requires confirmation)
  goto init                                Output shell integration
  goto help|--help|-h                      Show help
`)
}

func printInit(w io.Writer) {
	_, _ = io.WriteString(w, `goto() {
  if [[ "$#" -eq 0 ]]; then
    command goto
    return
  fi

  case "$1" in
    help|--help|-h|create|list|ls|rm|init)
      command goto "$@"
      return
      ;;
  esac

  local destination
  destination="$(command goto "$@")" || return
  if [[ -z "$destination" ]]; then
    return
  fi
  if [[ "$destination" == /* ]]; then
    cd "$destination"
  else
    printf '%s\n' "$destination"
  fi
}

_goto_complete() {
  if [[ -n "$BASH_VERSION" ]]; then
    local words=("${COMP_WORDS[@]}")
    local cword="${COMP_CWORD}"
    COMPREPLY=($(command goto __complete "$cword" "${words[@]}"))
  elif [[ -n "$ZSH_VERSION" ]]; then
    local cword="$CURRENT"
    reply=($(command goto __complete "$cword" "${words[@]}"))
  fi
}

if [[ -n "$BASH_VERSION" ]]; then
  complete -F _goto_complete goto
elif [[ -n "$ZSH_VERSION" ]]; then
  compctl -K _goto_complete goto
fi
`)
}
