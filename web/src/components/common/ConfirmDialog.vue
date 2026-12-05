<script setup lang="ts">
import { AlertTriangle, Loader2 } from '@lucide/vue'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'

withDefaults(
  defineProps<{
    open: boolean
    title: string
    description?: string
    confirmText?: string
    cancelText?: string
    destructive?: boolean
    loading?: boolean
  }>(),
  {
    description: '',
    confirmText: '确定',
    cancelText: '取消',
    destructive: false,
    loading: false,
  }
)

const emit = defineEmits<{
  (e: 'update:open', value: boolean): void
  (e: 'confirm'): void
}>()
</script>

<template>
  <Dialog :open="open" @update:open="emit('update:open', $event)">
    <DialogContent class="sm:max-w-md">
      <div class="flex items-start gap-3.5">
        <div
          v-if="destructive"
          class="flex size-9 shrink-0 items-center justify-center rounded-lg border border-destructive/25 bg-destructive/10 text-destructive"
        >
          <AlertTriangle class="size-4" />
        </div>
        <DialogHeader class="min-w-0 flex-1">
          <DialogTitle class="leading-snug">{{ title }}</DialogTitle>
          <DialogDescription v-if="description" class="leading-relaxed">
            {{ description }}
          </DialogDescription>
        </DialogHeader>
      </div>
      <DialogFooter>
        <Button variant="outline" :disabled="loading" @click="emit('update:open', false)">
          {{ cancelText }}
        </Button>
        <Button
          :variant="destructive ? 'destructive' : 'default'"
          :disabled="loading"
          @click="emit('confirm')"
        >
          <Loader2 v-if="loading" class="size-4 animate-spin" />
          {{ confirmText }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
