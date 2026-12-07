<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { cn } from 'cn'

const props = defineProps<{
  class?: HTMLAttributes['class']
}>()
</script>

<template>
  <th
    data-slot="table-head"
    :class="cn('sticky top-0 z-10 h-9.5 bg-table-header px-3.5 text-left align-middle font-mono text-[11px] font-semibold tracking-[0.08em] uppercase text-foreground/80 whitespace-nowrap [box-shadow:inset_0_-1px_0_var(--border-strong)] [&:has([role=checkbox])]:pr-0', props.class)"
  >
    <slot />
  </th>
</template>
