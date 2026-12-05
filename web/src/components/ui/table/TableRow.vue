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
    :class="cn('border-b border-border/60 transition-colors duration-150 hover:bg-muted/40 data-[state=selected]:bg-primary/6 last:border-0 has-aria-expanded:bg-muted/45', props.class)"
  >
    <slot />
  </tr>
</template>
