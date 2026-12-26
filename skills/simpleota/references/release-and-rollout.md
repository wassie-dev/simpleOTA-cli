# Release and rollout

Every command acts on the current project; add `--project <slug>` or set
`SIMPLEOTA_PROJECT` to choose another. Add `--json` and read the fields named
here.

## How builds reach devices

- The server numbers each upload one above the last. A device is offered only
  builds higher than the one it runs, and installs the highest one offered.
- A deployment offers one build to the devices on a channel (`stable` by
  default), in a group, or in the whole project, limited to a rollout
  percentage. A device keeps its place in the rollout, so one included at
  10% stays included at 50%.
- Devices check in every hour by default, so progress takes at least that
  long. A board flashed over USB reports build 0 and is offered the current
  release on its first check-in.

## Release

Bump the firmware's version label, build, then:

```sh
simpleota release <app.bin> --version-label 1.4.0 --percent 10 --json
```

- The JSON gives `build_number`, `deployment_id`, `security_mode` and
  `compatible_audience_device_count`. A count of 0 means no active device can
  run the build: check the chip, framework and channel before going on.
- `--channel <name>` deploys to another channel; it must exist
  (`simpleota channel list --json`).
- In CI, `--require-devices` exits 4 when no device can run the build.
- If the project already has this exact binary, `simpleota release` stops
  before uploading. Add `--allow-duplicate` only to release byte-identical
  code on purpose, such as returning to earlier code.
- To upload now and deploy later:

  ```sh
  simpleota build upload <app.bin> --version-label 1.4.0 --json
  simpleota deployment create --build <build-number> --percent 10 --json
  ```

  `simpleota deployment create` also takes `--channel`, `--group` (repeat
  for more) and `--all-devices`.

## Follow a deployment

```sh
simpleota deployment show <deployment-id> --json
simpleota deployment devices <deployment-id> --json
simpleota device show <device-id> --json
simpleota device events <device-id> --json
```

- `simpleota deployment show`: `devices` has `offered`, `in_progress`,
  `confirmed`, `failed` and `rolled_back`; `failures` lists each device's
  reason; `outcome` is `succeeded`, `in_progress`, `device_failed`,
  `stopped` or `no_devices`. A device counts only after it has checked in.
- `simpleota deployment devices` lists the devices able to run the build,
  whether or not they have checked in yet.
- `simpleota device events` shows each check: `offered`, `up_to_date`,
  `not_in_rollout`, `no_compatible_build`, `no_active_deployment`,
  `device_inactive` or `over_limit`.
- Poll every few minutes, not in a tight loop, and tell the user when the
  next check-ins are due.

A build is done on a device when `confirmed` counts it and
`simpleota device show <device-id> --json` reports the new build.

## Canary, then widen

1. Release at a small percentage, such as `--percent 10`.
2. Wait until the canary devices confirm the build, and `failed` and
   `rolled_back` are 0.
3. Widen it; the percentage can only go up:

   ```sh
   simpleota deployment ramp <deployment-id> --percent 50 --json
   simpleota deployment ramp <deployment-id> --percent 100 --json
   ```

For a named canary set instead of a percentage, deploy to a device group with
`simpleota deployment create --build <build-number> --group <name>`; manage
groups with `simpleota group list` and `simpleota group member add`.

## Pause, resume, cancel, complete

```sh
simpleota deployment pause <deployment-id> --json
simpleota deployment resume <deployment-id> --json
simpleota deployment cancel <deployment-id> --json
simpleota deployment complete <deployment-id> --json
```

- `simpleota deployment pause` stops offering the build; devices that
  installed it keep it. Rollbacks pause a deployment on their own once they
  reach its threshold.
- `simpleota deployment resume` offers it again at the same percentage. A
  deployment that targets every device needs `--all-devices` to resume.
- `simpleota deployment cancel` and `simpleota deployment complete` stop
  it for good. Ask the user first.
- To shrink a rollout, cancel it and create a new deployment.
- `simpleota deployment list --json` shows every deployment and its state.

## Roll forward

When devices report `failed` or `rolled_back`:

1. Pause the deployment if it is not paused already.
2. Read `failures` in `simpleota deployment show <deployment-id> --json` and
   the device's `simpleota device events <device-id> --json`. Common reasons:
   `update_begin_failed` (no second app slot, or the build is too big),
   `signature_invalid`, `checksum_mismatch`, and for rollbacks
   `confirm_timeout`, `panic`, `task_wdt` or `watchdog`.
3. Fix the firmware, bump the version label, and release it. The new build
   has a higher number and supersedes the failed one. Start with a small
   `--percent` again.
4. Once the fix is out, ask the user whether to cancel the failed deployment.

Never resume a deployment whose devices rolled back, unless every entry in
`failures` is `rolled_back` with reason `confirm_timeout`, and the user
confirms that each of those boards was **Waiting to register** and has been
allowed. If any device failed or rolled back for another reason, or the user
cannot confirm every board, keep the deployment paused and roll forward.

Never deploy an older build. To go back to earlier code, check that code
out, build it, and release it as a new build; add `--allow-duplicate` if the
binary is byte-identical to an earlier upload.

More detail:
- https://wiki.simpleota.com/getting-started/first-deployment/?utm_source=agent-skill
- https://wiki.simpleota.com/guides/promoting-deployments/?utm_source=agent-skill
- https://wiki.simpleota.com/guides/pause-rollback/?utm_source=agent-skill
- https://wiki.simpleota.com/guides/rollback/?utm_source=agent-skill
- https://wiki.simpleota.com/concepts/build-numbers/?utm_source=agent-skill
- https://wiki.simpleota.com/cli/usage/?utm_source=agent-skill
