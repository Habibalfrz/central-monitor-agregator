<template>
  <canvas ref="canvasRef" class="waveform-canvas"></canvas>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue';
import type { WaveformData } from '../types/canonical';

const props = defineProps<{
  bedId: string;
  waveformType: string;
  color?: string;
}>();

const color = props.color || '#00ff00';

const canvasRef = ref<HTMLCanvasElement | null>(null);

// Vanilla Canvas & Animation variables
let ctx: CanvasRenderingContext2D | null = null;
let animationFrameId: number;
let resizeObserver: ResizeObserver | null = null;

// Data Buffer
const buffer: number[] = [];
const MAX_BUFFER_SIZE = 2000;

// Sweep/Erase Bar Variables
let currentX = 0;
let lastY = 0;
const sweepSpeed = 2; // TWEAK THIS: Determines how many pixels the cursor moves horizontally per data point
const eraseWidth = 20; // Width of the black box erasing old data ahead of the current cursor
let initialized = false;

// Synchronize internal canvas resolution with CSS visual size
const updateCanvasResolution = () => {
  if (canvasRef.value) {
    const canvas = canvasRef.value;
    const parent = canvas.parentElement;
    
    if (parent) {
      // Use client dimensions to avoid blurring
      canvas.width = parent.clientWidth;
      canvas.height = parent.clientHeight;
      
      if (ctx) {
        ctx.fillStyle = '#000000';
        ctx.fillRect(0, 0, canvas.width, canvas.height);
      }
      
      currentX = 0;
      initialized = false;
    }
  }
};

const draw = () => {
  if (!canvasRef.value || !ctx) {
    animationFrameId = requestAnimationFrame(draw);
    return;
  }

  const width = canvasRef.value.width;
  const height = canvasRef.value.height;

  // Wait until canvas actually has a width before drawing
  if (width === 0 || height === 0) {
    animationFrameId = requestAnimationFrame(draw);
    return;
  }

  const pointsToProcess = Math.min(buffer.length, 10); 

  if (pointsToProcess > 0) {
    ctx.beginPath();
    ctx.strokeStyle = color;
    ctx.lineWidth = 2;
    ctx.lineJoin = 'round';

    if (!initialized) {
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

      if (currentX >= width) {
        currentX = 0;
        ctx.moveTo(currentX, y);
      } else {
        ctx.lineTo(currentX, y);
      }
      lastY = y;
    }

    ctx.stroke();

    ctx.fillStyle = '#000000';
    if (currentX + eraseWidth > width) {
      ctx.fillRect(currentX, 0, width - currentX, height);
      ctx.fillRect(0, 0, eraseWidth - (width - currentX), height);
    } else {
      ctx.fillRect(currentX, 0, eraseWidth, height);
    }
  }

  animationFrameId = requestAnimationFrame(draw);
};

// Extremely rudimentary auto-scaling / centering for the PoC.
const mapValueToY = (val: number, canvasHeight: number) => {
  const scale = 2.0; 
  const y = (canvasHeight / 2) - (val * scale);
  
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
      buffer.splice(0, data.values.length);
      buffer.push(...data.values);
    }
  }
};

onMounted(() => {
  if (canvasRef.value) {
    ctx = canvasRef.value.getContext('2d');
    
    // Setup ResizeObserver to keep canvas resolution crisp on flexbox resize
    const parent = canvasRef.value.parentElement;
    if (parent) {
      resizeObserver = new ResizeObserver(() => {
        updateCanvasResolution();
      });
      resizeObserver.observe(parent);
    }
    
    updateCanvasResolution();
  }

  animationFrameId = requestAnimationFrame(draw);
  window.addEventListener('waveform-data', handleWaveformData);
});

onUnmounted(() => {
  if (resizeObserver) {
    resizeObserver.disconnect();
  }
  window.removeEventListener('waveform-data', handleWaveformData);
  if (animationFrameId) {
    cancelAnimationFrame(animationFrameId);
  }
});
</script>

<style scoped>
.waveform-canvas {
  display: block;
  width: 100%;
  height: 100%;
  /* No borders or margins, pure fill */
}
</style>
