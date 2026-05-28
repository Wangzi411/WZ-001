import { defineStore } from 'pinia'
import { SAMPLE_PATTERNS, SAMPLE_PRESETS } from '../data/sampleMaterials'

export const useMaterialStore = defineStore('material', {
  state: () => ({
    patterns: [...SAMPLE_PATTERNS],
    presets: [...SAMPLE_PRESETS],
    customPatterns: [],
    selectedPatternId: null,
    selectedPresetId: null
  }),

  getters: {
    allPatterns: (state) => [...state.patterns, ...state.customPatterns],
    selectedPattern: (state) => {
      const all = [...state.patterns, ...state.customPatterns]
      return all.find(p => p.id === state.selectedPatternId)
    },
    selectedPreset: (state) => state.presets.find(p => p.id === state.selectedPresetId)
  },

  actions: {
    selectPattern(id) {
      this.selectedPatternId = id
    },

    selectPreset(id) {
      this.selectedPresetId = id
    },

    addCustomPattern(pattern) {
      this.customPatterns.push({
        id: 'custom-' + Date.now(),
        ...pattern
      })
    },

    removeCustomPattern(id) {
      const index = this.customPatterns.findIndex(p => p.id === id)
      if (index > -1) {
        this.customPatterns.splice(index, 1)
      }
    }
  }
})
