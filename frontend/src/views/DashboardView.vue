<template>
  <div class="dashboard">
    <header class="dashboard-header">
      <h1>ICU Central Station</h1>
      <div class="status-indicator" :class="{ connected: isConnected }">
        {{ isConnected ? 'Live' : 'Connecting...' }}
      </div>
    </header>

    <main class="dashboard-grid">
      <!-- For PoC, we are hardcoding the Bed ID matching our TCP fallback logic -->
      <!-- In production, we'd loop over Object.keys(vitalsStore.numerics) -->
      <BedMonitorCard bed-id="127.0.0.1:55214" />
    </main>

    <footer v-if="vitalsStore.lastError" class="error-banner">
      {{ vitalsStore.lastError }}
    </footer>
  </div>
</template>

<script setup lang="ts">
import { onMounted } from 'vue';
import { useWebsocket } from '../composables/useWebsocket';
import { useVitalsStore } from '../stores/vitalsStore';
import BedMonitorCard from '../components/BedMonitorCard.vue';

const vitalsStore = useVitalsStore();

// Create WebSocket connection
const { connect, isConnected, onMessageReceived } = useWebsocket('ws://localhost:3000/ws');

onMounted(() => {
  // Bind the incoming websocket data to the Pinia store action
  onMessageReceived(vitalsStore.processIncomingData);
  
  // Start connection
  connect();
});
</script>

<style scoped>
.dashboard {
  display: flex;
  flex-direction: column;
  height: 100vh;
  background-color: #000;
  color: #fff;
}

.dashboard-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px 24px;
  background-color: #111;
  border-bottom: 2px solid #333;
}

.dashboard-header h1 {
  margin: 0;
  font-size: 1.5rem;
  color: #ccc;
  letter-spacing: 1px;
}

.status-indicator {
  padding: 4px 12px;
  border-radius: 12px;
  font-size: 0.8rem;
  font-weight: bold;
  background-color: #444;
  color: #aaa;
}

.status-indicator.connected {
  background-color: #004400;
  color: #00ff00;
  box-shadow: 0 0 8px #00ff00;
}

.dashboard-grid {
  flex: 1;
  padding: 16px;
  overflow-y: auto;
  
  /* Ready for multiple beds */
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(600px, 1fr));
  gap: 16px;
}

.error-banner {
  background-color: #880000;
  color: white;
  padding: 8px 16px;
  text-align: center;
  font-size: 0.9rem;
}
</style>
