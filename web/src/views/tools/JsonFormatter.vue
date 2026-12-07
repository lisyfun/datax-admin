<template>
  <div class="flex h-full min-h-0 flex-1 flex-col gap-4 lg:overflow-hidden">
    <PageHeader title="JSON 格式化" description="支持实时语法校验、树形检索、格式化压缩与本地文件导入导出" class="shrink-0">
      <template #badge>
        <Badge v-if="isValidJson" variant="success" class="gap-1">
          <CircleCheck class="size-3" />
          有效 JSON
        </Badge>
        <Badge v-else-if="jsonContent && !isValidJson" variant="danger" class="gap-1">
          <CircleX class="size-3" />
          语法错误
        </Badge>
        <span
          v-if="jsonStats.size"
          class="font-mono text-xs tabular-nums text-muted-foreground"
        >
          {{ jsonStats.lines }} 行 · {{ jsonStats.size }} 字符
        </span>
      </template>
      <template #actions>
        <Button variant="outline" :disabled="!jsonContent" @click="compressJson">
          <Minimize2 class="size-4" />
          压缩
        </Button>
        <Button variant="outline" :disabled="!jsonContent" @click="copyContent">
          <Copy class="size-4" />
          复制
        </Button>
        <Button variant="outline" :disabled="!jsonContent" @click="clearContent">
          <Trash2 class="size-4" />
          清空
        </Button>
        <Button :disabled="!jsonContent" @click="formatJson">
          <Braces class="size-4" />
          格式化
        </Button>
      </template>
    </PageHeader>

    <!-- 分栏工作台 -->
    <Card class="flex min-h-0 flex-1 flex-col gap-0 overflow-hidden py-0">
      <div class="main-content relative flex min-h-0 flex-1 flex-col overflow-hidden md:flex-row">
        <!-- 左侧编辑器 -->
        <div
          class="editor-panel flex min-h-0 flex-col overflow-hidden max-md:h-1/2 max-md:w-full! max-md:border-b max-md:border-border-strong/75"
          :class="{ 'bg-primary/[0.03]': isDraggingFile }"
          :style="{ width: leftWidth + '%' }"
          @dragover.prevent="isDraggingFile = true"
          @dragleave.prevent="isDraggingFile = false"
          @drop.prevent="handleFileDrop"
        >
          <div class="flex h-11 shrink-0 items-center justify-between gap-2 overflow-hidden border-b border-border-strong/75 bg-table-header px-3.5">
            <div class="flex min-w-0 shrink-0 items-center gap-2">
              <Code class="size-3.5 shrink-0 text-muted-foreground" />
              <span class="whitespace-nowrap text-xs font-medium text-foreground">源码输入</span>
            </div>
            <div class="flex shrink-0 items-center gap-1">
              <Button variant="ghost" size="xs" @click="loadSample">
                <Braces class="size-3" />
                示例
              </Button>
              <Button variant="ghost" size="xs" @click="uploadFile">
                <Upload class="size-3" />
                上传
              </Button>
              <Button variant="ghost" size="xs" :disabled="!isValidJson" @click="downloadFile">
                <Download class="size-3" />
                下载
              </Button>
            </div>
          </div>

          <div class="relative flex min-h-0 flex-1 flex-col overflow-hidden">
            <Textarea
              v-model="jsonContent"
              placeholder="在此输入、粘贴或拖入 .json 文件…"
              spellcheck="false"
              class="h-full min-h-0 flex-1 resize-none overflow-y-auto rounded-none border-0 bg-surface-subtle/30 px-4 py-3.5 font-mono text-[13px] leading-relaxed text-foreground shadow-none field-sizing-fixed placeholder:text-muted-foreground/60 focus-visible:border-0 focus-visible:ring-0 dark:bg-[#0d1017]"
              @update:model-value="handleInput"
              @paste="handlePaste"
            />
            <div
              v-if="errorMessage"
              class="flex shrink-0 items-center gap-2 border-t border-destructive/25 bg-destructive/10 px-3.5 py-2 font-mono text-xs text-destructive"
            >
              <CircleX class="size-3.5 shrink-0" />
              <span class="truncate" :title="errorMessage">{{ errorMessage }}</span>
            </div>
          </div>
        </div>

        <!-- 极细可拖动分割线 -->
        <div
          class="group relative w-px shrink-0 cursor-col-resize bg-border-strong/60 transition-colors duration-150 hover:bg-industrial-signal max-md:hidden"
          title="拖动调整分栏宽度，双击重置"
          @mousedown="startResize"
          @dblclick="resetSplit"
        >
          <div class="absolute inset-y-0 -inset-x-1.5 z-10" />
          <div
            class="pointer-events-none absolute left-1/2 top-1/2 h-8 w-1 -translate-x-1/2 -translate-y-1/2 rounded-none bg-border-strong opacity-0 transition-opacity duration-150 group-hover:bg-industrial-signal group-hover:opacity-100"
          />
        </div>

        <!-- 右侧预览面板 -->
        <div
          class="preview-panel flex min-h-0 flex-col overflow-hidden max-md:h-1/2 max-md:w-full!"
          :style="{ width: rightWidth + '%' }"
        >
          <div class="flex h-11 shrink-0 items-center justify-between gap-2 overflow-hidden border-b border-border-strong/75 bg-table-header px-3.5">
            <div class="flex shrink-0 items-center gap-2">
              <div class="inline-flex items-center rounded-none border border-border-strong/80 bg-background p-0.5">
                <Button
                  :variant="viewMode === 'tree' ? 'secondary' : 'ghost'"
                  size="xs"
                  class="h-6 rounded-none px-2 text-xs"
                  @click="viewMode = 'tree'"
                >
                  <ListTree class="size-3" />
                  树形
                </Button>
                <Button
                  :variant="viewMode === 'text' ? 'secondary' : 'ghost'"
                  size="xs"
                  class="h-6 rounded-none px-2 text-xs"
                  @click="viewMode = 'text'"
                >
                  <Code class="size-3" />
                  文本
                </Button>
              </div>
            </div>

            <div v-if="viewMode === 'tree' && jsonData" class="flex min-w-0 flex-1 items-center justify-end gap-1.5">
              <div class="relative min-w-0 flex-1 max-w-[172px]">
                <Search
                  class="pointer-events-none absolute left-2 top-1/2 size-3.5 -translate-y-1/2 text-muted-foreground"
                />
                <Input
                  v-model="searchText"
                  placeholder="搜索键或值…"
                  class="h-7 w-full pl-7 pr-6 text-xs"
                  @keyup.enter="handleSearch(searchText)"
                />
                <button
                  v-if="searchText"
                  type="button"
                  class="absolute right-1.5 top-1/2 flex size-4 -translate-y-1/2 items-center justify-center rounded-none text-muted-foreground hover:text-foreground"
                  aria-label="清除搜索"
                  @click="clearSearch"
                >
                  <X class="size-3" />
                </button>
              </div>
              <Button variant="ghost" size="xs" class="shrink-0" title="展开全部" @click="expandAll">
                <ChevronsUpDown class="size-3.5" />
                展开
              </Button>
              <Button variant="ghost" size="xs" class="shrink-0" title="收起全部" @click="collapseAll">
                <ChevronsDownUp class="size-3.5" />
                收起
              </Button>
            </div>
          </div>

          <div class="flex min-h-0 flex-1 flex-col overflow-hidden">
            <!-- 空状态 -->
            <div v-if="!jsonData" class="flex flex-1 items-center justify-center p-6">
              <EmptyState
                title="等待输入 JSON"
                description="在左侧输入、粘贴或拖入 .json 文件，右侧将实时渲染树形结构与格式化文本"
                compact
              >
                <template #icon>
                  <FileJson class="size-5 text-muted-foreground" />
                </template>
                <template #action>
                  <Button variant="outline" size="sm" @click="loadSample">
                    <Braces class="size-3.5" />
                    加载示例 JSON
                  </Button>
                </template>
              </EmptyState>
            </div>

            <!-- 树形视图 -->
            <div v-else-if="viewMode === 'tree'" class="min-h-0 flex-1 overflow-auto p-3.5">
              <div
                v-if="visibleTreeNodes.length === 0"
                class="py-12 text-center text-xs text-muted-foreground"
              >
                未找到匹配「{{ searchText }}」的节点
              </div>
              <div
                v-for="node in visibleTreeNodes"
                :key="node.key"
                class="group flex items-start gap-1.5 rounded-none py-0.5 pr-2 font-mono text-[13px] leading-relaxed transition-colors duration-100 hover:bg-muted/60"
                :class="{ 'bg-primary/10 ring-1 ring-primary/20': node.highlight }"
                :style="{ paddingLeft: node.depth * 18 + 6 + 'px' }"
              >
                <button
                  v-if="node.children && node.children.length"
                  type="button"
                  class="mt-1 flex size-3.5 shrink-0 items-center justify-center rounded-none text-muted-foreground transition-colors hover:bg-muted hover:text-foreground"
                  :aria-label="isExpanded(node.key) ? '收起节点' : '展开节点'"
                  @click="toggleNode(node.key)"
                >
                  <ChevronRight
                    class="size-3.5 transition-transform duration-150"
                    :class="{ 'rotate-90': isExpanded(node.key) }"
                  />
                </button>
                <span v-else class="mt-1 size-3.5 shrink-0" />
                <span class="shrink-0 font-medium text-primary dark:text-sky-300">{{ node.title }}</span>
                <template v-if="!isObject(node.value)">
                  <span class="text-muted-foreground/70">:</span>
                  <span
                    class="min-w-0 flex-1 whitespace-pre-wrap break-words"
                    :class="getValueClass(node.value)"
                  >
                    {{ formatValue(node.value) }}
                  </span>
                  <button
                    type="button"
                    class="ml-auto shrink-0 rounded-none px-1 py-0.5 text-[11px] text-muted-foreground opacity-0 transition-opacity hover:bg-muted hover:text-foreground group-hover:opacity-100"
                    title="复制值"
                    @click.stop="copyNodeValue(node.value)"
                  >
                    <Copy class="size-3" />
                  </button>
                </template>
                <span
                  v-else
                  class="ml-1 mt-0.5 rounded-none border border-border-strong/50 bg-muted px-1.5 py-0.5 font-mono text-[11px] tabular-nums text-muted-foreground"
                >
                  {{ getObjectTypeLabel(node.value) }}
                </span>
              </div>
            </div>

            <!-- 文本视图 -->
            <div v-else class="min-h-0 flex-1 overflow-auto bg-surface-subtle/30 dark:bg-[#0d1017]">
              <pre class="m-0 min-h-full whitespace-pre-wrap p-4 font-mono text-[13px] leading-relaxed text-foreground">{{ formattedJson }}</pre>
            </div>
          </div>
        </div>
      </div>

      <!-- 底部工作台状态栏 -->
      <div class="flex h-7 shrink-0 items-center justify-between gap-4 border-t border-border-strong/75 bg-table-header px-3.5 font-mono text-[11px] tabular-nums text-muted-foreground">
        <div class="flex items-center gap-2.5">
          <span>UTF-8</span>
          <span class="text-border">·</span>
          <span>{{ jsonStats.lines }} 行 / {{ jsonStats.size }} 字符</span>
        </div>
        <span class="hidden sm:inline">拖动中线调整分栏比例 · 双击重置 50/50</span>
      </div>
    </Card>

    <!-- 隐藏的文件输入 -->
    <input
      ref="fileInput"
      type="file"
      accept=".json,.txt"
      class="hidden"
      @change="handleFileUpload"
    />
  </div>
</template>

<script lang="ts" setup>
import { ref, computed, watch, nextTick, onUnmounted } from 'vue'
import { toast } from 'vue-sonner'
import {
  Braces,
  ChevronRight,
  ChevronsDownUp,
  ChevronsUpDown,
  CircleCheck,
  CircleX,
  Code,
  Copy,
  Download,
  FileJson,
  ListTree,
  Minimize2,
  Search,
  Trash2,
  Upload,
  X,
} from '@lucide/vue'
import PageHeader from '@/components/common/PageHeader.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'

// 响应式数据
const jsonContent = ref('')
const jsonData = ref<any>(null)
const expandedKeys = ref<string[]>([])
const viewMode = ref<'tree' | 'text'>('tree')
const searchText = ref('')
const errorMessage = ref('')
const fileInput = ref<HTMLInputElement>()
const isDraggingFile = ref(false)

// 分割线拖拽相关
const leftWidth = ref(50)
const rightWidth = computed(() => 100 - leftWidth.value)
const isResizing = ref(false)

// JSON 验证和统计
const isValidJson = computed(() => {
  if (!jsonContent.value.trim()) return false
  try {
    JSON.parse(jsonContent.value)
    return true
  } catch {
    return false
  }
})

const jsonStats = computed(() => {
  if (!jsonContent.value) return { lines: 0, size: 0 }
  return {
    lines: jsonContent.value.split('\n').length,
    size: jsonContent.value.length
  }
})

const formattedJson = computed(() => {
  if (!isValidJson.value) return jsonContent.value
  try {
    return JSON.stringify(JSON.parse(jsonContent.value), null, 2)
  } catch {
    return jsonContent.value
  }
})

// 将 JSON 数据转换为树形结构
const convertToTree = (data: any, parentKey = 'root', path = ''): any[] => {
  if (typeof data !== 'object' || data === null) {
    return []
  }

  return Object.entries(data).map(([key, value], index) => {
    const nodeKey = `${parentKey}-${key}-${index}`
    const currentPath = path ? `${path}.${key}` : key
    const isObject = typeof value === 'object' && value !== null

    return {
      key: nodeKey,
      title: key,
      value: value,
      path: currentPath,
      children: isObject ? convertToTree(value, nodeKey, currentPath) : undefined,
      highlight: false
    }
  })
}

const treeData = computed(() => {
  if (!jsonData.value) return []
  return convertToTree(jsonData.value)
})

// 搜索过滤后的树形数据
const filteredTreeData = computed(() => {
  if (!searchText.value) return treeData.value
  return filterTreeData(treeData.value, searchText.value.toLowerCase())
})

// 递归过滤树形数据
const filterTreeData = (nodes: any[], searchTerm: string): any[] => {
  return nodes.reduce((filtered: any[], node: any) => {
    const matchesKey = node.title.toLowerCase().includes(searchTerm)
    const matchesValue = !isObject(node.value) &&
      String(node.value).toLowerCase().includes(searchTerm)

    let filteredChildren: any[] = []
    if (node.children) {
      filteredChildren = filterTreeData(node.children, searchTerm)
    }

    if (matchesKey || matchesValue || filteredChildren.length > 0) {
      filtered.push({
        ...node,
        highlight: matchesKey || matchesValue,
        children: filteredChildren.length > 0 ? filteredChildren : node.children
      })
    }

    return filtered
  }, [])
}

interface JsonTreeNode {
  key: string
  title: string
  value: unknown
  children?: JsonTreeNode[]
  highlight?: boolean
  path?: string
}

interface FlatJsonNode extends JsonTreeNode {
  depth: number
}

// 将树形数据按展开状态拍平用于渲染（保持原有 expandedKeys 逻辑）
const flattenNodes = (nodes: JsonTreeNode[], expanded: string[], depth = 0): FlatJsonNode[] => {
  return nodes.reduce((acc: FlatJsonNode[], node: JsonTreeNode) => {
    acc.push({ ...node, depth })
    if (node.children && node.children.length > 0 && expanded.includes(node.key)) {
      acc.push(...flattenNodes(node.children, expanded, depth + 1))
    }
    return acc
  }, [])
}

const visibleTreeNodes = computed(() =>
  flattenNodes(filteredTreeData.value, expandedKeys.value)
)

const isExpanded = (key: string) => expandedKeys.value.includes(key)

const toggleNode = (key: string) => {
  expandedKeys.value = isExpanded(key)
    ? expandedKeys.value.filter((k) => k !== key)
    : [...expandedKeys.value, key]
}

// 事件处理方法
const handleInput = (value?: string | number) => {
  if (typeof value === 'string') {
    jsonContent.value = value
  }
  errorMessage.value = ''
  try {
    if (!jsonContent.value.trim()) {
      jsonData.value = null
      return
    }
    const obj = JSON.parse(jsonContent.value)
    jsonData.value = obj
    nextTick(() => {
      if (viewMode.value === 'tree') {
        expandAll()
      }
    })
  } catch (error: any) {
    jsonData.value = null
    errorMessage.value = `JSON 解析错误: ${error.message}`
  }
}

// 搜索相关方法
const handleSearch = (value: string) => {
  searchText.value = value
  if (value && filteredTreeData.value.length > 0) {
    expandAll()
  }
}

const clearSearch = () => {
  searchText.value = ''
}

// 文件操作方法
const uploadFile = () => {
  fileInput.value?.click()
}

const handleFileUpload = (event: Event) => {
  const file = (event.target as HTMLInputElement).files?.[0]
  if (!file) return
  readJsonFile(file)
}

const handleFileDrop = (event: DragEvent) => {
  isDraggingFile.value = false
  const file = event.dataTransfer?.files?.[0]
  if (!file) return
  readJsonFile(file)
}

const readJsonFile = (file: File) => {
  const reader = new FileReader()
  reader.onload = (e) => {
    const content = e.target?.result as string
    jsonContent.value = content
    handleInput()
    toast.success('文件加载成功')
  }
  reader.onerror = () => {
    toast.error('文件读取失败')
  }
  reader.readAsText(file)
}

const loadSample = () => {
  const sample = {
    service: 'datax-admin',
    version: '2.4.0',
    active: true,
    nodes: [
      { id: 1, host: '10.0.1.12', port: 6379, role: 'primary' },
      { id: 2, host: '10.0.1.13', port: 6379, role: 'replica' },
    ],
    metrics: {
      qps: 12840,
      latencyMs: 3.4,
      lastError: null,
    },
  }
  jsonContent.value = JSON.stringify(sample, null, 2)
  handleInput()
}

const copyNodeValue = async (value: unknown) => {
  try {
    const text = value === null ? 'null' : String(value)
    await navigator.clipboard.writeText(text)
    toast.success('已复制节点值')
  } catch {
    toast.error('复制失败')
  }
}

const downloadFile = () => {
  if (!isValidJson.value) {
    toast.warning('请确保 JSON 格式正确')
    return
  }

  const blob = new Blob([formattedJson.value], { type: 'application/json' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = 'formatted.json'
  document.body.appendChild(a)
  a.click()
  document.body.removeChild(a)
  URL.revokeObjectURL(url)
  toast.success('文件下载成功')
}

const handlePaste = (e: ClipboardEvent) => {
  e.preventDefault()
  const pastedText = e.clipboardData?.getData('text') || ''
  try {
    if (!pastedText.trim()) {
      return
    }
    const obj = JSON.parse(pastedText)
    jsonContent.value = JSON.stringify(obj, null, 2)
    jsonData.value = obj
    toast.success('格式化成功')
    expandAll()
  } catch (error) {
    jsonContent.value = pastedText
    toast.error('无效的 JSON 格式')
  }
}

// JSON 操作方法
const formatJson = () => {
  try {
    if (!jsonContent.value.trim()) {
      toast.warning('请输入 JSON 内容')
      return
    }
    const obj = JSON.parse(jsonContent.value)
    jsonContent.value = JSON.stringify(obj, null, 2)
    jsonData.value = obj
    errorMessage.value = ''
    toast.success('格式化成功')
  } catch (error: any) {
    errorMessage.value = `JSON 解析错误: ${error.message}`
    toast.error('无效的 JSON 格式')
  }
}

const compressJson = () => {
  try {
    if (!jsonContent.value.trim()) {
      toast.warning('请输入 JSON 内容')
      return
    }
    const obj = JSON.parse(jsonContent.value)
    jsonContent.value = JSON.stringify(obj)
    jsonData.value = obj
    errorMessage.value = ''
    toast.success('压缩成功')
  } catch (error: any) {
    errorMessage.value = `JSON 解析错误: ${error.message}`
    toast.error('无效的 JSON 格式')
  }
}

const clearContent = () => {
  jsonContent.value = ''
  jsonData.value = null
  errorMessage.value = ''
  searchText.value = ''
  toast.success('已清空')
}

const copyContent = async () => {
  if (!jsonContent.value) {
    toast.warning('没有可复制的内容')
    return
  }
  try {
    const textToCopy = viewMode.value === 'text' ? formattedJson.value : jsonContent.value
    await navigator.clipboard.writeText(textToCopy)
    toast.success('复制成功')
  } catch (error) {
    toast.error('复制失败')
  }
}

// 树形操作方法
const expandAll = () => {
  const allKeys = treeData.value
    .map(node => getAllKeys(node))
    .flat()
  expandedKeys.value = allKeys
}

const collapseAll = () => {
  expandedKeys.value = []
}

// 分割线拖拽方法
let stopResizeCleanup: (() => void) | null = null

const startResize = (e: MouseEvent) => {
  stopResizeCleanup?.()

  isResizing.value = true
  const startX = e.clientX
  const startLeftWidth = leftWidth.value

  const handleMouseMove = (e: MouseEvent) => {
    if (!isResizing.value) return

    const container = document.querySelector('.main-content') as HTMLElement
    if (!container) return

    const containerRect = container.getBoundingClientRect()
    const deltaX = e.clientX - startX
    const deltaPercent = (deltaX / containerRect.width) * 100

    let newLeftWidth = startLeftWidth + deltaPercent

    // 限制最小和最大宽度
    newLeftWidth = Math.max(20, Math.min(80, newLeftWidth))

    leftWidth.value = newLeftWidth
  }

  const cleanup = () => {
    isResizing.value = false
    document.removeEventListener('mousemove', handleMouseMove)
    document.removeEventListener('mouseup', cleanup)
    document.body.style.cursor = ''
    document.body.style.userSelect = ''
    if (stopResizeCleanup === cleanup) {
      stopResizeCleanup = null
    }
  }

  stopResizeCleanup = cleanup
  document.addEventListener('mousemove', handleMouseMove)
  document.addEventListener('mouseup', cleanup)
  document.body.style.cursor = 'col-resize'
  document.body.style.userSelect = 'none'
}

onUnmounted(() => {
  stopResizeCleanup?.()
})

const resetSplit = () => {
  leftWidth.value = 50
}

const getAllKeys = (node: any): string[] => {
  const keys = [node.key]
  if (node.children) {
    node.children.forEach((child: any) => {
      keys.push(...getAllKeys(child))
    })
  }
  return keys
}

// 工具方法
const getValueType = (value: any): string => {
  if (value === null) return 'null'
  if (Array.isArray(value)) return 'array'
  return typeof value
}

const getValueLengthClass = (value: any): string => {
  if (typeof value === 'string' && value.length > 100) {
    return 'long-text'
  }
  return ''
}

const formatValue = (value: any): string => {
  if (value === null) return 'null'
  if (typeof value === 'object') return ''
  if (typeof value === 'string') return `"${value}"`
  return String(value)
}

const getValueClass = (value: unknown): string => {
  if (value === null) return 'italic text-rose-600 dark:text-rose-400'
  if (typeof value === 'string') return 'text-emerald-600 dark:text-emerald-400'
  if (typeof value === 'number') return 'text-sky-600 dark:text-sky-400'
  if (typeof value === 'boolean') return 'text-amber-600 dark:text-amber-400'
  return 'text-muted-foreground'
}

const getObjectTypeLabel = (value: any): string => {
  if (Array.isArray(value)) {
    return `Array(${value.length})`
  }
  if (value === null) {
    return 'null'
  }
  if (typeof value === 'object') {
    const keys = Object.keys(value)
    return `Object(${keys.length})`
  }
  return ''
}

const isObject = (value: any): boolean => {
  return typeof value === 'object' && value !== null
}

// 监听器
watch(treeData, () => {
  if (treeData.value.length > 0 && viewMode.value === 'tree') {
    nextTick(() => {
      expandAll()
    })
  }
}, { immediate: true })

// 监听搜索文本变化
watch(searchText, (newValue) => {
  if (newValue && filteredTreeData.value.length > 0) {
    nextTick(() => {
      expandAll()
    })
  }
})
</script>
