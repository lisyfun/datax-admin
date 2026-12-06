<script setup lang="ts">
import { computed } from 'vue'
import { ChevronLeft, ChevronRight } from '@lucide/vue'
import { Button } from '@/components/ui/button'

const props = withDefaults(
  defineProps<{
    page: number
    pageSize: number
    total: number
    pageSizeOptions?: number[]
    showPageSize?: boolean
  }>(),
  {
    pageSizeOptions: () => [10, 20, 50, 100],
    showPageSize: true,
  }
)

const emit = defineEmits<{
  (e: 'update:page', value: number): void
  (e: 'update:pageSize', value: number): void
}>()

const totalPages = computed(() => Math.max(1, Math.ceil(props.total / props.pageSize)))
const canPrev = computed(() => props.page > 1)
const canNext = computed(() => props.page < totalPages.value)
const rangeStart = computed(() => (props.total === 0 ? 0 : (props.page - 1) * props.pageSize + 1))
const rangeEnd = computed(() => Math.min(props.total, props.page * props.pageSize))

function go(page: number) {
  if (page < 1 || page > totalPages.value || page === props.page) return
  emit('update:page', page)
}

function onPageSizeChange(event: Event) {
  const value = Number((event.target as HTMLSelectElement).value)
  if (value > 0 && value !== props.pageSize) {
    emit('update:pageSize', value)
  }
}
</script>

<template>
  <div
    class="flex shrink-0 flex-col gap-3 rounded-b-2xl border-t border-border/70 bg-table-header/60 px-4 py-2.5 text-xs sm:flex-row sm:items-center sm:justify-between"
  >
    <div class="flex flex-wrap items-center gap-3 text-muted-foreground tabular-nums">
      <span v-if="total > 0">
        第 <span class="font-medium text-foreground">{{ rangeStart }}–{{ rangeEnd }}</span> 条 · 共
        <span class="font-medium text-foreground">{{ total }}</span> 条
      </span>
      <span v-else>共 0 条</span>

      <label v-if="showPageSize" class="flex items-center gap-1.5">
        <span>每页</span>
        <select
          class="h-7 rounded-lg border border-input bg-card px-2 text-xs text-foreground shadow-xs tabular-nums transition-colors outline-none hover:border-foreground/25 focus-visible:border-ring focus-visible:ring-2 focus-visible:ring-ring/25 dark:bg-input/30"
          :value="pageSize"
          @change="onPageSizeChange"
        >
          <option v-for="size in pageSizeOptions" :key="size" :value="size">{{ size }}</option>
        </select>
        <span>条</span>
      </label>
    </div>

    <div class="flex items-center gap-1.5">
      <Button variant="outline" size="sm" :disabled="!canPrev" @click="go(page - 1)">
        <ChevronLeft class="size-3.5" />
        上一页
      </Button>
      <span
        class="inline-flex h-7 min-w-14 items-center justify-center rounded-lg border border-border/75 bg-card px-2.5 text-xs font-medium text-muted-foreground shadow-xs tabular-nums"
      >
        <span class="text-foreground">{{ page }}</span>
        <span class="mx-1 text-muted-foreground/60">/</span>
        <span>{{ totalPages }}</span>
      </span>
      <Button variant="outline" size="sm" :disabled="!canNext" @click="go(page + 1)">
        下一页
        <ChevronRight class="size-3.5" />
      </Button>
    </div>
  </div>
</template>
