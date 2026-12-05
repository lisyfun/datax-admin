<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { cn } from 'cn'

const props = defineProps<{
  class?: HTMLAttributes['class']
}>()
</script>

<template>
  <div
    data-slot="card-footer"
    :class="cn('shrink-0 bg-muted/35 rounded-b-xl border-t border-border/70 px-5 py-3.5 group-data-[size=sm]/card:px-3 group-data-[size=sm]/card:py-2.5 flex items-center', props.class)"
  >
    <slot />
  </div>
</template>
