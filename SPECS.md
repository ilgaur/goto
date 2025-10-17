# goto - Fast Directory Switching Tool

## Overview
A minimal Unix-philosophy tool for fast directory switching in the terminal. Organizes directories into workspaces under `~/goto/`.

## Directory Structure
```
~/goto/
  default/
    project1/
    project2/
  private/
    secret-project/
  work/
    client-a/
```

## Commands

### Navigation
```bash
goto <project>                      # cd to ~/goto/default/<project>
goto <project> --workspace|-w <ws>  # cd to ~/goto/<ws>/<project>  
goto <workspace>                     # cd to ~/goto/<workspace>/
```

### Creation
```bash
goto create <project>                     # creates ~/goto/default/<project>/
goto create <project> --workspace|-w <ws> # creates ~/goto/<ws>/<project>/
goto create --workspace|-w <ws>          # creates ~/goto/<ws>/
```

### Listing
```bash
goto list|ls                        # lists projects in default workspace
goto list|ls --workspace|-w <ws>    # lists projects in specific workspace
goto list|ls --workspaces           # lists all workspaces
```

### Removal
```bash
goto rm <project>                   # removes ~/goto/default/<project>
goto rm <project> --workspace|-w <ws> # removes ~/goto/<ws>/<project>
goto rm --workspace|-w <ws>         # removes entire workspace
```

Removal requires confirmation by typing the full path (e.g., `private/secret-project`).

### Help
```bash
goto                                # shows help
goto help                           # shows help
goto --help|-h                      # shows help
```

## Naming Rules
- Lowercase letters, numbers, hyphens only
- Must start with a letter
- Valid: `my-project`, `test-1`, `client-a`
- Invalid: `MyProject`, `my_project`, `123-test`

## Shell Integration
Requires sourcing a shell function to change directory in current shell:
```bash
# Add to ~/.bashrc or ~/.zshrc
source <(goto init)
```

## Implementation Requirements
- Single binary
- No configuration files
- No external dependencies
- Shell function wrapper for cd capability
