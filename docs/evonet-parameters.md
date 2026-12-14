# ecoVENT Simple parameters (evoNET profile)

Meanings below come from the vendor's evoNET Cloud device profile for
ecoVENT Simple H1.1.0 / S001.02 (`profiles/139/ecoVENT Simple/H1.1.0/S001.02/web/profile.json`
with `trans_pl.json`). The profile is what the official web and mobile apps use to label values.

## Operating state

The app shows **Stan pracy centrali** from `u7151`, **unless bit 0 of `u78` is set**:
then it shows **Antyzamarzanie** (exchanger anti-freeze) instead. The REST bridge does the same:
`status` is `anti_freeze` while `u78 & 1`, and `unit_status` always carries the `u7151` value.

| u7151 | Label (PL) | Code |
|---|---|---|
| 0 | Brak statusu | none |
| 1 | Centrala wyłączona | off |
| 2 | Centrala w postoju | stopped |
| 3 | Zwykła praca | normal |
| 4 | Praca grzanie | heating |
| 5 | Praca chłodzenie | cooling |
| 6 | Odwadnianie wymiennika | exchanger_drainage |
| 7 | Czyszczenie wymiennika | heat_exchanger_cleaning |
| 8 | Przewietrzanie w centrali alarmowej | alarm_ventilation |
| 9 | Chłodzenie nagrzewnicy | heater_cooling |
| 10 | Test zabrudzenia filtrów | filter_test |
| 11 | Tryb BOOST, zwiększenie wydatku | boost |
| 12 | Rozmrażanie | defrost |
| 13 | Opóźnienie startu | start_delay |
| 14 | Odzysk ciepła | heat_recovery |
| 15 | Odzysk zimna | cool_recovery |
| 16 | Zatrzymanie serwisowe | service_stop |

## Other parameters used by the bridge

| Parameter | Meaning |
|---|---|
| u6630 | Schedule: bit 0 set = Harmonogram, clear = Ręczny |
| u81 | Current gear: 0 off, 3–5 gear 1–3, 6 pause |
| u82 | Heater/cooler mode: bit 2 (not 3) automatic, bit 1 alone cooler blocked, bit 0 alone heater blocked, bit 3 alone both blocked |
| u6639 | Timed modes: bit 6 BOOST 1, bit 7 BOOST 2, bit 8 Kominek; bits 0/1/4 = same modes from an external signal |
| u6337 | Current comfort temperature |
| u6338 | Leading temperature (room) |
| u6204 / u6209 | Outdoor / intake temperature |
| u6206 | Temperature after exchanger |
| u6202 / u6203 | Supply / extract fan control (%) |
| u7394 / u7396 | Supply / extract fan RPM |
| u6938 / u6939 | Supply / extract filter wear (%) |
| u6936 / u6937 | Supply / extract filter work days |
| u7076 | Days to filter replacement |
| u6800 | Device work days |
| u6798 | Days to service (-1 when disabled) |
| u6273 | Room humidity |
| u6265 | CO2 (only with an SCO2 sensor connected) |
