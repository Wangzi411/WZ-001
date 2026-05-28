<template>
  <div class="app-container">
    <header class="app-header">
      <h1>手账纸胶带生成器</h1>
      <div class="header-actions">
        <button class="btn btn-secondary btn-small" @click="handleNewProject">
          <span>新建</span>
        </button>
        <button class="btn btn-secondary btn-small" @click="handleImport">
          <span>导入</span>
        </button>
        <button class="btn btn-secondary btn-small" @click="handleSave">
          <span>保存</span>
        </button>
        <button class="btn btn-primary btn-small" @click="handleExport">
          <span>导出图片</span>
        </button>
      </div>
    </header>

    <main class="main-content">
      <aside class="sidebar">
        <LayerPanel />
        <Toolbar />
      </aside>

      <div class="canvas-area">
        <Canvas ref="canvasRef" />
      </div>

      <aside class="right-panel">
        <div class="panel-tabs">
          <button 
            class="panel-tab" 
            :class="{ active: activeTab === 'materials' }"
            @click="activeTab = 'materials'"
          >
            素材库
          </button>
          <button 
            class="panel-tab" 
            :class="{ active: activeTab === 'presets' }"
            @click="activeTab = 'presets'"
          >
            预设
          </button>
          <button 
            class="panel-tab" 
            :class="{ active: activeTab === 'config' }"
            @click="activeTab = 'config'"
          >
            配置
          </button>
        </div>
        
        <div class="panel-content">
          <MaterialLibrary v-if="activeTab === 'materials'" />
          <PresetPanel v-else-if="activeTab === 'presets'" />
          <ConfigPanel v-else-if="activeTab === 'config'" />
        </div>
      </aside>
    </main>

    <div v-if="toast.show" class="toast">{{ toast.message }}</div>

    <input 
      ref="fileInput" 
      type="file" 
      accept=".json"
      style="display: none"
      @change="handleFileSelect"
    />
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { useProjectStore } from './stores'
import Canvas from './components/Canvas.vue'
import LayerPanel from './components/LayerPanel.vue'
import Toolbar from './components/Toolbar.vue'
import MaterialLibrary from './components/MaterialLibrary.vue'
import PresetPanel from './components/PresetPanel.vue'
import ConfigPanel from './components/ConfigPanel.vue'
import { exportAsImage, downloadProject, importProject } from './utils/export'

const projectStore = useProjectStore()
const canvasRef = ref(null)
const fileInput = ref(null)
const activeTab = ref('materials')

const toast = reactive({
  show: false,
  message: ''
})

const showToast = (message) => {
  toast.message = message
  toast.show = true
  setTimeout(() => {
    toast.show = false
  }, 2000)
}

onMounted(() => {
  projectStore.initProject()
})

const handleNewProject = () => {
  if (projectStore.isDirty) {
    if (!confirm('当前项目未保存，是否继续新建？')) {
      return
    }
  }
  projectStore.newProject()
  showToast('已创建新项目')
}

const handleSave = () => {
  projectStore.saveProject()
  downloadProject(projectStore.project)
  showToast('项目已保存')
}

const handleImport = () => {
  fileInput.value?.click()
}

const handleFileSelect = async (e) => {
  const file = e.target.files?.[0]
  if (!file) return
  
  try {
    const project = await importProject(file)
    projectStore.project = project
    projectStore.saveHistory()
    showToast('项目导入成功')
  } catch (error) {
    showToast('导入失败：' + error.message)
  }
  
  e.target.value = ''
}

const handleExport = () => {
  const canvas = canvasRef.value?.getCanvas()
  if (canvas) {
    exportAsImage(canvas, projectStore.project?.name || 'washi-tape')
    showToast('图片已导出')
  }
}
</script>
