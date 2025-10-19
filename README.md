# goto

Minimal directory switcher under `~/goto/`.

```bash
make install   # prints PATH hint + shell function
make build     # builds bin/goto
make test      # runs go test ./...
```

Add the printed `export PATH=…` and `goto()` function to your shell RC and then reload. Tab completion is included.

## Usage

```bash
goto create demo            # creates ~/goto/default/demo
goto create demo -w work    # ensures workspace and creates project
goto list                   # projects in default workspace
goto list --workspaces      # all workspaces
goto demo                   # prints path for cd via shell function
```
