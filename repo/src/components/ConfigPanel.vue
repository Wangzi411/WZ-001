<template>
  <div class="config-panel">
    <div v-if="!selectedLayer" class="empty-state">
      <div class="empty-state-icon">⚙️</div>
      <div class="empty-state-text">请先选择一个图层</div>
    </div>
    
    <template v-else>
      <div class="config-section">
        <h4>图层设置</h4>
        
        <div class="form-group">
          <label>图层名称</label>
          <input 
            type="text" 
            class="form-input"
            v-model="layerConfig.name"
            @change="updateLayer"
          />
        </div>
        
        <div class="form-group">
          <label>不透明度</label>
          <div class="range-wrapper">
            <input 
              type="range" 
              class="form-range"
              min="0"
              max="1"
              step="0.1"
              v-model.number="layerConfig.opacity"
              @change="updateLayer"
            />
            <span class="range-value">{{ Math.round(layerConfig.opacity * 100) }}%</span>
          </div>
        </div>
      </div>
      
      <div class="config-section">
        <h4>图案设置</h4>
        
        <div class="form-group">
          <label>图案颜色</label>
          <div class="color-picker-wrapper">
            <input 
              type="color" 
              class="color-picker"
              v-model="layerConfig.color"
              @change="updateLayer"
            />
            <span class="color-value">{{ layerConfig.color }}</span>
          </div>
        </div>
        
        <div class="form-group">
          <label>重复次数 (X)</label>
          <div class="range-wrapper">
            <input 
              type="range" 
              class="form-range"
              min="1"
              max="20"
              v-model.number="layerConfig.repeatX"
              @change="updateLayer"
            />
            <span class="range-value">{{ layerConfig.repeatX }}</span>
          </div>
        </div>
        
        <div class="form-group">
          <label>图案大小</label>
          <div class="range-wrapper">
            <input 
              type="range" 
              class="form-range"
              min="0.3"
              max="2"
              step="0.1"
              v-model.number="layerConfig.scale"
              @change="updateLayer"
            />
            <span class="range-value">{{ layerConfig.scale.toFixed(1) }}x</span>
          </div>
        </div>
        
        <div class="form-group">
          <label>X 偏移</label>
          <div class="range-wrapper">
            <input 
              type="range" 
              class="form-range"
              min="-50"
              max="50"
              v-model.number="layerConfig.offsetX"
              @change="updateLayer"
            />
            <span class="range-value">{{ layerConfig.offsetX }}px</span>
          </div>
        </div>
        
        <div class="form-group">
          <label>Y 偏移</label>
          <div class="range-wrapper">
            <input 
              type="range" 
              class="form-range"
              min="-50"
              max="50"
              v-model.number="layerConfig.offsetY"
              @change="updateLayer"
            />
            <span class="range-value">{{ layerConfig.offsetY }}px</span>
          </div>
        </div>
        
        <div class="form-group">
          <label>旋转角度</label>
          <div class="range-wrapper">
            <input 
              type="range" 
              class="form-range"
              min="-180"
              max="180"
              v-model.number="layerConfig.rotation"
              @change="updateLayer"
            />
            <span class="range-value">{{ layerConfig.rotation }}°</span>
          </div>
        </div>
      </div>
      
      <div class="config-section">
        <h4>项目设置</h4>
        
        <div class="form-group">
          <label>项目名称</label>
          <input 
            type="text" 
            class="form-input"
            v-model="projectConfig.name"
            @change="updateProject"
          />
        </div>
        
        <div class="form-group">
          <label>胶带宽度</label>
          <select 
            class="form-select"
            v-model.number="projectConfig.tapeWidth"
            @change="updateProjectSize"
          >
            <option v-for="width in tapeWidths" :key="width" :value="width">
              {{ width }}mm
            </option>
          </select>
        </div>
        
        <div class="form-group">
          <label>背景颜色</label>
          <div class="color-picker-wrapper">
            <input 
              type="color" 
              class="color-picker"
              v-model="projectConfig.backgroundColor"
              @change="updateProject"
            />
            <span class="color-value">{{ projectConfig.backgroundColor }}</span>
          </div>
        </div>
        
        <div class="form-group">
          <label>画布长度</label>
          <div class="range-wrapper">
            <input 
              type="range" 
              class="form-range"
              min="200"
              max="2000"
              step="100"
              v-model.number="projectConfig.width"
              @change="updateProject"
            />
            <span class="range-value">{{ projectConfig.width }}px</span>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import { useProjectStore } from '../stores'
import { TAPE_WIDTHS } from '../models'

const projectStore = useProjectStore()

const tapeWidths = TAPE_WIDTHS

const selectedLayer = computed(() => projectStore.selectedLayer)
const project = computed(() => projectStore.project)

const layerConfig = ref({
  name: '',
  opacity: 1,
  color: '#e91e63',
  repeatX: 8,
  scale: 1,
  offsetX: 0,
  offsetY: 0,
  rotation: 0
})

const projectConfig = ref({
  name: '',
  tapeWidth: 25,
  backgroundColor: '#ffffff',
  width: 800
})

watch(selectedLayer, (layer) => {
  if (layer) {
    layerConfig.value = {
      name: layer.name,
      opacity: layer.opacity,
      color: layer.color,
      repeatX: layer.repeatX,
      scale: layer.scale,
      offsetX: layer.offsetX,
      offsetY: layer.offsetY,
      rotation: layer.rotation
    }
  }
}, { immediate: true })

watch(project, (p) => {
  if (p) {
    projectConfig.value = {
      name: p.name,
      tapeWidth: p.tapeWidth,
      backgroundColor: p.backgroundColor,
      width: p.width
    }
  }
}, { immediate: true })

const updateLayer = () => {
  if (selectedLayer.value) {
    projectStore.updateLayer(selectedLayer.value.id, { ...layerConfig.value })
  }
}

const updateProject = () => {
  projectStore.updateProject({ ...projectConfig.value })
}

const updateProjectSize = () => {
  const height = projectConfig.value.tapeWidth * 4
  projectStore.updateProject({
    tapeWidth: projectConfig.value.tapeWidth,
    height
  })
}
</script>

<style scoped>
.config-panel {
  display: flex;
  flex-direction: column;
  gap: 24px;
}

.config-section h4 {
  font-size: 14px;
  font-weight: 600;
  margin: 0 0 16px 0;
  padding-bottom: 8px;
  border-bottom: 1px solid var(--border-color);
}

.range-wrapper {
  display: flex;
  align-items: center;
  gap: 12px;
}

.range-wrapper .form-range {
  flex: 1;
}

.range-value {
  min-width: 50px;
  text-align: right;
  font-size: 12px;
  color: var(--text-secondary);
  font-family: monospace;
}
</style>
