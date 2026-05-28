<template>
  <div class="canvas-wrapper">
    <div class="canvas-container" :style="containerStyle">
      <canvas 
        ref="canvasRef" 
        :width="project?.width || 800" 
        :height="project?.height || 100"
        @click="handleCanvasClick"
      ></canvas>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted } from 'vue'
import { useProjectStore } from '../stores'
import { drawPattern } from '../utils/patterns'

const projectStore = useProjectStore()
const canvasRef = ref(null)

const project = computed(() => projectStore.project)

const containerStyle = computed(() => ({
  width: `${project.value?.width || 800}px`,
  height: `${project.value?.height || 100}px`
}))

const renderCanvas = () => {
  const canvas = canvasRef.value
  if (!canvas || !project.value) return
  
  const ctx = canvas.getContext('2d')
  const { width, height, backgroundColor, layers } = project.value
  
  ctx.clearRect(0, 0, width, height)
  
  ctx.fillStyle = backgroundColor
  ctx.fillRect(0, 0, width, height)
  
  const visibleLayers = layers.filter(l => l.visible).reverse()
  
  visibleLayers.forEach(layer => {
    renderLayer(ctx, layer, width, height)
  })
  
  addTapeEffect(ctx, width, height)
}

const renderLayer = (ctx, layer, canvasWidth, canvasHeight) => {
  if (!layer.pattern) return
  
  ctx.save()
  ctx.globalAlpha = layer.opacity
  ctx.globalCompositeOperation = layer.blendMode === 'normal' ? 'source-over' : layer.blendMode
  
  const patternSize = 30 * layer.scale
  const spacing = canvasWidth / layer.repeatX
  
  for (let i = 0; i < layer.repeatX; i++) {
    const x = spacing * i + spacing / 2 + layer.offsetX
    const y = canvasHeight / 2 + layer.offsetY
    
    ctx.save()
    ctx.translate(x, y)
    ctx.rotate(layer.rotation * Math.PI / 180)
    
    drawPattern(ctx, layer.pattern, 0, 0, patternSize, layer.color)
    
    ctx.restore()
  }
  
  ctx.restore()
}

const addTapeEffect = (ctx, width, height) => {
  const gradient = ctx.createLinearGradient(0, 0, 0, height)
  gradient.addColorStop(0, 'rgba(255, 255, 255, 0.15)')
  gradient.addColorStop(0.5, 'rgba(255, 255, 255, 0)')
  gradient.addColorStop(1, 'rgba(0, 0, 0, 0.05)')
  
  ctx.fillStyle = gradient
  ctx.fillRect(0, 0, width, height)
  
  ctx.strokeStyle = 'rgba(0, 0, 0, 0.1)'
  ctx.lineWidth = 1
  ctx.strokeRect(0.5, 0.5, width - 1, height - 1)
  
  const dashLength = 8
  ctx.setLineDash([dashLength, dashLength])
  ctx.strokeStyle = 'rgba(0, 0, 0, 0.2)'
  ctx.lineWidth = 1
  
  ctx.beginPath()
  ctx.moveTo(0, 0)
  ctx.lineTo(width, 0)
  ctx.stroke()
  
  ctx.beginPath()
  ctx.moveTo(0, height)
  ctx.lineTo(width, height)
  ctx.stroke()
  
  ctx.setLineDash([])
}

const handleCanvasClick = (e) => {
  const rect = canvasRef.value.getBoundingClientRect()
  const x = e.clientX - rect.left
  const y = e.clientY - rect.top
  
  console.log('Canvas clicked at:', x, y)
}

const getCanvas = () => canvasRef.value

watch(
  () => projectStore.project,
  () => {
    renderCanvas()
  },
  { deep: true }
)

onMounted(() => {
  renderCanvas()
})

defineExpose({
  getCanvas,
  renderCanvas
})
</script>
