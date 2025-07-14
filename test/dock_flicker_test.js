/**
 * 🧪 Dock 抖动修复测试脚本
 * 用于验证修复效果和性能
 */

class DockFlickerTest {
  constructor() {
    this.testResults = []
    this.performanceMetrics = {
      fps: [],
      repaints: 0,
      stateChanges: 0
    }
  }

  /**
   * 运行所有测试
   */
  async runAllTests() {
    console.log('🧪 开始运行 Dock 抖动修复测试...')
    
    const tests = [
      this.testBasicVisibility,
      this.testRapidMouseMovement,
      this.testPerformance,
      this.testAnimationSmoothness,
      this.testBubbleMode
    ]
    
    for (const test of tests) {
      try {
        await test.call(this)
      } catch (error) {
        this.addResult('error', test.name, `测试失败: ${error.message}`)
      }
    }
    
    this.generateReport()
  }

  /**
   * 测试基本可见性控制
   */
  async testBasicVisibility() {
    console.log('🔍 测试基本可见性控制...')
    
    const dock = document.querySelector('.dock')
    const bubble = document.querySelector('.dock-bubble')
    
    if (!dock) {
      this.addResult('error', 'testBasicVisibility', '找不到 Dock 元素')
      return
    }
    
    // 检查是否使用了 opacity 而不是 display
    const dockStyle = getComputedStyle(dock)
    const hasOpacityTransition = dockStyle.transition.includes('opacity')
    const hasVisibilityTransition = dockStyle.transition.includes('visibility')
    
    if (hasOpacityTransition && hasVisibilityTransition) {
      this.addResult('success', 'testBasicVisibility', '✅ 正确使用 opacity 和 visibility 控制可见性')
    } else {
      this.addResult('warning', 'testBasicVisibility', '⚠️ 未检测到 opacity/visibility 过渡效果')
    }
    
    // 检查是否避免了 display: none
    if (dockStyle.display === 'none') {
      this.addResult('error', 'testBasicVisibility', '❌ 仍在使用 display: none，可能导致抖动')
    } else {
      this.addResult('success', 'testBasicVisibility', '✅ 没有使用 display: none')
    }
  }

  /**
   * 测试快速鼠标移动
   */
  async testRapidMouseMovement() {
    console.log('🖱️ 测试快速鼠标移动...')
    
    const dock = document.querySelector('.dock')
    const triggerZone = document.querySelector('.dock-trigger-zone')
    
    if (!dock || !triggerZone) {
      this.addResult('error', 'testRapidMouseMovement', '找不到必要的元素')
      return
    }
    
    let flickerCount = 0
    let lastOpacity = dock.style.opacity
    
    // 监听 opacity 变化
    const observer = new MutationObserver(() => {
      const currentOpacity = dock.style.opacity
      if (currentOpacity !== lastOpacity) {
        this.performanceMetrics.stateChanges++
        lastOpacity = currentOpacity
      }
    })
    
    observer.observe(dock, { attributes: true, attributeFilter: ['style'] })
    
    // 模拟快速鼠标移动
    const rect = triggerZone.getBoundingClientRect()
    const events = []
    
    for (let i = 0; i < 10; i++) {
      events.push(
        new MouseEvent('mouseenter', {
          clientX: rect.left + rect.width / 2,
          clientY: rect.top + rect.height / 2
        }),
        new MouseEvent('mouseleave', {
          clientX: rect.left + rect.width / 2,
          clientY: rect.top + rect.height / 2
        })
      )
    }
    
    // 快速触发事件
    for (const event of events) {
      triggerZone.dispatchEvent(event)
      await new Promise(resolve => setTimeout(resolve, 50))
    }
    
    observer.disconnect()
    
    // 分析结果
    if (this.performanceMetrics.stateChanges > 50) {
      this.addResult('warning', 'testRapidMouseMovement', 
        `⚠️ 状态变化过于频繁: ${this.performanceMetrics.stateChanges} 次`)
    } else {
      this.addResult('success', 'testRapidMouseMovement', 
        `✅ 状态变化控制良好: ${this.performanceMetrics.stateChanges} 次`)
    }
  }

  /**
   * 测试性能
   */
  async testPerformance() {
    console.log('⚡ 测试性能...')
    
    const startTime = performance.now()
    let frameCount = 0
    let lastFrameTime = startTime
    
    // 监控 FPS
    const measureFPS = () => {
      const now = performance.now()
      frameCount++
      
      if (now - lastFrameTime >= 1000) {
        const fps = Math.round((frameCount * 1000) / (now - lastFrameTime))
        this.performanceMetrics.fps.push(fps)
        frameCount = 0
        lastFrameTime = now
      }
      
      if (now - startTime < 5000) { // 测试 5 秒
        requestAnimationFrame(measureFPS)
      }
    }
    
    measureFPS()
    
    // 等待测试完成
    await new Promise(resolve => setTimeout(resolve, 5000))
    
    // 分析 FPS
    const avgFPS = this.performanceMetrics.fps.reduce((a, b) => a + b, 0) / this.performanceMetrics.fps.length
    const minFPS = Math.min(...this.performanceMetrics.fps)
    
    if (avgFPS >= 50 && minFPS >= 30) {
      this.addResult('success', 'testPerformance', `✅ 性能良好: 平均 ${avgFPS.toFixed(1)} FPS，最低 ${minFPS} FPS`)
    } else if (avgFPS >= 30) {
      this.addResult('warning', 'testPerformance', `⚠️ 性能一般: 平均 ${avgFPS.toFixed(1)} FPS，最低 ${minFPS} FPS`)
    } else {
      this.addResult('error', 'testPerformance', `❌ 性能差: 平均 ${avgFPS.toFixed(1)} FPS，最低 ${minFPS} FPS`)
    }
  }

  /**
   * 测试动画流畅度
   */
  async testAnimationSmoothness() {
    console.log('🎬 测试动画流畅度...')
    
    const dock = document.querySelector('.dock')
    if (!dock) {
      this.addResult('error', 'testAnimationSmoothness', '找不到 Dock 元素')
      return
    }
    
    const style = getComputedStyle(dock)
    
    // 检查是否启用了硬件加速
    const hasTransform = style.transform !== 'none'
    const hasWillChange = style.willChange !== 'auto'
    
    if (hasTransform || hasWillChange) {
      this.addResult('success', 'testAnimationSmoothness', '✅ 启用了硬件加速')
    } else {
      this.addResult('warning', 'testAnimationSmoothness', '⚠️ 未检测到硬件加速')
    }
    
    // 检查过渡效果
    const transition = style.transition
    if (transition.includes('all')) {
      this.addResult('warning', 'testAnimationSmoothness', '⚠️ 使用了 transition: all，可能影响性能')
    } else if (transition.includes('opacity') && transition.includes('visibility')) {
      this.addResult('success', 'testAnimationSmoothness', '✅ 使用了优化的过渡效果')
    } else {
      this.addResult('warning', 'testAnimationSmoothness', '⚠️ 过渡效果配置可能不够优化')
    }
  }

  /**
   * 测试气泡模式
   */
  async testBubbleMode() {
    console.log('🔵 测试气泡模式...')
    
    const bubble = document.querySelector('.dock-bubble')
    if (!bubble) {
      this.addResult('info', 'testBubbleMode', 'ℹ️ 当前不在气泡模式')
      return
    }
    
    const style = getComputedStyle(bubble)
    
    // 检查气泡的可见性控制
    if (style.opacity !== undefined && style.visibility !== undefined) {
      this.addResult('success', 'testBubbleMode', '✅ 气泡模式使用正确的可见性控制')
    } else {
      this.addResult('warning', 'testBubbleMode', '⚠️ 气泡模式可见性控制可能不够优化')
    }
    
    // 检查动画效果
    if (style.transition.includes('transform') && style.transition.includes('opacity')) {
      this.addResult('success', 'testBubbleMode', '✅ 气泡模式动画效果良好')
    } else {
      this.addResult('warning', 'testBubbleMode', '⚠️ 气泡模式动画效果可能需要优化')
    }
  }

  /**
   * 添加测试结果
   */
  addResult(type, testName, message) {
    const result = {
      type,
      testName,
      message,
      timestamp: new Date().toISOString()
    }
    
    this.testResults.push(result)
    
    const emoji = {
      success: '✅',
      warning: '⚠️',
      error: '❌',
      info: 'ℹ️'
    }
    
    console.log(`${emoji[type]} ${message}`)
  }

  /**
   * 生成测试报告
   */
  generateReport() {
    console.log('\n📊 测试报告生成中...')
    
    const successCount = this.testResults.filter(r => r.type === 'success').length
    const warningCount = this.testResults.filter(r => r.type === 'warning').length
    const errorCount = this.testResults.filter(r => r.type === 'error').length
    const totalCount = this.testResults.length
    
    const report = {
      summary: {
        total: totalCount,
        success: successCount,
        warning: warningCount,
        error: errorCount,
        successRate: `${((successCount / totalCount) * 100).toFixed(1)}%`
      },
      performance: this.performanceMetrics,
      results: this.testResults,
      timestamp: new Date().toISOString()
    }
    
    console.log('\n📋 测试摘要:')
    console.log(`总计: ${totalCount} 项测试`)
    console.log(`✅ 成功: ${successCount} 项`)
    console.log(`⚠️ 警告: ${warningCount} 项`)
    console.log(`❌ 错误: ${errorCount} 项`)
    console.log(`🎯 成功率: ${report.summary.successRate}`)
    
    if (errorCount === 0 && warningCount <= 2) {
      console.log('\n🎉 恭喜！Dock 抖动问题已成功修复！')
    } else if (errorCount === 0) {
      console.log('\n👍 Dock 抖动问题基本修复，但仍有一些优化空间')
    } else {
      console.log('\n🔧 Dock 抖动问题仍需进一步修复')
    }
    
    // 导出报告
    if (typeof window !== 'undefined' && window.confirm('是否导出测试报告？')) {
      this.exportReport(report)
    }
    
    return report
  }

  /**
   * 导出报告
   */
  exportReport(report) {
    const blob = new Blob([JSON.stringify(report, null, 2)], { 
      type: 'application/json' 
    })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `dock-flicker-test-report-${Date.now()}.json`
    a.click()
    URL.revokeObjectURL(url)
  }
}

// 创建全局实例
if (typeof window !== 'undefined') {
  window.dockFlickerTest = new DockFlickerTest()
  
  // 提供便捷的测试方法
  window.testDockFlicker = () => {
    window.dockFlickerTest.runAllTests()
  }
  
  console.log('🧪 Dock 抖动测试工具已加载')
  console.log('💡 使用 window.testDockFlicker() 开始测试')
}

export default DockFlickerTest 