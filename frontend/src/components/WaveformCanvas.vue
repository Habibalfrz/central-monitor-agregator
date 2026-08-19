<template>
  <div class="waveform-container" ref="containerRef">
    <canvas ref="canvasRef" class="waveform-canvas"></canvas>
    <!-- Label indicating the signal type -->
    <div class="signal-label" :style="{ color: color }">
      {{ waveformType }}
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted, watchEffect } from 'vue';
import type { WaveformData } from '../types/canonical';

const props = defineProps<{
  bedId: string;
  waveformType: string;
  color?: string;
}>();

const color = props.color || '#00ff00';

const containerRef = ref<HTMLElement | null>(null);
const canvasRef = ref<HTMLCanvasElement | null>(null);

// Vanilla Canvas & Animation variables
let ctx: CanvasRenderingContext2D | null = null;
let animationFrameId: number;

// Data Buffer
// We use a simple array as a queue for incoming data points.
// For high frequency, a RingBuffer / Float32Array is best, but a standard JS array
// shifted from the front is sufficient for PoC as long as we keep it bounded.
const buffer: number[] = [];
const MAX_BUFFER_SIZE = 2000; // prevent memory leak if drawing falls behind

// Sweep/Erase Bar Variables
let currentX = 0;
let lastY = 0;
const sweepSpeed = 2; // TWEAK THIS: Determines how many pixels the cursor moves horizontally per data point
const eraseWidth = 20; // Width of the black box erasing old data ahead of the current cursor
let initialized = false;

// Handle window resizing dynamically
const resizeCanvas = () => {
  if (containerRef.value && canvasRef.value) {
    const rect = containerRef.value.getBoundingClientRect();
    canvasRef.value.width = rect.width;
    canvasRef.value.height = rect.height;
    
    // Reset canvas background
    if (ctx) {
      ctx.fillStyle = '#000000';
      ctx.fillRect(0, 0, rect.width, rect.height);
    }
    
    // Reset cursor on resize
    currentX = 0;
    initialized = false;
  }
};

const draw = () => {
  if (!canvasRef.value || !ctx) {
    animationFrameId = requestAnimationFrame(draw);
    return;
  }

  const width = canvasRef.value.width;
  const height = canvasRef.value.height;

  // Process up to a certain number of points per frame to catch up if buffer is large,
  // but usually we process exactly what came in.
  const pointsToProcess = Math.min(buffer.length, 10); 

  if (pointsToProcess > 0) {
    ctx.beginPath();
    ctx.strokeStyle = color;
    ctx.lineWidth = 2;
    ctx.lineJoin = 'round';

    // Start from last known position
    if (!initialized) {
      // First point mapping: assume values range roughly between 0-100 or relative offsets.
      // For PoC, we will center it and scale blindly, or just let raw values map directly if they are small.
      // A more robust mapper would track Min/Max and auto-scale.
      // Here we assume values are centered around 0, and we shift to middle.
      lastY = mapValueToY(buffer[0] || 0, height);
      ctx.moveTo(currentX, lastY);
      initialized = true;
    } else {
      ctx.moveTo(currentX, lastY);
    }

    for (let i = 0; i < pointsToProcess; i++) {
      const val = buffer.shift() as number;
      const y = mapValueToY(val, height);
      
      currentX += sweepSpeed;

      // If we hit the right edge, wrap around to the left
      if (currentX >= width) {
        currentX = 0;
        ctx.moveTo(currentX, y); // Jump to left without drawing a line across
      } else {
        ctx.lineTo(currentX, y);
      }
      lastY = y;
    }

    ctx.stroke();

    // Erase Bar: Draw a black rectangle ahead of the current X
    // to "erase" the old wave and create the classic monitor sweep effect.
    ctx.fillStyle = '#000000';
    if (currentX + eraseWidth > width) {
      // Handle wrap-around erasing (erasing both at the end and the beginning)
      ctx.fillRect(currentX, 0, width - currentX, height);
      ctx.fillRect(0, 0, eraseWidth - (width - currentX), height);
    } else {
      ctx.fillRect(currentX, 0, eraseWidth, height);
    }
  }

  // Continue the loop
  animationFrameId = requestAnimationFrame(draw);
};

// Extremely rudimentary auto-scaling / centering for the PoC.
// Modify this if the HL7 payload provides very large or very small numbers.
const mapValueToY = (val: number, canvasHeight: number) => {
  // Assume generic range. If values are around 0 (-50 to +50):
  // center = canvasHeight/2. Subtract val so positive goes UP.
  // TWEAK THIS SCALE based on actual HL7 data magnitudes.
  const scale = 2.0; 
  const y = (canvasHeight / 2) - (val * scale);
  
  // Clamp to canvas bounds
  if (y < 0) return 0;
  if (y > canvasHeight) return canvasHeight;
  return y;
};

// Global Event Listener for Waveform Data
const handleWaveformData = (e: Event) => {
  const customEvent = e as CustomEvent<WaveformData>;
  const data = customEvent.detail;

  if (data.bed_id === props.bedId && data.signal_type === props.waveformType) {
    if (buffer.length < MAX_BUFFER_SIZE) {
      buffer.push(...data.values);
    } else {
      // If buffer overflows, we are getting data faster than we draw.
      // Drop old data to prevent memory leak.
      buffer.splice(0, data.values.length);
      buffer.push(...data.values);
    }
  }
};

onMounted(() => {
  // Setup Canvas
  if (canvasRef.value) {
    ctx = canvasRef.value.getContext('2d');
    resizeCanvas();
    window.addEventListener('resize', resizeCanvas);
  }

  // Start Animation Loop
  animationFrameId = requestAnimationFrame(draw);

  // Start Listening to Global Custom Event
  window.addEventListener('waveform-data', handleWaveformData);
});

onUnmounted(() => {
  window.removeEventListener('resize', resizeCanvas);
  window.removeEventListener('waveform-data', handleWaveformData);
  if (animationFrameId) {
    cancelAnimationFrame(animationFrameId);
  }
});
</script>

<style scoped>
.waveform-container {
  position: relative;
  width: 100%;
  height: 100%;
  background-color: #000;
  overflow: hidden;
  border-radius: 4px;
  border: 1px solid #333;
}

.waveform-canvas {
  display: block;
  width: 100%;
  height: 100%;
}

.signal-label {
  position: absolute;
  top: 8px;
  left: 8px;
  font-family: monospace;
  font-weight: bold;
  font-size: 0.9rem;
  background-color: rgba(0, 0, 0, 0.5);
  padding: 2px 4px;
  border-radius: 2px;
}
</style>
