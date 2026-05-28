<template>
  <div class="material-library">
    <div class="search-box">
      <input 
        type="text" 
        class="form-input" 
        placeholder="搜索素材..."
        v-model="searchQuery"
      />
    </div>
    
    <div class="category-tabs">
      <button 
        v-for="cat in categories" 
        :key="cat.id"
        class="category-tab"
        :class="{ active: activeCategory === cat.id }"
        @click="activeCategory = cat.id"
      >
        {{ cat.name }}
      </button>
    </div>
    
    <div v-if="filteredPatterns.length === 0" class="empty-state">
      <div class="empty-state-icon">🔍</div>
      <div class="empty-state-text">未找到匹配的素材</div>
    </div>
    
    <div v-else class="material-grid">
      <div 
        v-for="pattern in filteredPatterns" 
        :key="pattern.id"
        class="material-item"
        :class="{ active: selectedPatternId === pattern.id }"
        @click="selectPattern(pattern)"
        :title="pattern.name"
      >
        {{ pattern.icon }}
      </div>
    </div>
    
    <div v-if="selectedPattern" class="selected-pattern-info">
      <div class="pattern-name">已选: {{ selectedPattern.name }}</div>
      <button class="btn btn-primary btn-small" @click="applyPattern">
        应用到当前图层
      </button>
    </div>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'
import { useMaterialStore, useProjectStore } from '../stores'

const materialStore = useMaterialStore()
const projectStore = useProjectStore()

const searchQuery = ref('')
const activeCategory = ref('all')

const categories = [
  { id: 'all', name: '全部' },
  { id: 'shape', name: '形状' },
  { id: 'nature', name: '自然' },
  { id: 'animal', name: '动物' },
  { id: 'food', name: '食物' },
  { id: 'decoration', name: '装饰' },
  { id: 'symbol', name: '符号' }
]

const selectedPatternId = computed(() => materialStore.selectedPatternId)
const selectedPattern = computed(() => materialStore.selectedPattern)

const filteredPatterns = computed(() => {
  let patterns = materialStore.allPatterns
  
  if (activeCategory.value !== 'all') {
    patterns = patterns.filter(p => p.category === activeCategory.value)
  }
  
  if (searchQuery.value) {
    const query = searchQuery.value.toLowerCase()
    patterns = patterns.filter(p => 
      p.name.toLowerCase().includes(query) ||
      p.category.toLowerCase().includes(query)
    )
  }
  
  return patterns
})

const selectPattern = (pattern) => {
  materialStore.selectPattern(pattern.id)
}

const applyPattern = () => {
  if (!selectedPattern.value || !projectStore.selectedLayerId) {
    if (!projectStore.selectedLayerId) {
      const layer = projectStore.addLayer({
        pattern: selectedPattern.value.id,
        name: selectedPattern.value.name
      })
    } else {
      projectStore.updateLayer(projectStore.selectedLayerId, {
        pattern: selectedPattern.value.id,
        name: selectedPattern.value.name
      })
    }
  } else {
    projectStore.updateLayer(projectStore.selectedLayerId, {
      pattern: selectedPattern.value.id,
      name: selectedPattern.value.name
    })
  }
}
</script>

<style scoped>
.material-library {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.search-box {
  width: 100%;
}

.category-tabs {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.category-tab {
  padding: 6px 12px;
  background: var(--background-color);
  border: none;
  border-radius: 20px;
  font-size: 12px;
  cursor: pointer;
  transition: all 0.2s;
}

.category-tab:hover {
  background: rgba(233, 30, 99, 0.1);
}

.category-tab.active {
  background: var(--primary-color);
  color: white;
}

.selected-pattern-info {
  padding: 12px;
  background: var(--background-color);
  border-radius: var(--radius);
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.pattern-name {
  font-size: 13px;
  font-weight: 500;
}
</style>
