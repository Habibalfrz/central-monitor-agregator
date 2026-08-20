package parser

import (
	"log"
	"strconv"
	"strings"
	"time"

	"sistem-icu-backend/internal/models"
)

// PragmaticHL7Parser implements a flexible, regex/string-based parser
// for HL7 v2 messages. It is designed to be tolerant of varying segment
// delimiters (CR, LF, CRLF) and deviations in OBX formatting.
type PragmaticHL7Parser struct {
	BedIDFallback string
	mapper        *MDCMapper
}

// NewPragmaticHL7Parser initializes a new pragmatic parser.
// The fallbackBedID is used if the message itself lacks explicit Bed/Patient identification.
func NewPragmaticHL7Parser(fallbackBedID string) *PragmaticHL7Parser {
	return &PragmaticHL7Parser{
		BedIDFallback: fallbackBedID,
		mapper:        NewMDCMapper(),
	}
}

// Parse extracts numerics and waveforms from a raw HL7 message payload.
func (p *PragmaticHL7Parser) Parse(raw []byte) (ParseResult, error) {
	msg := string(raw)

	msg = strings.TrimPrefix(msg, "\x0b")
	msg = strings.TrimSuffix(msg, "\x1c\x0d")
	msg = strings.TrimSuffix(msg, "\x1c")

	// Normalize line breaks to simple newline '\n' to handle CR, CRLF, LF gracefully
	msg = strings.ReplaceAll(msg, "\r\n", "\n")
	msg = strings.ReplaceAll(msg, "\r", "\n")
	
	segments := strings.Split(msg, "\n")

	var patientID string
	var bedID string
	
	now := time.Now()
	
	// Pre-allocate maps for numeric accumulation per timestamp/bed
	numericValues := make(map[string]float64)
	var waveforms []models.Waveform

	for _, segment := range segments {
		segment = strings.TrimSpace(segment)
		if segment == "" {
			continue
		}

		// HL7 fields are pipe-delimited
		fields := strings.Split(segment, "|")
		if len(fields) == 0 {
			continue
		}

		segName := fields[0]

		switch segName {
		case "PID":
			// PID.3 usually contains the Patient ID
			if len(fields) > 3 && fields[3] != "" {
				// Sometimes PID.3 has subcomponents separated by '^'
				pidParts := strings.Split(fields[3], "^")
				patientID = pidParts[0]
			}
		case "PV1":
			// PV1.3 usually contains the Assigned Patient Location (Point of Care^Room^Bed)
			if len(fields) > 3 && fields[3] != "" {
				locParts := strings.Split(fields[3], "^")
				if len(locParts) >= 3 && locParts[1] != "" {
					bedID = locParts[1]
				} else {
					bedID = locParts[0]
				}
			}
		case "OBX":
			// Parse Observation Result
			p.parseOBX(segment, fields, now, &numericValues, &waveforms, patientID, bedID)
		}
	}

	// Fallbacks if not found in message
	if bedID == "" {
		bedID = p.BedIDFallback
	}
	if patientID == "" {
		patientID = "pat-" + p.BedIDFallback
	}

	var numerics []models.Numeric
	if len(numericValues) > 0 {
		numerics = append(numerics, models.Numeric{
			BedID:     bedID,
			PatientID: patientID,
			Timestamp: now,
			Values:    numericValues,
		})
	}
	
	// Ensure Waveforms have the correct IDs
	for i := range waveforms {
		if waveforms[i].BedID == "" {
			waveforms[i].BedID = bedID
		}
		if waveforms[i].PatientID == "" {
			waveforms[i].PatientID = patientID
		}
	}

	return ParseResult{
		Numerics:  numerics,
		Waveforms: waveforms,
	}, nil
}

// parseOBX extracts data from a single OBX segment.
func (p *PragmaticHL7Parser) parseOBX(rawSegment string, fields []string, timestamp time.Time, numericValues *map[string]float64, waveforms *[]models.Waveform, patientID, bedID string) {
	if len(fields) < 6 {
		return // Not enough fields to hold an observation
	}

	valueType := fields[2] // OBX.2 (e.g., NM, NA, ST, WAV)
	obsIDRaw := fields[3]  // OBX.3 (e.g., 12345^MDC_ECG_HEART_RATE^MDC)
	obsValue := fields[5]  // OBX.5 (The actual value)

	if obsValue == "" {
		return
	}

	// 1. Map the raw Observation ID to canonical name
	canonicalName, isMapped := p.mapper.Map(obsIDRaw)
	if !isMapped {
		// Log the unmapped raw segment so developers can see what the monitor sent
		log.Printf("[UNMAPPED OBX] Bed: %s | Sensor: %s | Raw Segment: %s\n", p.BedIDFallback, obsIDRaw, rawSegment)
		canonicalName = "UNKNOWN_" + obsIDRaw // keep it distinct just in case
	}

	// 2. Extract Value based on type
	// Pragmatic check: sometimes vendors don't strictly use 'NA' or 'WAV' for waveforms,
	// but the payload itself contains multiple numbers separated by spaces/commas.
	if isWaveformPayload(obsValue) || valueType == "NA" || valueType == "WAV" {
		// Parse array of numbers
		waveData := parseWaveformData(obsValue)
		if len(waveData) > 0 {
			*waveforms = append(*waveforms, models.Waveform{
				BedID:      bedID,
				PatientID:  patientID,
				Timestamp:  timestamp,
				SignalType: canonicalName,
				Values:     waveData,
			})
		} else if !isMapped {
			// Failed to extract waveform from unmapped type
			log.Printf("[PARSE FAIL] Bed: %s | Failed to extract waveform values | Raw Segment: %s\n", p.BedIDFallback, rawSegment)
		}
	} else if valueType == "NM" || isNumericPayload(obsValue) {
		// Parse single float
		if val, err := strconv.ParseFloat(strings.TrimSpace(obsValue), 64); err == nil {
			(*numericValues)[canonicalName] = val
		} else if !isMapped {
			// Failed to extract numeric from unmapped type
			log.Printf("[PARSE FAIL] Bed: %s | Failed to extract numeric value | Raw Segment: %s\n", p.BedIDFallback, rawSegment)
		}
	} else {
		// Value type is something else (like String/ST) and not mapped
		if !isMapped {
			log.Printf("[UNHANDLED TYPE] Bed: %s | Type: %s | Raw Segment: %s\n", p.BedIDFallback, valueType, rawSegment)
		}
	}
}

// isWaveformPayload does a quick heuristic check to see if a string looks like an array of numbers.
func isWaveformPayload(val string) bool {
	return strings.Contains(val, ",") || strings.Contains(val, " ") || strings.Contains(val, "^")
}

// isNumericPayload checks if a string is purely a number.
func isNumericPayload(val string) bool {
	_, err := strconv.ParseFloat(strings.TrimSpace(val), 64)
	return err == nil
}

// parseWaveformData securely extracts an array of int32 from a string
// where numbers might be separated by commas, spaces, or carets.
func parseWaveformData(val string) []int32 {
	var wavePoints []int32

	// Use FieldsFunc to split by comma, space, or caret
	tokens := strings.FieldsFunc(val, func(r rune) bool {
		return r == ',' || r == ' ' || r == '^'
	})

	for _, token := range tokens {
		t := strings.TrimSpace(token)
		if t == "" {
			continue
		}
		
		// Typically waveforms are integers, but handle gracefully
		if num, err := strconv.ParseInt(t, 10, 32); err == nil {
			wavePoints = append(wavePoints, int32(num))
		} else if floatNum, err := strconv.ParseFloat(t, 64); err == nil {
			wavePoints = append(wavePoints, int32(floatNum))
		}
	}
	
	return wavePoints
}
