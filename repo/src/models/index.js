export const TAPE_WIDTHS = [15, 20, 25, 30, 40, 50]
export const REPEAT_MODES = ['none', 'horizontal', 'vertical', 'both']
export const BLEND_MODES = ['normal', 'multiply', 'screen', 'overlay', 'darken', 'lighten']

export const createLayer = (overrides = {}) => ({
  id: Date.now().toString() + Math.random().toString(36).substr(2, 9),
  name: '新图层',
  type: 'pattern',
  visible: true,
  locked: false,
  opacity: 1,
  blendMode: 'normal',
  pattern: null,
  color: '#e91e63',
  backgroundColor: '#ffffff',
  repeatX: 1,
  repeatY: 1,
  offsetX: 0,
  offsetY: 0,
  scale: 1,
  rotation: 0,
  ...overrides
})

export const createProject = (overrides = {}) => ({
  id: Date.now().toString(),
  name: '未命名项目',
  width: 800,
  height: 100,
  tapeWidth: 25,
  backgroundColor: '#ffffff',
  layers: [],
  createdAt: new Date().toISOString(),
  updatedAt: new Date().toISOString(),
  ...overrides
})
