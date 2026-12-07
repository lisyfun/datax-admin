<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { useVModel } from '@vueuse/core'
import { cn } from 'cn'

const props = defineProps<{
  class?: HTMLAttributes['class']
  defaultValue?: string | number
  modelValue?: string | number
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
  <textarea
    v-model="modelValue"
    data-slot="textarea"
    :class="cn('border-border-strong/75 bg-card dark:bg-surface-subtle hover:border-border-strong focus-visible:border-industrial-signal focus-visible:shadow-[2px_2px_0_0_var(--industrial-signal)] aria-invalid:border-destructive disabled:bg-muted/60 rounded-none border px-2.5 py-2 text-base transition-[border-color,box-shadow] md:text-sm flex field-sizing-content min-h-16 w-full outline-none placeholder:text-muted-foreground/75 disabled:cursor-not-allowed disabled:opacity-55', props.class)"
  />
</template>
