<script setup lang="ts">
import { ref, onMounted, useTemplateRef } from 'vue'
import { Events, WML } from '@wailsio/runtime'
import { GreetService } from '@/bindings/market-ruler'

// Show the actual Wails version this project was generated against.
const wailsVersion = 'v3.1.0'

// 标题文字入场/退场的过渡类（Tailwind 会在本文件中扫描到这些字面量）
const TITLE_TEXT_BASE =
  'inline-block transition duration-[600ms] ease-[cubic-bezier(0.22,0.68,0.2,1)]'

const name = ref('')
const time = ref('Listening for Time event...')
const toastVisible = ref(false)

const titleNameRef = useTemplateRef<HTMLElement>('titleNameRef')
const resultRef = useTemplateRef<HTMLElement>('resultRef')
let toastTimer: ReturnType<typeof setTimeout>

// Crossfade the framework word in the heading ("Wails + Vue") to the name the
// user entered ("Wails + <name>"): the old word fades out while the new one
// fades in over the same spot.
function swapTitleName(newName: string) {
  const titleNameElement = titleNameRef.value
  if (!titleNameElement) {
    return
  }
  const current = titleNameElement.querySelector('[data-title-text]:not([data-outgoing])')
  if (!current || current.textContent === newName) {
    return
  }
  const incoming = document.createElement('span')
  incoming.dataset.titleText = ''
  incoming.className = `${TITLE_TEXT_BASE} absolute top-0 left-0 translate-y-[0.3em] opacity-0`
  incoming.textContent = newName
  current.setAttribute('data-outgoing', '')
  titleNameElement.appendChild(incoming)
  // Force a reflow so the transitions run from the starting state.
  void incoming.offsetWidth
  incoming.classList.remove('translate-y-[0.3em]', 'opacity-0')
  current.classList.add('-translate-y-[0.3em]', 'opacity-0')
  current.addEventListener(
    'transitionend',
    () => {
      current.remove()
    },
    { once: true },
  )
}

// Pop the toast with the message Go returned, then auto-dismiss it.
function showToast(message: string) {
  if (!resultRef.value) {
    return
  }
  resultRef.value.innerText = message
  toastVisible.value = true
  clearTimeout(toastTimer)
  toastTimer = setTimeout(() => {
    toastVisible.value = false
  }, 4000)
}

const doGreet = () => {
  const n = name.value || 'anonymous'
  swapTitleName(n)
  GreetService.Greet(n).then(showToast).catch(console.error)
}

onMounted(() => {
  Events.On('time', (timeValue: { data: string }) => {
    // On a narrow screen the full RFC1123 stamp is too wide for the footer, so
    // show just the clock time there (matching the CSS breakpoint).
    const full = timeValue.data
    const compact = (full.match(/\d{1,2}:\d{2}:\d{2}/) || [full])[0]
    time.value = window.matchMedia('(max-width: 640px)').matches ? compact : full
  })
  // Wire up data-wml-openURL links (logos + footer "Docs" link).
  WML.Reload()
})
</script>

<template>
  <div class="flex flex-1 flex-col">
    <section
      class="flex w-full max-w-[540px] flex-1 flex-col justify-center text-left max-sm:items-center max-sm:text-center"
    >
      <header class="mb-[2.618rem] flex items-center gap-4">
        <a
          class="inline-flex cursor-pointer items-center justify-center transition hover:-translate-y-0.5 hover:drop-shadow-[0_0_1em_rgba(255,77,77,0.45)]"
          data-wml-openURL="https://v3.wails.io"
          aria-label="Wails website"
        >
          <img src="/wails.png" class="block h-[4.236rem] w-auto object-contain" alt="Wails logo" />
        </a>
        <a
          class="inline-flex cursor-pointer items-center justify-center transition hover:-translate-y-0.5 hover:drop-shadow-[0_0_1em_rgba(255,77,77,0.45)]"
          data-wml-openURL="https://vuejs.org/"
          aria-label="Vue"
        >
          <img src="/vue.svg" class="block h-[3.33rem] w-auto object-contain" alt="Vue logo" />
        </a>
      </header>

      <h1
        class="m-0 mb-4 max-w-full text-[clamp(2.5rem,7.5vw,3.7rem)] leading-[1.05] font-extrabold tracking-[-0.02em] break-words"
      >
        <span
          class="bg-gradient-to-br from-[#ff5a4d] to-[#ff2d72] bg-clip-text text-transparent max-sm:block"
          >Wails +</span
        >
        <span ref="titleNameRef" class="relative inline-block">
          <span data-title-text :class="TITLE_TEXT_BASE">Vue</span>
        </span>
      </h1>
      <p
        class="m-0 mb-[4.236rem] max-w-[32rem] text-[clamp(1.05rem,2.9vw,1.2rem)] leading-[1.55] text-muted"
      >
        Build beautiful cross-platform apps with Go and Vue.
      </p>

      <div class="w-[62%] max-sm:w-[86%]">
        <div
          class="flex w-full items-center gap-[7px] rounded-card border border-white/10 bg-glass py-1 pr-[5px] pl-[11px] backdrop-blur-md transition-colors focus-within:border-accent/55 max-sm:gap-1.5 max-sm:py-[3px] max-sm:pr-1 max-sm:pl-2.5"
        >
          <svg
            class="h-[23px] w-[23px] flex-none text-muted max-sm:h-[21px] max-sm:w-[21px]"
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
            aria-label="input"
            class="min-w-0 flex-1 border-none bg-transparent px-0.5 py-[5px] text-[16px] text-fg outline-none placeholder:text-muted/70"
            id="name"
            v-model="name"
            type="text"
            placeholder="Your name"
            autocomplete="off"
          />
          <button
            aria-label="greet-btn"
            class="inline-flex flex-none cursor-pointer items-center gap-[5px] rounded-lg bg-gradient-to-br from-[#ff5a4d] to-[#ff2d72] px-[15px] py-1.5 text-sm font-semibold text-white shadow-[0_6px_18px_rgba(255,45,114,0.35)] transition hover:shadow-[0_8px_24px_rgba(255,45,114,0.5)] active:scale-[0.97] max-sm:px-[13px] max-sm:py-[5px]"
            @click="doGreet"
          >
            Greet
            <svg
              class="h-[17px] w-[17px] max-sm:h-4 max-sm:w-4"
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

      <slot />
    </section>

    <hr class="m-0 w-full border-0 border-t border-white/10" />
    <footer
      class="grid w-full grid-cols-[1fr_auto_1fr] items-center pt-[11px] pr-2 pb-[max(11px,env(safe-area-inset-bottom))] text-[12.5px] text-muted max-sm:gap-1 max-sm:pb-[max(11px,env(safe-area-inset-bottom))] max-sm:text-[11px]"
    >
      <span class="inline-flex items-center gap-[7px] justify-self-start whitespace-nowrap">{{
        wailsVersion
      }}</span>
      <span class="inline-flex items-center gap-[7px] justify-self-center max-sm:gap-[5px]">
        <svg
          class="h-[19px] w-[19px] opacity-85 max-sm:h-[13px] max-sm:w-[13px]"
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
      <a
        class="inline-flex cursor-pointer items-center gap-[5px] justify-self-end whitespace-nowrap text-muted no-underline transition-colors hover:text-fg"
        data-wml-openURL="https://v3.wails.io"
        aria-label="Wails documentation"
        >Docs
        <svg
          class="h-[17px] w-[17px]"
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
    <div
      class="fixed top-[max(1.618rem,env(safe-area-inset-top))] right-[max(1.618rem,env(safe-area-inset-right))] z-20 inline-flex max-w-[min(86vw,420px)] flex-col items-start gap-[3px] rounded-[14px] border border-white/10 bg-[#0d111c]/72 px-4 py-[11px] text-[15px] leading-[1.45] text-fg shadow-[0_16px_44px_rgba(0,0,0,0.45)] backdrop-blur-xl transition duration-300 ease-out"
      :class="
        toastVisible ? 'translate-y-0 opacity-100' : 'pointer-events-none -translate-y-4 opacity-0'
      "
      id="toast"
      role="status"
      aria-live="polite"
    >
      <span class="text-[10.5px] font-bold tracking-[0.09em] text-muted uppercase">From Go</span>
      <span aria-label="result" class="min-w-0" id="result" ref="resultRef"></span>
    </div>
  </div>
</template>
