<template>
  <div class="sidebar-section toolbar-section">
    <h3>工具</h3>
    
    <div class="toolbar-actions">
      <button 
        class="btn btn-secondary btn-small" 
        :disabled="!canUndo"
        @click="undo"
        title="撤销 (Ctrl+Z)"
      >
        ↩️ 撤销
      </button>
      <button 
        class="btn btn-secondary btn-small" 
        :disabled="!canRedo"
        @click="redo"
        title="重做 (Ctrl+Y)"
      >
        ↪️ 重做
      </button>
    </div>
    
    <div class="toolbar-actions">
      <button 
        class="btn btn-secondary btn-small" 
        @click="resetProject"
        title="重置项目"
      >
        🔄 重置
      </button>
      <button 
        class="btn btn-secondary btn-small" 
        @click="clearLayers"
        title="清空图层"
      >
        🗑️ 清空
      </button>
    </div>
    
    <div class="toolbar-info">
      <div class="info-item">
        <span class="info-label">图层:</span>
        <span class="info-value">{{ layerCount }}</span>
      </div>
      <div class="info-item">
        <span class="info-label">尺寸:</span>
        <span class="info-value">{{ projectWidth }}×{{ projectHeight }}</span>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { useProjectStore } from '../stores'

const projectStore = useProjectStore()

const canUndo = computed(() => projectStore.canUndo)
const canRedo = computed(() => projectStore.canRedo)
const layerCount = computed(() => projectStore.layerCount)

const projectWidth = computed(() => projectStore.project?.width || 800)
const projectHeight = computed(() => projectStore.project?.height || 100)

const undo = () => {
  projectStore.undo()
}

const redo = () => {
  projectStore.redo()
}

const resetProject = () => {
  if (confirm('确定要重置项目吗？所有更改将丢失。')) {
    projectStore.newProject()
  }
}

const clearLayers = () => {
  if (projectStore.project?.layers.length === 0) return
  
  if (confirm('确定要清空所有图层吗？')) {
    projectStore.project.layers = []
    projectStore.selectedLayerId = null
    projectStore.saveHistory()
    projectStore.saveProject()
  }
}
</script>

<style scoped>
.toolbar-section {
  flex: 0 0 auto;
}

.toolbar-actions {
  display: flex;
  gap: 8px;
  margin-bottom: 12px;
}

.toolbar-actions:last-child {
  margin-bottom: 0;
}

.toolbar-info {
  margin-top: 16px;
  padding-top: 16px;
  border-top: 1px solid var(--border-color);
}

.info-item {
  display: flex;
  justify-content: space-between;
  margin-bottom: 8px;
  font-size: 13px;
}

.info-label {
  color: var(--text-secondary);
}

.info-value {
  font-weight: 500;
}
</style>
