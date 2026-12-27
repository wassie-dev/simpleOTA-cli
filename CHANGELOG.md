# Changelog

All notable changes to simpleota are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.2.3] - 2026-12-27

### Changed

- The `simpleota` agent skill sets up boards with a registration token
  (`soto_reg_`) and SimpleOTAClient 1.3.0. It also covers allowing boards to
  register and moving boards off device and project tokens.
- The skill's polling mode examples confirm a new build only after a
  successful check-in. With `manual_confirm`, the skill makes a successful
  check-in part of the health check.
- The skill resumes a deployment with rolled back devices only when every
  failure is a `confirm_timeout` rollback, and you confirm that each board was
  waiting to register and is now allowed.

## [0.2.2] - 2026-12-21

### Added

- A `simpleota` agent skill in `skills/simpleota/`, installable with
  `npx skills add wassie-dev/simpleOTA-cli --skill simpleota`. It covers
  setting up OTA updates on an ESP32 and operating a fleet with the CLI.
- `make skill-check`, run in CI, checks that every `simpleota` command and
  flag the skill names exists.

### Changed

- Built with Go 1.27.5, with `filippo.io/age` 1.4.0, `golang.org/x/term`
  0.49.0, `golang.org/x/mod` 0.44.0 and `github.com/zalando/go-keyring` 0.2.9.

## [0.2.1] - 2026-11-25

### Fixed

- A device created in the dashboard has no device ID until it checks in.
  `device list` now shows `(not saved yet)` in its DEVICE column, and
  `device show` names it by its name, or by its UUID when it has no name,
  and shows `(not saved yet)` as its device ID. With `--json`, its
  `device_id` is `null`, not `""`.
- An empty or blank device argument, such as `device show ""`, no longer
  matches a device without a device ID.
- The empty `device list` message no longer says devices appear only once
  their firmware checks in.

## [0.2.0] - 2026-11-18

### Added

- Signed builds are strict-ready: after a signed upload, `release` and
  `build upload` sign a short text with the same key, naming the project,
  the key, the build number the server gave the build and its SHA-256, and
  attach that strict signature. Only the signature is sent. Strict mode is
  part of client API 1.2, and no released client has it yet. Once a client
  has it, a device in strict mode takes only such builds, and cannot be
  offered an old signed image under a higher build number, or another
  project's image signed with a shared key.
- `build make-strict <build> <bin>` makes a build uploaded earlier
  strict-ready: one whose strict signature failed after the upload, or one
  from an older CLI.
- `build show` and the `release` and `build upload` results say whether a
  build is strict-ready, and `build show` names the key that signed it.
  With `--json`, these and `build list` have `strict_ready`, and
  `build show` has `key_id`. The plain-text `build list` table does not
  show strict readiness.
- The `key generate` snippet ends with a commented `cfg.project_id` line, for
  clients with API 1.2.

### Changed

- A signed `release` uploads, makes the build strict-ready and then creates
  and starts the deployment, instead of using one quick-release call, so a
  deployment never offers a signed build without its strict signature. The
  channel is checked before the upload. If the deployment is not created or
  does not start, the error names the build and the command to finish with.
  Unsigned releases still use one call. This needs a server with the
  strict-signature endpoint.

## [0.1.4] - 2026-11-11

### Added

- `release` and `deployment create` report the server's count of active
  devices in the new deployment's audience whose last reported metadata is
  compatible with the build, in text and as
  `compatible_audience_device_count` in `--json`. The count does not apply the
  rollout percentage, and a device's next check-in can change it.
  `--require-devices` makes them exit 4 when the count is 0. A server too old
  to report it leaves the count `null`, and `--require-devices` then exits 1.
- `deployment devices [id]` lists the devices that count includes, reading
  every page from the server.

### Removed

- `deployment wait`. Devices may check in once a day, so CI cannot wait for
  them; use `--require-devices` on `release` or `deployment create`, and
  `deployment show` to follow a rollout.

### Fixed

- `deployment resume` can resume a paused deployment that targets every
  device: pass `--all-devices` to confirm, as for `deployment create`. Without
  it, the command stops with exit code 2 and shows the command to run.
- `key generate` no longer deletes the new private key when the server's reply
  to the registration is lost or is a server error. It checks the project's
  keys and finishes if the key was registered. Otherwise it keeps the
  encrypted key, and running the same command again finishes the job.
- The `key generate` snippet pins your default signing key next to the new
  key, instead of the project's newest other key. A default key set by an
  older version at a custom path is read once, with its passphrase, to
  recognise it.
- `release` and `build upload` refuse ESP-IDF's `bootloader.bin`,
  `partition-table.bin` and `ota_data_initial.bin`, which are not OTA app
  images. The content check is still only the image header's first byte and
  chip ID.
- A device whose ID is a MAC address can be named in any case, with colons or
  dashes, as the server stores it in one form.
- `release` and `build upload` check the binary before loading the signing
  key, so a wrong file is reported as such instead of as a missing passphrase.
- When a `release` or `build upload` fails without showing whether the server
  created anything, the command reads the project and lists each build of the
  binary, and for `release` its deployments, with how they differ from what
  was asked for. It still exits 1, claims none of them, and sends nothing
  again.
- When `release` stops because the project already has the binary, it lists
  that build's running deployments.
- Text from the server, such as a failure reason a device reported or a device
  ID, could carry terminal control sequences that recoloured, retitled or
  overwrote the terminal, or forged output lines. Text output now shows
  control characters as escapes such as `\x1b`, and doubles backslashes. JSON
  keeps the exact values, and now escapes C1 control characters too; a tool
  that decodes them, such as `jq -r`, still prints them raw.
- With `--json`, an unknown flag or command now prints the JSON error object
  to stdout, as for other errors.
- A staff account's change to another owner's project, which the server
  refuses, is explained as read-only access, with exit code 3, instead of as
  a missing project or deployment.
- A failure line names the device by the ID it reports when that is plain
  printable text, and by its UUID otherwise. The JSON failure object adds
  `device`.
- `SIMPLEOTA_PROJECT:` prefixes only errors about that project, not network
  errors.
- A `go install` build reports its version without a leading `v`, as release
  builds do.

### Changed

- An unknown deployment ID exits with code 2, like an unknown build or
  device, instead of 1.
- Times in text output end in `UTC`, the zone they were always shown in.
- Exit code 4 now means only that `--require-devices` found no active device
  in the audience with compatible metadata. Exit code 5 is no longer used.
- On Windows, two `simpleota` commands saving the config or the credentials
  file at the same moment could fail with "Access is denied". The save now
  retries for up to a second.
- Commands running at the same time, such as `login`, `project use` and
  `key generate`, could undo each other's changes to the config file, and
  logins to different servers could drop each other's stored tokens. Each
  change now reads the file afresh under an operating system lock shared by
  every `simpleota` process, which ends with the process. `login` and
  `logout` change the stored token and the config in one step.

## [0.1.3] - 2026-11-06

### Added

- `login` offers to open the API tokens page in your browser: press Enter at
  the prompt. `--no-browser` removes the offer, and it is not made over SSH or
  without a graphical session.

### Fixed

- An error about the number of arguments to a nested command pointed at the
  wrong help page. It now shows the command's usage.
- An invalid stored token was reported as "the OS keychain is invalid".

### Changed

- `list` commands show 20 rows as text and say when there are more. `--limit <n>`
  changes that, and `--limit 0` shows all. JSON stays complete unless you pass
  `--limit`.
- `device list` and `group member list` sort by most recently seen, with devices
  never seen last.
- Clearer text throughout. Help starts with what a command does, uses short
  lists, and fits 80 columns, with commands in workflow order and examples
  last. Flags name what they take (`--channel name`, not `--channel string`).
  Commands you should run sit on their own lines, and commands mentioned in a
  sentence are in single quotes. Errors say what is wrong on the first line and
  what to do on the lines after it, so `error` in `--json` output can contain
  newlines, as can `next_step`.

## [0.1.2] - 2026-10-30

The commands are laid out by API resource, and `login` no longer chooses a
project. Commands that changed name or behaviour are listed under Changed.

### Added

- `project list`, `project show` and `project use`: list projects, show one,
  and choose the current project that resource commands act on. The current
  project is `--project`, then `SIMPLEOTA_PROJECT`, then the one chosen with
  `project use`, then the only project the token can see.
- `build list` and `build show <build-number>`.
- `deployment list`.
- `device list` (filter with `--channel`, `--group` or `--state`) and
  `device show <device-id|uuid>`.
- `channel list` and `channel create`.
- `key list`, and `key revoke`, which needs a personal token and `--yes`.
- `build upload`, which uploads a build without deploying it, and
  `build archive` and `build unarchive`.
- `deployment create`, which deploys an uploaded build to channels,
  groups or every device, and starts it.
- `device events`, which shows a device's recent update checks, and
  `device update`, which renames, moves or (de)activates a device.
- `group list`, `group create` and `group member list|add|remove`.
- `audit`, which shows the project's audit log.
- `status` shows the account a personal token belongs to and where the
  current project came from (`project_source` in JSON).
- Help with examples on every command and group, and grouped commands in
  `simpleota --help`.
- `release` reads the chip family from the image header, so `--chip` is
  optional. A `--chip` that differs from the header is refused unless a
  device in the project reports that chip.
- `release` lists the other active deployments for the same chip on its
  channel (`also_active` in JSON), which go on reaching the devices the new
  build does not.

### Fixed

- `login` with a staff account's personal token failed with "this token
  cannot list projects". The CLI now asks the API's `/me/` endpoint for the
  account and lists its own projects; another account's project is opened
  by ID.
- `deployment wait` exited 0 for a deployment completed before any device
  was offered the build. It now exits 4 with outcome `no_devices`.
- `status --project <ref>` exited 0 without saying the project was not
  found. It now reports it in `project_error` and exits 2.
- `status` showed an empty project name for a staff account.
- `key generate` for a backup key printed a snippet with only the new key.
  The snippet now pins the new key and the project's newest other active
  key (`pinned_key_ids` in JSON).
- `logout` said "Logged out" when nothing was stored; it now says so, and
  `logged_out` is false.
- `update --version` to an older release said "Updated"; it now says
  "Downgraded".

### Changed

- `login` only checks and stores the token, using the API's `/me/` endpoint
  to report the account. It no longer chooses or remembers a project, and
  logging in again clears the project chosen with `project use`. Its JSON
  has `account` and `project_count`, and `project` is null unless the token
  sees exactly one project.
- `deployment status` is split into `deployment show` and
  `deployment wait`, which replaces `deployment status --wait`.
- `keys` is renamed `key`; `keys` still works as an alias.
- `login` explains which tokens it accepts and where to make them in the
  dashboard before asking for one.
- `install.sh`: after adding the install directory to PATH, it also prints
  the command that puts it on PATH in the current terminal, which a script
  cannot change for you.

## [0.1.1] - 2026-10-30

### Changed

- `install.sh` adds the install directory to PATH when it is not there yet,
  with one line in your shell's startup file (`~/.zshrc` for zsh,
  `~/.bash_profile` or `~/.bashrc` for bash, `conf.d/simpleota.fish` for
  fish, else `~/.profile`). Set `SIMPLEOTA_NO_MODIFY_PATH=1` to skip it. It
  used to print a hint that always named `~/.profile`, which zsh does not
  read.

## [0.1.0] - 2026-10-30

### Added

- `login` and `logout`: store a personal or project token from the dashboard
  in the OS keychain, or in a 0600 file when there is none.
- `keys generate`: create an Ed25519 signing key on this machine, keep it
  encrypted with a passphrase, register only the public key, and print the
  `signing_keys` snippet for the 1.0 firmware clients.
- `keys export`: print the private key, encrypted or as PEM, for a CI secret.
- `release`: sign, upload and deploy a firmware binary in one call. The
  manifest carries the binary's SHA-256 for the server to check, the upload
  is never retried, and a binary the project already has is refused unless
  `--allow-duplicate` is passed.
- `deployment status`: show a deployment's device progress; `--wait` gates
  CI on it.
- `deployment ramp`, `pause`, `resume`, `complete` and `cancel`: change a
  deployment's state.
- `status`: show the CLI's version and any newer release, the login and
  whether its token works, the project, and the signing key.
- `update`: replace the binary with the latest or a given release after
  checking its SHA-256.
- `--json` output with a documented schema, and fixed exit codes.
- Static binaries for Linux, macOS and Windows on amd64 and arm64.
- `install.sh` and `install.ps1`: one-line install and update scripts,
  published with each release, that verify the download's checksum.

[Unreleased]: https://github.com/wassie-dev/simpleOTA-cli/compare/v0.2.3...HEAD
[0.2.3]: https://github.com/wassie-dev/simpleOTA-cli/compare/v0.2.2...v0.2.3
[0.2.2]: https://github.com/wassie-dev/simpleOTA-cli/compare/v0.2.1...v0.2.2
[0.2.1]: https://github.com/wassie-dev/simpleOTA-cli/compare/v0.2.0...v0.2.1
[0.2.0]: https://github.com/wassie-dev/simpleOTA-cli/compare/v0.1.4...v0.2.0
[0.1.4]: https://github.com/wassie-dev/simpleOTA-cli/compare/v0.1.3...v0.1.4
[0.1.3]: https://github.com/wassie-dev/simpleOTA-cli/compare/v0.1.2...v0.1.3
[0.1.2]: https://github.com/wassie-dev/simpleOTA-cli/compare/v0.1.1...v0.1.2
[0.1.1]: https://github.com/wassie-dev/simpleOTA-cli/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/wassie-dev/simpleOTA-cli/releases/tag/v0.1.0
