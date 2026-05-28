export const exportAsImage = (canvas, filename = 'washi-tape', format = 'png') => {
  if (!canvas) return null
  
  const mimeType = format === 'jpg' ? 'image/jpeg' : 'image/png'
  const quality = format === 'jpg' ? 0.92 : 1
  
  const dataUrl = canvas.toDataURL(mimeType, quality)
  
  const link = document.createElement('a')
  link.download = `${filename}.${format}`
  link.href = dataUrl
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
  
  return dataUrl
}

export const exportAsLongImage = (canvas, repeatCount = 5) => {
  if (!canvas) return null
  
  const longCanvas = document.createElement('canvas')
  longCanvas.width = canvas.width * repeatCount
  longCanvas.height = canvas.height
  
  const ctx = longCanvas.getContext('2d')
  
  for (let i = 0; i < repeatCount; i++) {
    ctx.drawImage(canvas, canvas.width * i, 0)
  }
  
  return longCanvas
}

export const copyToClipboard = async (canvas) => {
  if (!canvas) return false
  
  try {
    const blob = await new Promise((resolve) => {
      canvas.toBlob(resolve, 'image/png')
    })
    
    await navigator.clipboard.write([
      new ClipboardItem({ 'image/png': blob })
    ])
    
    return true
  } catch (error) {
    console.error('Failed to copy to clipboard:', error)
    return false
  }
}

export const downloadProject = (project) => {
  const data = JSON.stringify(project, null, 2)
  const blob = new Blob([data], { type: 'application/json' })
  const url = URL.createObjectURL(blob)
  
  const link = document.createElement('a')
  link.download = `${project.name || 'washi-tape-project'}.json`
  link.href = url
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
  
  URL.revokeObjectURL(url)
}

export const importProject = (file) => {
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    
    reader.onload = (e) => {
      try {
        const project = JSON.parse(e.target.result)
        resolve(project)
      } catch (error) {
        reject(new Error('Invalid project file'))
      }
    }
    
    reader.onerror = () => reject(new Error('Failed to read file'))
    reader.readAsText(file)
  })
}
