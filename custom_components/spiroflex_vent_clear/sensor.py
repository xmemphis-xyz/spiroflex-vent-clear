from __future__ import annotations

from typing import Any

from homeassistant.components.sensor import (
    SensorDeviceClass,
    SensorEntity,
    SensorEntityDescription,
)
from homeassistant.const import PERCENTAGE, UnitOfTemperature
from homeassistant.core import HomeAssistant
from homeassistant.helpers.entity_platform import AddConfigEntryEntitiesCallback

from .const import DOMAIN
from .coordinator import SpiroflexCoordinator
from .entity import SpiroflexEntity


# Codes returned by the REST bridge in "status" and "unit_status".
STATUS_OPTIONS = [
    "none", "off", "stopped", "normal", "heating", "cooling",
    "exchanger_drainage", "heat_exchanger_cleaning", "alarm_ventilation",
    "heater_cooling", "filter_test", "boost", "defrost", "start_delay",
    "heat_recovery", "cool_recovery", "service_stop", "anti_freeze", "unknown",
]
HEATING_COOLING_OPTIONS = [
    "auto", "heater_blocked", "cooler_blocked", "heater_cooler_blocked", "unknown",
]
ENUM_OPTIONS = {
    "status": STATUS_OPTIONS,
    "unit_status": STATUS_OPTIONS,
    "heating_cooling_mode": HEATING_COOLING_OPTIONS,
}

# Optional values: the entity is unavailable while the bridge reports null.
OPTIONAL_KEYS = {
    "supply_fan_rpm", "extract_fan_rpm", "comfort_temperature",
    "after_exchanger_temperature", "supply_filter_days", "extract_filter_days",
    "device_work_days", "days_to_service",
}

SENSORS = (
    SensorEntityDescription(key="boost_1_remaining", name="BOOST 1 - pozostały czas", icon="mdi:timer-outline", native_unit_of_measurement="min"),
    SensorEntityDescription(key="boost_2_remaining", name="BOOST 2 - pozostały czas", icon="mdi:timer-outline", native_unit_of_measurement="min"),
    SensorEntityDescription(key="fireplace_remaining", name="Kominek - pozostały czas", icon="mdi:timer-outline", native_unit_of_measurement="min"),
    SensorEntityDescription(
        key="status",
        name="Stan pracy",
        icon="mdi:state-machine",
        device_class=SensorDeviceClass.ENUM,
        options=STATUS_OPTIONS,
        translation_key="status",
    ),
    SensorEntityDescription(
        key="unit_status",
        name="Stan pracy centrali (u7151)",
        icon="mdi:state-machine",
        device_class=SensorDeviceClass.ENUM,
        options=STATUS_OPTIONS,
        translation_key="status",
        entity_registry_enabled_default=False,
    ),
    SensorEntityDescription(
        key="heating_cooling_mode",
        name="Tryb pracy nagrzewnicy i chłodnicy",
        icon="mdi:heat-wave",
        device_class=SensorDeviceClass.ENUM,
        options=HEATING_COOLING_OPTIONS,
        translation_key="heating_cooling_mode",
    ),
    SensorEntityDescription(
        key="comfort_temperature",
        name="Temperatura komfortu",
        icon="mdi:home-thermometer",
        native_unit_of_measurement=UnitOfTemperature.CELSIUS,
        device_class=SensorDeviceClass.TEMPERATURE,
    ),
    SensorEntityDescription(
        key="after_exchanger_temperature",
        name="Temperatura za wymiennikiem",
        icon="mdi:thermometer",
        native_unit_of_measurement=UnitOfTemperature.CELSIUS,
        device_class=SensorDeviceClass.TEMPERATURE,
        entity_registry_enabled_default=False,
    ),
    SensorEntityDescription(key="supply_filter_days", name="Dni pracy filtra nawiewu", icon="mdi:air-filter", native_unit_of_measurement="d"),
    SensorEntityDescription(key="extract_filter_days", name="Dni pracy filtra wywiewu", icon="mdi:air-filter", native_unit_of_measurement="d"),
    SensorEntityDescription(key="supply_fan_rpm", name="Obroty wentylatora nawiewu", icon="mdi:fan", native_unit_of_measurement="rpm", entity_registry_enabled_default=False),
    SensorEntityDescription(key="extract_fan_rpm", name="Obroty wentylatora wywiewu", icon="mdi:fan", native_unit_of_measurement="rpm", entity_registry_enabled_default=False),
    SensorEntityDescription(key="device_work_days", name="Dni pracy urządzenia", icon="mdi:calendar-clock", native_unit_of_measurement="d", entity_registry_enabled_default=False),
    SensorEntityDescription(key="days_to_service", name="Dni do przeglądu", icon="mdi:wrench-clock", native_unit_of_measurement="d", entity_registry_enabled_default=False),
    SensorEntityDescription(
        key="supply_temperature",
        name="Temperatura nawiewu",
        icon="mdi:thermometer",
        native_unit_of_measurement=UnitOfTemperature.CELSIUS,
        device_class=SensorDeviceClass.TEMPERATURE,
    ),
    SensorEntityDescription(
        key="extract_temperature",
        name="Temperatura wyciągu",
        icon="mdi:thermometer",
        native_unit_of_measurement=UnitOfTemperature.CELSIUS,
        device_class=SensorDeviceClass.TEMPERATURE,
    ),
    SensorEntityDescription(
        key="intake_temperature",
        name="Temperatura czerpni",
        icon="mdi:thermometer",
        native_unit_of_measurement=UnitOfTemperature.CELSIUS,
        device_class=SensorDeviceClass.TEMPERATURE,
    ),
    SensorEntityDescription(
        key="exhaust_temperature",
        name="Temperatura wyrzutni",
        icon="mdi:thermometer",
        native_unit_of_measurement=UnitOfTemperature.CELSIUS,
        device_class=SensorDeviceClass.TEMPERATURE,
    ),
    SensorEntityDescription(
        key="room_temperature",
        name="Temperatura pomieszczenia",
        icon="mdi:home-thermometer",
        native_unit_of_measurement=UnitOfTemperature.CELSIUS,
        device_class=SensorDeviceClass.TEMPERATURE,
    ),
    SensorEntityDescription(
        key="humidity",
        name="Wilgotność",
        icon="mdi:water-percent",
        native_unit_of_measurement=PERCENTAGE,
        device_class=SensorDeviceClass.HUMIDITY,
    ),
    SensorEntityDescription(
        key="supply_fan_percent",
        name="Nawiew",
        icon="mdi:fan",
        native_unit_of_measurement=PERCENTAGE,
    ),
    SensorEntityDescription(
        key="extract_fan_percent",
        name="Wywiew",
        icon="mdi:fan",
        native_unit_of_measurement=PERCENTAGE,
    ),
    SensorEntityDescription(
        key="filter_days_remaining",
        name="Pozostało dni do wymiany filtrów",
        icon="mdi:air-filter",
        native_unit_of_measurement="d",
    ),
    SensorEntityDescription(
        key="supply_filter_usage",
        name="Zużycie filtra nawiewu",
        icon="mdi:air-filter",
        native_unit_of_measurement=PERCENTAGE,
    ),
    SensorEntityDescription(
        key="extract_filter_usage",
        name="Zużycie filtra wywiewu",
        icon="mdi:air-filter",
        native_unit_of_measurement=PERCENTAGE,
    ),
)


async def async_setup_entry(
    hass: HomeAssistant,
    entry,
    async_add_entities: AddConfigEntryEntitiesCallback,
) -> None:
    """Set up Spiroflex sensors."""
    async_add_entities(
        [SpiroflexSensor(entry.runtime_data, description) for description in SENSORS]
    )


class SpiroflexSensor(SpiroflexEntity, SensorEntity):
    """A sensor backed by the coordinator status."""

    def __init__(
        self,
        coordinator: SpiroflexCoordinator,
        description: SensorEntityDescription,
    ) -> None:
        super().__init__(coordinator)
        self.entity_description = description
        self._attr_unique_id = f"{DOMAIN}_{description.key}"

    @property
    def available(self) -> bool:
        # Values the controller may not provide (e.g. fan RPM without a
        # tachometer) make the entity unavailable instead of unknown or 0.
        if self.entity_description.key in OPTIONAL_KEYS:
            return super().available and self.coordinator.data.get(self.entity_description.key) is not None
        return super().available

    @property
    def native_value(self) -> Any:
        value = self.coordinator.data.get(self.entity_description.key)

        if value is None:
            return None

        # An older REST bridge may send codes that are no longer valid
        # options (e.g. "9600", "dehumidifying"); report them as unknown.
        options = ENUM_OPTIONS.get(self.entity_description.key)
        if options is not None and value not in options:
            return "unknown"

        if self.entity_description.key in {
            "humidity",
            "supply_filter_usage",
            "extract_filter_usage",
        }:
            return round(float(value), 1)

        return value
