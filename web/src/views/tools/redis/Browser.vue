<template>
  <div class="flex min-h-0 flex-1 flex-col lg:overflow-hidden">
    <Card class="flex min-h-0 flex-1 flex-col gap-0 overflow-hidden py-0">
      <!-- 顶部工作台工具栏 -->
      <div class="flex shrink-0 flex-col gap-2.5 border-b border-border-strong/75 bg-table-header px-3.5 py-2.5 xl:flex-row xl:items-center xl:justify-between">
        <!-- 连接与 DB 控制组 -->
        <div class="flex flex-wrap items-center gap-2">
          <Select
            :model-value="connId !== undefined ? String(connId) : undefined"
            @update:model-value="onConnSelect"
          >
            <SelectTrigger class="w-[196px] bg-background">
              <div class="flex min-w-0 items-center gap-2">
                <Database class="size-3.5 shrink-0 text-primary" />
                <SelectValue placeholder="选择 Redis 连接" />
              </div>
            </SelectTrigger>
            <SelectContent>
              <SelectItem v-for="c in connections" :key="c.id" :value="String(c.id)">
                {{ c.name }}
              </SelectItem>
            </SelectContent>
          </Select>

          <Select :model-value="String(db)" :disabled="!connId" @update:model-value="onDbSelect">
            <SelectTrigger class="w-[88px] bg-background font-mono text-xs tabular-nums">
              <SelectValue placeholder="DB" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem v-for="d in dbs" :key="d" :value="String(d)" class="font-mono text-xs tabular-nums">
                DB{{ d }}
              </SelectItem>
            </SelectContent>
          </Select>

          <Button variant="outline" @click="openConnDrawer">
            <Settings class="size-4" />
            管理连接
          </Button>
        </div>

        <!-- 筛选与视图模式控制组 -->
        <div class="flex flex-wrap items-center gap-2">
          <template v-if="!cliMode">
            <div class="relative w-full sm:w-[210px] lg:w-[236px]">
              <Search class="pointer-events-none absolute left-2.5 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
              <Input
                v-model="pattern"
                placeholder="筛选模式（如 * 或 user:*）"
                class="bg-background pl-8 font-mono text-xs"
                :disabled="!connId"
                @keyup.enter="() => loadKeys(false)"
              />
            </div>

            <Button variant="secondary" :disabled="!connId || loadingKeys" @click="() => loadKeys(false)">
              <Loader2 v-if="loadingKeys" class="size-4 animate-spin" />
              <Search v-else class="size-4" />
              搜索
            </Button>

            <Separator orientation="vertical" class="mx-0.5 hidden h-5 sm:block" />
          </template>

          <div class="inline-flex items-center rounded-none border border-border-strong/80 bg-background p-0.5">
            <Button
              :variant="!cliMode ? 'secondary' : 'ghost'"
              size="xs"
              class="h-7 rounded-none px-2.5 text-xs"
              @click="cliMode = false"
            >
              <KeyRound class="size-3.5" />
              键值浏览
            </Button>
            <Button
              :variant="cliMode ? 'secondary' : 'ghost'"
              size="xs"
              class="h-7 rounded-none px-2.5 text-xs"
              @click="cliMode = true"
            >
              <Terminal class="size-3.5" />
              命令行
            </Button>
          </div>

          <Button variant="outline" :disabled="!connId" @click="doExport">
            <Download class="size-4" />
            导出 JSON
          </Button>
        </div>
      </div>

      <!-- 主工作区内容 -->
      <CardContent class="flex min-h-0 flex-1 flex-col overflow-hidden p-0">
        <!-- 未选择连接空状态 -->
        <div v-if="!connId" class="flex flex-1 items-center justify-center p-6">
          <EmptyState
            title="尚未选择 Redis 连接"
            description="请先在连接管理中新增或选择一个 Redis 实例，即可浏览键值或运行命令行"
            compact
          >
            <template #icon>
              <Database class="size-5 text-muted-foreground" />
            </template>
            <template #action>
              <Button size="sm" @click="openConnDrawer">
                <Settings class="size-3.5" />
                管理连接
              </Button>
            </template>
          </EmptyState>
        </div>

        <!-- 命令行模式 -->
        <CommandConsole v-else-if="cliMode" :conn-id="connId" :db="db" class="min-h-0 flex-1" />

        <!-- 桌面 IDE 级主从分栏工作台 -->
        <div v-else class="flex min-h-0 flex-1 flex-col overflow-hidden lg:flex-row">
          <!-- 左栏：Key 列表与类型筛选 -->
          <aside
            class="flex min-h-[260px] flex-col overflow-hidden border-b border-border-strong/75 bg-card lg:min-h-0 lg:w-[360px] lg:shrink-0 lg:border-b-0 lg:border-r xl:w-[410px]"
          >
            <!-- 实例上下文栏 -->
            <div class="flex h-9 shrink-0 items-center justify-between gap-2 border-b border-border-strong/70 bg-surface-subtle/60 px-3 text-xs text-muted-foreground">
              <div class="flex min-w-0 items-center gap-1.5">
                <span v-if="currentConnection" class="code-inline max-w-[165px] truncate tabular-nums text-foreground">
                  {{ currentConnection.host }}:{{ currentConnection.port }}
                </span>
                <Badge variant="info" class="font-mono text-[10px] tabular-nums">DB{{ db }}</Badge>
                <span v-if="currentConnection?.use_tls" class="font-mono text-[10px] font-medium text-success">TLS</span>
              </div>
              <div class="flex shrink-0 items-center gap-1.5">
                <span class="font-mono text-[11px] tabular-nums">{{ filteredKeys.length }} / {{ pagination.total }}</span>
                <Button
                  variant="ghost"
                  size="icon-xs"
                  title="刷新键列表"
                  aria-label="刷新键列表"
                  :disabled="loadingKeys"
                  @click="() => loadKeys(false)"
                >
                  <RefreshCw class="size-3.5" :class="{ 'animate-spin': loadingKeys }" />
                </Button>
              </div>
            </div>

            <!-- 类型筛选胶囊条 -->
            <div class="flex shrink-0 items-center gap-1 overflow-x-auto border-b border-border-strong/70 bg-surface-subtle/30 px-2.5 py-1.5">
              <button
                v-for="tab in typeFilterTabs"
                :key="tab.value"
                type="button"
                class="inline-flex shrink-0 items-center gap-1 rounded-none px-2 py-0.5 font-mono text-[11px] transition-colors duration-150"
                :class="
                  activeTypeFilter === tab.value
                    ? 'bg-primary text-primary-foreground font-medium'
                    : 'text-muted-foreground hover:bg-muted hover:text-foreground'
                "
                @click="selectTypeFilter(tab.value)"
              >
                <span>{{ tab.label }}</span>
                <span
                  v-if="tab.count !== undefined"
                  class="tabular-nums opacity-75"
                  :class="activeTypeFilter === tab.value ? 'text-primary-foreground' : 'text-muted-foreground'"
                >
                  {{ tab.count }}
                </span>
              </button>
            </div>

            <!-- Key 滚动列表 -->
            <div class="min-h-0 flex-1 overflow-y-auto">
              <div v-if="loadingKeys" class="flex h-full min-h-[160px] items-center justify-center">
                <div class="inline-flex items-center gap-2 text-xs text-muted-foreground">
                  <Loader2 class="size-4 animate-spin" />
                  <span>正在扫描键列表…</span>
                </div>
              </div>

              <div v-else-if="!pagedFilteredKeys.length" class="flex h-full min-h-[180px] items-center justify-center p-4">
                <EmptyState
                  title="未匹配到键"
                  description="调整筛选模式或切换类型过滤后重试"
                  compact
                >
                  <template #icon>
                    <KeyRound class="size-4 text-muted-foreground" />
                  </template>
                </EmptyState>
              </div>

              <div v-else class="divide-y divide-border/50">
                <div
                  v-for="record in pagedFilteredKeys"
                  :key="record.key"
                  role="button"
                  tabindex="0"
                  class="group flex cursor-pointer items-center gap-2 border-l-2 px-3 py-2 transition-colors duration-150"
                  :class="
                    currentKey === record.key
                      ? 'border-l-primary bg-primary/[0.08] text-foreground'
                      : 'border-l-transparent hover:bg-muted/50'
                  "
                  @click="selectKey(record.key)"
                  @keydown.enter.prevent="selectKey(record.key)"
                >
                  <Badge
                    :variant="getRedisTypeVariant(record.type)"
                    class="w-[52px] shrink-0 justify-center px-1.5 font-mono text-[10px] uppercase"
                  >
                    {{ record.type || '-' }}
                  </Badge>
                  <span
                    class="min-w-0 flex-1 truncate font-mono text-xs"
                    :class="currentKey === record.key ? 'font-semibold text-primary' : 'font-medium text-foreground'"
                    :title="record.key"
                  >
                    {{ record.key }}
                  </span>
                  <button
                    type="button"
                    class="shrink-0 rounded-none p-0.5 text-muted-foreground opacity-0 transition-opacity hover:bg-muted hover:text-foreground group-hover:opacity-100"
                    title="复制 Key 名称"
                    aria-label="复制 Key 名称"
                    @click.stop="copyText(record.key, '已复制 Key 名称')"
                  >
                    <Copy class="size-3" />
                  </button>
                </div>
              </div>
            </div>

            <!-- 底部紧凑分页条 -->
            <div class="flex shrink-0 items-center justify-between gap-2 border-t border-border-strong/75 bg-table-header px-3 py-1.5 text-xs text-muted-foreground">
              <span class="font-mono text-[11px] tabular-nums">
                第 {{ pagination.current }} / {{ totalPages }} 页 · 共 {{ pagination.total }} 项
              </span>
              <div class="flex items-center gap-1">
                <Button
                  variant="outline"
                  size="icon-xs"
                  title="上一页"
                  aria-label="上一页"
                  :disabled="pagination.current <= 1"
                  @click="onPageChange(pagination.current - 1)"
                >
                  <ChevronLeft class="size-3.5" />
                </Button>
                <Button
                  variant="outline"
                  size="icon-xs"
                  title="下一页"
                  aria-label="下一页"
                  :disabled="pagination.current >= totalPages"
                  @click="onPageChange(pagination.current + 1)"
                >
                  <ChevronRight class="size-3.5" />
                </Button>
              </div>
            </div>
          </aside>

          <!-- 右栏：内联 Key 详情与值编辑器 -->
          <section class="flex min-h-[320px] min-w-0 flex-1 flex-col overflow-hidden bg-card lg:min-h-0">
            <div v-if="!currentKey" class="flex flex-1 items-center justify-center p-6">
              <EmptyState
                title="选择左侧 Key 查看与编辑"
                description="点击左侧任意键即可在此实时编辑键值、格式化 JSON、调整 TTL 或执行重命名/复制/移动"
                compact
              >
                <template #icon>
                  <KeyRound class="size-5 text-muted-foreground" />
                </template>
              </EmptyState>
            </div>

            <template v-else>
              <!-- 选中 Key 标题与操作栏 -->
              <div class="flex shrink-0 flex-wrap items-center justify-between gap-2 border-b border-border-strong/75 bg-table-header/70 px-4 py-2.5">
                <div class="flex min-w-0 flex-1 items-center gap-2">
                  <Badge
                    :variant="getRedisTypeVariant(selectedType)"
                    class="shrink-0 font-mono text-[11px] uppercase"
                  >
                    {{ selectedType || '-' }}
                  </Badge>
                  <span
                    class="min-w-0 truncate font-mono text-sm font-semibold text-foreground"
                    :title="currentKey"
                  >
                    {{ currentKey }}
                  </span>
                  <Button
                    variant="ghost"
                    size="icon-xs"
                    title="复制 Key 名称"
                    aria-label="复制 Key 名称"
                    @click="copyText(currentKey, '已复制 Key 名称')"
                  >
                    <Copy class="size-3.5" />
                  </Button>
                </div>

                <div class="flex shrink-0 flex-wrap items-center gap-1">
                  <Button variant="ghost" size="xs" title="重命名 Key" @click="openRename(currentKey)">
                    <Pencil class="size-3.5" />
                    <span class="hidden xl:inline">重命名</span>
                  </Button>
                  <Button variant="ghost" size="xs" title="复制 Key" @click="openCopy(currentKey)">
                    <Copy class="size-3.5" />
                    <span class="hidden xl:inline">复制</span>
                  </Button>
                  <Button variant="ghost" size="xs" title="移动到其他 DB" @click="openMove(currentKey)">
                    <ArrowRightLeft class="size-3.5" />
                    <span class="hidden xl:inline">移动</span>
                  </Button>
                  <Button
                    variant="ghost"
                    size="icon-xs"
                    title="刷新键值"
                    aria-label="刷新键值"
                    :disabled="loadingDetail"
                    @click="loadSelectedKey(currentKey)"
                  >
                    <RefreshCw class="size-3.5" :class="{ 'animate-spin': loadingDetail }" />
                  </Button>
                  <Separator orientation="vertical" class="mx-0.5 h-4" />
                  <Button variant="destructive-soft" size="xs" @click="confirmDeleteKeyOpen = true">
                    <Trash2 class="size-3.5" />
                    删除
                  </Button>
                </div>
              </div>

              <!-- TTL 与编辑器控制条 -->
              <div class="flex shrink-0 flex-wrap items-center justify-between gap-2 border-b border-border-strong/70 bg-surface-subtle/60 px-4 py-2">
                <div class="flex flex-wrap items-center gap-2">
                  <Badge variant="neutral" class="gap-1 font-mono text-[11px] tabular-nums">
                    <Clock class="size-3" />
                    TTL: {{ selectedTtlText }}
                  </Badge>
                  <div class="flex items-center gap-1.5">
                    <Input
                      type="number"
                      :min="-1"
                      :model-value="selectedTtlInput ?? ''"
                      placeholder="秒（-1 永久）"
                      class="h-7 w-[118px] bg-background font-mono text-xs tabular-nums"
                      @update:model-value="onSelectedTtlInput"
                      @keyup.enter="applySelectedTTL"
                    />
                    <Button
                      variant="outline"
                      size="xs"
                      :disabled="selectedTtlInput === undefined"
                      @click="applySelectedTTL"
                    >
                      应用 TTL
                    </Button>
                  </div>
                </div>

                <div class="flex flex-wrap items-center gap-1.5">
                  <span class="font-mono text-[11px] tabular-nums text-muted-foreground">
                    {{ selectedValue.length }} 字符
                  </span>
                  <Button variant="ghost" size="xs" @click="formatSelectedJson">
                    <Braces class="size-3" />
                    格式化 JSON
                  </Button>
                  <Button
                    variant="ghost"
                    size="xs"
                    :disabled="!selectedValue"
                    @click="copyText(selectedValue, '已复制键值')"
                  >
                    <Copy class="size-3" />
                    复制值
                  </Button>
                  <Button size="xs" :disabled="savingKey || loadingDetail" @click="saveSelectedKey">
                    <Loader2 v-if="savingKey" class="size-3 animate-spin" />
                    <Save v-else class="size-3" />
                    保存修改
                  </Button>
                </div>
              </div>

              <!-- 全高键值编辑区 -->
              <div class="relative flex min-h-0 flex-1 flex-col overflow-hidden p-3.5">
                <div
                  v-if="loadingDetail"
                  class="flex flex-1 items-center justify-center text-xs text-muted-foreground"
                >
                  <Loader2 class="mr-2 size-4 animate-spin" />
                  正在读取键值…
                </div>
                <Textarea
                  v-else
                  v-model="selectedValue"
                  spellcheck="false"
                  placeholder="键值内容"
                  class="h-full min-h-0 flex-1 resize-none overflow-y-auto bg-surface-subtle/35 font-mono text-[13px] leading-relaxed text-foreground field-sizing-fixed dark:bg-[#0d1017]"
                />
              </div>
            </template>
          </section>
        </div>
      </CardContent>
    </Card>

    <ConfirmDialog
      v-model:open="confirmDeleteKeyOpen"
      title="删除 Key"
      :description="`确定删除 Key「${currentKey}」吗？此操作不可撤销。`"
      confirm-text="删除"
      destructive
      @confirm="deleteSelectedKey"
    />

    <Dialog :open="renameVisible" @update:open="(v) => (renameVisible = v)">
      <DialogContent class="sm:max-w-[440px]">
        <DialogHeader>
          <DialogTitle>重命名 Key</DialogTitle>
          <DialogDescription>将当前 Key 重命名为新的键名</DialogDescription>
        </DialogHeader>
        <div class="space-y-3">
          <div class="space-y-1.5">
            <Label class="text-xs text-muted-foreground">当前 Key</Label>
            <div class="code-inline block truncate py-1.5">{{ currentKey }}</div>
          </div>
          <div class="space-y-1.5">
            <Label for="rename-to">新 Key 名称</Label>
            <Input
              id="rename-to"
              v-model="renameTo"
              placeholder="输入新的 Key 名称"
              class="font-mono text-xs"
              @keyup.enter="doRename"
            />
          </div>
        </div>
        <DialogFooter>
          <Button variant="outline" @click="renameVisible = false">取消</Button>
          <Button @click="doRename">确认重命名</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <Dialog :open="copyVisible" @update:open="(v) => (copyVisible = v)">
      <DialogContent class="sm:max-w-[440px]">
        <DialogHeader>
          <DialogTitle>复制 Key</DialogTitle>
          <DialogDescription>将当前 Key 的数据复制到目标 Key（可选跨 DB）</DialogDescription>
        </DialogHeader>
        <div class="space-y-3">
          <div class="space-y-1.5">
            <Label class="text-xs text-muted-foreground">源 Key</Label>
            <div class="code-inline block truncate py-1.5">{{ currentKey }}</div>
          </div>
          <div class="space-y-1.5">
            <Label for="copy-to">目标 Key</Label>
            <Input id="copy-to" v-model="copyTo" placeholder="目标 Key 名称" class="font-mono text-xs" />
          </div>
          <div class="space-y-1.5">
            <Label for="copy-db">目标 DB（可选）</Label>
            <Input
              id="copy-db"
              type="number"
              :min="0"
              :model-value="copyDb ?? ''"
              placeholder="留空默认当前 DB"
              class="font-mono text-xs tabular-nums"
              @update:model-value="onCopyDbInput"
            />
          </div>
          <div class="flex items-center gap-2 pt-1">
            <Switch id="copy-replace" v-model="copyReplace" />
            <Label for="copy-replace" class="font-normal">覆盖已存在的目标 Key</Label>
          </div>
        </div>
        <DialogFooter>
          <Button variant="outline" @click="copyVisible = false">取消</Button>
          <Button @click="doCopy">确认复制</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <Dialog :open="moveVisible" @update:open="(v) => (moveVisible = v)">
      <DialogContent class="sm:max-w-[420px]">
        <DialogHeader>
          <DialogTitle>移动 Key</DialogTitle>
          <DialogDescription>将当前 Key 迁移至指定目标 DB</DialogDescription>
        </DialogHeader>
        <div class="space-y-3">
          <div class="space-y-1.5">
            <Label class="text-xs text-muted-foreground">当前 Key</Label>
            <div class="code-inline block truncate py-1.5">{{ currentKey }}</div>
          </div>
          <div class="space-y-1.5">
            <Label for="move-db">目标 DB</Label>
            <Input
              id="move-db"
              type="number"
              :min="0"
              :model-value="moveDb"
              placeholder="输入目标 DB 编号"
              class="font-mono text-xs tabular-nums"
              @update:model-value="onMoveDbInput"
            />
          </div>
        </div>
        <DialogFooter>
          <Button variant="outline" @click="moveVisible = false">取消</Button>
          <Button @click="doMove">确认移动</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <ConnectionDrawer v-model:visible="connDrawerVisible" @refresh="onConnectionsRefreshed" />
  </div>
</template>

<script setup lang="ts">
import { ref, watch, reactive, computed, onUnmounted } from 'vue'
import { toast } from 'vue-sonner'
import {
  ArrowRightLeft,
  Braces,
  ChevronLeft,
  ChevronRight,
  Clock,
  Copy,
  Database,
  Download,
  KeyRound,
  Loader2,
  Pencil,
  RefreshCw,
  Save,
  Search,
  Settings,
  Terminal,
  Trash2,
} from '@lucide/vue'
import ConnectionDrawer from './ConnectionDrawer.vue'
import CommandConsole from './CommandConsole.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Separator } from '@/components/ui/separator'
import { Switch } from '@/components/ui/switch'
import { Textarea } from '@/components/ui/textarea'
import { useRedisStore } from '@/stores/redis'
import {
  listKeys,
  getKey,
  setKey,
  deleteKey,
  getTTL,
  setTTL,
  renameKey,
  copyKey,
  moveKey,
  exportKeys,
  selectDb,
  countKeys,
} from '@/api/redis'

const store = useRedisStore()
const connections = computed(() => store.connections)
const connId = ref<number | undefined>(store.currentConnId)
const currentConnection = computed(() => connections.value.find((c) => c.id === connId.value))
const pattern = ref<string>('')
const activeTypeFilter = ref<string>('all')
const keys = ref<{ key: string; type: string }[]>([])
const cursor = ref<number>(0)
const nextCursor = ref<number>(0)
const cursorStack = ref<number[]>([])
const loadingKeys = ref(false)
const pagination = reactive({
  total: 0,
  current: 1,
  pageSize: 20,
  showTotal: true,
  showJumper: true,
  showPageSize: true,
  pageSizeOptions: [10, 20, 50, 100],
})

const currentKey = ref('')
const selectedType = ref('')
const selectedValue = ref('')
const selectedTtl = ref<number | undefined>(undefined)
const selectedTtlInput = ref<number | undefined>(undefined)
const loadingDetail = ref(false)
const savingKey = ref(false)
const confirmDeleteKeyOpen = ref(false)

let listRequestSeq = 0
let detailRequestSeq = 0
let isUnmounted = false
const keyTypeCache = new Map<string, string>()

function getKeyCacheId(targetConnId: number, targetDb: number, key: string) {
  return `${targetConnId}:${targetDb}:${key}`
}

const connDrawerVisible = ref(false)
const dbs = Array.from({ length: 16 }, (_, i) => i)
const db = ref<number>(0)
const cliMode = ref(false)
const renameVisible = ref(false)
const copyVisible = ref(false)
const moveVisible = ref(false)
const renameTo = ref('')
const copyTo = ref('')
const copyDb = ref<number | undefined>(undefined)
const copyReplace = ref(false)
const moveDb = ref<number>(0)

const typeFilterTabs = computed(() => {
  const activeCount = keys.value.length
  return [
    { value: 'all', label: 'ALL', count: activeTypeFilter.value === 'all' ? activeCount : undefined },
    { value: 'string', label: 'STR', count: activeTypeFilter.value === 'string' ? activeCount : undefined },
    { value: 'hash', label: 'HASH', count: activeTypeFilter.value === 'hash' ? activeCount : undefined },
    { value: 'list', label: 'LIST', count: activeTypeFilter.value === 'list' ? activeCount : undefined },
    { value: 'set', label: 'SET', count: activeTypeFilter.value === 'set' ? activeCount : undefined },
    { value: 'zset', label: 'ZSET', count: activeTypeFilter.value === 'zset' ? activeCount : undefined },
  ]
})

const filteredKeys = computed(() => keys.value)

const totalPages = computed(() => {
  const total = Math.max(pagination.total, filteredKeys.value.length)
  return Math.max(1, Math.ceil(total / pagination.pageSize))
})

const pagedFilteredKeys = computed(() => {
  const start = (pagination.current - 1) * pagination.pageSize
  return filteredKeys.value.slice(start, start + pagination.pageSize)
})

const selectedTtlText = computed(() => {
  if (selectedTtl.value === undefined || selectedTtl.value === null || !Number.isFinite(selectedTtl.value)) {
    return '—'
  }
  return selectedTtl.value === -1 ? '永久' : `${selectedTtl.value}s`
})

function openConnDrawer() {
  connDrawerVisible.value = true
}

function onConnSelect(value: unknown) {
  connId.value = value === undefined || value === null || value === '' ? undefined : Number(value)
  onConnChange()
}

function onDbSelect(value: unknown) {
  db.value = Number(value)
  onDbChange(db.value)
}

function onCopyDbInput(value: string | number) {
  const n = Number(value)
  copyDb.value = value === '' || Number.isNaN(n) ? undefined : n
}

function onMoveDbInput(value: string | number) {
  const n = Number(value)
  moveDb.value = Number.isNaN(n) ? 0 : n
}

function onSelectedTtlInput(value: string | number) {
  const n = Number(value)
  selectedTtlInput.value = value === '' || Number.isNaN(n) ? undefined : n
}

function resetKeyState() {
  cursor.value = 0
  nextCursor.value = 0
  cursorStack.value = []
  keys.value = []
  pagination.current = 1
  pagination.total = 0
  currentKey.value = ''
  selectedType.value = ''
  selectedValue.value = ''
  selectedTtl.value = undefined
  selectedTtlInput.value = undefined
}

async function fetchConnections() {
  await store.fetchConnections()
  if (isUnmounted) return
  connId.value = store.currentConnId
  if (connId.value) {
    pattern.value = '*'
    await loadKeys(false)
  } else {
    resetKeyState()
  }
}

async function onConnectionsRefreshed() {
  const nextId = store.currentConnId
  if (nextId !== connId.value) {
    connId.value = nextId
    db.value = 0
    if (connId.value) {
      pattern.value = '*'
      await loadKeys(false)
    } else {
      listRequestSeq++
      detailRequestSeq++
      resetKeyState()
    }
  }
}

async function selectTypeFilter(type: string) {
  if (activeTypeFilter.value === type) return
  activeTypeFilter.value = type
  if (connId.value) {
    await loadKeys(false)
  }
}

async function loadSelectedKey(keyName: string) {
  if (!connId.value || !keyName) return
  const seq = ++detailRequestSeq
  const targetConnId = connId.value
  const targetDb = db.value
  loadingDetail.value = true
  try {
    const { data } = await getKey({ conn_id: targetConnId, db: targetDb, key: keyName })
    if (isUnmounted || seq !== detailRequestSeq || connId.value !== targetConnId || db.value !== targetDb) {
      return
    }
    const resolvedType = data.type || ''
    selectedType.value = resolvedType
    if (resolvedType) {
      keyTypeCache.set(getKeyCacheId(targetConnId, targetDb, keyName), resolvedType)
      const listItem = keys.value.find((item) => item.key === keyName)
      if (listItem) {
        listItem.type = resolvedType
      }
    }
    if (resolvedType === 'string') {
      selectedValue.value = data.value ?? ''
    } else {
      selectedValue.value = JSON.stringify(data.value, null, 2)
    }
    try {
      const { data: t } = await getTTL({ conn_id: targetConnId, db: targetDb, key: keyName })
      if (isUnmounted || seq !== detailRequestSeq || connId.value !== targetConnId || db.value !== targetDb) {
        return
      }
      const rawTtl = t?.ttl
      selectedTtl.value = typeof rawTtl === 'number' && Number.isFinite(rawTtl) ? rawTtl : undefined
      selectedTtlInput.value = selectedTtl.value
    } catch {
      if (isUnmounted || seq !== detailRequestSeq || connId.value !== targetConnId || db.value !== targetDb) {
        return
      }
      selectedTtl.value = undefined
      selectedTtlInput.value = undefined
    }
  } finally {
    if (seq === detailRequestSeq) {
      loadingDetail.value = false
    }
  }
}

function selectKey(keyName: string) {
  currentKey.value = keyName
  loadSelectedKey(keyName)
}

async function loadKeys(next = false, expectedSeq?: number) {
  if (!connId.value) return
  const seq = next && expectedSeq !== undefined ? expectedSeq : ++listRequestSeq
  const targetConnId = connId.value
  const targetDb = db.value
  const targetType = activeTypeFilter.value === 'all' ? undefined : activeTypeFilter.value

  if (!next) {
    cursor.value = 0
    nextCursor.value = 0
    cursorStack.value = []
  }

  loadingKeys.value = true
  try {
    const pat = pattern.value && pattern.value.trim() ? pattern.value : '*'
    const { data } = await listKeys({
      conn_id: targetConnId,
      db: targetDb,
      pattern: pat,
      cursor: next ? nextCursor.value : 0,
      count: pagination.pageSize,
      type: targetType,
    })
    if (isUnmounted || seq !== listRequestSeq || connId.value !== targetConnId || db.value !== targetDb) {
      return
    }
    nextCursor.value = data.cursor
    const arr: string[] = data.keys || []
    const mapped = arr.map((k) => {
      const cacheId = getKeyCacheId(targetConnId, targetDb, k)
      if (targetType) {
        keyTypeCache.set(cacheId, targetType)
      }
      return { key: k, type: targetType || keyTypeCache.get(cacheId) || '' }
    })
    if (next) {
      const existing = new Set(keys.value.map((item) => item.key))
      const deduped = mapped.filter((item) => !existing.has(item.key))
      keys.value = keys.value.concat(deduped)
    } else {
      keys.value = mapped
      pagination.current = 1
      if (!targetType) {
        try {
          const { data: cnt } = await countKeys({ conn_id: targetConnId, db: targetDb, pattern: pat, batch: 200 })
          if (isUnmounted || seq !== listRequestSeq || connId.value !== targetConnId || db.value !== targetDb) {
            return
          }
          pagination.total = cnt.total || keys.value.length
        } catch {
          if (isUnmounted || seq !== listRequestSeq) return
          pagination.total = keys.value.length
        }
      } else {
        pagination.total = keys.value.length
      }
      if (keys.value.length > 0) {
        const stillExists = keys.value.some((k) => k.key === currentKey.value)
        const target = stillExists ? currentKey.value : keys.value[0].key
        currentKey.value = target
        await loadSelectedKey(target)
      } else {
        detailRequestSeq++
        currentKey.value = ''
        selectedType.value = ''
        selectedValue.value = ''
        selectedTtl.value = undefined
        selectedTtlInput.value = undefined
      }
    }
    if (!next && seq === listRequestSeq && !isUnmounted) {
      toast.success('已加载键列表')
    }
  } finally {
    if (seq === listRequestSeq) {
      loadingKeys.value = false
    }
  }
}

async function ensurePageData(page: number, size: number) {
  const seq = listRequestSeq
  const needed = page * size
  let guard = 10
  while (!isUnmounted && seq === listRequestSeq && keys.value.length < needed && nextCursor.value !== 0 && guard-- > 0) {
    cursorStack.value.push(cursor.value)
    cursor.value = nextCursor.value
    await loadKeys(true, seq)
  }
}

const onPageChange = async (current: number) => {
  if (current < 1 || current > totalPages.value) return
  pagination.current = current
  await ensurePageData(current, pagination.pageSize)
}

async function saveSelectedKey() {
  if (!connId.value || !currentKey.value) return
  savingKey.value = true
  try {
    let v: any = selectedValue.value
    if (selectedType.value !== 'string') {
      try {
        v = JSON.parse(selectedValue.value)
      } catch {
        /* 保持原值 */
      }
    }
    await setKey({
      conn_id: connId.value,
      db: db.value,
      type: selectedType.value,
      key: currentKey.value,
      value: v,
    })
    toast.success('保存成功')
  } finally {
    savingKey.value = false
  }
}

async function applySelectedTTL() {
  if (!connId.value || !currentKey.value || selectedTtlInput.value === undefined) return
  await setTTL({ conn_id: connId.value, db: db.value, key: currentKey.value, seconds: selectedTtlInput.value })
  selectedTtl.value = selectedTtlInput.value
  toast.success('TTL 已更新')
}

async function deleteSelectedKey() {
  if (!connId.value || !currentKey.value) return
  await deleteKey({ conn_id: connId.value, db: db.value, key: currentKey.value })
  confirmDeleteKeyOpen.value = false
  toast.success('删除成功')
  currentKey.value = ''
  await loadKeys(false)
}

function formatSelectedJson() {
  if (!selectedValue.value.trim()) return
  try {
    selectedValue.value = JSON.stringify(JSON.parse(selectedValue.value), null, 2)
    toast.success('已格式化 JSON')
  } catch {
    toast.warning('当前键值不是有效的 JSON 字符串')
  }
}

function openRename(k: string) {
  currentKey.value = k
  renameTo.value = `${k}-copy`
  renameVisible.value = true
}

function openCopy(k: string) {
  currentKey.value = k
  copyTo.value = `${k}-copy`
  copyVisible.value = true
}

function openMove(k: string) {
  currentKey.value = k
  moveDb.value = 1
  moveVisible.value = true
}

function getRedisTypeVariant(type?: string) {
  switch ((type || '').toLowerCase()) {
    case 'string':
      return 'info' as const
    case 'hash':
      return 'default' as const
    case 'list':
      return 'warning' as const
    case 'set':
      return 'success' as const
    case 'zset':
      return 'danger' as const
    default:
      return 'neutral' as const
  }
}

async function copyText(text: string, msg: string) {
  if (!text) return
  try {
    await navigator.clipboard.writeText(text)
    toast.success(msg)
  } catch {
    toast.error('复制失败')
  }
}

async function doRename() {
  if (!connId.value) return
  await renameKey({ conn_id: connId.value, db: db.value, key: currentKey.value, new_key: renameTo.value })
  renameVisible.value = false
  currentKey.value = renameTo.value
  toast.success('重命名成功')
  await loadKeys(false)
}

async function doCopy() {
  if (!connId.value) return
  await copyKey({
    conn_id: connId.value,
    db: db.value,
    key: currentKey.value,
    dest_key: copyTo.value,
    replace: copyReplace.value,
    dest_db: copyDb.value,
  })
  copyVisible.value = false
  toast.success('复制成功')
}

async function doMove() {
  if (!connId.value) return
  await moveKey({ conn_id: connId.value, db: db.value, key: currentKey.value, dest_db: moveDb.value })
  moveVisible.value = false
  currentKey.value = ''
  toast.success('移动成功')
  await loadKeys(false)
}

async function doExport() {
  if (!connId.value) return
  const { data } = await exportKeys({ conn_id: connId.value, db: db.value, pattern: pattern.value, count: 200 })
  const blob = new Blob([JSON.stringify(data.items || [], null, 2)], { type: 'application/json' })
  const a = document.createElement('a')
  a.href = URL.createObjectURL(blob)
  a.download = 'redis-export.json'
  a.click()
  URL.revokeObjectURL(a.href)
}

const onConnChange = async () => {
  listRequestSeq++
  detailRequestSeq++
  db.value = 0
  activeTypeFilter.value = 'all'
  resetKeyState()
  store.setCurrent(connId.value)
  if (connId.value) {
    pattern.value = pattern.value || '*'
    await loadKeys(false)
  }
}

const onDbChange = async (v: number) => {
  if (!connId.value) return
  const seq = ++listRequestSeq
  detailRequestSeq++
  activeTypeFilter.value = 'all'
  resetKeyState()
  const targetConnId = connId.value
  await selectDb(targetConnId, v)
  if (isUnmounted || seq !== listRequestSeq || connId.value !== targetConnId || db.value !== v) {
    return
  }
  await loadKeys(false)
}

watch(
  () => store.currentConnId,
  async (id) => {
    if (id !== connId.value) {
      listRequestSeq++
      detailRequestSeq++
      connId.value = id
      db.value = 0
      activeTypeFilter.value = 'all'
      resetKeyState()
      if (connId.value) {
        pattern.value = '*'
        await loadKeys(false)
      }
    }
  },
)

onUnmounted(() => {
  isUnmounted = true
  listRequestSeq++
  detailRequestSeq++
})

fetchConnections()
</script>
