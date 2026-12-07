<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { cn } from 'cn'

const props = defineProps<{
  class?: HTMLAttributes['class']
}>()
</script>

<template>
  <tr
    data-slot="table-row"
    :class="cn('border-b border-border/80 transition-colors duration-100 hover:bg-table-row-hover data-[state=selected]:bg-industrial-signal/10 last:border-0 has-aria-expanded:bg-table-row-hover', props.class)"
  >
    <slot />
  </tr>
</template>
