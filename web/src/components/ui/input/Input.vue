<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { useVModel } from '@vueuse/core'
import { cn } from 'cn'

const props = defineProps<{
  defaultValue?: string | number
  modelValue?: string | number
  class?: HTMLAttributes['class']
}>()

const emits = defineEmits<{
  (e: 'update:modelValue', payload: string | number): void
}>()

const modelValue = useVModel(props, 'modelValue', emits, {
  passive: true,
  defaultValue: props.defaultValue,
})
</script>

<template>
  <input
    v-model="modelValue"
    data-slot="input"
    :class="cn(
      'bg-card dark:bg-surface-subtle border-border-strong/75 hover:border-border-strong focus-visible:border-industrial-signal focus-visible:shadow-[2px_2px_0_0_var(--industrial-signal)] aria-invalid:border-destructive aria-invalid:shadow-[2px_2px_0_0_var(--destructive)] disabled:bg-muted/60 h-8 rounded-none border px-2.5 py-1 text-base transition-[border-color,box-shadow] file:h-6 file:text-sm file:font-medium md:text-sm w-full min-w-0 outline-none file:inline-flex file:border-0 file:bg-transparent file:text-foreground placeholder:text-muted-foreground/75 disabled:pointer-events-none disabled:cursor-not-allowed disabled:opacity-55',
      props.class,
    )"
  >
</template>
