export const drawPattern = (ctx, patternId, x, y, size, color) => {
  ctx.save()
  ctx.fillStyle = color
  ctx.strokeStyle = color
  ctx.lineWidth = 2
  
  const halfSize = size / 2
  const quarterSize = size / 4
  
  switch (patternId) {
    case 'heart':
      drawHeart(ctx, x, y, size)
      break
    case 'star':
      drawStar(ctx, x, y, size, 5)
      break
    case 'flower':
      drawFlower(ctx, x, y, size)
      break
    case 'leaf':
      drawLeaf(ctx, x, y, size)
      break
    case 'cloud':
      drawCloud(ctx, x, y, size)
      break
    case 'rainbow':
      drawRainbow(ctx, x, y, size)
      break
    case 'moon':
      drawMoon(ctx, x, y, size)
      break
    case 'sun':
      drawSun(ctx, x, y, size)
      break
    case 'diamond':
      drawDiamond(ctx, x, y, size)
      break
    case 'ribbon':
      drawRibbon(ctx, x, y, size)
      break
    case 'sparkle':
      drawSparkle(ctx, x, y, size)
      break
    case 'music':
      drawMusic(ctx, x, y, size)
      break
    case 'butterfly':
      drawButterfly(ctx, x, y, size)
      break
    case 'cherry':
      drawCherry(ctx, x, y, size)
      break
    case 'strawberry':
      drawStrawberry(ctx, x, y, size)
      break
    case 'cookie':
      drawCookie(ctx, x, y, size)
      break
    case 'cat':
      drawCat(ctx, x, y, size)
      break
    case 'rabbit':
      drawRabbit(ctx, x, y, size)
      break
    case 'bear':
      drawBear(ctx, x, y, size)
      break
    case 'panda':
      drawPanda(ctx, x, y, size)
      break
    case 'crown':
      drawCrown(ctx, x, y, size)
      break
    case 'gift':
      drawGift(ctx, x, y, size)
      break
    case 'balloon':
      drawBalloon(ctx, x, y, size)
      break
    case 'party':
      drawParty(ctx, x, y, size)
      break
    default:
      ctx.beginPath()
      ctx.arc(x, y, halfSize, 0, Math.PI * 2)
      ctx.fill()
  }
  
  ctx.restore()
}

const drawHeart = (ctx, x, y, size) => {
  const s = size / 2
  ctx.beginPath()
  ctx.moveTo(x, y + s / 4)
  ctx.bezierCurveTo(x, y - s / 2, x - s, y - s / 2, x - s, y + s / 4)
  ctx.bezierCurveTo(x - s, y + s, x, y + s * 1.2, x, y + s * 1.2)
  ctx.bezierCurveTo(x, y + s * 1.2, x + s, y + s, x + s, y + s / 4)
  ctx.bezierCurveTo(x + s, y - s / 2, x, y - s / 2, x, y + s / 4)
  ctx.fill()
}

const drawStar = (ctx, x, y, size, points) => {
  const outerRadius = size / 2
  const innerRadius = outerRadius * 0.4
  
  ctx.beginPath()
  for (let i = 0; i < points * 2; i++) {
    const radius = i % 2 === 0 ? outerRadius : innerRadius
    const angle = (i * Math.PI) / points - Math.PI / 2
    const px = x + Math.cos(angle) * radius
    const py = y + Math.sin(angle) * radius
    
    if (i === 0) {
      ctx.moveTo(px, py)
    } else {
      ctx.lineTo(px, py)
    }
  }
  ctx.closePath()
  ctx.fill()
}

const drawFlower = (ctx, x, y, size) => {
  const petalSize = size / 3
  const petalDistance = size / 4
  
  for (let i = 0; i < 5; i++) {
    const angle = (i * Math.PI * 2) / 5 - Math.PI / 2
    const px = x + Math.cos(angle) * petalDistance
    const py = y + Math.sin(angle) * petalDistance
    
    ctx.beginPath()
    ctx.arc(px, py, petalSize, 0, Math.PI * 2)
    ctx.fill()
  }
  
  ctx.beginPath()
  ctx.arc(x, y, petalSize * 0.6, 0, Math.PI * 2)
  ctx.fillStyle = '#fff3e0'
  ctx.fill()
}

const drawLeaf = (ctx, x, y, size) => {
  const s = size / 2
  
  ctx.beginPath()
  ctx.moveTo(x, y - s)
  ctx.bezierCurveTo(x + s, y - s / 2, x + s, y + s / 2, x, y + s)
  ctx.bezierCurveTo(x - s, y + s / 2, x - s, y - s / 2, x, y - s)
  ctx.fill()
  
  ctx.beginPath()
  ctx.moveTo(x, y - s * 0.8)
  ctx.lineTo(x, y + s * 0.8)
  ctx.strokeStyle = 'rgba(255,255,255,0.5)'
  ctx.lineWidth = 1
  ctx.stroke()
}

const drawCloud = (ctx, x, y, size) => {
  const s = size / 4
  
  ctx.beginPath()
  ctx.arc(x - s, y, s, 0, Math.PI * 2)
  ctx.arc(x + s, y, s, 0, Math.PI * 2)
  ctx.arc(x, y - s * 0.8, s * 1.2, 0, Math.PI * 2)
  ctx.arc(x, y + s * 0.5, s * 0.8, 0, Math.PI * 2)
  ctx.fill()
}

const drawRainbow = (ctx, x, y, size) => {
  const colors = ['#f44336', '#ff9800', '#ffeb3b', '#4caf50', '#2196f3', '#9c27b0']
  const s = size / 2
  
  colors.forEach((color, i) => {
    ctx.beginPath()
    ctx.arc(x, y + s * 0.3, s - i * (s / 8), Math.PI, 0)
    ctx.strokeStyle = color
    ctx.lineWidth = size / 12
    ctx.stroke()
  })
}

const drawMoon = (ctx, x, y, size) => {
  const s = size / 2
  
  ctx.beginPath()
  ctx.arc(x, y, s, 0, Math.PI * 2)
  ctx.fill()
  
  ctx.beginPath()
  ctx.arc(x + s * 0.4, y - s * 0.2, s * 0.7, 0, Math.PI * 2)
  ctx.fillStyle = ctx.canvas ? '#1a237e' : '#ffffff'
  ctx.globalCompositeOperation = 'destination-out'
  ctx.fill()
  ctx.globalCompositeOperation = 'source-over'
}

const drawSun = (ctx, x, y, size) => {
  const s = size / 2
  
  ctx.beginPath()
  ctx.arc(x, y, s * 0.5, 0, Math.PI * 2)
  ctx.fill()
  
  for (let i = 0; i < 8; i++) {
    const angle = (i * Math.PI * 2) / 8
    const x1 = x + Math.cos(angle) * s * 0.6
    const y1 = y + Math.sin(angle) * s * 0.6
    const x2 = x + Math.cos(angle) * s
    const y2 = y + Math.sin(angle) * s
    
    ctx.beginPath()
    ctx.moveTo(x1, y1)
    ctx.lineTo(x2, y2)
    ctx.lineWidth = 2
    ctx.stroke()
  }
}

const drawDiamond = (ctx, x, y, size) => {
  const s = size / 2
  
  ctx.beginPath()
  ctx.moveTo(x, y - s)
  ctx.lineTo(x + s * 0.7, y)
  ctx.lineTo(x, y + s)
  ctx.lineTo(x - s * 0.7, y)
  ctx.closePath()
  ctx.fill()
}

const drawRibbon = (ctx, x, y, size) => {
  const s = size / 2
  
  ctx.beginPath()
  ctx.moveTo(x - s, y - s * 0.3)
  ctx.quadraticCurveTo(x - s * 0.5, y - s * 0.8, x, y - s * 0.3)
  ctx.quadraticCurveTo(x + s * 0.5, y - s * 0.8, x + s, y - s * 0.3)
  ctx.lineTo(x + s, y + s * 0.3)
  ctx.quadraticCurveTo(x + s * 0.5, y + s * 0.8, x, y + s * 0.3)
  ctx.quadraticCurveTo(x - s * 0.5, y + s * 0.8, x - s, y + s * 0.3)
  ctx.closePath()
  ctx.fill()
}

const drawSparkle = (ctx, x, y, size) => {
  const s = size / 2
  
  for (let i = 0; i < 4; i++) {
    const angle = (i * Math.PI) / 2
    ctx.beginPath()
    ctx.moveTo(x, y)
    ctx.lineTo(x + Math.cos(angle) * s, y + Math.sin(angle) * s)
    ctx.lineTo(x + Math.cos(angle + Math.PI / 4) * s * 0.3, y + Math.sin(angle + Math.PI / 4) * s * 0.3)
    ctx.closePath()
    ctx.fill()
  }
}

const drawMusic = (ctx, x, y, size) => {
  const s = size / 2
  
  ctx.beginPath()
  ctx.arc(x - s * 0.3, y + s * 0.5, s * 0.35, 0, Math.PI * 2)
  ctx.fill()
  
  ctx.beginPath()
  ctx.moveTo(x + s * 0.05, y + s * 0.4)
  ctx.lineTo(x + s * 0.05, y - s * 0.7)
  ctx.quadraticCurveTo(x + s * 0.5, y - s * 0.5, x + s * 0.5, y - s * 0.2)
  ctx.lineWidth = 3
  ctx.stroke()
}

const drawButterfly = (ctx, x, y, size) => {
  const s = size / 2
  
  ctx.beginPath()
  ctx.ellipse(x - s * 0.4, y - s * 0.2, s * 0.5, s * 0.35, -Math.PI / 6, 0, Math.PI * 2)
  ctx.fill()
  
  ctx.beginPath()
  ctx.ellipse(x + s * 0.4, y - s * 0.2, s * 0.5, s * 0.35, Math.PI / 6, 0, Math.PI * 2)
  ctx.fill()
  
  ctx.beginPath()
  ctx.ellipse(x - s * 0.3, y + s * 0.3, s * 0.35, s * 0.25, -Math.PI / 6, 0, Math.PI * 2)
  ctx.fill()
  
  ctx.beginPath()
  ctx.ellipse(x + s * 0.3, y + s * 0.3, s * 0.35, s * 0.25, Math.PI / 6, 0, Math.PI * 2)
  ctx.fill()
  
  ctx.beginPath()
  ctx.ellipse(x, y, s * 0.1, s * 0.5, 0, 0, Math.PI * 2)
  ctx.fillStyle = '#5d4037'
  ctx.fill()
}

const drawCherry = (ctx, x, y, size) => {
  const s = size / 2
  
  ctx.beginPath()
  ctx.moveTo(x, y - s * 0.8)
  ctx.quadraticCurveTo(x - s * 0.3, y - s * 0.3, x - s * 0.4, y + s * 0.2)
  ctx.strokeStyle = '#4caf50'
  ctx.lineWidth = 2
  ctx.stroke()
  
  ctx.beginPath()
  ctx.moveTo(x, y - s * 0.8)
  ctx.quadraticCurveTo(x + s * 0.3, y - s * 0.3, x + s * 0.4, y + s * 0.2)
  ctx.stroke()
  
  ctx.beginPath()
  ctx.arc(x - s * 0.4, y + s * 0.4, s * 0.35, 0, Math.PI * 2)
  ctx.fillStyle = ctx.fillStyle
  ctx.fill()
  
  ctx.beginPath()
  ctx.arc(x + s * 0.4, y + s * 0.4, s * 0.35, 0, Math.PI * 2)
  ctx.fill()
}

const drawStrawberry = (ctx, x, y, size) => {
  const s = size / 2
  
  ctx.beginPath()
  ctx.moveTo(x, y - s * 0.3)
  ctx.bezierCurveTo(x + s * 0.8, y - s * 0.3, x + s * 0.8, y + s * 0.8, x, y + s)
  ctx.bezierCurveTo(x - s * 0.8, y + s * 0.8, x - s * 0.8, y - s * 0.3, x, y - s * 0.3)
  ctx.fill()
  
  ctx.fillStyle = '#fff'
  const seeds = [[0, 0.2], [0.3, 0.4], [-0.3, 0.4], [0.15, 0.6], [-0.15, 0.6]]
  seeds.forEach(([dx, dy]) => {
    ctx.beginPath()
    ctx.arc(x + dx * s, y + dy * s, s * 0.05, 0, Math.PI * 2)
    ctx.fill()
  })
}

const drawCookie = (ctx, x, y, size) => {
  const s = size / 2
  
  ctx.beginPath()
  ctx.arc(x, y, s, 0, Math.PI * 2)
  ctx.fillStyle = '#d7a86e'
  ctx.fill()
  
  ctx.fillStyle = '#5d4037'
  const chips = [[0.3, -0.2], [-0.2, 0.3], [0.1, 0.4], [-0.3, -0.1], [0.2, 0.1]]
  chips.forEach(([dx, dy]) => {
    ctx.beginPath()
    ctx.ellipse(x + dx * s, y + dy * s, s * 0.15, s * 0.1, Math.random(), 0, Math.PI * 2)
    ctx.fill()
  })
}

const drawCat = (ctx, x, y, size) => {
  const s = size / 2
  
  ctx.beginPath()
  ctx.arc(x, y + s * 0.1, s * 0.7, 0, Math.PI * 2)
  ctx.fill()
  
  ctx.beginPath()
  ctx.moveTo(x - s * 0.5, y - s * 0.4)
  ctx.lineTo(x - s * 0.3, y - s * 0.9)
  ctx.lineTo(x - s * 0.1, y - s * 0.5)
  ctx.fill()
  
  ctx.beginPath()
  ctx.moveTo(x + s * 0.5, y - s * 0.4)
  ctx.lineTo(x + s * 0.3, y - s * 0.9)
  ctx.lineTo(x + s * 0.1, y - s * 0.5)
  ctx.fill()
  
  ctx.fillStyle = '#fff'
  ctx.beginPath()
  ctx.arc(x - s * 0.2, y, s * 0.15, 0, Math.PI * 2)
  ctx.arc(x + s * 0.2, y, s * 0.15, 0, Math.PI * 2)
  ctx.fill()
}

const drawRabbit = (ctx, x, y, size) => {
  const s = size / 2
  
  ctx.beginPath()
  ctx.ellipse(x - s * 0.25, y - s * 0.6, s * 0.15, s * 0.45, 0, 0, Math.PI * 2)
  ctx.ellipse(x + s * 0.25, y - s * 0.6, s * 0.15, s * 0.45, 0, 0, Math.PI * 2)
  ctx.fill()
  
  ctx.beginPath()
  ctx.arc(x, y + s * 0.1, s * 0.55, 0, Math.PI * 2)
  ctx.fill()
  
  ctx.fillStyle = '#fff'
  ctx.beginPath()
  ctx.arc(x - s * 0.15, y, s * 0.1, 0, Math.PI * 2)
  ctx.arc(x + s * 0.15, y, s * 0.1, 0, Math.PI * 2)
  ctx.fill()
}

const drawBear = (ctx, x, y, size) => {
  const s = size / 2
  
  ctx.beginPath()
  ctx.arc(x - s * 0.5, y - s * 0.5, s * 0.3, 0, Math.PI * 2)
  ctx.arc(x + s * 0.5, y - s * 0.5, s * 0.3, 0, Math.PI * 2)
  ctx.fill()
  
  ctx.beginPath()
  ctx.arc(x, y + s * 0.1, s * 0.65, 0, Math.PI * 2)
  ctx.fill()
  
  ctx.fillStyle = '#5d4037'
  ctx.beginPath()
  ctx.arc(x, y + s * 0.2, s * 0.2, 0, Math.PI * 2)
  ctx.fill()
}

const drawPanda = (ctx, x, y, size) => {
  const s = size / 2
  
  ctx.fillStyle = '#000'
  ctx.beginPath()
  ctx.arc(x - s * 0.5, y - s * 0.5, s * 0.3, 0, Math.PI * 2)
  ctx.arc(x + s * 0.5, y - s * 0.5, s * 0.3, 0, Math.PI * 2)
  ctx.fill()
  
  ctx.fillStyle = '#fff'
  ctx.beginPath()
  ctx.arc(x, y + s * 0.1, s * 0.65, 0, Math.PI * 2)
  ctx.fill()
  
  ctx.fillStyle = '#000'
  ctx.beginPath()
  ctx.ellipse(x - s * 0.25, y - s * 0.1, s * 0.2, s * 0.25, 0, 0, Math.PI * 2)
  ctx.ellipse(x + s * 0.25, y - s * 0.1, s * 0.2, s * 0.25, 0, 0, Math.PI * 2)
  ctx.fill()
  
  ctx.beginPath()
  ctx.arc(x, y + s * 0.3, s * 0.15, 0, Math.PI * 2)
  ctx.fill()
}

const drawCrown = (ctx, x, y, size) => {
  const s = size / 2
  
  ctx.beginPath()
  ctx.moveTo(x - s, y + s * 0.5)
  ctx.lineTo(x - s, y - s * 0.2)
  ctx.lineTo(x - s * 0.5, y + s * 0.2)
  ctx.lineTo(x, y - s * 0.6)
  ctx.lineTo(x + s * 0.5, y + s * 0.2)
  ctx.lineTo(x + s, y - s * 0.2)
  ctx.lineTo(x + s, y + s * 0.5)
  ctx.closePath()
  ctx.fill()
}

const drawGift = (ctx, x, y, size) => {
  const s = size / 2
  
  ctx.fillRect(x - s * 0.7, y - s * 0.2, s * 1.4, s * 0.9)
  
  ctx.fillRect(x - s * 0.1, y - s * 0.2, s * 0.2, s * 0.9)
  ctx.fillRect(x - s * 0.7, y + s * 0.15, s * 1.4, s * 0.2)
  
  ctx.beginPath()
  ctx.moveTo(x - s * 0.1, y - s * 0.2)
  ctx.quadraticCurveTo(x - s * 0.1, y - s * 0.7, x - s * 0.5, y - s * 0.6)
  ctx.moveTo(x + s * 0.1, y - s * 0.2)
  ctx.quadraticCurveTo(x + s * 0.1, y - s * 0.7, x + s * 0.5, y - s * 0.6)
  ctx.strokeStyle = ctx.fillStyle
  ctx.lineWidth = 3
  ctx.stroke()
}

const drawBalloon = (ctx, x, y, size) => {
  const s = size / 2
  
  ctx.beginPath()
  ctx.ellipse(x, y - s * 0.2, s * 0.5, s * 0.65, 0, 0, Math.PI * 2)
  ctx.fill()
  
  ctx.beginPath()
  ctx.moveTo(x - s * 0.15, y + s * 0.4)
  ctx.lineTo(x + s * 0.15, y + s * 0.4)
  ctx.lineTo(x, y + s * 0.55)
  ctx.closePath()
  ctx.fill()
  
  ctx.beginPath()
  ctx.moveTo(x, y + s * 0.55)
  ctx.quadraticCurveTo(x + s * 0.2, y + s * 0.8, x, y + s)
  ctx.strokeStyle = ctx.fillStyle
  ctx.lineWidth = 1
  ctx.stroke()
}

const drawParty = (ctx, x, y, size) => {
  const s = size / 2
  
  ctx.beginPath()
  ctx.moveTo(x - s * 0.3, y - s * 0.8)
  ctx.lineTo(x + s * 0.5, y + s * 0.3)
  ctx.lineTo(x - s * 0.5, y + s * 0.1)
  ctx.closePath()
  ctx.fill()
  
  const confetti = [
    { dx: 0.6, dy: -0.4 },
    { dx: -0.6, dy: -0.3 },
    { dx: 0.4, dy: 0.5 },
    { dx: -0.4, dy: 0.6 }
  ]
  
  confetti.forEach(({ dx, dy }) => {
    ctx.beginPath()
    ctx.arc(x + dx * s, y + dy * s, s * 0.08, 0, Math.PI * 2)
    ctx.fill()
  })
}
