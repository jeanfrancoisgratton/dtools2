# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html) since version 2.7.1.

## Unreleased


## [3.9.0] - 2026-12-28

### Added

- Shell completion of arguments: TAB now offers the names of the daemon's containers, images, networks and volumes, fetched live from the daemon targeted by the command line (`-H`, `--runtime`)
  - Container commands only offer the containers they can act on: `start` the stopped ones, `stop` / `kill` / `container port` the running or paused ones, `pause` / `exec` / `container attach` the running ones, `unpause` the paused ones. Each container's image and status is shown next to its name
  - Commands taking several names (`rmc`, `rmi`, `rmv`, `rmn`, `start`, `stop`...) do not offer the names already typed
  - `cp` offers `CONTAINER:` for one argument and host files for the other
  - Flag values: `run --network`, `run -v`, `volume backup` / `restore -i`, `network create --driver`, `build --progress`, `--runtime`
  - `blacklist add RESOURCE_TYPE` offers the daemon's resources of that type, `blacklist rmb RESOURCE_TYPE` the blacklisted ones, and `get tags` the repositories of the default registry's catalog
  - Completion scripts installed by earlier versions need not be regenerated
- README: the `completion` section lists what each argument completes to

### Changed

- **Packaging:** the Debian and Red Hat packages are now named `dtools2`, like the Alpine one (they were named `dtools`). The binary is unchanged: `/opt/bin/dtools`
  - RPM: `dtools2` obsoletes `dtools` (< 3.9.0), so `dnf upgrade` replaces `dtools` with `dtools2` on its own
  - deb: `dtools2` conflicts with, replaces and provides `dtools`. apt has no equivalent of RPM's *Obsoletes*, so `apt upgrade` will not switch over: run `apt install dtools2` once on each host, which removes `dtools`
- Commands that take no resource names (`lsc`, `lsi`, `lsv`, `lsn`, `startall`, `system clean`...) no longer complete local file names on TAB
- README brought up to date with the code. It no longer documents nonexistent TLS flags (`--ca-cert`, `--cert`, `--key`, `--insecure-skip-verify`), nor claims that every subcommand is also available at the root level, nor that `login` prompts for the username. It now documents `container port`, the `exec -- COMMAND` argument ordering, and the containerd backend's limits (`container port` unsupported, blacklist not enforced)

### Fixed

- Every TAB, even to complete a command's name, connected to the daemon, ignoring the `-H` / `--runtime` typed on the command line. When no runtime answered, each TAB took 5 seconds and printed the connection error to stdout, which the shell took as completion candidates


## [3.8.0] - 2026-12-27

### Added

- `volume backup` now saves the volume configuration (driver, driver options, labels) in the archive, as a `.dtools-volume.json` entry ahead of the volume content
- `volume restore` creates a missing volume with that configuration. The `com.docker.volume.anonymous` label is not carried over, as it would make the restored volume prunable as an anonymous one
- `volume restore` warns when the target volume already exists with a configuration different from the archived one
- README: a *Caveats* section for `volume backup` / `restore`: UID/GID preservation is not guaranteed, extended attributes are not preserved, driver options are restored verbatim, etc.

### Changed

- `volume restore` no longer deletes and re-creates an existing volume: the volume is kept, configuration included, and only its content is wiped
- Archives made before 3.8.0 are restored as before (a missing volume then gets the daemon defaults); older releases restore 3.8.0 archives fine, ignoring the configuration entry

### Fixed

- `volume backup` on a volume that does not exist silently created an empty volume, and reported its empty archive as a successful backup; it now fails
- `volume restore` destroyed the volume before noticing that the archive was corrupted or not compressed as its name says; the archive is now checked before any container is stopped or the volume is touched
- `volume restore` onto an existing volume lost its driver, driver options and labels, as the volume was re-created with the daemon defaults
- `volume restore` onto an existing volume backed by a bind mount or a network share merged the archive into the previous content, since deleting such a volume does not delete its content


## [3.7.0] - 2026-12-25


### Changed

- `container pause` / `container unpause` are now promoted to root-level commands
- clearer output : \n before the `ls` commands header

## [3.6.2] - 2026-12-20

### Changed

- `dtools lsc` now sorts container by state (created, exited, paused, etc)
- build dependencies updated


## [3.6.1] - 2026-12-20

### Added

- `dtools lsc` : added color for _created_ but not _started_ containers


## [3.6.0] - 2026-12-19

### Changed

- `dtools lsc [-x]` : enhanced readability between running/non-running containers
- other readability enhancements on all other _list_ commands (`lsv`, `lsb`, `lsn`)


## [3.5.1] - 2026-12-15

### Changed

- The extended container information (`dtools container info`) now ends with a blank line, so it no longer runs into the next prompt or command output
- The `go` directive in `src/go.mod` is now 1.27.5, in line with `go.version` and `dtools2.json`

### Removed

- Stale files that were still in the tree: `docs/ROADMAP.md`, `docs/dtools-go_test_failure.txt` and `src/dtools.json` (a leftover 2.7.2 descriptor, superseded by `dtools2.json`)

## [3.5.0] - 2026-12-09

### Changed

- **Breaking:** `dtools -h` has been decluttered: a number of commands are no longer registered at the root level and are now only available under their group (see *Removed* below for the list and the replacements). Container list, remove, start, stop, kill, restart and rename stay at the root level
- `container` now also answers to `containers`, `cont` and `con`
- Go 1.27.5 is now the build toolchain (`go.version`, `dtools2.json`)
- `version-bump.sh` was rewritten. `-v <version>` bumps the package version, `-r <release>` the release number and `-g <goversion>` the Go version; a flag left out keeps the current value, and `-v` without `-r` resets every distro's release counter to 1

### Added

- Project icon (`images/dtools2_icon.png`)

### Removed

- Root-level forms of these commands; use the group form instead:
  - `dtools info`, `pause`, `unpause`, `startall`, `stopall`, `killall`, `restartall`, `attach`, `inspect` and `port` → `dtools container <command>`
  - `dtools load`, `save` and `commit` → `dtools image <command>`
  - `dtools prune` (volumes) → `dtools volume prune`
  - the `inspi`, `inspn` and `inspv` / `insv` shortcuts → `dtools image inspect`, `dtools network inspect` and `dtools volume inspect`

## [3.4.0] - 2026-11-10

### Added

- `dtools port CONTAINER [PRIVATE_PORT[/PROTO]]`: lists the published port mappings of a container, like `docker port`. The protocol defaults to `tcp`; exposed ports that are not published are skipped; `--json` and quiet mode are honoured. An unpublished `PRIVATE_PORT` gives a "No such port mapping" warning and an invalid one an error

### Removed

- Arch Linux packaging (`__archlinux/`); the `archlinux` stub is now disabled in `dtools2.json`

## [3.3.1] - 2026-11-03

### Changed

- `dtools stop/stopall` and `dtools kill/killall` used to share the same output: `container XYZ STOPPED`. Now the proper verb (STOPPED or KILLED) is used for each case:
  - container XYZ **STOPPED**
  - container XYZ **KILLED**

## [3.3.0] - 2026-11-02

### Added

- Unit tests across all packages (fake docker daemon in `src/internal/testutil`)
- `inspv`, `inspn` and `inspi` shortcuts for the volume, network and image `inspect` (`insv` is kept)

### Changed

- Failing commands now exit with code 1, like docker (they used to exit 0)
- `version`, `blacklist`, `env`, `get`, `login` and `completion` no longer contact the daemon; "Connected to" is only shown once connected
- Bare `inspect` now always means containers (it could resolve to the volume, network or image `inspect`)
- `run -v` now creates a missing host directory (like docker), resolves relative and `~` paths, and keeps mode options (`:z`, `:Z`...)
- Public images on an explicit registry (quay.io, ghcr.io...) can be pulled without a stored login

### Fixed

- `login` no longer drops the other settings of `~/.docker/config.json` (`credsStore`, `currentContext`, `proxies`, ...)
- `load` never uploaded the archive
- `pause` / `unpause` always failed with HTTP 404
- Crash of `rmn` on a network still in use; daemon errors are now shown as-is
- `-B` now works in quiet mode for `rmv`, `rmi` and `rmn`, so `prune -B` and `clean -B` remove blacklisted resources
- Blacklist: `rmi nginx` is now blocked when `nginx` was blacklisted; names with uppercase letters are now protected; `image` and `images` behave the same
- `run -p` accepts IPv6 host addresses (`[::1]:8080:80`)
- `lsc --format Name` now prints the container names
- `prune` and `clean` restore quiet mode after a failure; `clean` honours `-q` and reports accurate counts
- Registry commands honour `$DOCKER_CONFIG`
- `inspv` works as documented
- `lsi --json` no longer outputs malformed keys such as `"ParentId.omitempty"`

### Security

- `cp` from a container could write files outside the destination through a symlink in the archive

## [3.2.1] - 2026-11-02

### Changed

- `startall` now only targets non-running containers
- `restartall` now only restarts the containers that were running when invoked; it used to also start containers that were already stopped

### Fixed

- `restart -k` / `restartall -k`: containers were killed but never restarted, as the daemon still reported them running right after the kill; dtools now waits for them to exit before starting them
- `start` no longer silently ignores a container that is already running (warning) or that does not exist (error)

## [3.2.0] - 2026-10-18

### Added

- New `dtools volume backup` and `dtools volume restore` commands, folded in from `dvol` (which is being phased out); they use dtools' own REST client, so `-H`, TLS, `-V` and the timeout flags apply
- Backups can now be xz-compressed (`.xz`/`.txz`), not only gzipped

### Changed

- Unlike `dvol`, every daemon response is validated; on failure, the temp container and partial archive are cleaned up, and stopped containers are restarted unless the volume was already reset
- Restoring a blacklisted volume issues a warning and proceeds

### Fixed

- Restoring a volume still referenced by stopped containers now wipes its content instead of merging the archive into the old data
- The archive is opened before the volume is reset, so a wrong path no longer destroys the volume

## [3.1.1] - 2026-09-21

### Added

- New `dtools backend active` command to show the currently selected backend on demand

### Changed

- The routine "Using backend: ..." message is no longer printed for the expected case (explicit `--runtime`, or auto-detect resolving to docker/podman); it's now only shown when auto-detect falls back to containerd, since that's the case worth knowing about

## [3.0.2] - 2026-09-21

### Changed

- The backend probe and _normal_ clients now use different fast-fail http timeouts

## [3.0.1] - 2026-09-21

### Added

- New `containerd` backend (`--runtime containerd`), auto-detected as a fallback when no docker/podman daemon is reachable
- New `Backend` abstraction: `container`/`image`/`system` commands now work against docker, podman, or containerd; `network`, `volume`, `run`, `build`, `exec`, `logs` and `cp` remain docker/podman-only and report "not supported" on containerd
- New flags: `--runtime`, `--containerd-socket`, `--namespace`/`-N`, `--all-namespaces`/`-A` (containerd namespace selection, list-only)

### Changed

- **Breaking:** `-A` is now `--all-namespaces` (was `--api-version`); `--api-version` moved to `-V`

### Removed

- **Breaking:** the `-V`/`--version` flag; use `dtools version` instead

## [2.8.0] - 2026-08-10

### Fixed

- `--rm`, `--network` and a host of other ignored flags in the `run` subcommand
- The `build` command now fully works with podman and docker's BuildKit

## [2.7.2] - 2026-08-08

### Changed

- `lsb` output is now displayed in JSON instead of tables

### Removed

- Shell completion packaging scripts

## [2.7.1] - 2026-07-17

### Added

- Test files

### Changed

- Version numbering now aligned with SemVer
- Packaging scripts enhancements

## [2.70.00] - 2026-05-01

### Changed

- Blacklist subcommands behaviour changes
- Modified output of `lsc`

## [2.60.00] - 2026-03-31

### Added

- Extra capabilities (flags) to `dtools run`

### Changed

- GO version bump -> 1.26.1
- Upgraded to helperFunctions/v5

## [2.52.00] - 2026-03-03

### Changed

- Temp closure of development of dtools, with `dtools build` still not working

## [2.51.00] - 2026-02-14

### Fixed

- `dtools run` and `dtools build`

## [2.50.00] - 2026-02-01

### Added

- `inspect` feature on containers (more objects to come)

### Changed

- Updated to GO 1.26

### Fixed

- http timeouts on long http transactions
- http 409 on `dtools kill`

## [2.40.01] - 2026-01-30

### Added

- Completed the `commit`, `load`, and `save` commands

### Changed

- Removed duplicate code

## [2.31.00] - 2026-01-30

### Added

- Environment support (`-e` flag) in `dtools run`
- New feature: `dtools attach`

## [2.30.00] - 2026-01-29

### Added

- Completed the `cp` command

### Changed

- Moved `sys catalog` and `sys tags` to the new `get` subcommand

## [2.21.01] - 2026-01-07

### Added

- The `--json [--format] --file` output handlers

## [2.20.00] - 2026-01-06

### Added

- New features: `rm`, `clean` and `sys info`

## [2.12.00] - 2026-01-04

### Added

- The forgotten `volume create` command

## [2.11.00] - 2026-01-04

### Added

- The (forgotten !) `build` command

## [2.00.00] - 2026-01-03

### Changed

- Complete rewrite

## [0.10.00] - 2025-11-11

### Added

- Initial version
