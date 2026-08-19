package parser

import (
	"math/rand"
	"time"

	"sistem-icu-backend/internal/models"
)

// ParseResult encapsulates the result of parsing raw medical device data.
// It contains any successfully parsed numerics and waveforms.
type ParseResult struct {
	Numerics  []models.Numeric
	Waveforms []models.Waveform
}

// Parser defines the universal interface for converting raw device payloads
// into canonical medical models regardless of the underlying protocol.
type Parser interface {
	Parse(raw []byte) (ParseResult, error)
}

// DummyParser simulates a parser that generates synthetic data for testing.
type DummyParser struct {
	BedID     string
	PatientID string
	rnd       *rand.Rand
}

// NewDummyParser creates a new instance of DummyParser.
func NewDummyParser(bedID, patientID string) *DummyParser {
	return &DummyParser{
		BedID:     bedID,
		PatientID: patientID,
		rnd:       rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// Parse ignores the raw input and returns synthetic data for testing purposes.
func (p *DummyParser) Parse(raw []byte) (ParseResult, error) {
	now := time.Now()

	// Generate synthetic Numeric data
	numerics := []models.Numeric{
		{
			BedID:     p.BedID,
			PatientID: p.PatientID,
			Timestamp: now,
			Values: map[string]float64{
				"HR":   60.0 + (p.rnd.Float64() * 40.0), // 60-100
				"SpO2": 95.0 + (p.rnd.Float64() * 5.0),  // 95-100
			},
		},
	}

	// Generate synthetic Waveform data (e.g., simple sine wave representation or random points)
	wavePoints := make([]int32, 20)
	for i := range wavePoints {
		wavePoints[i] = int32(p.rnd.Intn(100))
	}

	waveforms := []models.Waveform{
		{
			BedID:      p.BedID,
			PatientID:  p.PatientID,
			Timestamp:  now,
			SignalType: "ECG",
			Values:     wavePoints,
		},
	}

	return ParseResult{Numerics: numerics, Waveforms: waveforms}, nil
}
