# Signed firmware (optional)

With signing, the CLI signs each build with an Ed25519 key, and the device
verifies the signature against public keys pinned in its firmware before the
new build can boot. A build that is not signed by a pinned key is refused,
even if the server or the download path was compromised.

This protects the delivery path. It is not ESP32 Secure Boot, which protects
the device itself; the two stack.

## Who does what

- The user generates the private key on their own machine. It stays there,
  encrypted with a passphrase. Never generate, print, copy, commit or upload a
  private key, and never ask for the passphrase.
- Only the public key is registered with the project, and pinned in the
  firmware. Public keys are not secrets.

## 1. The user makes two keys

Ask the user to run these in their own terminal. `simpleota key generate`
needs a personal token (`soto_pat_`) and asks for a passphrase.

```sh
simpleota key generate --key-id prod-2026
simpleota key generate --key-id backup-2026 --out <path on offline storage>
```

The first key becomes the default signing key. The second is an offline
backup: devices pin at most two keys and cannot change them over the air, so
pin both from the start. The output of the second command includes a
`kSigningKeys` snippet that pins both keys.

## 2. Pin the public keys in the firmware

Read the public keys with:

```sh
simpleota key list --json
```

Each entry has `key_id` and `public_key_pem`. In the config, for every
framework:

```c
static const simpleota_signing_key_t kSigningKeys[] = {
    { "prod-2026",
      "-----BEGIN PUBLIC KEY-----\n"
      "...\n"
      "-----END PUBLIC KEY-----\n" },
    { "backup-2026",
      "-----BEGIN PUBLIC KEY-----\n"
      "...\n"
      "-----END PUBLIC KEY-----\n" },
};

cfg.security_mode = SIMPLEOTA_SECURITY_SIGNED;
cfg.signing_keys = kSigningKeys;
cfg.num_signing_keys = 2;
```

Set both `security_mode` and the keys: keys without
`SIMPLEOTA_SECURITY_SIGNED` do not bind.

## 3. Release

`simpleota release` signs with the first key it finds: `--key-file`, then
`SIMPLEOTA_SIGNING_KEY` (an exported key, with
`SIMPLEOTA_SIGNING_KEY_PASSPHRASE` if it is encrypted), then the default key.
`security_mode` in the release JSON should be `signed`. For CI, the user
stores the key as a secret themselves; see `simpleota key export --help`.

## New fleet or existing fleet

- New fleet: pin the keys and set `SIMPLEOTA_SECURITY_SIGNED` in the firmware
  that is flashed over USB. Every release after that is signed.
- Existing unsigned fleet: release one build whose code pins the keys and
  sets `SIMPLEOTA_SECURITY_SIGNED`, uploaded unsigned with
  `--security-mode basic` so every device is offered it. From then on, only
  release signed builds; signed devices are never offered unsigned ones.

## Strict signing (client 1.2.0 or newer)

Strict signing also binds each build to the project and its build number, so
an old signed build cannot be passed off as a newer one. Signed releases from
this CLI are strict-ready (`strict_ready` in the release JSON). Once a fleet
runs signed firmware and every build is strict-ready, release a signed build
whose code keeps the signing keys and sets:

```c
cfg.security_mode = SIMPLEOTA_SECURITY_STRICT;
cfg.project_id = "<project UUID>";  // "id" from simpleota project show --json
```

`project_id` is the project's UUID, not its slug. A build that is not
strict-ready can be fixed with `simpleota build make-strict <build-number> <bin>`.

## Keys over time

To replace a key, ship firmware that pins the next key first, then sign with
it. `simpleota key revoke <key-id> --yes` cannot be undone; leave revocation
to the user.

More detail: https://wiki.simpleota.com/guides/signed-firmware/?utm_source=agent-skill
