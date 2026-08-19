package parser

import (
	"testing"
)

func TestPragmaticHL7Parser_Parse(t *testing.T) {
	parser := NewPragmaticHL7Parser("IP-192.168.1.100")

	// Raw HL7 with mixed CR/LF, PID, PV1, and multiple OBX segments
	rawMsg := "MSH|^~\\&|SENDING_APP|SENDING_FAC|RECV_APP|RECV_FAC|20260819||ORU^R01|MSG12345|P|2.3.1\r\n" +
		"PID|||PAT12345^^^HOSP~SSN123^^^GOV||DOE^JOHN||19700101|M\n" +
		"PV1||I|ICU^BED-04^1^^^HOSP\r" +
		// Numeric (HR)
		"OBX|1|NM|12345^MDC_ECG_HEART_RATE^MDC||85|bpm|||||R\r\n" +
		// Numeric (SpO2) using fallback substring match
		"OBX|2|NM|99999^VENDOR_PULS_OXIM_SAT_O2^VENDOR||98|%|||||R\n" +
		// Waveform (ECG I) space separated
		"OBX|3|NA|12345^MDC_ECG_ELEC_POTL_I^MDC||-10 0 10 20 15 5 0 -5||||||R\r" +
		// Waveform (Pleth) comma separated
		"OBX|4|WAV|12345^MDC_PULS_OXIM_PLETH^MDC||50,55,60,65,70,60,50||||||R\r\n"

	result, err := parser.Parse([]byte(rawMsg))

	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	// 1. Verify IDs (Bed extracted from PV1, Patient extracted from PID)
	expectedBed := "BED-04"
	expectedPatient := "PAT12345"

	// 2. Verify Numerics
	if len(result.Numerics) != 1 {
		t.Fatalf("Expected 1 numeric aggregate record, got %d", len(result.Numerics))
	}

	numRecord := result.Numerics[0]
	if numRecord.BedID != expectedBed {
		t.Errorf("Numeric BedID mismatch. Want %s, got %s", expectedBed, numRecord.BedID)
	}
	if numRecord.PatientID != expectedPatient {
		t.Errorf("Numeric PatientID mismatch. Want %s, got %s", expectedPatient, numRecord.PatientID)
	}

	if val, ok := numRecord.Values["HR"]; !ok || val != 85.0 {
		t.Errorf("Expected HR=85, got %v", val)
	}
	if val, ok := numRecord.Values["SpO2"]; !ok || val != 98.0 {
		t.Errorf("Expected SpO2=98, got %v", val)
	}

	// 3. Verify Waveforms
	if len(result.Waveforms) != 2 {
		t.Fatalf("Expected 2 waveform records, got %d", len(result.Waveforms))
	}

	for _, wv := range result.Waveforms {
		if wv.BedID != expectedBed {
			t.Errorf("Waveform BedID mismatch. Want %s, got %s", expectedBed, wv.BedID)
		}
		if wv.PatientID != expectedPatient {
			t.Errorf("Waveform PatientID mismatch. Want %s, got %s", expectedPatient, wv.PatientID)
		}

		switch wv.SignalType {
		case "ECG_I":
			if len(wv.Values) != 8 {
				t.Errorf("Expected 8 points for ECG_I, got %d", len(wv.Values))
			}
			if wv.Values[0] != -10 || wv.Values[3] != 20 {
				t.Errorf("ECG_I values mismatch: %v", wv.Values)
			}
		case "PLETH":
			if len(wv.Values) != 7 {
				t.Errorf("Expected 7 points for PLETH, got %d", len(wv.Values))
			}
			if wv.Values[0] != 50 || wv.Values[3] != 65 {
				t.Errorf("PLETH values mismatch: %v", wv.Values)
			}
		default:
			t.Errorf("Unexpected waveform signal type: %s", wv.SignalType)
		}
	}
}

func TestPragmaticHL7Parser_FallbackIDs(t *testing.T) {
	fallbackIP := "192.168.1.55"
	parser := NewPragmaticHL7Parser(fallbackIP)

	// Minimal message without PID or PV1
	rawMsg := "OBX|1|NM|12345^MDC_ECG_HEART_RATE^MDC||75|bpm|||||R\n"

	result, err := parser.Parse([]byte(rawMsg))
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if len(result.Numerics) != 1 {
		t.Fatalf("Expected 1 numeric record, got %d", len(result.Numerics))
	}

	numRecord := result.Numerics[0]
	if numRecord.BedID != fallbackIP {
		t.Errorf("Expected fallback BedID %s, got %s", fallbackIP, numRecord.BedID)
	}
	if numRecord.PatientID != "pat-"+fallbackIP {
		t.Errorf("Expected fallback PatientID pat-%s, got %s", fallbackIP, numRecord.PatientID)
	}
}
