package api

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/mtojek/spiroflex-vent-clear/econet"
)

const statusComponent = "comp-1"

func statusParams(overrides map[string]string) json.RawMessage {
	values := map[string]string{
		"u7074": "[1]", "u81": "[4]", "u6630": "[0]", "u6205": "[19.5]",
		"u6207": "[21.0]", "u6209": "[8.2]", "u6208": "[10.1]", "u6338": "[21.4]",
		"u6273": "[48]", "u7151": "[3]", "u6202": "[40]", "u6203": "[40]",
		"u7076": "[120]", "u6938": "[30]", "u6939": "[31]", "u6999": "[0]",
		"u6639": "[0]", "u7427": "[-1]", "u7428": "[-1]", "u7429": "[-1]",
	}
	for k, v := range overrides {
		values[k] = v
	}
	parts := make([]string, 0, len(values))
	for k, v := range values {
		parts = append(parts, `"`+k+`":`+v)
	}
	return json.RawMessage("{" + strings.Join(parts, ",") + "}")
}

func statusFrom(t *testing.T, target econet.TargetResponse) (VentStatus, error) {
	t.Helper()
	params, err := findVentParameters([]econet.TargetResponse{target}, statusComponent)
	if err != nil {
		return VentStatus{}, err
	}
	return buildVentStatus(params)
}

func TestStatusFullRead(t *testing.T) {
	st, err := statusFrom(t, econet.TargetResponse{Component: statusComponent, Parameters: statusParams(nil)})
	if err != nil {
		t.Fatal(err)
	}
	if st.Status != "normal" || st.Level == nil || *st.Level != 2 || st.SupplyTemperature != 19.5 {
		t.Fatalf("unexpected status: %+v", st)
	}
}

func TestStatusPartialReadU7151Err(t *testing.T) {
	for name, errValue := range map[string]string{"list": `["err"]`, "string": `"err"`} {
		t.Run(name, func(t *testing.T) {
			target := econet.TargetResponse{
				Component:  statusComponent,
				StatusCode: 1,
				Parameters: statusParams(map[string]string{"u7151": errValue}),
			}
			st, err := statusFrom(t, target)
			if err != nil {
				t.Fatalf("partial read must not fail: %v", err)
			}
			if st.Status != "unknown" || !st.Power || st.Humidity != 48 {
				t.Fatalf("unexpected status: %+v", st)
			}
		})
	}
}

func TestStatusRequiredParameterErrStillFails(t *testing.T) {
	target := econet.TargetResponse{
		Component:  statusComponent,
		StatusCode: 1,
		Parameters: statusParams(map[string]string{"u6205": `["err"]`}),
	}
	if _, err := statusFrom(t, target); err == nil || !strings.Contains(err.Error(), "u6205") {
		t.Fatalf("expected error naming u6205, got %v", err)
	}
}

func TestStatusTargetFailedWithoutParameters(t *testing.T) {
	target := econet.TargetResponse{Component: statusComponent, StatusCode: 1}
	if _, err := statusFrom(t, target); err == nil || !strings.Contains(err.Error(), "status code: 1") {
		t.Fatalf("expected target failure, got %v", err)
	}
}

func TestStatusPowerOffOverridesUnknown(t *testing.T) {
	target := econet.TargetResponse{
		Component:  statusComponent,
		StatusCode: 1,
		Parameters: statusParams(map[string]string{"u7074": "[0]", "u7151": `["err"]`}),
	}
	st, err := statusFrom(t, target)
	if err != nil || st.Status != "off" {
		t.Fatalf("got %+v, %v", st, err)
	}
}

func TestStatusAntiFreezeOverridesUnitStatus(t *testing.T) {
	target := econet.TargetResponse{
		Component:  statusComponent,
		Parameters: statusParams(map[string]string{"u7151": "[14]", "u78": "[28569]", "u82": "[6]", "u6337": "[23]", "u6936": "[76]", "u6798": "[-1]"}),
	}
	st, err := statusFrom(t, target)
	if err != nil {
		t.Fatal(err)
	}
	if st.Status != "anti_freeze" || st.UnitStatus != "heat_recovery" || st.AntiFreeze == nil || !*st.AntiFreeze {
		t.Fatalf("unexpected status: %+v", st)
	}
	if st.HeatingCoolingMode != "auto" || st.ComfortTemperature == nil || *st.ComfortTemperature != 23 ||
		st.SupplyFilterDays == nil || *st.SupplyFilterDays != 76 || st.DaysToService != nil {
		t.Fatalf("unexpected optional fields: %+v", st)
	}
}

func TestStatusAntiFreezeInactive(t *testing.T) {
	target := econet.TargetResponse{
		Component:  statusComponent,
		Parameters: statusParams(map[string]string{"u7151": "[12]", "u78": "[28568]"}),
	}
	st, err := statusFrom(t, target)
	if err != nil {
		t.Fatal(err)
	}
	if st.Status != "defrost" || st.UnitStatus != "defrost" || st.AntiFreeze == nil || *st.AntiFreeze {
		t.Fatalf("unexpected status: %+v", st)
	}
}

func TestStatusOptionalParametersMissing(t *testing.T) {
	st, err := statusFrom(t, econet.TargetResponse{Component: statusComponent, Parameters: statusParams(nil)})
	if err != nil {
		t.Fatal(err)
	}
	if st.AntiFreeze != nil || st.ComfortTemperature != nil || st.HeatingCoolingMode != "unknown" || st.Status != "normal" {
		t.Fatalf("unexpected status: %+v", st)
	}
}

func TestHeatingCoolingModeName(t *testing.T) {
	for v, want := range map[uint64]string{6: "auto", 4: "auto", 8: "heater_cooler_blocked", 2: "cooler_blocked", 1: "heater_blocked", 0: "unknown", 12: "unknown"} {
		if got := heatingCoolingModeName(v); got != want {
			t.Errorf("u82=%d: got %s, want %s", v, got, want)
		}
	}
}

func TestStatusFanRPMUnmeasured(t *testing.T) {
	st, err := statusFrom(t, econet.TargetResponse{Component: statusComponent, Parameters: statusParams(map[string]string{"u7394": "[0]", "u7396": "[1250]"})})
	if err != nil {
		t.Fatal(err)
	}
	if st.SupplyFanRPM != nil || st.ExtractFanRPM == nil || *st.ExtractFanRPM != 1250 {
		t.Fatalf("unexpected RPM: supply=%v extract=%v", st.SupplyFanRPM, st.ExtractFanRPM)
	}
	st, err = statusFrom(t, econet.TargetResponse{Component: statusComponent, Parameters: statusParams(map[string]string{"u7394": "[0]", "u6202": "[0]"})})
	if err != nil || st.SupplyFanRPM == nil || *st.SupplyFanRPM != 0 {
		t.Fatalf("stopped fan should report 0 RPM: %v %v", st.SupplyFanRPM, err)
	}
}
