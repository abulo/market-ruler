<script setup lang="ts">
/**
 * 应用根组件：仅作为最外层容器，把页面主体交给 HelloWorld。
 *
 * 演示性交互全部收敛在 HelloWorld 内部，后续替换为真实业务视图时
 * 只需改动此处的子组件，不影响入口挂载逻辑。
 */
import HelloWorld from '@/components/HelloWorld.vue'
</script>

<template>
  <!-- 单视图入口；接入路由后此处改为 <RouterView /> -->
  <HelloWorld />
</template>
