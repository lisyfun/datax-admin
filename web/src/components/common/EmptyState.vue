<script setup lang="ts">
import { Inbox } from '@lucide/vue'

withDefaults(
  defineProps<{
    title?: string
    description?: string
    compact?: boolean
  }>(),
  {
    title: '暂无数据',
    description: '',
    compact: false,
  }
)
</script>

<template>
  <div
    class="flex flex-col items-center justify-center text-center"
    :class="compact ? 'gap-2 py-8 px-4' : 'gap-2.5 py-14 px-6'"
  >
    <div
      class="flex items-center justify-center rounded-none border border-border-strong bg-card text-foreground shadow-xs"
      :class="compact ? 'size-9' : 'size-11'"
    >
      <slot name="icon">
        <Inbox :class="compact ? 'size-4' : 'size-5'" />
      </slot>
    </div>
    <div class="space-y-0.5">
      <p class="font-mono font-semibold tracking-[0.04em] uppercase text-foreground" :class="compact ? 'text-[12.5px]' : 'text-[13px]'">
        {{ title }}
      </p>
      <p
        v-if="description"
        class="max-w-sm font-mono text-[11.5px] leading-relaxed text-muted-foreground"
      >
        {{ description }}
      </p>
    </div>
    <div v-if="$slots.action" class="mt-1">
      <slot name="action" />
    </div>
  </div>
</template>
