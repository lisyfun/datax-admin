<template>
  <div class="flex flex-col overflow-hidden rounded-xl border border-border/80 bg-card">
    <div class="border-b border-border/70 bg-surface-subtle/60 p-2.5">
      <div class="relative">
        <Search
          class="pointer-events-none absolute left-2.5 top-1/2 size-3.5 -translate-y-1/2 text-muted-foreground"
        />
        <Input
          v-model="search"
          placeholder="搜索 Key（回车）"
          class="h-8 bg-background pl-8 font-mono text-xs"
          @keyup.enter="emitSearch"
        />
      </div>
    </div>

    <div class="max-h-[420px] divide-y divide-border/60 overflow-y-auto">
      <button
        v-for="k in flatKeys"
        :key="k"
        type="button"
        class="flex w-full items-center gap-2 px-3 py-2 text-left font-mono text-xs transition-colors duration-150 hover:bg-muted/60"
        :class="selectedKey === k ? 'bg-primary/10 font-medium text-primary' : 'text-foreground'"
        :title="k"
        @click="select(k)"
      >
        <KeyRound class="size-3 shrink-0 text-muted-foreground" />
        <span class="truncate">{{ k }}</span>
      </button>
      <div v-if="!flatKeys.length" class="p-4">
        <EmptyState title="暂无 Key" description="请检查当前筛选模式或切换数据库" compact>
          <template #icon>
            <KeyRound class="size-4 text-muted-foreground" />
          </template>
        </EmptyState>
      </div>
    </div>

    <div class="flex items-center justify-between gap-2 border-t border-border/70 bg-surface-subtle/40 px-3 py-2">
      <span class="font-mono text-[11px] tabular-nums text-muted-foreground">
        {{ flatKeys.length }} 项
      </span>
      <div class="flex items-center gap-1.5">
        <Button size="xs" variant="outline" :disabled="cursor === 0" @click="loadMore">
          <ChevronDown class="size-3" />
          加载更多
        </Button>
        <Button size="xs" variant="ghost" :disabled="cursor === 0" @click="loadAll">
          <Download class="size-3" />
          全部加载
        </Button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, watch, onMounted } from 'vue'
import { ChevronDown, Download, KeyRound, Search } from '@lucide/vue'
import { listKeys } from '@/api/redis'
import EmptyState from '@/components/common/EmptyState.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'

const props = defineProps<{ connId?: number; pattern?: string }>()
const emit = defineEmits(['select', 'search'])
const cursor = ref<number>(0)
const flatKeys = ref<string[]>([])
const search = ref('')
const selectedKey = ref('')

async function fetch(next = false) {
  if (!props.connId) return
  const { data } = await listKeys({
    conn_id: props.connId,
    pattern: props.pattern || '*',
    cursor: next ? cursor.value : 0,
    count: 200,
  })
  cursor.value = data.cursor
  const ks: string[] = data.keys || []
  flatKeys.value = next ? [...flatKeys.value, ...ks] : ks
}

function select(k: string) {
  selectedKey.value = k
  emit('select', k)
}
function loadMore() {
  fetch(true)
}
async function loadAll() {
  while (cursor.value !== 0) {
    await fetch(true)
  }
}
function emitSearch() {
  emit('search', search.value)
}

watch(
  () => [props.connId, props.pattern],
  () => {
    cursor.value = 0
    fetch(false)
  },
)
onMounted(() => fetch(false))
</script>
