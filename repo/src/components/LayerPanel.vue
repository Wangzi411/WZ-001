<template>
  <div class="sidebar-section">
    <div class="section-header">
      <h3>图层</h3>
      <button class="btn btn-primary btn-small" @click="addLayer">+ 添加</button>
    </div>
    
    <div v-if="layers.length === 0" class="empty-state">
      <div class="empty-state-icon">📋</div>
      <div class="empty-state-text">暂无图层<br>点击上方按钮添加</div>
    </div>
    
    <div v-else class="layer-list">
      <div 
        v-for="(layer, index) in [...layers].reverse()" 
        :key="layer.id"
        class="layer-item"
        :class="{ active: selectedLayerId === layer.id }"
        @click="selectLayer(layer.id)"
      >
        <div class="layer-preview" :style="getPreviewStyle(layer)"></div>
        <div class="layer-info">
          <div class="layer-name">{{ layer.name }}</div>
          <div class="layer-type">{{ getLayerTypeName(layer.type) }}</div>
        </div>
        <div class="layer-actions">
          <button 
            class="layer-btn" 
            :class="{ active: !layer.visible }"
            @click.stop="toggleVisibility(layer.id)"
            :title="layer.visible ? '隐藏' : '显示'"
          >
            {{ layer.visible ? '👁️' : '👁️‍🗨️' }}
          </button>
          <button 
            class="layer-btn"
            @click.stop="duplicateLayer(layer.id)"
            title="复制"
          >
            📋
          </button>
          <button 
            class="layer-btn"
            @click.stop="removeLayer(layer.id)"
            title="删除"
          >
            🗑️
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { useProjectStore } from '../stores'

const projectStore = useProjectStore()

const layers = computed(() => projectStore.project?.layers || [])
const selectedLayerId = computed(() => projectStore.selectedLayerId)

const addLayer = () => {
  projectStore.addLayer()
}

const selectLayer = (id) => {
  projectStore.selectLayer(id)
}

const removeLayer = (id) => {
  projectStore.removeLayer(id)
}

const duplicateLayer = (id) => {
  projectStore.duplicateLayer(id)
}

const toggleVisibility = (id) => {
  projectStore.toggleLayerVisibility(id)
}

const getLayerTypeName = (type) => {
  const types = {
    pattern: '图案',
    solid: '纯色',
    gradient: '渐变'
  }
  return types[type] || type
}

const getPreviewStyle = (layer) => {
  if (!layer.pattern) {
    return {
      backgroundColor: layer.color || '#e91e63'
    }
  }
  
  return {
    background: layer.backgroundColor || '#ffffff',
    display: 'flex',
    alignItems: 'center',
    justifyContent: 'center',
    fontSize: '20px'
  }
}
</script>

<style scoped>
.section-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 12px;
}

.section-header h3 {
  margin: 0;
}

.layer-list {
  max-height: 300px;
  overflow-y: auto;
}
</style>
