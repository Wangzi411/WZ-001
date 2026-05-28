import { defineStore } from 'pinia'
import { createProject, createLayer } from '../models'
import { saveToStorage, loadFromStorage } from '../utils/storage'

export const useProjectStore = defineStore('project', {
  state: () => ({
    project: null,
    history: [],
    historyIndex: -1,
    maxHistory: 50,
    selectedLayerId: null,
    isDirty: false
  }),

  getters: {
    currentProject: (state) => state.project,
    selectedLayer: (state) => {
      if (!state.project || !state.selectedLayerId) return null
      return state.project.layers.find(l => l.id === state.selectedLayerId)
    },
    canUndo: (state) => state.historyIndex > 0,
    canRedo: (state) => state.historyIndex < state.history.length - 1,
    layerCount: (state) => state.project?.layers.length || 0
  },

  actions: {
    initProject() {
      const saved = loadFromStorage('washi-tape-project')
      if (saved) {
        this.project = saved
      } else {
        this.newProject()
      }
      this.saveHistory()
    },

    newProject(name = '未命名项目') {
      this.project = createProject({ name })
      this.selectedLayerId = null
      this.history = []
      this.historyIndex = -1
      this.isDirty = false
      this.saveHistory()
      this.saveProject()
    },

    saveProject() {
      if (this.project) {
        this.project.updatedAt = new Date().toISOString()
        saveToStorage('washi-tape-project', this.project)
        this.isDirty = false
      }
    },

    saveHistory() {
      if (!this.project) return
      
      const state = JSON.parse(JSON.stringify(this.project))
      
      if (this.historyIndex < this.history.length - 1) {
        this.history = this.history.slice(0, this.historyIndex + 1)
      }
      
      this.history.push(state)
      
      if (this.history.length > this.maxHistory) {
        this.history.shift()
      } else {
        this.historyIndex++
      }
    },

    undo() {
      if (this.canUndo) {
        this.historyIndex--
        this.project = JSON.parse(JSON.stringify(this.history[this.historyIndex]))
        this.isDirty = true
      }
    },

    redo() {
      if (this.canRedo) {
        this.historyIndex++
        this.project = JSON.parse(JSON.stringify(this.history[this.historyIndex]))
        this.isDirty = true
      }
    },

    updateProject(updates) {
      if (this.project) {
        Object.assign(this.project, updates)
        this.isDirty = true
        this.saveHistory()
        this.saveProject()
      }
    },

    addLayer(layerData = {}) {
      if (!this.project) return
      
      const layer = createLayer({
        name: `图层 ${this.project.layers.length + 1}`,
        ...layerData
      })
      
      this.project.layers.push(layer)
      this.selectedLayerId = layer.id
      this.isDirty = true
      this.saveHistory()
      this.saveProject()
      
      return layer
    },

    removeLayer(layerId) {
      if (!this.project) return
      
      const index = this.project.layers.findIndex(l => l.id === layerId)
      if (index > -1) {
        this.project.layers.splice(index, 1)
        if (this.selectedLayerId === layerId) {
          this.selectedLayerId = this.project.layers[0]?.id || null
        }
        this.isDirty = true
        this.saveHistory()
        this.saveProject()
      }
    },

    updateLayer(layerId, updates) {
      if (!this.project) return
      
      const layer = this.project.layers.find(l => l.id === layerId)
      if (layer) {
        Object.assign(layer, updates)
        this.isDirty = true
        this.saveHistory()
        this.saveProject()
      }
    },

    selectLayer(layerId) {
      this.selectedLayerId = layerId
    },

    moveLayer(layerId, direction) {
      if (!this.project) return
      
      const index = this.project.layers.findIndex(l => l.id === layerId)
      if (index === -1) return
      
      const newIndex = direction === 'up' ? index + 1 : index - 1
      if (newIndex < 0 || newIndex >= this.project.layers.length) return
      
      const [layer] = this.project.layers.splice(index, 1)
      this.project.layers.splice(newIndex, 0, layer)
      this.isDirty = true
      this.saveHistory()
      this.saveProject()
    },

    duplicateLayer(layerId) {
      if (!this.project) return
      
      const layer = this.project.layers.find(l => l.id === layerId)
      if (layer) {
        const newLayer = createLayer({
          ...layer,
          name: `${layer.name} 副本`
        })
        const index = this.project.layers.indexOf(layer)
        this.project.layers.splice(index + 1, 0, newLayer)
        this.selectedLayerId = newLayer.id
        this.isDirty = true
        this.saveHistory()
        this.saveProject()
      }
    },

    toggleLayerVisibility(layerId) {
      if (!this.project) return
      
      const layer = this.project.layers.find(l => l.id === layerId)
      if (layer) {
        layer.visible = !layer.visible
        this.isDirty = true
        this.saveProject()
      }
    },

    toggleLayerLock(layerId) {
      if (!this.project) return
      
      const layer = this.project.layers.find(l => l.id === layerId)
      if (layer) {
        layer.locked = !layer.locked
        this.isDirty = true
        this.saveProject()
      }
    }
  }
})
