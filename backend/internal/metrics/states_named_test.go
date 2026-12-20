package metrics

import (
	"maps"
	"slices"
	"testing"
)

// A unit in the hysteresis band stays named only over an unbroken chain of
// weeks back to one it fired in. The weeks are given latest first.
func TestNamedHoldsOverWeeks(t *testing.T) {
	const key = "slow"
	week := func(status int, value float64) map[string]stateEval {
		return map[string]stateEval{key: {lower: 10, units: []stateUnit{
			{StateUnit: StateUnit{Name: "a", Value: value}, status: status},
		}}}
	}
	fires, band, clear := week(unitFires, 20), week(unitClear, 12), week(unitClear, 5)
	missing := map[string]stateEval{}
	for name, tc := range map[string]struct {
		back []map[string]stateEval
		want bool
	}{
		"no weeks":                  {nil, false},
		"fired last week":           {[]map[string]stateEval{fires, clear}, true},
		"held since it fired":       {[]map[string]stateEval{band, band, fires}, true},
		"in the band, never fired":  {[]map[string]stateEval{band, band, band}, false},
		"clear last week":           {[]map[string]stateEval{clear, fires}, false},
		"clear between":             {[]map[string]stateEval{band, clear, fires}, false},
		"state missing last week":   {[]map[string]stateEval{missing, fires}, false},
		"state missing in between":  {[]map[string]stateEval{band, missing, fires}, false},
		"state missing at the end":  {[]map[string]stateEval{band, fires, missing}, true},
		"fired again after a break": {[]map[string]stateEval{band, fires, clear, fires}, true},
	} {
		t.Run(name, func(t *testing.T) {
			got := slices.Collect(maps.Keys(named(tc.back, key)))
			var want []string
			if tc.want {
				want = []string{"a"}
			}
			if !slices.Equal(got, want) {
				t.Errorf("named = %v, want %v", got, want)
			}
		})
	}
}
