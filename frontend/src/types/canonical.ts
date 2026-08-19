// EventType categorizes the type of medical data event.
export type EventType = 'numeric' | 'waveform';

// Numeric represents scalar medical measurements (e.g., HR, SpO2, NIBP).
export interface NumericData {
  bed_id: string;
  patient_id: string;
  timestamp: string;
  values: Record<string, number>;
}

// Waveform represents continuous signal data (e.g., ECG, Pleth).
// Note: We bypass storing this in Pinia, but define the type for strict typing.
export interface WaveformData {
  bed_id: string;
  patient_id: string;
  timestamp: string;
  signal_type: string;
  values: number[];
}

// Event is the wrapper structure multiplexed over WebSocket.
export interface MedicalEvent {
  type: EventType;
  numeric?: NumericData;
  waveform?: WaveformData;
}
