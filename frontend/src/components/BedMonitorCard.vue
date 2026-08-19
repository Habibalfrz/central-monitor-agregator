<template>
  <div class="bed-card">
    <div class="bed-header">
      <h2 class="bed-title">{{ bedId }}</h2>
      <span v-if="patientId" class="patient-id">PID: {{ patientId }}</span>
    </div>
    
    <div class="monitor-grid">
      <!-- Waveforms Area (Left/Center) -->
      <div class="waveforms-section">
        <!-- We can dynamically list waveforms here later, but for PoC we hardcode two essential ones -->
        <div class="waveform-wrapper">
          <WaveformCanvas :bed-id="bedId" waveform-type="ECG_I" color="#00ff00" />
        </div>
        <div class="waveform-wrapper">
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
  background-color: #111;
  border: 1px solid #444;
  border-radius: 8px;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  height: 400px; /* Fixed height for PoC */
  color: white;
  font-family: 'Courier New', Courier, monospace; /* Medical monitor feel */
}

.bed-header {
  background-color: #222;
  padding: 8px 16px;
  display: flex;
  justify-content: space-between;
  align-items: center;
  border-bottom: 1px solid #444;
}

.bed-title {
  margin: 0;
  font-size: 1.2rem;
  font-weight: bold;
  color: #fff;
}

.patient-id {
  font-size: 0.9rem;
  color: #aaa;
}

.monitor-grid {
  display: flex;
  flex: 1;
  overflow: hidden;
}

.waveforms-section {
  flex: 3;
  display: flex;
  flex-direction: column;
  padding: 8px;
  gap: 8px;
  border-right: 1px solid #333;
}

.waveform-wrapper {
  flex: 1;
  position: relative;
}

.numerics-section {
  flex: 1;
  display: flex;
  flex-direction: column;
  padding: 8px;
  gap: 8px;
  background-color: #0a0a0a;
}

.numeric-tile {
  flex: 1;
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: flex-end;
  padding: 8px 16px;
  border: 1px solid #222;
  border-radius: 4px;
  background-color: #1a1a1a;
}

.numeric-label {
  font-size: 1rem;
  font-weight: bold;
  margin-bottom: 4px;
  align-self: flex-start;
}

.numeric-value {
  font-size: 3.5rem;
  font-weight: bold;
  line-height: 1;
}

.numeric-value-small {
  font-size: 2rem;
  font-weight: bold;
  line-height: 1;
}

.numeric-label-sub {
  font-size: 0.8rem;
  margin-top: 4px;
}
</style>
