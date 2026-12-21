# Changelog

## 0.1.13

- Fixed the HTTP 409 error *"another BOOST command is in progress"* when a BOOST or Kominek switch was tapped again while the previous command was still running.
- A second command now waits for the running one, up to 40 s in total, instead of being rejected. It then sees the already-changed state and completes as a verified no-op, so HA shows no error.
- HACS integration code is unchanged; its version is bumped to 0.1.13 to match the release.

## 0.1.12

- Fan RPM is reported only when the controller measures it. Without fan monitoring (tachometer) enabled in the installer menu, the controller reports 0 RPM while the fan runs. The bridge now returns `null` in that case, and the HA RPM sensors show *unavailable* instead of 0 rpm.
- RPM sensors are disabled by default for new installations.
- Optional sensors (comfort temperature, filter work days, RPM, service counters) are *unavailable* when the controller does not report them.

## 0.1.11

- **Stan pracy** now matches the official app. While the exchanger anti-freeze is active (bit 0 of `u78`), it shows **Antyzamarzanie** (`anti_freeze`) instead of the `u7151` value.
- Operating state labels verified against the vendor's evoNET device profile:
  - `heat_recovery` (14) was correct;
  - fixed 12, now `defrost` (Rozmrażanie) instead of `9600`;
  - fixed 6, now `exchanger_drainage` (Odwadnianie wymiennika) instead of `dehumidifying`.
- The HA status sensor is now an enum with Polish and English state names. A new disabled-by-default sensor shows the raw `u7151` state.
- New entities:
  - Antyzamarzanie (binary);
  - Temperatura komfortu;
  - Tryb pracy nagrzewnicy i chłodnicy (automatic / blocked);
  - Dni pracy filtra nawiewu and Dni pracy filtra wywiewu;
  - Obroty wentylatora nawiewu and Obroty wentylatora wywiewu (RPM);
  - disabled by default: Temperatura za wymiennikiem, Dni pracy urządzenia, Dni do przeglądu.
- New parameters are optional: if a controller does not report them, the entities stay unavailable, and the rest of the status still works.
- Added `docs/evonet-parameters.md` with the parameter meanings taken from the vendor profile.
- Requires Home Assistant app 0.1.11 or newer for the new values.

## 0.1.9

- Fixed HTTP 502 `GET_VALUES target failed, status code: 1` from `/api/vent/status` on controllers that return `"err"` for `u7151` (operating status).
- A partial `GET_VALUES` read (status code 1) now keeps all readable parameters. Unreadable ones are written to the log.
- If `u7151` cannot be read, `status` is reported as `unknown`, so the HA operating status sensor shows *unknown*. All other entities keep working.
- Other required parameters returning `"err"` still fail the read, with the parameter name in the error.
- BOOST and Kominek reads and writes keep their strict checks.
- HACS integration code is unchanged; its version is bumped to 0.1.9 to match the release.

## 0.1.8

- The REST bridge now needs only the ecoNET account **username and password**.
- Built-in defaults for the Spiroflex backend identifiers: Cognito user pool, app client, identity pool, API Gateway, IoT endpoint and region (`eu-central-1`). Configured values still override them.
- The installation is discovered automatically after login. With several installations, it is chosen by `installation.name` (or set `installation.id`). An ambiguous account logs the available installations.
- `api.endpoint` defaults to `0.0.0.0:8088` and `api.rest` defaults to `true`.
- Configurations with an old placeholder region and no backend identifiers are migrated to the built-in values.
- Existing configurations with all values filled in work unchanged.
- HACS integration code is unchanged; its version is bumped to 0.1.8 to match the release.

## 0.1.7

- Added **Kominek** as the third timed mode, after BOOST 1/2, with a native HA ON/OFF switch, active binary sensor, and remaining-time sensor.
- Mapped on the real device: `u6639` 0 → 256, `u7429` -1 → 10, supply fan 40% → 100%, extract fan 40% → 10%.
- Added `POST /api/vent/fireplace/on` and `/off`, preserving unrelated u6639 bits.
- Reads all three mode timers and blocks starting a mode if another is running.
- Requires confirmed flag and timer readback, sends a single write, and supports cancellation without turning off ventilation.
- Retains existing BOOST switch IDs when reconfiguring the backend host.
- Added Go control tests and Python HA client/entity contract tests.

**Hardware note:** Kominek activation via the official app was confirmed, but ON/OFF via the new REST endpoints still require live testing. Upgrade the backend app to 0.1.7 before HACS 0.1.7.

## 0.1.6

- Added Reconfigure for moving the integration to another REST API host without losing the existing device and entity identifiers.
- Moved app publishing into its own repository; HACS releases do not build GHCR images.


## 0.1.5

- Added native BOOST 1/2 switches with ON and OFF. An active switch stays available for cancellation.
- Added per-BOOST cancellation endpoints. Clear only the selected bit of u6639; do not write power, base mode, fan setpoints or configured duration.
- Verify both the selected state flag and its timer after every command. Report unconfirmed changes as errors, not success.
- Serialize BOOST writes within each backend process; repeated ON does not restart a running timer.
- Preserve legacy start buttons and their unique IDs for existing automations. They are disabled by default for new installations.
- Allow up to 45 seconds for BOOST HTTP calls and refresh actual HA state after errors as well as successful commands.
- Added Go unit tests, Python entity/client contract tests and CI.

Hardware note: cancellation by clearing the selected bit requires live validation on the user's controller. Tests cover the software contract, not the physical device. Upgrade the backend before installing this integration version. See docs/boost-controls.md.

## 0.1.1

- Removed the unnecessary Home Assistant version restriction from HACS metadata.

## 0.1.0

Initial Home Assistant release.

- Added HACS-compatible Home Assistant integration.
- Added local REST communication between Home Assistant and `ventclear`.
- Added power, level, pause and operating-mode controls.
- Added temperature, humidity, fan and filter sensors.
- Added alarm binary sensor.
- Removed unsupported CO2, airflow and Protect Box entities from the Home Assistant integration.
- Added VentClear integration icon.
