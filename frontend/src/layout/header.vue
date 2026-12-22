<template>
  <div class="page-header p-1">
    <div class="header-left">
      <!-- <a class="logo">
        <img src="/wails.png">
        <span class="title">logo</span>
      </a> -->
      <vxe-link>中等尺寸</vxe-link>
    </div>
    <div class="header-middle">ddd</div>
    <div class="header-right">
      <vxe-color-picker
        v-model="currPrimaryColor"
        class="switch-primary-color"
        :colors="colorList"
        show-eye-dropper
        click-to-copy
      ></vxe-color-picker>
      <vxe-select
        v-model="currCompVScrollbar"
        class="link switch-vscrollbar"
        :options="vmScrollbarOptions"
      ></vxe-select>
      <vxe-select v-model="currCompSize" class="switch-size" :options="sizeOptions"></vxe-select>
      <vxe-radio-group v-model="currTheme" class="link switch-theme">
        <vxe-radio-button checked-value="light" icon="vxe-icon-sunny"></vxe-radio-button>
        <vxe-radio-button checked-value="dark" icon="vxe-icon-moon"></vxe-radio-button>
      </vxe-radio-group>

    </div>
  </div>
</template>

<script setup lang="ts">
defineOptions({
  name: 'LayoutHeader',
})
import { computed, ref } from 'vue'
import { useGlobalStore } from '@/stores/modules'
const globalStore = useGlobalStore()
const colorList = ref([
  '#409eff',
  '#29D2F8',
  '#31FC49',
  '#3FF2B3',
  '#B52DFE',
  '#FC3243',
  '#FA3077',
  '#D1FC44',
  '#FEE529',
  '#FA9A2C',
])

const currTheme = computed({
  get() {
    return globalStore.theme
  },
  set(name) {
    globalStore.setTheme(name)
  },
})

const currPrimaryColor = computed({
  get() {
    return globalStore.primaryColor
  },
  set(color) {
    globalStore.setPrimaryColor(color || '')
  },
})

const currCompSize = computed({
  get() {
    return globalStore.size
  },
  set(size) {
    globalStore.setSize(size)
  },
})

const currCompVScrollbar = computed({
  get() {
    return globalStore.scrollbar
  },
  set(isScrollbar) {
    globalStore.setScrollbar(isScrollbar)
  },
})

const vmScrollbarOptions = computed(() => {
  return [
    { label: '原生滚动条', value: false },
    { label: '虚拟滚动条', value: true },
  ]
})

const sizeOptions = computed(() => {
  return [
    { label: '特大', value: 'xlarge' },
    { label: '大', value: 'large' },
    { label: '默认', value: 'default' },
    { label: '中', value: 'medium' },
    { label: '小', value: 'small' },
    { label: '迷你', value: 'mini' },
  ]
})
</script>

<style lang="scss" scoped>
.page-header {
  display: flex;
  flex-direction: row;
  align-items: center;
  // min-height: 50px;
  border-bottom: 1px solid var(--vxe-ui-market-layout-border-color);
  .header-left,
  .header-right {
    display: flex;
    flex-direction: row;
    align-items: center;
    flex-shrink: 0;
  }
  .header-right {
    padding: 0;
  }
  .header-middle {
    flex-grow: 1;
  }
  .switch-vscrollbar {
    width: 110px;
  }
  .switch-size {
    width: 120px;
  }
  .switch-plugin,
  .switch-system,
  .switch-size,
  .switch-vscrollbar,
  .switch-primary-color,
  .system-menu-btn,
  .switch-theme,
  .switch-primary-color,
  .switch-size,
  .switch-lang-btn,
  .switch-lang,
  .switch-version,
  .switch-vscrollbar,
  .free-donation,
  .plugin-shopping,
  .git-btn {
    flex-shrink: 0;
    margin-left: 6px;
  }
  .plugin-shopping {
    position: relative;
    color: #333;
    padding: 2px 15px;
    border-radius: 15px;
    background-color: #f6ca9d;
    user-select: none;
    text-decoration: none;
    &:hover {
      text-decoration: underline;
    }
    &.unread {
      &::after {
        content: '';
        position: absolute;
        top: 2px;
        right: 8px;
        width: 6px;
        height: 6px;
        border-radius: 50%;
        background-color: red;
      }
    }
  }
}
.header-left {
  padding: 0;
  .logo {
    text-decoration: none;
    color: var(--vxe-ui-market-font-color);
    padding: 0 0.4em;
    font-weight: 700;
    font-size: 18px;
    padding: 0 8px;
    cursor: pointer;
    img {
      height: 20px;
      margin-right: 16px;
    }
    img,
    span {
      display: inline-block;
      vertical-align: middle;
    }
  }
}

@media screen and (min-width: 1400px) {
  .page-header {
    .switch-plugin,
    .switch-system,
    .switch-size,
    .switch-vscrollbar,
    .switch-primary-color {
      display: block;
    }
  }
}
@media screen and (min-width: 1700px) {
  .header-left {
    .pendant {
      display: block;
    }
  }
}
</style>
