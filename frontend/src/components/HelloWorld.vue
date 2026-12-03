<script setup lang="ts">
/**
 * 演示组件：输入名字 → 调用 Go 侧 GreetService.Greet → toast 展示返回值，
 * 同时监听 Go 每秒广播的 "time" 事件，刷新页脚时钟。
 *
 * 这是 Wails + Vue 前后端通信的最小示例：JS 侧通过 bindings（`@/bindings/market-ruler`）
 * 直接调用 Go 方法，事件则由 `@wailsio/runtime` 的 Events 订阅。
 */
import { ref, onMounted, useTemplateRef } from 'vue'
import { Events, WML } from '@wailsio/runtime'
import { GreetService } from '@/bindings/market-ruler'

// Show the actual Wails version this project was generated against.
const wailsVersion = 'v3.1.0'

/** 输入框双向绑定的名字，空串表示用户尚未填写 */
const name = ref('')
/** 页脚时钟文本；挂载前为占位提示，收到 time 事件后替换为真实时间 */
const time = ref('Listening for Time event...')

/** 标题中承载框架名的节点，替换名字时在其内部做交叉过渡 */
const titleNameRef = useTemplateRef<HTMLElement>('titleNameRef')
/** toast 容器，显隐通过切换 is-visible 类控制 */
const toastRef = useTemplateRef<HTMLElement>('toastRef')
/** toast 正文节点，直接写入 Go 返回的问候语 */
const resultRef = useTemplateRef<HTMLElement>('resultRef')
/** toast 自动消失的定时器句柄；重复弹出前需清除，避免多个定时器叠加 */
let toastTimer: ReturnType<typeof setTimeout>

/**
 * 标题名交叉淡出淡入：旧名字淡出、新名字在同一位置淡入。
 *
 * 实现要点：新增节点先以 entering 状态插入，随后 `void incoming.offsetWidth`
 * 强制触发一次重排，使浏览器在"初始状态"与"目标状态"之间产生真正的过渡；
 * 若同帧内直接切换类名，样式会被合并，动画不会执行。
 *
 * @param newName 用户输入的新名字；与当前显示文本相同则直接跳过。
 */
function swapTitleName(newName: string) {
  const titleNameElement = titleNameRef.value
  if (!titleNameElement) {
    return
  }
  const current = titleNameElement.querySelector('.title-name-text:not(.is-outgoing)')
  if (!current || current.textContent === newName) {
    return
  }
  const incoming = document.createElement('span')
  incoming.className = 'title-name-text is-entering'
  incoming.textContent = newName
  current.classList.add('is-outgoing')
  titleNameElement.appendChild(incoming)
  // 强制重排：让 incoming 的初始样式先被应用，transition 才会真正播放
  void incoming.offsetWidth
  incoming.classList.remove('is-entering')
  current.classList.add('is-leaving')
  current.addEventListener('transitionend', () => current.remove(), { once: true })
}

/**
 * 弹出 toast 展示 Go 返回的信息，4 秒后自动收起。
 *
 * 重复调用时先 clearTimeout，保证上一次的关闭定时器不会提前把新 toast 关掉。
 *
 * @param message 后端 Greet 返回的文本。
 */
function showToast(message: string) {
  if (!resultRef.value || !toastRef.value) {
    return
  }
  resultRef.value.innerText = message
  toastRef.value.classList.add('is-visible')
  clearTimeout(toastTimer)
  toastTimer = setTimeout(() => toastRef.value?.classList.remove('is-visible'), 4000)
}

/**
 * 点击 Greet 按钮的处理函数：先本地切换标题名字，再异步调用 Go 方法。
 * 空输入兜底为 anonymous，保证后端始终能收到非空字符串。
 */
const doGreet = () => {
  let n = name.value || 'anonymous'
  swapTitleName(n)
  GreetService.Greet(n).then(showToast).catch(console.error)
}

onMounted(() => {
  // 订阅 Go 端每秒广播的时间事件：窄屏下 RFC1123 全文过宽，只保留时分秒
  Events.On('time', (timeValue: { data: string }) => {
    const full = timeValue.data
    const compact = (full.match(/\d{1,2}:\d{2}:\d{2}/) || [full])[0]
    // 与 CSS 的 640px 断点保持一致，避免文案与布局不同步
    time.value = window.matchMedia('(max-width: 640px)').matches ? compact : full
  })
  // 接管带 data-wml-openURL 的链接（顶部 logo 与页脚 Docs），交由系统浏览器打开
  WML.Reload()
})
</script>

<template>
  <!-- 页面主体：品牌区 + 标题 + 输入区，均为相对轻量的静态布局 -->
  <main class="container">
    <!-- 品牌区：两个 logo 都带 data-wml-openURL，由 WML.Reload 接管为系统浏览器打开 -->
    <header class="brand">
      <a class="brand-mark" data-wml-openURL="https://v3.wails.io" aria-label="Wails website">
        <img src="/wails.png" class="brand-logo" alt="Wails logo" />
      </a>
      <a class="brand-badge" data-wml-openURL="https://vuejs.org/" aria-label="Vue">
        <img src="/vue.svg" alt="Vue logo" />
      </a>
    </header>

    <h1 class="title">
      <span class="title-accent">Wails +</span>
      <span ref="titleNameRef" class="title-name"><span class="title-name-text">Vue</span></span>
    </h1>
    <p class="subtitle">Build beautiful cross-platform apps with Go and Vue.</p>

    <div class="greet">
      <!-- 输入区：按钮点击触发 doGreet，空值由前端兜底为 anonymous -->
      <div id="input" class="input-box">
        <svg
          class="input-icon"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="2"
          stroke-linecap="round"
          stroke-linejoin="round"
          aria-hidden="true"
        >
          <path d="M20 21v-2a4 4 0 0 0-4-4H8a4 4 0 0 0-4 4v2" />
          <circle cx="12" cy="7" r="4" />
        </svg>
        <input
          id="name"
          v-model="name"
          aria-label="input"
          class="input"
          type="text"
          placeholder="Your name"
          autocomplete="off"
        />
        <button aria-label="greet-btn" class="btn" @click="doGreet">
          Greet
          <svg
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="2.2"
            stroke-linecap="round"
            stroke-linejoin="round"
            aria-hidden="true"
          >
            <line x1="5" y1="12" x2="19" y2="12" />
            <polyline points="12 5 19 12 12 19" />
          </svg>
        </button>
      </div>
    </div>
  </main>

  <hr class="footer-divider" />
  <!-- 页脚：Wails 版本、实时时钟（time 事件驱动）、文档外链 -->
  <footer class="footer">
    <span class="footer-version">{{ wailsVersion }}</span>
    <span class="footer-time">
      <svg
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        stroke-width="2"
        stroke-linecap="round"
        stroke-linejoin="round"
        aria-hidden="true"
      >
        <circle cx="12" cy="12" r="10" />
        <polyline points="12 6 12 12 16 14" />
      </svg>
      <span id="time">{{ time }}</span>
    </span>
    <a class="footer-docs" data-wml-openURL="https://v3.wails.io" aria-label="Wails documentation"
      >Docs
      <svg
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        stroke-width="2"
        stroke-linecap="round"
        stroke-linejoin="round"
        aria-hidden="true"
      >
        <line x1="7" y1="17" x2="17" y2="7" />
        <polyline points="7 7 17 7 17 17" />
      </svg>
    </a>
  </footer>

  <!-- Toast: shows the greeting returned by the Go backend (overlay, so it never
       reflows the layout). -->
  <div id="toast" ref="toastRef" class="toast" role="status" aria-live="polite">
    <span class="toast-label">From Go</span>
    <span id="result" ref="resultRef" aria-label="result" class="toast-msg"></span>
  </div>
</template>
