---
name: simpleota
description: Add over-the-air (OTA) firmware updates to an ESP32 project with SimpleOTA (Arduino IDE, PlatformIO or ESP-IDF), and run a SimpleOTA fleet with the simpleota CLI (status, releases, canary rollouts, ramp, pause, resume, cancel, device checks, rolling forward). Use when the user mentions SimpleOTA, the simpleota CLI, or OTA updates or staged rollouts for ESP32 firmware.
---

# SimpleOTA

SimpleOTA delivers firmware to ESP32 devices in the field. Each device runs a
small client (version 1.2.0) that checks in with the server, downloads an
offered build over HTTPS, hashes the firmware while it writes it, and boots
it as a trial that rolls back unless it is confirmed. The `simpleota` CLI
uploads builds and controls rollouts.

Work in this order: check the CLI, choose the project, set up the firmware,
then release. Skip the setup when the firmware already uses the client.

## Rules

- Never ask the user to paste a token or private key into chat, and never
  print, commit or upload one. Put a firmware token in a git-ignored file
  that the user fills in.
- Never run `simpleota login`, `simpleota key generate`,
  `simpleota key export` or `simpleota key revoke` yourself. The user runs
  them in their own terminal.
- Never create projects, devices or tokens. The user creates them in the
  dashboard. The CLI cannot create projects.
- No guest or throwaway projects, fake devices, sample binaries or
  simulated check-ins. Only release firmware built from the user's project.
- Keep two OTA app slots, bootloader rollback and first-boot confirmation on.
  Never suggest a partition scheme with one app slot, or a build option that
  turns rollback or the trial watchdog off.
- Signed firmware is verified on the device with Ed25519 against keys pinned
  in the firmware. Once a fleet is signed, keep it signed.
- Never deploy an older build. Always roll forward with a new, higher build
  number. There is no rollback command.
- Ask before running `simpleota deployment cancel` or
  `simpleota deployment complete`; neither can be undone.

## 1. Check the CLI

```sh
simpleota status --json
```

- Command not found: install it.
  - macOS and Linux:
    `curl -fsSL https://github.com/wassie-dev/simpleOTA-cli/releases/latest/download/install.sh | sh`
    When it installs to `$HOME/.local/bin`, only new shells get that folder
    on PATH. Run `export PATH="$HOME/.local/bin:$PATH"` in the same shell
    before `simpleota status --json`.
  - Windows (PowerShell):
    `irm https://github.com/wassie-dev/simpleOTA-cli/releases/latest/download/install.ps1 | iex`
- Exit code 3, or `auth.state` is `not_logged_in` or `rejected`: ask the user
  to run `simpleota login` in their own terminal, or to set `SIMPLEOTA_TOKEN`
  in the environment the agent runs in. A personal token starts with
  `soto_pat_`; a project token for CI starts with `soto_proj_` and needs the
  api scope.
- On headless Linux with `SIMPLEOTA_TOKEN` unset, a command that reads the
  saved login can hang waiting for a locked keyring when
  `DBUS_SESSION_BUS_ADDRESS` points at one, instead of exiting 3. Setting
  `SIMPLEOTA_TOKEN`, or `DBUS_SESSION_BUS_ADDRESS=/dev/null` for the command,
  keeps it non-interactive.
- Exit code 1: the API cannot be reached. Exit code 2: the chosen project
  does not exist.
- `update_available` is true: suggest `simpleota update` to the user.

Add `--json` to every command you run. Errors come back as
`{"error": "...", "exit_code": n}`. Exit codes: 0 ok, 1 error, 2 usage,
3 not logged in or token rejected, 4 `--require-devices` found no compatible
device.

## 2. Choose the project

```sh
simpleota project list --json
simpleota project use <slug>
```

Or pass `--project <slug|id>` on each command, or set `SIMPLEOTA_PROJECT`. A
project token always acts on its own project. If the list is empty, ask the
user to create a project in the dashboard and run the list again.

## 3. Set up the firmware

1. Detect the framework from the project files:

   | Found | Framework | Reference |
   | --- | --- | --- |
   | `platformio.ini` with `framework = arduino` | PlatformIO | [references/platformio.md](references/platformio.md) |
   | `CMakeLists.txt` that includes `$ENV{IDF_PATH}/tools/cmake/project.cmake`, with a `main/` folder | ESP-IDF | [references/esp-idf.md](references/esp-idf.md) |
   | A `<name>/<name>.ino` sketch and no `platformio.ini` | Arduino IDE or arduino-cli | [references/arduino.md](references/arduino.md) |

   For anything else, such as PlatformIO with `framework = espidf`, ask the
   user before going on.
2. Ask the user to put the firmware token in the git-ignored file
   themselves: a project token with only the device scope (`soto_proj_`), or
   a per-device token (`soto_dev_`), from the dashboard. Never put a
   personal token or an api-scope token in firmware.
3. Add the 1.2.0 client, as the reference describes.
4. Make sure the partition table has two OTA app slots (`ota_0` and `ota_1`)
   and bootloader rollback is on. The partition table and the bootloader only
   change with a serial flash, never over the air.
5. Add the client calls: `simpleota_init(&cfg)` early at boot, then
   `simpleota_start()` (managed mode). Set `cfg.version_label` to the same
   version you release with.
6. Build, then ask the user to flash the board once over USB. The device
   registers on its first check-in; confirm it with
   `simpleota device list --json`.
7. Optional: signed firmware, see [references/signing.md](references/signing.md).
   Decide before the first USB flash, because the pinned keys ship in the
   firmware.

The starter repositories `wassie-dev/simpleOTA-starter-arduino` and
`wassie-dev/simpleOTA-starter-esp-idf` are complete examples. If the one you
use pins a client older than 1.2.0, use it only for reference and add 1.2.0
as described here.

## 4. Release and roll out

Details: [references/release-and-rollout.md](references/release-and-rollout.md).

```sh
simpleota release <app.bin> --version-label <version> --percent 10 --json
simpleota deployment show <deployment-id> --json
simpleota deployment ramp <deployment-id> --percent 100 --json
```

- Upload the application image, not a merged or bootloader image: Arduino
  `<sketch>.ino.bin`, PlatformIO `.pio/build/<env>/firmware.bin`, ESP-IDF
  `build/<project>.bin`.
- Without `--percent` the build goes to every device on the channel at once.
- Read `devices` and `outcome` from `simpleota deployment show --json`, and a
  device's checks with `simpleota device events <device-id> --json`.
- Control a deployment with `simpleota deployment pause <deployment-id>`,
  `simpleota deployment resume <deployment-id>` and
  `simpleota deployment cancel <deployment-id>`.

## 5. When a build fails or rolls back

A device that crashes, hangs or never confirms the new build goes back to
its previous build; the trial watchdog rolls back a hung image (watchdog
rollback). Enough rollbacks pause the deployment.

1. Read the reasons: `simpleota deployment show <deployment-id> --json`
   (`failures`) and `simpleota device events <device-id> --json`.
2. Keep the deployment paused, or pause it.
3. Fix the firmware and release it again. It gets a new, higher build number
   and supersedes the failed one.
4. To go back to earlier code, release that code again as a new build. If the
   rebuilt binary is byte-identical to an earlier upload, add
   `--allow-duplicate`. Bumping the version label already changes the
   binary, so this is rarely needed.

Never resume a deployment whose devices rolled back, and never try to offer
an older build: devices refuse any build at or below the one they run.

## Docs

- Getting started: https://wiki.simpleota.com/getting-started/?utm_source=agent-skill
- First device: https://wiki.simpleota.com/getting-started/first-device/?utm_source=agent-skill
- First deployment: https://wiki.simpleota.com/getting-started/first-deployment/?utm_source=agent-skill
- Arduino and PlatformIO: https://wiki.simpleota.com/guides/arduino/?utm_source=agent-skill
- ESP-IDF: https://wiki.simpleota.com/guides/esp-idf/?utm_source=agent-skill
- Signed firmware: https://wiki.simpleota.com/guides/signed-firmware/?utm_source=agent-skill
- Trial install and rollback: https://wiki.simpleota.com/guides/rollback/?utm_source=agent-skill
- Pausing deployments: https://wiki.simpleota.com/guides/pause-rollback/?utm_source=agent-skill
- Promoting deployments: https://wiki.simpleota.com/guides/promoting-deployments/?utm_source=agent-skill
- Build numbers: https://wiki.simpleota.com/concepts/build-numbers/?utm_source=agent-skill
- Device tokens: https://wiki.simpleota.com/guides/device-tokens/?utm_source=agent-skill
- Dashboard tokens: https://wiki.simpleota.com/dashboard/tokens/?utm_source=agent-skill
- CLI: https://wiki.simpleota.com/cli/?utm_source=agent-skill and https://wiki.simpleota.com/cli/usage/?utm_source=agent-skill
