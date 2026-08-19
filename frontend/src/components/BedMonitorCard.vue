<template>
  <div class="bed-card">
    <div class="bed-header">
      <h2 class="bed-title">{{ bedId }}</h2>
      <span v-if="patientId" class="patient-id">PID: {{ patientId }}</span>
    </div>
    
    <div class="monitor-grid">
      <!-- Waveforms Area (Left) -->
      <div class="waveforms-section">
        <!-- We can dynamically list waveforms here later, but for PoC we hardcode two essential ones -->
        <div class="waveform-wrapper">
          <div class="signal-label" style="color: #00ff00;">ECG_I</div>
          <WaveformCanvas :bed-id="bedId" waveform-type="ECG_I" color="#00ff00" />
        </div>
        <div class="waveform-wrapper">
          <div class="signal-label" style="color: #00ffff;">PLETH</div>
          <WaveformCanvas :bed-id="bedId" waveform-type="PLETH" color="#00ffff" />
        </div>
      </div>

      <!-- Numerics Area (Right) -->
      <div class="numerics-section">
        <div class="numeric-tile" style="color: #00ff00;">
          <div class="numeric-label">HR</div>
          <div class="numeric-value">{{ formatValue('HR') }}</div>
        </div>
        
        <div class="numeric-tile" style="color: #00ffff;">
          <div class="numeric-label">SpO2</div>
          <div class="numeric-value">{{ formatValue('SpO2') }}</div>
          <div class="numeric-label-sub">%</div>
        </div>

        <div class="numeric-tile" style="color: #ffaa00;">
          <div class="numeric-label">NIBP</div>
          <div class="numeric-value-small">
            {{ formatValue('NIBP_SYS') }} / {{ formatValue('NIBP_DIA') }}
          </div>
          <div class="numeric-label-sub">({{ formatValue('NIBP_MEAN') }})</div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue';
import { useVitalsStore } from '../stores/vitalsStore';
import WaveformCanvas from './WaveformCanvas.vue';

const props = defineProps<{
  bedId: string;
}>();

const vitalsStore = useVitalsStore();

// Computed property to specifically grab numeric data for THIS bed
const numericData = computed(() => vitalsStore.numerics[props.bedId]);

const patientId = computed(() => numericData.value?.patient_id || 'Waiting...');

// Helper to format values securely
const formatValue = (key: string): string => {
  if (!numericData.value || !numericData.value.values) return '--';
  const val = numericData.value.values[key];
  return val !== undefined ? val.toFixed(0) : '--';
};
</script>

<style scoped>
.bed-card {
  background-color: #000; /* Deep black for true monitor aesthetic */
  border: 1px solid #222; /* Very thin, subtle border */
  border-radius: 8px;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  height: 450px; /* Slightly taller to accommodate large text */
  color: white;
  font-family: 'Roboto Mono', 'Courier New', Courier, monospace; /* Digital typography */
  box-shadow: 0 4px 12px rgba(0,0,0,0.5);
}

.bed-header {
  background-color: #050505;
  padding: 6px 16px;
  display: flex;
  justify-content: space-between;
  align-items: center;
  border-bottom: 1px solid #1a1a1a;
}

.bed-title {
  margin: 0;
  font-size: 1.2rem;
  font-weight: bold;
  color: #ddd;
}

.patient-id {
  font-size: 0.9rem;
  color: #888;
}

.monitor-grid {
  display: grid;
  grid-template-columns: 1fr 280px; /* Fluid waveforms, fixed width numerics */
  gap: 10px;
  flex: 1;
  overflow: hidden;
  padding: 10px; /* Uniform padding inside the grid */
  background-color: #050505;
}

/* --- Waveforms --- */
.waveforms-section {
  display: flex;
  flex-direction: column;
  overflow: hidden;
  gap: 10px;
}

.waveform-wrapper {
  flex: 1;
  min-height: 0; /* Crucial for flexbox so canvas doesn't overflow */
  position: relative;
  background-color: #000; /* Pure black for canvas background */
  border-radius: 4px;
  border: 1px solid #111;
  overflow: hidden;
}

.signal-label {
  position: absolute;
  top: 10px;
  left: 10px;
  z-index: 10;
  font-size: 1.1rem;
  font-weight: bold;
  /* Neon glow effect inheriting from currentColor (set inline via style) */
  text-shadow: 0 0 8px currentColor, 0 0 15px currentColor;
  pointer-events: none; /* Let clicks pass through to canvas if needed */
}

/* --- Numerics --- */
.numerics-section {
  display: flex;
  flex-direction: column;
  gap: 10px;
  overflow: hidden;
}

.numeric-tile {
  flex: 1;
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: flex-end;
  padding: 10px 20px;
  background-color: #000; /* Pure black */
  border: 1px solid #111;
  border-radius: 4px;
}

.numeric-label {
  font-size: 1.2rem;
  font-weight: bold;
  align-self: flex-start;
  margin-bottom: -10px;
  /* Neon glow */
  text-shadow: 0 0 5px currentColor, 0 0 10px currentColor;
}

.numeric-value {
  font-size: 5rem; /* Massive font for standard vitals */
  font-weight: bold;
  line-height: 1.1;
  text-shadow: 0 0 15px currentColor, 0 0 30px currentColor;
}

.numeric-value-small {
  font-size: 3rem; /* Slightly smaller for NIBP multi-value */
  font-weight: bold;
  line-height: 1.2;
  margin-top: 10px;
  text-shadow: 0 0 12px currentColor, 0 0 25px currentColor;
}

.numeric-label-sub {
  font-size: 1.2rem;
  margin-top: 0px;
  text-shadow: 0 0 8px currentColor;
}
</style>
