<template>
  <div class="preset-panel">
    <h4 class="panel-title">快速预设</h4>
    <p class="panel-desc">选择预设快速创建纸胶带样式</p>
    
    <div class="preset-list">
      <div 
        v-for="preset in presets" 
        :key="preset.id"
        class="preset-item"
        :class="{ active: selectedPresetId === preset.id }"
        @click="applyPreset(preset)"
      >
        <div class="preset-preview" :style="{ background: preset.preview }"></div>
        <div class="preset-name">{{ preset.name }}</div>
      </div>
    </div>
    
    <div class="preset-actions">
      <button class="btn btn-secondary btn-small" @click="randomPreset">
        🎲 随机生成
      </button>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { useMaterialStore, useProjectStore } from '../stores'
import { SAMPLE_PATTERNS } from '../data/sampleMaterials'

const materialStore = useMaterialStore()
const projectStore = useProjectStore()

const presets = computed(() => materialStore.presets)
const selectedPresetId = computed(() => materialStore.selectedPresetId)

const applyPreset = (preset) => {
  materialStore.selectPreset(preset.id)
  
  projectStore.project.layers = []
  
  const layerData = {
    name: preset.name,
    pattern: preset.config.pattern,
    color: preset.config.color,
    backgroundColor: preset.config.backgroundColor,
    repeatX: preset.config.repeatX,
    repeatY: preset.config.repeatY,
    scale: preset.config.scale || 1
  }
  
  projectStore.updateProject({
    backgroundColor: preset.config.backgroundColor
  })
  
  projectStore.addLayer(layerData)
}

const randomPreset = () => {
  const randomPattern = SAMPLE_PATTERNS[Math.floor(Math.random() * SAMPLE_PATTERNS.length)]
  const randomColor = getRandomColor()
  const randomBgColor = getRandomLightColor()
  
  projectStore.project.layers = []
  
  projectStore.updateProject({
    backgroundColor: randomBgColor
  })
  
  projectStore.addLayer({
    name: `随机-${randomPattern.name}`,
    pattern: randomPattern.id,
    color: randomColor,
    backgroundColor: randomBgColor,
    repeatX: Math.floor(Math.random() * 10) + 3,
    repeatY: 1,
    scale: 0.5 + Math.random() * 0.8
  })
}

const getRandomColor = () => {
  const colors = ['#e91e63', '#9c27b0', '#2196f3', '#4caf50', '#ff9800', '#f44336', '#00bcd4', '#ff5722']
  return colors[Math.floor(Math.random() * colors.length)]
}

const getRandomLightColor = () => {
  const colors = ['#fce4ec', '#f3e5f5', '#e3f2fd', '#e8f5e9', '#fff3e0', '#ffebee', '#e0f7fa', '#fbe9e7']
  return colors[Math.floor(Math.random() * colors.length)]
}
</script>

<style scoped>
.preset-panel {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.panel-title {
  font-size: 16px;
  font-weight: 600;
  margin: 0;
}

.panel-desc {
  font-size: 13px;
  color: var(--text-secondary);
  margin: 0;
}

.preset-actions {
  padding-top: 16px;
  border-top: 1px solid var(--border-color);
}
</style>
