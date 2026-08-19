import { defineStore } from 'pinia';
import { ref } from 'vue';
import type { MedicalEvent, NumericData } from '../types/canonical';

export const useVitalsStore = defineStore('vitals', () => {
  // State: We store only Numeric data mapped by BedID.
  // Waveform data is explicitly bypassed from Pinia to prevent reactivity overhead.
  const numerics = ref<Record<string, NumericData>>({});

  // Error tracking for parsing or corrupted payloads
  const lastError = ref<string | null>(null);

  // Action to process incoming raw JSON strings from the WebSocket
  const processIncomingData = (rawMessage: string) => {
    try {
      const event: MedicalEvent = JSON.parse(rawMessage);

      if (event.type === 'numeric' && event.numeric) {
        // Update reactivity by replacing or mutating the specific bed's numeric data.
        // For performance and ensuring Vue reacts properly to nested map updates,
        // we can assign it entirely.
        numerics.value[event.numeric.bed_id] = event.numeric;
        lastError.value = null;
      } else if (event.type === 'waveform' && event.waveform) {
        // STRICT RULE: Do NOT store waveform in Pinia state.
        // We bypass the state here. Later, the Canvas component will directly listen 
        // to a dedicated EventTarget or custom event bus for waveform rendering.
        
        // E.g., dispatching a DOM event for canvas to pick up 
        // window.dispatchEvent(new CustomEvent('waveform-data', { detail: event.waveform }));
      }
    } catch (e) {
      console.error('[vitalsStore] Failed to parse incoming data:', e);
      lastError.value = 'Failed to parse incoming JSON payload.';
    }
  };

  return {
    numerics,
    lastError,
    processIncomingData,
  };
});
