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
    :class="cn('sticky top-0 z-10 h-10 bg-surface-subtle px-3.5 text-left align-middle text-xs font-medium tracking-wide text-muted-foreground whitespace-nowrap [box-shadow:inset_0_-1px_0_var(--border)] [&:has([role=checkbox])]:pr-0', props.class)"
  >
    <slot />
  </th>
</template>
