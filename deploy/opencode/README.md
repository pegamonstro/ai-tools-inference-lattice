# OpenCode on the Mac M1 — committed Lattice config

This directory is the source of truth for the OpenCode config used on the Mac
M1 (the host the Lattice guard allowlist protects). It is committed so the
config can be reviewed, diffed, reapplied, and rolled back instead of being
hand-edited on the host.

| file | purpose |
|---|---|
| `opencode.json.template` | the committed config (provider, allowlist, safe permissions) |
| `../scripts/apply-opencode-config.sh` | dry-run-by-default installer with timestamped backup and `--rollback` |
| `../scripts/tests/test_apply_opencode_config.sh` | fixtures; runs the installer against throwaway `HOME`s |

## One entry point

The only base URL in the config is:

```
http://100.80.26.89:8080/v1
```

That is the Lattice frontend (VPN/tailnet). Do not point OpenCode at a gateway's
Ollama port, at a loopback gateway, or at any host other than the frontend. A
direct gateway host bypasses the Lattice control plane, the memory guard, and
telemetry. The installer rejects any template whose only non-schema URL is not
the frontend, so a direct host cannot creep back in through a config change.

## Model allowlist

OpenCode is allowed to offer exactly these models (the guard allowlist):

| model | notes |
|---|---|
| `gemma4:12b` | small / fast |
| `gemma4:26b` | **default** (`model` and `small_model`) |
| `gemma4:31b` | largest allowlisted model |
| `qwen3.8:27b` | second family |

Anything else — including every cloud-tagged model (`*:cloud`) — is
deliberately absent. The installer refuses a template that adds a `:cloud`
model or changes the set above, so a removed cloud entry cannot return by
accident. If the allowlist should change, change
`opencode.json.template`, the expected list in `apply-opencode-config.sh`, and
the fixture in the same PR so review sees all three.

The 32768 context cap per model mirrors the existing M1 OpenCode config. It is
a client-side declaration only; the gateway still applies its own memory guard.

## Apply

Default is a dry run. It prints the target, whether a backup would be created,
and a unified diff — and writes nothing.

```sh
# from the repo root
scripts/apply-opencode-config.sh            # dry-run
scripts/apply-opencode-config.sh --apply    # write
scripts/apply-opencode-config.sh --rollback # restore newest backup
scripts/apply-opencode-config.sh --rollback /path/to/opencode.json.bak.20261130T101500Z
```

Target resolution, in order:

1. `$OPENCODE_CONFIG_FILE`
2. `$XDG_CONFIG_HOME/opencode/opencode.json`
3. `~/.config/opencode/opencode.json`

`--apply` copies any existing config to
`opencode.json.bak.<UTC timestamp>` in the same directory **before** writing
the template. `--rollback` restores the newest `.bak.*` (or the file you name)
and first saves the replaced file as `opencode.json.pre-rollback.<UTC timestamp>`
so a mistaken rollback is itself recoverable. A failed `--rollback` when no
backup exists exits non-zero and changes nothing.

The script only manages the config file. It never installs or uninstalls
OpenCode, never edits shell startup files, and never touches the network.

## PATH precedence (stale Homebrew 1.15.10)

The M1 has two OpenCode binaries. The managed install lives at
`~/.opencode/bin/opencode`. Homebrew also has one under `/opt/homebrew/bin`
(Intel Macs: `/usr/local/bin`) and it is stale — Homebrew's `opencode 1.15.10`
must not win the lookup.

**Do not uninstall the Homebrew copy.** Just make the managed directory win:

```sh
# ~/.zshrc (before any other PATH edits)
export PATH="$HOME/.opencode/bin:$PATH"
```

Then verify in a fresh shell:

```sh
hash -r
command -v opencode     # must print $HOME/.opencode/bin/opencode
opencode --version      # must NOT print 1.15.10
```

If `command -v` still prints `/opt/homebrew/bin/opencode`, a later line in the
same startup file (or `/etc/paths` / a profile.d fragment) is re-prepending
Homebrew. Move the managed `PATH` line below it, or prepend again after it. On
an Intel Mac the stale path is `/usr/local/bin/opencode`. The Homebrew install
is left in place, just shadowed; removing it would be a separate, human-gated
change.

## Test

```sh
scripts/tests/test_apply_opencode_config.sh
```

The fixtures build throwaway `HOME` roots under `mktemp -d` and cover: dry run
writes nothing; `--apply` installs the template; a second `--apply` is a no-op;
an existing config is backed up with a UTC timestamp; `--rollback` and
`--rollback FILE` restore; a missing backup fails cleanly; a direct-gateway URL,
a `:cloud` model, and an allowlist change are rejected before any write; and
the PATH note above still names the managed directory, the Homebrew directory,
and the stale `1.15.10` version.

## Rollback of this change

Reverting the config on a host needs no repo change:

```sh
scripts/apply-opencode-config.sh --rollback
```

Reverting the committed files is a normal `git revert` of the PR. No deploy, no
restart, and no uninstall is involved.
