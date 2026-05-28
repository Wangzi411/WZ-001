export const SAMPLE_PATTERNS = [
  { id: 'heart', name: '爱心', icon: '❤️', category: 'shape' },
  { id: 'star', name: '星星', icon: '⭐', category: 'shape' },
  { id: 'flower', name: '花朵', icon: '🌸', category: 'nature' },
  { id: 'leaf', name: '叶子', icon: '🍃', category: 'nature' },
  { id: 'cloud', name: '云朵', icon: '☁️', category: 'nature' },
  { id: 'rainbow', name: '彩虹', icon: '🌈', category: 'nature' },
  { id: 'moon', name: '月亮', icon: '🌙', category: 'nature' },
  { id: 'sun', name: '太阳', icon: '☀️', category: 'nature' },
  { id: 'diamond', name: '钻石', icon: '💎', category: 'shape' },
  { id: 'ribbon', name: '丝带', icon: '🎀', category: 'decoration' },
  { id: 'sparkle', name: '闪光', icon: '✨', category: 'decoration' },
  { id: 'music', name: '音符', icon: '🎵', category: 'symbol' },
  { id: 'butterfly', name: '蝴蝶', icon: '🦋', category: 'nature' },
  { id: 'cherry', name: '樱桃', icon: '🍒', category: 'food' },
  { id: 'strawberry', name: '草莓', icon: '🍓', category: 'food' },
  { id: 'cookie', name: '饼干', icon: '🍪', category: 'food' },
  { id: 'cat', name: '猫咪', icon: '🐱', category: 'animal' },
  { id: 'rabbit', name: '兔子', icon: '🐰', category: 'animal' },
  { id: 'bear', name: '小熊', icon: '🐻', category: 'animal' },
  { id: 'panda', name: '熊猫', icon: '🐼', category: 'animal' },
  { id: 'crown', name: '皇冠', icon: '👑', category: 'decoration' },
  { id: 'gift', name: '礼物', icon: '🎁', category: 'decoration' },
  { id: 'balloon', name: '气球', icon: '🎈', category: 'decoration' },
  { id: 'party', name: '派对', icon: '🎉', category: 'decoration' }
]

export const SAMPLE_PRESETS = [
  {
    id: 'preset-1',
    name: '粉色爱心',
    preview: 'linear-gradient(90deg, #fce4ec 0%, #f8bbd9 50%, #fce4ec 100%)',
    config: {
      backgroundColor: '#fce4ec',
      pattern: 'heart',
      color: '#e91e63',
      repeatX: 8,
      repeatY: 1,
      scale: 0.8
    }
  },
  {
    id: 'preset-2',
    name: '星空梦幻',
    preview: 'linear-gradient(90deg, #311b92 0%, #512da8 50%, #311b92 100%)',
    config: {
      backgroundColor: '#311b92',
      pattern: 'star',
      color: '#ffd54f',
      repeatX: 10,
      repeatY: 1,
      scale: 0.7
    }
  },
  {
    id: 'preset-3',
    name: '清新叶子',
    preview: 'linear-gradient(90deg, #e8f5e9 0%, #c8e6c9 50%, #e8f5e9 100%)',
    config: {
      backgroundColor: '#e8f5e9',
      pattern: 'leaf',
      color: '#4caf50',
      repeatX: 12,
      repeatY: 1,
      scale: 0.9
    }
  },
  {
    id: 'preset-4',
    name: '彩虹糖果',
    preview: 'linear-gradient(90deg, #ffcdd2, #ffe0b2, #fff9c4, #c8e6c9, #b3e5fc, #e1bee7)',
    config: {
      backgroundColor: '#ffffff',
      pattern: 'diamond',
      color: '#e91e63',
      repeatX: 15,
      repeatY: 1,
      scale: 0.6
    }
  },
  {
    id: 'preset-5',
    name: '樱花季节',
    preview: 'linear-gradient(90deg, #fff0f5 0%, #ffe4e9 50%, #fff0f5 100%)',
    config: {
      backgroundColor: '#fff0f5',
      pattern: 'flower',
      color: '#ff69b4',
      repeatX: 6,
      repeatY: 1,
      scale: 1
    }
  },
  {
    id: 'preset-6',
    name: '夜空月亮',
    preview: 'linear-gradient(90deg, #1a237e 0%, #283593 50%, #1a237e 100%)',
    config: {
      backgroundColor: '#1a237e',
      pattern: 'moon',
      color: '#fffde7',
      repeatX: 5,
      repeatY: 1,
      scale: 1.2
    }
  }
]

export const COLOR_PALETTES = [
  { name: '粉色系', colors: ['#fce4ec', '#f8bbd9', '#f48fb1', '#ec407a', '#e91e63', '#c2185b'] },
  { name: '紫色系', colors: ['#f3e5f5', '#e1bee7', '#ce93d8', '#ab47bc', '#9c27b0', '#7b1fa2'] },
  { name: '蓝色系', colors: ['#e3f2fd', '#bbdefb', '#90caf9', '#42a5f5', '#2196f3', '#1976d2'] },
  { name: '绿色系', colors: ['#e8f5e9', '#c8e6c9', '#a5d6a7', '#66bb6a', '#4caf50', '#388e3c'] },
  { name: '黄色系', colors: ['#fffde7', '#fff9c4', '#fff176', '#ffee58', '#ffeb3b', '#fbc02d'] },
  { name: '橙色系', colors: ['#fff3e0', '#ffe0b2', '#ffcc80', '#ffa726', '#ff9800', '#f57c00'] },
  { name: '红色系', colors: ['#ffebee', '#ffcdd2', '#ef9a9a', '#e57373', '#f44336', '#d32f2f'] },
  { name: '灰色系', colors: ['#fafafa', '#f5f5f5', '#eeeeee', '#bdbdbd', '#9e9e9e', '#616161'] }
]
