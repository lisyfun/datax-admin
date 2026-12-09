<template>
  <Sheet :open="visible" @update:open="onOpenChange">
    <SheetContent
      side="right"
      class="flex flex-col gap-0 p-0 data-[side=right]:w-full data-[side=right]:sm:max-w-[520px]"
    >
      <SheetHeader class="shrink-0 border-b border-border-strong/75 bg-table-header px-5 py-4">
        <SheetTitle>Redis 连接管理</SheetTitle>
        <SheetDescription>切换、搜索、测试连接或新增 Redis 实例</SheetDescription>
      </SheetHeader>

      <div class="flex-1 space-y-4 overflow-y-auto p-5">
        <!-- 搜索与新增触发栏 -->
        <div class="flex items-center gap-2">
          <div class="relative flex-1">
            <Search
              class="pointer-events-none absolute left-2.5 top-1/2 size-4 -translate-y-1/2 text-muted-foreground"
            />
            <Input
              v-model="keyword"
              placeholder="按名称或地址搜索连接…"
              class="pl-8"
            />
          </div>
          <Button :variant="showCreate ? 'secondary' : 'default'" @click="toggleCreate">
            <X v-if="showCreate" class="size-4" />
            <Plus v-else class="size-4" />
            {{ showCreate ? '取消' : '新增连接' }}
          </Button>
        </div>

        <!-- 新增连接表单 -->
        <div
          v-if="showCreate"
          class="animate-in fade-in slide-in-from-top-1 space-y-3 rounded-none border border-border-strong/80 bg-surface-subtle/70 p-4"
        >
          <div class="flex items-center justify-between border-b border-border-strong/60 pb-2.5">
            <span class="text-xs font-semibold text-foreground">新增 Redis 实例</span>
            <span class="text-[11px] text-muted-foreground">默认端口 6379</span>
          </div>

          <div class="grid gap-3">
            <div class="space-y-1.5">
              <Label for="conn-name">连接名称</Label>
              <Input id="conn-name" v-model="form.name" placeholder="例如：生产缓存主库" class="bg-background" />
            </div>

            <div class="grid grid-cols-1 gap-3 sm:grid-cols-[1fr_108px]">
              <div class="space-y-1.5">
                <Label for="conn-host">主机地址</Label>
                <Input
                  id="conn-host"
                  v-model="form.host"
                  placeholder="127.0.0.1"
                  class="bg-background font-mono text-xs"
                />
              </div>
              <div class="space-y-1.5">
                <Label for="conn-port">端口</Label>
                <Input
                  id="conn-port"
                  type="number"
                  :min="1"
                  :max="65535"
                  :model-value="form.port"
                  class="bg-background font-mono text-xs tabular-nums"
                  @update:model-value="onPortInput"
                />
              </div>
            </div>

            <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
              <div class="space-y-1.5">
                <Label for="conn-username">用户名（可选）</Label>
                <Input
                  id="conn-username"
                  v-model="form.username"
                  placeholder="default"
                  class="bg-background font-mono text-xs"
                />
              </div>
              <div class="space-y-1.5">
                <Label for="conn-password">密码（可选）</Label>
                <div class="relative">
                  <Input
                    id="conn-password"
                    v-model="form.password"
                    :type="showPassword ? 'text' : 'password'"
                    placeholder="无密码可留空"
                    class="bg-background pr-8"
                  />
                  <button
                    type="button"
                    class="absolute right-2 top-1/2 flex size-5 -translate-y-1/2 items-center justify-center text-muted-foreground transition-colors hover:text-foreground"
                    :aria-label="showPassword ? '隐藏密码' : '显示密码'"
                    @click="showPassword = !showPassword"
                  >
                    <EyeOff v-if="showPassword" class="size-3.5" />
                    <Eye v-else class="size-3.5" />
                  </button>
                </div>
              </div>
            </div>

            <div class="flex flex-wrap items-end justify-between gap-3 pt-0.5">
              <div class="w-28 space-y-1.5">
                <Label for="conn-db">默认 DB</Label>
                <Input
                  id="conn-db"
                  type="number"
                  :min="0"
                  :max="15"
                  :model-value="form.db"
                  class="bg-background font-mono text-xs tabular-nums"
                  @update:model-value="onDbInput"
                />
              </div>
              <div class="flex h-8 items-center gap-2">
                <Switch id="conn-tls" v-model="form.use_tls" />
                <Label for="conn-tls" class="font-normal">启用 TLS 加密</Label>
              </div>
            </div>
          </div>

          <div class="flex justify-end gap-2 border-t border-border-strong/60 pt-3">
            <Button variant="outline" size="sm" @click="closeCreate">取消</Button>
            <Button size="sm" :disabled="creating" @click="create">
              <Loader2 v-if="creating" class="size-3.5 animate-spin" />
              保存连接
            </Button>
          </div>
        </div>

        <!-- 连接列表 -->
        <div class="divide-y divide-border/70 overflow-hidden rounded-none border border-border-strong/80 bg-card">
          <div
            v-for="c in list"
            :key="c.id"
            class="group flex flex-col gap-2.5 p-3.5 transition-colors duration-150 hover:bg-muted/40 sm:flex-row sm:items-center sm:justify-between"
            :class="store.currentConnId === c.id ? 'bg-primary/[0.04]' : ''"
          >
            <div class="flex min-w-0 flex-1 cursor-pointer items-start gap-2.5" @click="selectConnection(c.id)">
              <button
                type="button"
                class="mt-0.5 flex size-6 shrink-0 items-center justify-center rounded-none text-muted-foreground transition-colors hover:bg-muted hover:text-warning"
                :title="c.favorite ? '取消收藏' : '收藏连接'"
                :aria-label="c.favorite ? '取消收藏' : '收藏连接'"
                @click.stop="fav(c.id)"
              >
                <Star
                  class="size-3.5"
                  :class="c.favorite ? 'fill-warning text-warning' : ''"
                />
              </button>
              <div class="min-w-0 flex-1">
                <div class="flex flex-wrap items-center gap-1.5">
                  <span class="truncate text-sm font-medium text-foreground">{{ c.name }}</span>
                  <Badge v-if="store.currentConnId === c.id" variant="info" class="text-[10px]">
                    当前
                  </Badge>
                  <Badge v-if="c.use_tls" variant="success" class="font-mono text-[10px]">
                    TLS
                  </Badge>
                </div>
                <div class="mt-0.5 truncate font-mono text-xs tabular-nums text-muted-foreground">
                  {{ c.host }}:{{ c.port }} · DB{{ c.db }}
                </div>
              </div>
            </div>

            <div class="flex shrink-0 items-center gap-1 pl-8 sm:pl-0">
              <Button
                size="xs"
                variant="outline"
                :disabled="testingId === c.id"
                @click="test(c.id)"
              >
                <Loader2 v-if="testingId === c.id" class="size-3 animate-spin" />
                测试
              </Button>
              <Button
                size="icon-xs"
                variant="ghost"
                class="text-muted-foreground hover:bg-destructive/10 hover:text-destructive"
                title="删除连接"
                aria-label="删除连接"
                @click="remove(c.id)"
              >
                <Trash2 class="size-3.5" />
              </Button>
            </div>
          </div>

          <div v-if="!list.length">
            <EmptyState
              title="暂无 Redis 连接"
              description="点击右上角「新增连接」配置第一个 Redis 实例"
              compact
            >
              <template #icon>
                <Database class="size-5 text-muted-foreground" />
              </template>
            </EmptyState>
          </div>
        </div>
      </div>
    </SheetContent>
  </Sheet>

  <ConfirmDialog
    v-model:open="confirmDeleteOpen"
    title="删除连接"
    :description="`确定删除连接「${pendingDeleteName}」吗？此操作不可撤销。`"
    confirm-text="删除"
    destructive
    :loading="deleting"
    @confirm="confirmRemove"
  />
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { Database, Eye, EyeOff, Loader2, Plus, Search, Star, Trash2, X } from '@lucide/vue'
import { toast } from 'vue-sonner'
import { createConnection, deleteConnection, testConnection } from '@/api/redis'
import { useRedisStore } from '@/stores/redis'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { Switch } from '@/components/ui/switch'

const props = defineProps<{ visible: boolean }>()
const emit = defineEmits(['update:visible', 'refresh'])
const store = useRedisStore()
const keyword = computed({
  get: () => store.keyword,
  set: (value: string) => store.setKeyword(value),
})
const showCreate = ref(false)
const showPassword = ref(false)
const confirmDeleteOpen = ref(false)
const pendingDeleteId = ref<number | undefined>(undefined)
const pendingDeleteName = ref('')
const deleting = ref(false)
const creating = ref(false)
const testingId = ref<number | undefined>(undefined)

const list = computed(() => store.filtered())
const form = ref({ name: '', host: '', port: 6379, username: '', password: '', db: 0, use_tls: false })

function close() {
  emit('update:visible', false)
  showCreate.value = false
}
function onOpenChange(open: boolean) {
  if (!open) close()
}
function toggleCreate() {
  showCreate.value = !showCreate.value
}
function closeCreate() {
  showCreate.value = false
}

function selectConnection(id: number) {
  store.setCurrent(id)
  close()
}

function onPortInput(value: string | number) {
  const n = Number(value)
  form.value.port = Number.isNaN(n) ? 6379 : n
}
function onDbInput(value: string | number) {
  const n = Number(value)
  form.value.db = Number.isNaN(n) ? 0 : n
}

watch(
  () => props.visible,
  (visible) => {
    if (visible && !store.loaded) {
      store.fetchConnections()
    }
  },
)

async function test(id: number) {
  testingId.value = id
  try {
    await testConnection(id)
    toast.success('连接测试成功')
  } catch {
    toast.error('连接测试失败')
  } finally {
    testingId.value = undefined
  }
}

function remove(id: number) {
  const target = store.connections.find((c) => c.id === id)
  pendingDeleteId.value = id
  pendingDeleteName.value = target?.name || ''
  confirmDeleteOpen.value = true
}

async function confirmRemove() {
  if (pendingDeleteId.value === undefined) return
  deleting.value = true
  try {
    await deleteConnection(pendingDeleteId.value)
    confirmDeleteOpen.value = false
    toast.success('连接已删除')
    await store.fetchConnections(true)
    emit('refresh')
  } finally {
    deleting.value = false
    pendingDeleteId.value = undefined
  }
}

async function create() {
  if (!form.value.name.trim() || !form.value.host.trim()) {
    toast.warning('请填写连接名称和主机地址')
    return
  }
  creating.value = true
  try {
    await createConnection(form.value)
    form.value = { name: '', host: '', port: 6379, username: '', password: '', db: 0, use_tls: false }
    showCreate.value = false
    toast.success('连接创建成功')
    await store.fetchConnections(true)
    emit('refresh')
  } finally {
    creating.value = false
  }
}

function fav(id: number) {
  store.toggleFavorite(id)
}
</script>
