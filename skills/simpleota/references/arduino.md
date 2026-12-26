# Arduino IDE and arduino-cli

The SimpleOTAClient library, version 1.3.0, for Arduino-ESP32 core 2.x or 3.x.
For PlatformIO, see [platformio.md](platformio.md); the code below is the same.

## Install the library

- Arduino IDE: Sketch > Include Library > Manage Libraries, search for
  `SimpleOTAClient`, pick 1.3.0 and install.
- arduino-cli:

  ```sh
  arduino-cli lib update-index
  arduino-cli lib install "SimpleOTAClient@1.3.0"
  ```

## Partition scheme

Use a scheme whose CSV has both `ota_0` and `ota_1`. On a 4 MB board:

| Tools > Partition Scheme | arduino-cli board option |
| --- | --- |
| Default 4MB with spiffs (1.2MB APP/1.5MB SPIFFS) | `PartitionScheme=default` |
| Default 4MB with ffat (1.2MB APP/1.5MB FATFS) | `PartitionScheme=defaultffat` |
| Minimal SPIFFS (1.9MB APP with OTA/190KB SPIFFS) | `PartitionScheme=min_spiffs` |

"Huge APP", "Minimal (1.3MB APP/700KB SPIFFS)" and the "No OTA" schemes have
one app slot, and every update fails with `update_begin_failed`. If the
sketch no longer fits a two-slot scheme, make it smaller; do not switch to a
one-slot scheme.

The scheme ships only with a USB upload. Moving a board off a one-slot
scheme needs one USB upload with Tools > Erase All Flash Before Sketch Upload
enabled. It wipes NVS too, so it is the user's call.

Arduino-ESP32 already has bootloader rollback, and the library keeps a new
build on trial. Never add a build flag that starts with `SIMPLEOTA_DISABLE_`.

## Secrets

Add `secrets.h` to `.gitignore` first, then create it next to the sketch with
empty values for the user to fill in:

```cpp
// secrets.h: not committed. Fill in your own values.
#define WIFI_SSID ""
#define WIFI_PASS ""
#define SOTA_TOKEN ""  // registration token (soto_reg_), the same for every board
```

## Managed mode (recommended)

The library's task registers the board, checks hourly, installs updates and
confirms a new build on its first successful check-in, or when its
registration waits for the user's approval. `loop()` stays as it is.

```cpp
#include <WiFi.h>
#include <simpleota.h>
#include "secrets.h"

#define FIRMWARE_VERSION "1.0.0"  // release with the same --version-label

static bool wifiUp(void *) { return WiFi.status() == WL_CONNECTED; }

static void onOtaEvent(const simpleota_event_t *e, void *) {
  if (e->id == SIMPLEOTA_EVENT_UPDATE_FAILED || e->id == SIMPLEOTA_EVENT_ROLLING_BACK) {
    Serial.printf("SimpleOTA: %s\n", e->reason ? e->reason : "unknown");
  }
}

void setup() {
  Serial.begin(115200);
  WiFi.begin(WIFI_SSID, WIFI_PASS);

  simpleota_config_t cfg = {};
  cfg.token = SOTA_TOKEN;
  cfg.version_label = FIRMWARE_VERSION;
  cfg.is_connected = wifiUp;  // checks wait for Wi-Fi
  cfg.event_cb = onOtaEvent;
  if (simpleota_init(&cfg) != ESP_OK || simpleota_start() != ESP_OK) {
    Serial.println("SimpleOTA did not start; see the log above");
  }
  // ... the rest of the existing setup()
}

void loop() {}
```

In an existing sketch, add the `setup()` lines and keep its own `loop()`.

- Call `simpleota_init()` early in `setup()`: the confirm timeout of a new
  build starts there.
- Fill the config field by field from `{}`, as above.
- To confirm only after the application's own health check, set
  `cfg.manual_confirm = true`, then call `simpleota_confirm()` when
  `simpleota_is_trial_boot()` is true and the check passes. Make a successful
  check-in part of it: `event_cb` gets `SIMPLEOTA_EVENT_CHECK_DONE` or
  `SIMPLEOTA_EVENT_UPDATE_AVAILABLE` after one. Only set a `volatile bool`
  flag there, and call `simpleota_confirm()` from `loop()`, never from the
  callback. An unconfirmed build rolls back after `confirm_timeout_s` (300 s
  by default).
- Confirm before deep sleep or `ESP.restart()`; either ends a trial and rolls
  it back.
- Once `simpleota_start()` runs, the first check-in happens as soon as
  `is_connected` returns true. Later checks come every `cfg.check_interval_s`
  seconds (3600 by default); set it lower, for example 60, while bringing up
  or testing a device.
- `simpleota_check_now()` asks the task to check at once, and
  `simpleota_current_build()` returns the running build number.
- `cfg.device_id` defaults to the Wi-Fi MAC address. Never compile one in:
  every board runs the same image, and each needs its own ID.
- Leave `cfg.image_build` at 0, and never write the library's NVS keys.

## Polling mode

When the sketch must decide when to update, skip `simpleota_start()` and
confirm the build yourself once it has checked in, or every update rolls back:

```cpp
void loop() {
  if (WiFi.status() != WL_CONNECTED) {
    delay(250);
    return;
  }
  bool update = false;
  bool checkedIn = simpleota_check(&update) == ESP_OK;
  if (simpleota_is_trial_boot()) {
    if (checkedIn) simpleota_confirm();
    delay(10UL * 1000UL);  // an hour would miss the confirm timeout
    return;
  }
  if (update) simpleota_apply();  // restarts on success
  delay(3600UL * 1000UL);
}
```

## Build and flash

- Arduino IDE: Sketch > Export Compiled Binary writes
  `build/<board>/<sketch>.ino.bin` into the sketch folder. Upload once over
  USB with the normal Upload button.
- arduino-cli:

  ```sh
  arduino-cli compile --fqbn esp32:esp32:esp32 --board-options PartitionScheme=min_spiffs --export-binaries <sketch-dir>
  arduino-cli upload --fqbn esp32:esp32:esp32 --board-options PartitionScheme=min_spiffs -p <port> <sketch-dir>
  ```

  The FQBN must match the target board, for example `esp32:esp32:esp32c6` or
  `esp32:esp32:esp32s3`. Boards with native USB serial may also need the
  board option `CDCOnBoot=cdc`.

Release `<sketch>.ino.bin`, never `.ino.merged.bin`, `.ino.bootloader.bin` or
`.ino.partitions.bin`. If `simpleota project show --json` gives a
`default_framework` other than `arduino`, add `--framework arduino` to
`simpleota release`.

## Troubleshooting

| Symptom | Cause |
| --- | --- |
| `update_begin_failed` | One app slot, or the build is larger than the slot |
| `simpleota_init()` returns `ESP_ERR_INVALID_ARG` | Empty token, or a bad signing setting; the serial log says which |
| A USB-flashed board installs the current release at once | Expected: a board flashed over USB reports build 0 |
| `not registered (...)` or `registration failed (...)` in the serial log | See Registration in [SKILL.md](../SKILL.md) |
| Checks fail with HTTP 401 and the log never mentions registration | The library is older than 1.3.0, or the token is not a registration token |
| No update arrives | See `status` in `simpleota device events <device-id> --json` |

More detail: https://wiki.simpleota.com/guides/arduino/?utm_source=agent-skill
(where it differs, use 1.3.0 and the polling loop above).
