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
    :class="cn('sticky top-0 z-10 h-10 bg-table-header px-3.5 text-left align-middle text-[11.5px] font-medium tracking-[0.02em] text-muted-foreground/90 whitespace-nowrap [box-shadow:inset_0_-1px_0_var(--border)] [&:has([role=checkbox])]:pr-0', props.class)"
  >
    <slot />
  </th>
</template>
