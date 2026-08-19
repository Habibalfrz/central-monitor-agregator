import { ref, onUnmounted } from 'vue';

export function useWebsocket(url: string) {
  const isConnected = ref(false);
  const error = ref<string | null>(null);
  let ws: WebSocket | null = null;
  let reconnectTimer: number | null = null;
  let isIntentionallyClosed = false;

  const callbacks: Array<(data: string) => void> = [];

  const connect = () => {
    if (ws && ws.readyState === WebSocket.OPEN) return;

    ws = new WebSocket(url);

    ws.onopen = () => {
      isConnected.value = true;
      error.value = null;
      console.log(`[WebSocket] Connected to ${url}`);
      
      // Clear any pending reconnect timers upon successful connection
      if (reconnectTimer) {
        clearTimeout(reconnectTimer);
        reconnectTimer = null;
      }
    };

    ws.onmessage = (event) => {
      callbacks.forEach(cb => cb(event.data));
    };

    ws.onclose = () => {
      isConnected.value = false;
      console.log(`[WebSocket] Disconnected from ${url}`);
      if (!isIntentionallyClosed) {
        scheduleReconnect();
      }
    };

    ws.onerror = (err) => {
      error.value = 'WebSocket connection error occurred.';
      console.error('[WebSocket] Error:', err);
      // Let onclose handle the reconnection logic
    };
  };

  const scheduleReconnect = () => {
    if (reconnectTimer) return;
    
    console.log('[WebSocket] Attempting to reconnect in 3 seconds...');
    reconnectTimer = window.setTimeout(() => {
      reconnectTimer = null;
      connect();
    }, 3000);
  };

  const disconnect = () => {
    isIntentionallyClosed = true;
    if (reconnectTimer) {
      clearTimeout(reconnectTimer);
      reconnectTimer = null;
    }
    if (ws) {
      ws.close();
      ws = null;
    }
  };

  const onMessageReceived = (callback: (data: string) => void) => {
    callbacks.push(callback);
  };

  // Automatically disconnect when the component using this composable is unmounted
  onUnmounted(() => {
    disconnect();
  });

  return {
    connect,
    disconnect,
    isConnected,
    error,
    onMessageReceived
  };
}
