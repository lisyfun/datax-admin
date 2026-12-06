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
      class="flex items-center justify-center rounded-2xl border border-border/80 bg-card text-muted-foreground shadow-xs"
      :class="compact ? 'size-9' : 'size-11'"
    >
      <slot name="icon">
        <Inbox :class="compact ? 'size-4' : 'size-5'" />
      </slot>
    </div>
    <div class="space-y-0.5">
      <p class="font-medium text-foreground" :class="compact ? 'text-[13px]' : 'text-sm'">
        {{ title }}
      </p>
      <p
        v-if="description"
        class="max-w-sm text-xs leading-relaxed text-muted-foreground"
      >
        {{ description }}
      </p>
    </div>
    <div v-if="$slots.action" class="mt-1">
      <slot name="action" />
    </div>
  </div>
</template>
