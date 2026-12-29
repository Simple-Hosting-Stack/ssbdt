# Scripting

`ssbdt` can run your own commands at several points in a deployment. They are
defined in the deployment file (`deploy.toml` by default).

| Section              | Runs on      | When                                    | Versioned only |
| -------------------- | ------------ | --------------------------------------- | -------------- |
| `local-script`       | your machine | after build and publish, before copying | no             |
| `preversion-script`  | the server   | after copying, before `current` moves   | yes            |
| `postversion-script` | the server   | after `current` moves                   | yes            |
| `server-script`      | the server   | last                                    | no             |

## Deployment order

1. `build-tasks`
2. `publish-tasks`
3. Local scripts
4. Copy `publish-folder` to the server
5. Preversion scripts
6. Point `current` at the new release
7. Postversion scripts
8. Server scripts

Steps 5 to 7 happen only when the environment has `use-versioned = true`.
Otherwise preversion and postversion scripts are skipped with a warning.

The deployment stops at the first failure.

## Defining scripts

Each script has a name and a list of commands:

```toml
[server-script.restart]
commands = [
  'sudo systemctl restart myapp',
  'systemctl is-active myapp',
]
```

You can define several scripts per section. They run in name order (plain
string order, so `10-x` runs before `2-y`). Prefix names with `01-`, `02-` and
so on to control the order. Do not use `/` in a local script name, because the
name becomes part of a file name.

TOML literal strings (`'...'`) keep quotes, `$` and backslashes as written. Use
`'''...'''` for a command that contains a single quote or spans several lines.

Scripts are not tied to an environment: every script runs whichever
environment you deploy with `--env`.

## Local scripts

The commands of one local script are written to a temporary file and run with
`/bin/bash`, in the directory where you started `ssbdt`.

- Commands share one shell, so `cd` and variables carry over to later commands.
- The script runs with `set -eo pipefail`: a failing command or pipeline stops
  it. Add `|| true` to a command that is allowed to fail.
- The temporary files are not deleted afterwards. Do not put secrets in them.

```toml
[local-script.01-test]
commands = [
  'go test ./...',
]

[local-script.02-assets]
commands = [
  'mkdir -p dist/static',
  'cp -R static/. dist/static/',
]
```

### Using local scripts instead of a task runner

If `use-taskfile` or `use-makefile` is set but `task` or `make` is not
installed, the deployment fails. If at least one local script has a command, the
tasks are instead skipped with a warning and the local scripts are expected to
do the work. Local scripts run after the point where build and publish tasks
would have run.

## Server scripts

`server-script`, `preversion-script` and `postversion-script` commands run over
SSH, using the `ssh-connection` of the environment.

- **Each command is a separate SSH session.** `cd` and variables do not carry
  over. Join dependent commands with `&&`.
- Commands run in the remote user's login shell, starting in its login
  directory.
- `set -e` and `pipefail` are **not** added. A command fails only if its final
  exit status is non-zero, so `false; true` succeeds.
- There is no terminal, so a command that prompts, such as `sudo` asking for a
  password, will not work. Configure passwordless `sudo` for what you need.

```toml
[server-script.01-reload]
commands = [
  'cd /srv/myapp && ./bin/reload',
]
```

## Versioned deployments

With `use-versioned = true`, each deployment is copied to its own folder and a
`current` symlink points at the live one:

```text
/srv/myapp/
├── 20260101120000/
├── 20260102093000/
└── current -> 20260102093000
```

Run your application from `<remote-folder>/current/`. Old releases are not
deleted, and a release whose copy or preversion script failed stays on disk.

`current` must be a symlink or not exist yet. A real file or folder with that
name stops the deployment.

### Variables

Preversion and postversion commands get these variables. Server scripts and
local scripts do not.

| Variable             | Value                        |
| -------------------- | ---------------------------- |
| `SSBDT_RELEASE_DIR`  | folder of the new release    |
| `SSBDT_CURRENT_LINK` | path of the `current` symlink |

They are built from `remote-folder`, so use an absolute `remote-folder` if your
commands change directory.

During preversion, `current` still points at the previous release. On the first
deployment it does not exist yet.

### Failures

| What fails    | Result                                                        |
| ------------- | ------------------------------------------------------------- |
| Preversion    | `current` is not moved                                        |
| Postversion   | `current` already points at the new release; no rollback      |
| Server script | the files are deployed (and `current` moved); no rollback     |

## Complete example

```toml
[config]
app-name = 'myapp'
use-taskfile = true
build-tasks = ['build']
publish-tasks = ['publish']
publish-folder = './dist'

[local-script.01-test]
commands = ['go test ./...']

[preversion-script.01-check]
commands = ['test -x "$SSBDT_RELEASE_DIR/myapp"']

[postversion-script.01-restart]
commands = [
  'sudo systemctl restart myapp',
  'systemctl is-active myapp',
]

[server-script.01-report]
commands = ['ls -l /srv/myapp']

[remote-config.default]
ssh-connection = 'web1'
remote-folder = '/srv/myapp'
use-versioned = true
```

```sh
ssbdt deploy                              # deploy.toml, "default" environment
ssbdt deploy --file prod.toml --env prod  # another file and environment
```

## Editing scripts

`ssbdt edit` opens a terminal editor with a section for each script type. Saving
removes comments and unknown settings from the file; the editor warns you when
you open a file that has them.

## Trying a configuration

A build made with the `localdev` tag (`task build-localdev`) logs local and
server commands without running them. It also skips tasks and the copy, and
looks for a relative deployment file under `./work/`.
