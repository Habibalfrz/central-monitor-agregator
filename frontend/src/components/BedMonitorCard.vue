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
          <div class="signal-label" style="color: #00FF00;">ECG_I</div>
          <WaveformCanvas :bed-id="bedId" waveform-type="ECG_I" color="#00FF00" />
        </div>
        <div class="waveform-wrapper">
          <div class="signal-label" style="color: #00BFFF;">PLETH</div>
          <WaveformCanvas :bed-id="bedId" waveform-type="PLETH" color="#00BFFF" />
        </div>
      </div>

      <!-- Numerics Area (Right) -->
      <div class="numerics-section">
        <div class="numeric-tile" style="color: #00FF00;">
          <div class="numeric-label">HR</div>
          <div class="numeric-value">{{ formatValue('HR') }}</div>
        </div>
        
        <div class="numeric-tile" style="color: #00BFFF;">
          <div class="numeric-label">SpO2</div>
          <div class="numeric-value">{{ formatValue('SpO2') }}</div>
          <div class="numeric-label-sub">%</div>
        </div>

        <div class="numeric-tile" style="color: #FFA500;">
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
  background-color: #000000;
  border-radius: 6px;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  height: 450px; 
  color: white;
  font-family: 'Roboto Mono', 'Courier New', Courier, monospace;
  -webkit-font-smoothing: antialiased;
  -moz-osx-font-smoothing: grayscale;
}

.bed-header {
  background-color: #0A0A0A;
  padding: 8px 16px;
  display: flex;
  justify-content: space-between;
  align-items: center;
  border-bottom: 1px solid #222;
}

.bed-title {
  margin: 0;
  font-size: 1.2rem;
  font-weight: 700;
  color: #ddd;
}

.patient-id {
  font-size: 0.9rem;
  color: #888;
}

.monitor-grid {
  display: grid;
  grid-template-columns: 1fr 280px; 
  flex: 1;
  overflow: hidden;
  background-color: #000000;
}

/* --- Waveforms --- */
.waveforms-section {
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.waveform-wrapper {
  flex: 1;
  min-height: 0;
  position: relative;
  background-color: #000000;
  overflow: hidden;
}

.signal-label {
  position: absolute;
  top: 10px;
  left: 10px;
  z-index: 10;
  font-size: 1.1rem;
  font-weight: 700;
  pointer-events: none;
}

/* --- Numerics --- */
.numerics-section {
  display: flex;
  flex-direction: column;
  overflow: hidden;
  border-left: 1px solid #222; /* Single vertical divider */
}

.numeric-tile {
  flex: 1;
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: flex-end;
  padding: 10px 20px;
  background-color: #000000;
  border-bottom: 1px solid #111; /* Extremely subtle separator between numbers, or can be removed */
}

.numeric-tile:last-child {
  border-bottom: none;
}

.numeric-label {
  font-size: 1.2rem;
  font-weight: 700;
  align-self: flex-start;
  margin-bottom: -10px;
}

.numeric-value {
  font-size: 5rem;
  font-weight: 700;
  line-height: 1.1;
}

.numeric-value-small {
  font-size: 3rem;
  font-weight: 700;
  line-height: 1.2;
  margin-top: 10px;
}

.numeric-label-sub {
  font-size: 1.2rem;
  margin-top: 0px;
}
</style>
