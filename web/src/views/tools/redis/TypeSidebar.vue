<template>
  <div class="flex flex-col overflow-hidden rounded-xl border border-border/80 bg-card">
    <div class="border-b border-border/70 bg-surface-subtle/60 px-3.5 py-2.5">
      <h3 class="text-xs font-semibold text-foreground">数据类型</h3>
    </div>
    <div class="p-2">
      <RadioGroup :model-value="current" class="gap-1" @update:model-value="onTypeChange">
        <label
          v-for="t in types"
          :key="t.value"
          :for="`type-${t.value}`"
          class="flex cursor-pointer items-center justify-between rounded-md px-2.5 py-1.5 text-xs transition-colors duration-150"
          :class="
            current === t.value
              ? 'bg-primary/10 font-medium text-primary'
              : 'text-muted-foreground hover:bg-muted/60 hover:text-foreground'
          "
        >
          <span class="flex items-center gap-2">
            <RadioGroupItem :id="`type-${t.value}`" :value="t.value" />
            <span class="font-mono uppercase">{{ t.label }}</span>
          </span>
        </label>
      </RadioGroup>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'

const emit = defineEmits(['change'])
const types = [
  { value: 'string', label: 'String' },
  { value: 'hash', label: 'Hash' },
  { value: 'list', label: 'List' },
  { value: 'set', label: 'Set' },
  { value: 'zset', label: 'ZSet' },
  { value: 'stream', label: 'Stream' },
]
const current = ref('string')
function onTypeChange(value: unknown) {
  current.value = String(value)
  emitType()
}
function emitType() {
  emit('change', current.value)
}
</script>
