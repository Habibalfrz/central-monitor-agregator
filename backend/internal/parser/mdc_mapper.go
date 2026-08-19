package parser

// MDCMapper translates raw medical device nomenclature (typically IEEE 11073 MDC codes
// or vendor-specific variants) into standardized, human-readable canonical names.
// It is strictly brand-agnostic.
type MDCMapper struct {
	// Exact matches for full standard MDC strings.
	exactMap map[string]string
	// Substring matches for when devices append custom suffixes or prefixes.
	// Order matters: more specific substrings should come first if iterating.
	// But for a simple approach, a map for partial lookup can be tricky without iteration.
	// We'll use a map here for direct prefix/suffix fallback mapping.
	fallbackMap map[string]string
}

// NewMDCMapper initializes a new mapper with standard dictionaries.
func NewMDCMapper() *MDCMapper {
	// Standard MDC Codes (IEEE 11073-10101 Nomenclature)
	exact := map[string]string{
		// Numerics
		"MDC_ECG_HEART_RATE": "HR",
		"MDC_PULS_OXIM_PULS_RATE": "PR",
		"MDC_PULS_OXIM_SAT_O2": "SpO2",
		"MDC_PRESS_BLD_NONINV_SYS": "NIBP_SYS",
		"MDC_PRESS_BLD_NONINV_DIA": "NIBP_DIA",
		"MDC_PRESS_BLD_NONINV_MEAN": "NIBP_MEAN",
		"MDC_RESP_RATE": "RR",
		"MDC_TEMP_BODY": "TEMP",
		"MDC_AWAY_CO2_ET": "ETCO2",
		"MDC_PRESS_BLD_ART_SYS": "ART_SYS",
		"MDC_PRESS_BLD_ART_DIA": "ART_DIA",
		"MDC_PRESS_BLD_ART_MEAN": "ART_MEAN",

		// Waveforms
		"MDC_ECG_ELEC_POTL_I": "ECG_I",
		"MDC_ECG_ELEC_POTL_II": "ECG_II",
		"MDC_ECG_ELEC_POTL_III": "ECG_III",
		"MDC_ECG_ELEC_POTL_V": "ECG_V",
		"MDC_PULS_OXIM_PLETH": "PLETH",
		"MDC_RESP_AWAY": "RESP",
		"MDC_AWAY_CO2": "CO2",
		"MDC_PRESS_BLD_ART": "ART_WAVE",
	}

	// Fallback mappings (if exact match fails, check if contains these substrings)
	// Keyed by substring, value is canonical name.
	fallback := map[string]string{
		"HEART_RATE": "HR",
		"PULS_RATE": "PR",
		"SAT_O2": "SpO2",
		"NONINV_SYS": "NIBP_SYS",
		"NONINV_DIA": "NIBP_DIA",
		"NONINV_MEAN": "NIBP_MEAN",
		"RESP_RATE": "RR",
		"TEMP": "TEMP",
		"CO2_ET": "ETCO2",
		"POTL_I": "ECG_I", // generic catch for ECG I
		"POTL_II": "ECG_II",
		"POTL_III": "ECG_III",
		"POTL_V": "ECG_V",
		"PLETH": "PLETH",
		"RESP": "RESP",
	}

	return &MDCMapper{
		exactMap:    exact,
		fallbackMap: fallback,
	}
}

// Map returns the canonical name for a given raw MDC code.
// Returns the original code if no match is found, to avoid data loss.
func (m *MDCMapper) Map(rawCode string) string {
	if rawCode == "" {
		return ""
	}

	// 1. Try exact match
	if val, ok := m.exactMap[rawCode]; ok {
		return val
	}

	// 2. Try substring matching (pragmatic approach for deviations)
	// This does a linear scan of the fallback map.
	// For small dictionaries, performance impact is negligible.
	for subStr, canonical := range m.fallbackMap {
		// Use simple string search
		if contains(rawCode, subStr) {
			return canonical
		}
	}

	// 3. Unmapped fallback: return original or cleaned up version
	return rawCode
}

// contains is a lightweight replacement for strings.Contains to avoid extra imports if possible,
// though strings package is standard.
func contains(s, substr string) bool {
	n := len(substr)
	if n == 0 {
		return true
	}
	if len(s) < n {
		return false
	}
	for i := 0; i <= len(s)-n; i++ {
		if s[i:i+n] == substr {
			return true
		}
	}
	return false
}
