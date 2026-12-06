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
    :class="cn('border-b border-border/65 transition-colors duration-150 hover:bg-table-row-hover data-[state=selected]:bg-primary/8 last:border-0 has-aria-expanded:bg-table-row-hover', props.class)"
  >
    <slot />
  </tr>
</template>
