package parser

import "strings"

// MDCMapper translates raw medical device nomenclature (typically IEEE 11073 MDC codes
// or vendor-specific variants) into standardized, human-readable canonical names.
// It is strictly brand-agnostic.
type MDCMapper struct {
	exactMap    map[string]string
	fallbackMap map[string]string
}

// NewMDCMapper initializes a new mapper with standard dictionaries.
func NewMDCMapper() *MDCMapper {
	exact := map[string]string{
		"MDC_ECG_HEART_RATE":        "HR",
		"MDC_PULS_OXIM_PULS_RATE":   "PR",
		"MDC_PULS_OXIM_SAT_O2":      "SpO2",
		"MDC_PRESS_BLD_NONINV_SYS":  "NIBP_SYS",
		"MDC_PRESS_BLD_NONINV_DIA":  "NIBP_DIA",
		"MDC_PRESS_BLD_NONINV_MEAN": "NIBP_MEAN",
		"MDC_RESP_RATE":             "RR",
		"MDC_TEMP_BODY":             "TEMP",
		"MDC_AWAY_CO2_ET":           "ETCO2",
		"MDC_PRESS_BLD_ART_SYS":     "ART_SYS",
		"MDC_PRESS_BLD_ART_DIA":     "ART_DIA",
		"MDC_PRESS_BLD_ART_MEAN":    "ART_MEAN",

		"MDC_ECG_ELEC_POTL_I":   "ECG_I",
		"MDC_ECG_ELEC_POTL_II":  "ECG_II",
		"MDC_ECG_ELEC_POTL_III": "ECG_III",
		"MDC_ECG_ELEC_POTL_V":   "ECG_V",
		"MDC_PULS_OXIM_PLETH":   "PLETH",
		"MDC_RESP_AWAY":         "RESP",
		"MDC_AWAY_CO2":          "CO2",
		"MDC_PRESS_BLD_ART":     "ART_WAVE",
	}

	fallback := map[string]string{
		"HEART_RATE":  "HR",
		"PULS_RATE":   "PR",
		"SAT_O2":      "SpO2",
		"NONINV_SYS":  "NIBP_SYS",
		"NONINV_DIA":  "NIBP_DIA",
		"NONINV_MEAN": "NIBP_MEAN",
		"RESP_RATE":   "RR",
		"TEMP":        "TEMP",
		"CO2_ET":      "ETCO2",
		"POTL_I":      "ECG_I",
		"POTL_II":     "ECG_II",
		"POTL_III":    "ECG_III",
		"POTL_V":      "ECG_V",
		"PLETH":       "PLETH",
		"RESP":        "RESP",
	}

	return &MDCMapper{
		exactMap:    exact,
		fallbackMap: fallback,
	}
}

// Map returns the canonical name and a boolean indicating if it was successfully mapped.
// If unmapped, it returns the original code and false.
func (m *MDCMapper) Map(rawCode string) (string, bool) {
	if rawCode == "" {
		return "", false
	}

	if val, ok := m.exactMap[rawCode]; ok {
		return val, true
	}

	for subStr, canonical := range m.fallbackMap {
		if strings.Contains(rawCode, subStr) {
			return canonical, true
		}
	}

	return rawCode, false
}
