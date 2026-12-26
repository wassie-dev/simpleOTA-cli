# ESP-IDF

The `wassie-dev/simpleota` component, version 1.3.0, from the Espressif
Component Registry. It needs ESP-IDF 5.1 or newer and supports esp32,
esp32s2, esp32s3, esp32c3, esp32c6 and esp32h2.

## Add the component

```sh
idf.py add-dependency "wassie-dev/simpleota^1.3.0"
```

This adds 1.3.0 or a later 1.x version to `main/idf_component.yml`; no CMake
change is needed. Never use the old `xanderwasserman/simpleota` name, which
stops at 0.2.1.

## Partition table and bootloader rollback

Two OTA app slots and no factory partition. Put this `partitions.csv` in the
project folder (it needs 4 MB of flash; each slot holds up to 1700 KB):

```
# Name,   Type, SubType, Offset,  Size, Flags
nvs,      data, nvs,     ,        0x6000,
otadata,  data, ota,     ,        0x2000,
phy_init, data, phy,     ,        0x1000,
ota_0,    app,  ota_0,   ,        1700K,
ota_1,    app,  ota_1,   ,        1700K,
```

Add to `sdkconfig.defaults`:

```
CONFIG_PARTITION_TABLE_CUSTOM=y
CONFIG_PARTITION_TABLE_CUSTOM_FILENAME="partitions.csv"
CONFIG_BOOTLOADER_APP_ROLLBACK_ENABLE=y
CONFIG_ESPTOOLPY_FLASHSIZE_4MB=y
CONFIG_ESP_TASK_WDT_TIMEOUT_S=30
```

- On ESP-IDF 5.4 and later, `CONFIG_PARTITION_TABLE_TWO_OTA_LARGE=y` selects
  the same table without a CSV.
- If the project keeps custom data partitions, keep them after `ota_1`, as
  long as both OTA slots stay.
- ESP-IDF reads `sdkconfig.defaults` only when it creates `sdkconfig`. If the
  project already has an `sdkconfig`, ask the user to set the same options
  with `idf.py menuconfig`, which is interactive.
- The 30 s task watchdog window avoids a harmless warning during the first
  TLS handshake. Never turn the watchdog or bootloader rollback off.
- The partition table and bootloader ship only with a serial flash. A board
  that ran another layout needs `idf.py -p <port> erase-flash` once first.
  It wipes NVS too, so it is the user's call.

## Secrets

Add `main/secrets.h` to `.gitignore` first, then create it with empty values
for the user to fill in:

```c
// secrets.h: not committed. Fill in your own values.
#define WIFI_SSID ""
#define WIFI_PASS ""
#define SOTA_TOKEN ""  // registration token (soto_reg_), the same for every board
```

## Managed mode (recommended)

The component's task registers the board, checks hourly, installs updates and
confirms a new build on its first successful check-in, or when its
registration waits for the user's approval.

```c
#include "nvs_flash.h"
#include "simpleota.h"
#include "secrets.h"

#define FIRMWARE_VERSION "1.0.0"  // release with the same --version-label

static bool is_connected(void *ctx) {
    (void)ctx;
    return wifi_has_ip();  // the project's own Wi-Fi or Ethernet state
}

void app_main(void) {
    esp_err_t err = nvs_flash_init();
    if (err == ESP_ERR_NVS_NO_FREE_PAGES || err == ESP_ERR_NVS_NEW_VERSION_FOUND) {
        ESP_ERROR_CHECK(nvs_flash_erase());
        err = nvs_flash_init();
    }
    ESP_ERROR_CHECK(err);

    // Start the project's existing Wi-Fi or Ethernet here.

    simpleota_config_t cfg = {
        .token = SOTA_TOKEN,
        .version_label = FIRMWARE_VERSION,
        .is_connected = is_connected,
    };
    ESP_ERROR_CHECK(simpleota_init(&cfg));
    ESP_ERROR_CHECK(simpleota_start());
}
```

- Call `simpleota_init()` early, right after `nvs_flash_init()`: the confirm
  timeout of a new build starts there.
- Once `simpleota_start()` runs, the first check-in happens as soon as
  `is_connected` returns true. Later checks come every `.check_interval_s`
  seconds (3600 by default); set it lower, for example 60, while bringing up
  or testing a device.
- Without `is_connected`, call `simpleota_start()` only once the device has an
  IP address, or the first check waits an hour.
- `.event_cb` receives `simpleota_event_t` events; log `reason` for
  `SIMPLEOTA_EVENT_UPDATE_FAILED` and `SIMPLEOTA_EVENT_ROLLING_BACK`.
- To confirm after the application's own health check, set
  `.manual_confirm = true` and call `simpleota_confirm()` when
  `simpleota_is_trial_boot()` is true and the check passes. Make a successful
  check-in part of it: `.event_cb` gets `SIMPLEOTA_EVENT_CHECK_DONE` or
  `SIMPLEOTA_EVENT_UPDATE_AVAILABLE` after one. Only set a `volatile bool`
  flag there, and call `simpleota_confirm()` from an application task, never
  from the callback.
- Polling mode: skip `simpleota_start()`, call `simpleota_check(&update)` and
  `simpleota_apply()` from one task. Wait until the device has an IP address
  before each check. While `simpleota_is_trial_boot()` is true, check every
  10 seconds and call `simpleota_confirm()` only after `simpleota_check()`
  returns `ESP_OK`, or every update rolls back.
- `.device_id` defaults to the Wi-Fi MAC address. Never compile one in: every
  board runs the same image, and each needs its own ID.
- Leave `.image_build` at 0, and never write the component's NVS keys.

## Build and flash

```sh
idf.py build
idf.py -p <port> flash monitor
```

A project without a target yet needs `idf.py set-target <chip>` first; it
recreates `sdkconfig`, so do not run it on a configured project. The
application image is
`build/<project>.bin`, where `<project>` is the name in the top-level
`CMakeLists.txt`. Release that file, not `bootloader/bootloader.bin` or
`partition_table/partition-table.bin`.

If `simpleota project show --json` gives a `default_framework` other than
`esp_idf`, add `--framework esp_idf` to `simpleota release`.

If the serial log says `not registered (...)` or `registration failed (...)`,
see Registration in [SKILL.md](../SKILL.md).

More detail: https://wiki.simpleota.com/guides/esp-idf/?utm_source=agent-skill
