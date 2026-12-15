package api

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sort"

	"github.com/mtojek/spiroflex-vent-clear/econet"
)

type VentStatus struct {
	Power               bool    `json:"power"`
	Level               *int    `json:"level"`
	Paused              bool    `json:"paused"`
	Mode                string  `json:"mode"`
	Status              string  `json:"status"`
	SupplyTemperature   float64 `json:"supply_temperature"`
	ExtractTemperature  float64 `json:"extract_temperature"`
	IntakeTemperature   float64 `json:"intake_temperature"`
	ExhaustTemperature  float64 `json:"exhaust_temperature"`
	RoomTemperature     float64 `json:"room_temperature"`
	Humidity            float64 `json:"humidity"`
	SupplyFanPercent    float64 `json:"supply_fan_percent"`
	ExtractFanPercent   float64 `json:"extract_fan_percent"`
	FilterDaysRemaining float64 `json:"filter_days_remaining"`
	SupplyFilterUsage   float64 `json:"supply_filter_usage"`
	ExtractFilterUsage  float64 `json:"extract_filter_usage"`
	Alarm               bool    `json:"alarm"`
	Boost1Active        bool    `json:"boost_1_active"`
	Boost2Active        bool    `json:"boost_2_active"`
	FireplaceActive     bool    `json:"fireplace_active"`
	Boost1Remaining     *int    `json:"boost_1_remaining"`
	Boost2Remaining     *int    `json:"boost_2_remaining"`
	FireplaceRemaining  *int    `json:"fireplace_remaining"`

	// Fields below are optional: they are null when the controller does not
	// report the parameter.
	UnitStatus                string   `json:"unit_status"`
	AntiFreeze                *bool    `json:"anti_freeze"`
	HeatingCoolingMode        string   `json:"heating_cooling_mode"`
	ComfortTemperature        *float64 `json:"comfort_temperature"`
	AfterExchangerTemperature *float64 `json:"after_exchanger_temperature"`
	SupplyFilterDays          *float64 `json:"supply_filter_days"`
	ExtractFilterDays         *float64 `json:"extract_filter_days"`
	SupplyFanRPM              *float64 `json:"supply_fan_rpm"`
	ExtractFanRPM             *float64 `json:"extract_fan_rpm"`
	DeviceWorkDays            *float64 `json:"device_work_days"`
	DaysToService             *float64 `json:"days_to_service"`
}

// Optional parameters read together with the status. Their meaning comes from
// the vendor's evoNET device profile (ecoVENT Simple S001.02).
var optionalStatusParameters = []string{
	"u78",   // bit 0: exchanger anti-freeze active
	"u82",   // heater/cooler mode bitmask
	"u6337", // current comfort temperature
	"u6206", // temperature after exchanger
	"u6936", // supply filter work days
	"u6937", // extract filter work days
	"u7394", // supply fan RPM
	"u7396", // extract fan RPM
	"u6800", // device work days
	"u6798", // days to service (-1: disabled)
}

func (ws *WebServer) apiVentStatus(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	session, componentID, err := ws.prepareEconet(ctx)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	defer session.Disconnect()

	values, err := session.GetValues(ctx, componentID, append([]string{
		"u7074",
		"u81",
		"u6630",
		"u6205",
		"u6207",
		"u6209",
		"u6208",
		"u6338",
		"u6273",
		"u7151",
		"u6202",
		"u6203",
		"u7076",
		"u6938",
		"u6939",
		"u6999",
		"u6639",
		"u7427",
		"u7428",
		"u7429",
	}, optionalStatusParameters...))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}

	parameters, err := findVentParameters(values, componentID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}

	status, err := buildVentStatus(parameters)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(status); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func findVentParameters(values []econet.TargetResponse, componentID string) (map[string][]float64, error) {
	for _, value := range values {
		if value.Component != componentID {
			continue
		}

		parameters, failed, err := decodeParameterValues(value.Parameters)
		if err != nil {
			if value.StatusCode != 0 {
				return nil, fmt.Errorf("GET_VALUES target failed, status code: %d", value.StatusCode)
			}
			return nil, err
		}

		// A non-zero target status with a parameter map means a partial
		// read: some parameters (e.g. u7151 on some controllers) return
		// "err" while the rest are valid. Keep the valid ones.
		if len(failed) > 0 || value.StatusCode != 0 {
			log.Printf("GET_VALUES partial read (status code %d), unreadable parameters: %v", value.StatusCode, failed)
		}
		if len(parameters) == 0 {
			return nil, fmt.Errorf("GET_VALUES target failed, status code: %d", value.StatusCode)
		}

		return parameters, nil
	}

	return nil, fmt.Errorf("component %s not found in GET_VALUES response", componentID)
}

// decodeParameterValues decodes a GET_VALUES parameter map. Each value is
// normally a list with one number; a controller may instead return "err" (as a
// string or inside the list) for a parameter it cannot read. Such parameters
// are left out of the result and reported in failed.
func decodeParameterValues(raw json.RawMessage) (map[string][]float64, []string, error) {
	var rawParameters map[string]json.RawMessage
	if err := json.Unmarshal(raw, &rawParameters); err != nil {
		return nil, nil, fmt.Errorf("unable to decode GET_VALUES parameters: %w", err)
	}

	parameters := make(map[string][]float64, len(rawParameters))
	var failed []string
	for name, value := range rawParameters {
		var list []float64
		if err := json.Unmarshal(value, &list); err == nil {
			parameters[name] = list
			continue
		}
		var single float64
		if err := json.Unmarshal(value, &single); err == nil {
			parameters[name] = []float64{single}
			continue
		}
		failed = append(failed, name)
	}
	sort.Strings(failed)
	return parameters, failed, nil
}

func buildVentStatus(parameters map[string][]float64) (VentStatus, error) {
	power, err := requiredParameter(parameters, "u7074")
	if err != nil {
		return VentStatus{}, err
	}

	levelValue, err := requiredParameter(parameters, "u81")
	if err != nil {
		return VentStatus{}, err
	}

	modeValue, err := requiredParameter(parameters, "u6630")
	if err != nil {
		return VentStatus{}, err
	}

	status := VentStatus{
		Power:  power != 0,
		Mode:   modeName(int(modeValue)),
		Status: "unknown",
	}

	// u7151 (operating status) is informational and returns "err" on some
	// controllers, so it must not fail the whole status read.
	if statusValue, err := requiredParameter(parameters, "u7151"); err == nil {
		status.Status = statusName(int(statusValue))
	}
	status.UnitStatus = status.Status

	// The vendor app shows "Antyzamarzanie" instead of u7151 while bit 0 of
	// u78 (exchanger anti-freeze) is set.
	if v := optionalParameter(parameters, "u78"); v != nil {
		active := uint64(*v)&1 != 0
		status.AntiFreeze = &active
		if active {
			status.Status = "anti_freeze"
		}
	}
	status.HeatingCoolingMode = "unknown"
	if v := optionalParameter(parameters, "u82"); v != nil {
		status.HeatingCoolingMode = heatingCoolingModeName(uint64(*v))
	}
	status.ComfortTemperature = optionalParameter(parameters, "u6337")
	status.AfterExchangerTemperature = optionalParameter(parameters, "u6206")
	status.SupplyFilterDays = optionalParameter(parameters, "u6936")
	status.ExtractFilterDays = optionalParameter(parameters, "u6937")
	status.SupplyFanRPM = optionalParameter(parameters, "u7394")
	status.ExtractFanRPM = optionalParameter(parameters, "u7396")
	status.DeviceWorkDays = optionalParameter(parameters, "u6800")
	if v := optionalParameter(parameters, "u6798"); v != nil && *v >= 0 {
		status.DaysToService = v
	}

	switch int(levelValue) {
	case 3, 4, 5:
		level := int(levelValue) - 2
		status.Level = &level
	case 6:
		status.Paused = true
	}

	if !status.Power {
		status.Status = "off"
		status.UnitStatus = "off"
	}

	status.SupplyTemperature, err = requiredParameter(parameters, "u6205")
	if err != nil {
		return VentStatus{}, err
	}

	status.ExtractTemperature, err = requiredParameter(parameters, "u6207")
	if err != nil {
		return VentStatus{}, err
	}

	status.IntakeTemperature, err = requiredParameter(parameters, "u6209")
	if err != nil {
		return VentStatus{}, err
	}

	status.ExhaustTemperature, err = requiredParameter(parameters, "u6208")
	if err != nil {
		return VentStatus{}, err
	}

	status.RoomTemperature, err = requiredParameter(parameters, "u6338")
	if err != nil {
		return VentStatus{}, err
	}

	status.Humidity, err = requiredParameter(parameters, "u6273")
	if err != nil {
		return VentStatus{}, err
	}

	status.SupplyFanPercent, err = requiredParameter(parameters, "u6202")
	if err != nil {
		return VentStatus{}, err
	}

	status.ExtractFanPercent, err = requiredParameter(parameters, "u6203")
	if err != nil {
		return VentStatus{}, err
	}

	// RPM is measured only with fan monitoring (tachometer) enabled in the
	// installer menu; otherwise the controller reports 0 while the fan runs.
	status.SupplyFanRPM = measuredRPM(status.SupplyFanRPM, status.SupplyFanPercent)
	status.ExtractFanRPM = measuredRPM(status.ExtractFanRPM, status.ExtractFanPercent)

	status.FilterDaysRemaining, err = requiredParameter(parameters, "u7076")
	if err != nil {
		return VentStatus{}, err
	}

	status.SupplyFilterUsage, err = requiredParameter(parameters, "u6938")
	if err != nil {
		return VentStatus{}, err
	}

	status.ExtractFilterUsage, err = requiredParameter(parameters, "u6939")
	if err != nil {
		return VentStatus{}, err
	}

	alarm, err := requiredParameter(parameters, "u6999")
	if err != nil {
		return VentStatus{}, err
	}
	status.Alarm = alarm != 0

	mask, err := requiredParameter(parameters, "u6639")
	if err != nil {
		return VentStatus{}, err
	}
	status.Boost1Active = int(mask)&64 != 0
	status.Boost2Active = int(mask)&128 != 0
	status.FireplaceActive = int(mask)&256 != 0
	remaining1, err := requiredParameter(parameters, "u7427")
	if err != nil {
		return VentStatus{}, err
	}
	remaining2, err := requiredParameter(parameters, "u7428")
	if err != nil {
		return VentStatus{}, err
	}
	if status.Boost1Active && remaining1 >= 0 {
		minutes := int(remaining1)
		status.Boost1Remaining = &minutes
	}
	if status.Boost2Active && remaining2 >= 0 {
		minutes := int(remaining2)
		status.Boost2Remaining = &minutes
	}
	remaining3, err := requiredParameter(parameters, "u7429")
	if err != nil {
		return VentStatus{}, err
	}
	if status.FireplaceActive && remaining3 >= 0 {
		minutes := int(remaining3)
		status.FireplaceRemaining = &minutes
	}
	return status, nil
}

// measuredRPM returns nil for a 0 RPM reading while the fan is driven, which
// means the controller does not measure the speed.
func measuredRPM(rpm *float64, controlPercent float64) *float64 {
	if rpm != nil && *rpm == 0 && controlPercent > 0 {
		return nil
	}
	return rpm
}

func optionalParameter(parameters map[string][]float64, name string) *float64 {
	values, ok := parameters[name]
	if !ok || len(values) == 0 {
		return nil
	}
	v := values[0]
	return &v
}

// heatingCoolingModeName decodes u82 using the bit conditions of the vendor
// profile ("Tryb pracy" in "Aktualny stan pracy").
func heatingCoolingModeName(v uint64) string {
	switch {
	case v&4 != 0 && v&8 == 0:
		return "auto"
	case v&8 != 0 && v&7 == 0:
		return "heater_cooler_blocked"
	case v&2 != 0 && v&13 == 0:
		return "cooler_blocked"
	case v&1 != 0 && v&14 == 0:
		return "heater_blocked"
	default:
		return "unknown"
	}
}

func requiredParameter(parameters map[string][]float64, name string) (float64, error) {
	values, ok := parameters[name]
	if !ok || len(values) == 0 {
		return 0, fmt.Errorf("parameter %s missing from GET_VALUES response", name)
	}
	return values[0], nil
}

func modeName(value int) string {
	switch value {
	case 0:
		return "manual"
	case 1:
		return "schedule"
	default:
		return "unknown"
	}
}

// statusName maps u7151 to a code. Labels from the vendor's evoNET profile:
// 0 Brak statusu, 1 Centrala wyłączona, 2 Centrala w postoju, 3 Zwykła praca,
// 4 Praca grzanie, 5 Praca chłodzenie, 6 Odwadnianie wymiennika,
// 7 Czyszczenie wymiennika, 8 Przewietrzanie w centrali alarmowej,
// 9 Chłodzenie nagrzewnicy, 10 Test zabrudzenia filtrów, 11 Tryb BOOST,
// 12 Rozmrażanie, 13 Opóźnienie startu, 14 Odzysk ciepła, 15 Odzysk zimna,
// 16 Zatrzymanie serwisowe.
func statusName(value int) string {
	switch value {
	case 0:
		return "none"
	case 1:
		return "off"
	case 2:
		return "stopped"
	case 3:
		return "normal"
	case 4:
		return "heating"
	case 5:
		return "cooling"
	case 6:
		return "exchanger_drainage"
	case 7:
		return "heat_exchanger_cleaning"
	case 8:
		return "alarm_ventilation"
	case 9:
		return "heater_cooling"
	case 10:
		return "filter_test"
	case 11:
		return "boost"
	case 12:
		return "defrost"
	case 13:
		return "start_delay"
	case 14:
		return "heat_recovery"
	case 15:
		return "cool_recovery"
	case 16:
		return "service_stop"
	default:
		return "unknown"
	}
}
