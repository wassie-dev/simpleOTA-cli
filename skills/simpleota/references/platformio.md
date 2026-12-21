# PlatformIO

PlatformIO projects with `framework = arduino` use the SimpleOTAClient Arduino
library, version 1.2.0. Pin the Git tag in `lib_deps` so PlatformIO pulls
directly from `wassie-dev/simpleOTAClient-Arduino`. The sketch code, secrets
file, managed and polling modes are the same as in [arduino.md](arduino.md).

## platformio.ini

Add to each environment that builds the firmware:

```ini
[env:esp32dev]
platform = espressif32
board = esp32dev
framework = arduino
lib_deps =
    https://github.com/wassie-dev/simpleOTAClient-Arduino.git#v1.2.0
board_build.partitions = default.csv
```

- Keep any `lib_deps` the project already has, and add the line above.
- `board_build.partitions` must name a table with both `ota_0` and `ota_1`:
  `default.csv`, `default_ffat.csv` or `min_spiffs.csv` on 4 MB boards, or a
  custom CSV with two OTA app slots. Never `huge_app.csv`, `minimal.csv`,
  `no_ota.csv` or another `noota` table; they have one app slot, and every
  update fails with `update_begin_failed`.
- Never add a `build_flags` entry that starts with `-DSIMPLEOTA_DISABLE_`.
- The code goes in `src/main.cpp`, with `#include <Arduino.h>` at the top;
  put `secrets.h` in `include/` and add it to `.gitignore`.

## Build and flash

```sh
pio run -e esp32dev
pio run -e esp32dev -t upload
```

The application image is `.pio/build/<env>/firmware.bin`; release that file,
not `bootloader.bin`, `partitions.bin` or a merged image.

The partition table ships only with a USB upload. Moving a board from a
one-slot table to a two-slot one needs `pio run -e <env> -t erase` before the
upload. It wipes NVS too, so it is the user's call.

If `simpleota project show --json` gives a `default_framework` other than
`arduino`, add `--framework arduino` to `simpleota release`.

More detail: https://wiki.simpleota.com/guides/arduino/?utm_source=agent-skill
(it also covers PlatformIO, and still shows 1.0.0 version pins; use v1.2.0).
