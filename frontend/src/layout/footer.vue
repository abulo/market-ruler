<template>
  <div>{{ time }}</div>
</template>

<script setup lang="ts">
defineOptions({
  name: 'LayoutFooter',
})
import { ref, onMounted } from 'vue'
import { Events, WML } from '@wailsio/runtime'
const time = ref('Listening for Time event...')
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

<!-- <style scoped></style> -->
