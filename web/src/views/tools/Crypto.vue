<template>
  <div class="flex h-full min-h-0 flex-1 flex-col gap-4 lg:overflow-hidden">
    <PageHeader title="加解密工具" description="支持 AES-CBC 与 SM4 对称加解密，解密出有效 JSON 时自动触发树形结构预览" class="shrink-0" />

    <Card class="flex min-h-0 flex-1 flex-col gap-0 overflow-hidden py-0">
      <Tabs v-model="activeTab" class="flex min-h-0 flex-1 flex-col gap-0 overflow-hidden">
        <!-- 顶部算法切换 + 密钥配置栏 -->
        <div class="flex shrink-0 flex-col gap-3 border-b border-border-strong/75 bg-table-header px-4 py-2.5 lg:flex-row lg:items-center lg:justify-between">
          <div class="flex flex-wrap items-center gap-3">
            <TabsList>
              <TabsTrigger value="1">AES</TabsTrigger>
              <TabsTrigger value="2">SM4</TabsTrigger>
            </TabsList>
            <Badge variant="neutral" class="font-mono text-[11px]">
              {{ activeTab === '1' ? 'AES-CBC / PKCS7' : 'SM4-ECB / Hex' }}
            </Badge>
          </div>

          <!-- 密钥内联配置条 -->
          <div class="flex flex-1 flex-wrap items-center justify-end gap-2 lg:max-w-[480px]">
            <div class="flex items-center gap-1.5 text-xs font-medium text-muted-foreground">
              <KeyRound class="size-3.5 shrink-0" />
              <span>{{ activeTab === '1' ? 'AES 密钥' : 'SM4 Key' }}</span>
            </div>
            <div class="relative min-w-[200px] flex-1">
              <Input
                v-if="activeTab === '1'"
                v-model="aesKey"
                :type="showKey ? 'text' : 'password'"
                placeholder="请输入 16/24/32 位 AES 密钥"
                class="h-8 pr-16 font-mono text-xs"
              />
              <Input
                v-else
                v-model="sm4Key"
                :type="showKey ? 'text' : 'password'"
                placeholder="请输入 32 位十六进制 SM4 密钥"
                class="h-8 pr-16 font-mono text-xs"
              />
              <div class="absolute right-1.5 top-1/2 flex -translate-y-1/2 items-center gap-1">
                <span class="font-mono text-[10px] tabular-nums text-muted-foreground">
                  {{ (activeTab === '1' ? aesKey : sm4Key).length }}
                </span>
                <button
                  type="button"
                  class="flex size-5 items-center justify-center rounded-none text-muted-foreground transition-colors hover:text-foreground"
                  :aria-label="showKey ? '隐藏密钥' : '显示密钥'"
                  @click="showKey = !showKey"
                >
                  <EyeOff v-if="showKey" class="size-3.5" />
                  <Eye v-else class="size-3.5" />
                </button>
              </div>
            </div>
            <Button
              variant="outline"
              size="icon-sm"
              title="复制密钥"
              aria-label="复制密钥"
              @click="copyToClipboard(activeTab === '1' ? aesKey : sm4Key)"
            >
              <Copy class="size-3.5" />
            </Button>
          </div>
        </div>

        <!-- AES 工作台 -->
        <TabsContent value="1" class="mt-0 flex min-h-0 flex-1 flex-col overflow-hidden">
          <div class="grid min-h-0 flex-1 grid-cols-1 divide-y divide-border/70 overflow-hidden lg:grid-cols-2 lg:divide-x lg:divide-y-0">
            <!-- 加密分栏 -->
            <section class="flex min-h-0 flex-col overflow-hidden">
              <div class="flex h-10 shrink-0 items-center justify-between gap-2 border-b border-border-strong/70 bg-surface-subtle/70 px-4">
                <div class="flex items-center gap-2">
                  <Lock class="size-3.5 text-primary" />
                  <h2 class="text-xs font-semibold text-foreground">明文加密</h2>
                  <span v-if="aesEncryptInput" class="font-mono text-[11px] tabular-nums text-muted-foreground">
                    {{ aesEncryptInput.length }} 字符
                  </span>
                </div>
                <div class="flex items-center gap-1.5">
                  <Button
                    variant="ghost"
                    size="xs"
                    :disabled="!aesEncryptInput && !aesEncryptResult"
                    @click="aesEncryptInput = ''; aesEncryptResult = ''"
                  >
                    <Trash2 class="size-3" />
                    清空
                  </Button>
                  <Button size="xs" @click="handleAesEncrypt">
                    <Lock class="size-3" />
                    加密
                  </Button>
                </div>
              </div>

              <div class="grid min-h-0 flex-1 grid-rows-2 divide-y divide-border/60 overflow-hidden">
                <div class="flex min-h-0 flex-col gap-1.5 p-3.5">
                  <label class="shrink-0 text-xs font-medium text-muted-foreground">待加密明文</label>
                  <Textarea
                    v-model="aesEncryptInput"
                    spellcheck="false"
                    placeholder="输入需要 AES 加密的明文字符串或 JSON…"
                    class="min-h-0 flex-1 resize-none overflow-y-auto bg-surface-subtle/35 font-mono text-[13px] leading-relaxed field-sizing-fixed dark:bg-[#0d1017]"
                  />
                </div>

                <div class="flex min-h-0 flex-col gap-1.5 bg-surface-subtle/15 p-3.5">
                  <div class="flex shrink-0 items-center justify-between">
                    <span class="text-xs font-medium text-muted-foreground">加密结果（Base64）</span>
                    <Button
                      v-if="aesEncryptResult"
                      variant="ghost"
                      size="xs"
                      @click="copyToClipboard(aesEncryptResult)"
                    >
                      <Copy class="size-3" />
                      复制结果
                    </Button>
                  </div>
                  <div
                    class="code-block group relative min-h-0 flex-1 overflow-y-auto p-3 leading-relaxed break-all transition-colors duration-150"
                    :class="aesEncryptResult ? 'cursor-pointer hover:border-primary/40' : ''"
                    @click="copyToClipboard(aesEncryptResult)"
                  >
                    <span v-if="aesEncryptResult" class="whitespace-pre-wrap text-foreground">{{ aesEncryptResult }}</span>
                    <span v-else class="text-muted-foreground/60">点击上方「加密」生成密文，点击结果区域即可一键复制</span>
                  </div>
                </div>
              </div>
            </section>

            <!-- 解密分栏 -->
            <section class="flex min-h-0 flex-col overflow-hidden">
              <div class="flex h-10 shrink-0 items-center justify-between gap-2 border-b border-border-strong/70 bg-surface-subtle/70 px-4">
                <div class="flex items-center gap-2">
                  <Unlock class="size-3.5 text-success" />
                  <h2 class="text-xs font-semibold text-foreground">密文解密</h2>
                  <span v-if="aesDecryptInput" class="font-mono text-[11px] tabular-nums text-muted-foreground">
                    {{ aesDecryptInput.length }} 字符
                  </span>
                </div>
                <div class="flex items-center gap-1.5">
                  <Button
                    variant="ghost"
                    size="xs"
                    :disabled="!aesDecryptInput && !aesDecryptResult"
                    @click="aesDecryptInput = ''; aesDecryptResult = ''"
                  >
                    <Trash2 class="size-3" />
                    清空
                  </Button>
                  <Button size="xs" @click="handleAesDecrypt">
                    <Unlock class="size-3" />
                    解密
                  </Button>
                </div>
              </div>

              <div class="grid min-h-0 flex-1 grid-rows-2 divide-y divide-border/60 overflow-hidden">
                <div class="flex min-h-0 flex-col gap-1.5 p-3.5">
                  <label class="shrink-0 text-xs font-medium text-muted-foreground">待解密密文</label>
                  <Textarea
                    v-model="aesDecryptInput"
                    spellcheck="false"
                    placeholder="粘贴需要 AES 解密的 Base64 密文…"
                    class="min-h-0 flex-1 resize-none overflow-y-auto bg-surface-subtle/35 font-mono text-[13px] leading-relaxed field-sizing-fixed dark:bg-[#0d1017]"
                  />
                </div>

                <div class="flex min-h-0 flex-col gap-1.5 bg-surface-subtle/15 p-3.5">
                  <div class="flex shrink-0 items-center justify-between gap-2">
                    <span class="text-xs font-medium text-muted-foreground">解密结果（UTF-8）</span>
                    <div class="flex items-center gap-1">
                      <Button
                        v-if="isJsonString(aesDecryptResult)"
                        variant="outline"
                        size="xs"
                        @click="openJsonPreview(aesDecryptResult)"
                      >
                        <Braces class="size-3" />
                        JSON 预览
                      </Button>
                      <Button
                        v-if="aesDecryptResult"
                        variant="ghost"
                        size="xs"
                        @click="copyToClipboard(aesDecryptResult)"
                      >
                        <Copy class="size-3" />
                        复制结果
                      </Button>
                    </div>
                  </div>
                  <div
                    class="code-block group relative min-h-0 flex-1 overflow-y-auto p-3 leading-relaxed break-all transition-colors duration-150"
                    :class="aesDecryptResult ? 'cursor-pointer hover:border-primary/40' : ''"
                    @click="copyToClipboard(aesDecryptResult)"
                  >
                    <span v-if="aesDecryptResult" class="whitespace-pre-wrap text-foreground">{{ aesDecryptResult }}</span>
                    <span v-else class="text-muted-foreground/60">点击上方「解密」还原明文；若为 JSON 将自动打开格式化预览</span>
                  </div>
                </div>
              </div>
            </section>
          </div>
        </TabsContent>

        <!-- SM4 工作台 -->
        <TabsContent value="2" class="mt-0 flex min-h-0 flex-1 flex-col overflow-hidden">
          <div class="grid min-h-0 flex-1 grid-cols-1 divide-y divide-border/70 overflow-hidden lg:grid-cols-2 lg:divide-x lg:divide-y-0">
            <!-- SM4 加密分栏 -->
            <section class="flex min-h-0 flex-col overflow-hidden">
              <div class="flex h-10 shrink-0 items-center justify-between gap-2 border-b border-border-strong/70 bg-surface-subtle/70 px-4">
                <div class="flex items-center gap-2">
                  <Lock class="size-3.5 text-primary" />
                  <h2 class="text-xs font-semibold text-foreground">明文加密</h2>
                  <span v-if="sm4EncryptInput" class="font-mono text-[11px] tabular-nums text-muted-foreground">
                    {{ sm4EncryptInput.length }} 字符
                  </span>
                </div>
                <div class="flex items-center gap-1.5">
                  <Button
                    variant="ghost"
                    size="xs"
                    :disabled="!sm4EncryptInput && !sm4EncryptResult"
                    @click="sm4EncryptInput = ''; sm4EncryptResult = ''"
                  >
                    <Trash2 class="size-3" />
                    清空
                  </Button>
                  <Button size="xs" @click="handleSm4Encrypt">
                    <Lock class="size-3" />
                    加密
                  </Button>
                </div>
              </div>

              <div class="grid min-h-0 flex-1 grid-rows-2 divide-y divide-border/60 overflow-hidden">
                <div class="flex min-h-0 flex-col gap-1.5 p-3.5">
                  <label class="shrink-0 text-xs font-medium text-muted-foreground">待加密明文</label>
                  <Textarea
                    v-model="sm4EncryptInput"
                    spellcheck="false"
                    placeholder="输入需要 SM4 加密的明文字符串或 JSON…"
                    class="min-h-0 flex-1 resize-none overflow-y-auto bg-surface-subtle/35 font-mono text-[13px] leading-relaxed field-sizing-fixed dark:bg-[#0d1017]"
                  />
                </div>

                <div class="flex min-h-0 flex-col gap-1.5 bg-surface-subtle/15 p-3.5">
                  <div class="flex shrink-0 items-center justify-between">
                    <span class="text-xs font-medium text-muted-foreground">加密结果（Hex）</span>
                    <Button
                      v-if="sm4EncryptResult"
                      variant="ghost"
                      size="xs"
                      @click="copyToClipboard(sm4EncryptResult)"
                    >
                      <Copy class="size-3" />
                      复制结果
                    </Button>
                  </div>
                  <div
                    class="code-block group relative min-h-0 flex-1 overflow-y-auto p-3 leading-relaxed break-all transition-colors duration-150"
                    :class="sm4EncryptResult ? 'cursor-pointer hover:border-primary/40' : ''"
                    @click="copyToClipboard(sm4EncryptResult)"
                  >
                    <span v-if="sm4EncryptResult" class="whitespace-pre-wrap text-foreground">{{ sm4EncryptResult }}</span>
                    <span v-else class="text-muted-foreground/60">点击上方「加密」生成密文，点击结果区域即可一键复制</span>
                  </div>
                </div>
              </div>
            </section>

            <!-- SM4 解密分栏 -->
            <section class="flex min-h-0 flex-col overflow-hidden">
              <div class="flex h-10 shrink-0 items-center justify-between gap-2 border-b border-border-strong/70 bg-surface-subtle/70 px-4">
                <div class="flex items-center gap-2">
                  <Unlock class="size-3.5 text-success" />
                  <h2 class="text-xs font-semibold text-foreground">密文解密</h2>
                  <span v-if="sm4DecryptInput" class="font-mono text-[11px] tabular-nums text-muted-foreground">
                    {{ sm4DecryptInput.length }} 字符
                  </span>
                </div>
                <div class="flex items-center gap-1.5">
                  <Button
                    variant="ghost"
                    size="xs"
                    :disabled="!sm4DecryptInput && !sm4DecryptResult"
                    @click="sm4DecryptInput = ''; sm4DecryptResult = ''"
                  >
                    <Trash2 class="size-3" />
                    清空
                  </Button>
                  <Button size="xs" @click="handleSm4Decrypt">
                    <Unlock class="size-3" />
                    解密
                  </Button>
                </div>
              </div>

              <div class="grid min-h-0 flex-1 grid-rows-2 divide-y divide-border/60 overflow-hidden">
                <div class="flex min-h-0 flex-col gap-1.5 p-3.5">
                  <label class="shrink-0 text-xs font-medium text-muted-foreground">待解密密文</label>
                  <Textarea
                    v-model="sm4DecryptInput"
                    spellcheck="false"
                    placeholder="粘贴需要 SM4 解密的十六进制密文…"
                    class="min-h-0 flex-1 resize-none overflow-y-auto bg-surface-subtle/35 font-mono text-[13px] leading-relaxed field-sizing-fixed dark:bg-[#0d1017]"
                  />
                </div>

                <div class="flex min-h-0 flex-col gap-1.5 bg-surface-subtle/15 p-3.5">
                  <div class="flex shrink-0 items-center justify-between gap-2">
                    <span class="text-xs font-medium text-muted-foreground">解密结果（UTF-8）</span>
                    <div class="flex items-center gap-1">
                      <Button
                        v-if="isJsonString(sm4DecryptResult)"
                        variant="outline"
                        size="xs"
                        @click="openJsonPreview(sm4DecryptResult)"
                      >
                        <Braces class="size-3" />
                        JSON 预览
                      </Button>
                      <Button
                        v-if="sm4DecryptResult"
                        variant="ghost"
                        size="xs"
                        @click="copyToClipboard(sm4DecryptResult)"
                      >
                        <Copy class="size-3" />
                        复制结果
                      </Button>
                    </div>
                  </div>
                  <div
                    class="code-block group relative min-h-0 flex-1 overflow-y-auto p-3 leading-relaxed break-all transition-colors duration-150"
                    :class="sm4DecryptResult ? 'cursor-pointer hover:border-primary/40' : ''"
                    @click="copyToClipboard(sm4DecryptResult)"
                  >
                    <span v-if="sm4DecryptResult" class="whitespace-pre-wrap text-foreground">{{ sm4DecryptResult }}</span>
                    <span v-else class="text-muted-foreground/60">点击上方「解密」还原明文；若为 JSON 将自动打开格式化预览</span>
                  </div>
                </div>
              </div>
            </section>
          </div>
        </TabsContent>
      </Tabs>
    </Card>

    <!-- JSON 格式化弹窗 -->
    <Dialog :open="showJsonModal" @update:open="onJsonModalOpen">
      <DialogContent class="flex h-[84vh] w-[92vw] flex-col gap-0 overflow-hidden p-0 sm:max-w-6xl">
        <DialogHeader class="shrink-0 border-b border-border-strong/75 bg-table-header px-5 py-3.5">
          <DialogTitle>JSON 格式化预览</DialogTitle>
          <DialogDescription>左侧编辑或格式化 JSON 源码，右侧同步浏览可折叠树形结构</DialogDescription>
        </DialogHeader>

        <div class="flex shrink-0 flex-wrap items-center justify-between gap-2 border-b border-border-strong/75 bg-surface-subtle/80 px-5 py-2.5">
          <div class="flex flex-wrap items-center gap-1.5">
            <Button size="sm" @click="formatJson">
              <Braces class="size-3.5" />
              格式化
            </Button>
            <Button variant="outline" size="sm" @click="compressJson">
              <Minimize2 class="size-3.5" />
              压缩
            </Button>
            <Button variant="outline" size="sm" @click="copyJsonContent">
              <Copy class="size-3.5" />
              复制
            </Button>
            <Button variant="outline" size="sm" @click="clearJsonContent">
              <Trash2 class="size-3.5" />
              清空
            </Button>
          </div>
          <div class="flex items-center gap-1">
            <Button variant="ghost" size="sm" @click="expandAll">
              <ChevronsUpDown class="size-3.5" />
              展开全部
            </Button>
            <Button variant="ghost" size="sm" @click="collapseAll">
              <ChevronsDownUp class="size-3.5" />
              收起全部
            </Button>
          </div>
        </div>

        <div class="grid min-h-0 flex-1 grid-cols-1 divide-y divide-border/70 overflow-hidden md:grid-cols-2 md:divide-x md:divide-y-0">
          <Textarea
            v-model="jsonContent"
            spellcheck="false"
            placeholder="请输入需要格式化的 JSON 内容…"
            class="h-full min-h-[240px] resize-none rounded-none border-0 bg-surface-subtle/30 p-4 font-mono text-[13px] leading-relaxed text-foreground shadow-none field-sizing-fixed placeholder:text-muted-foreground/60 focus-visible:border-0 focus-visible:ring-0 dark:bg-[#0d1017]"
            @update:model-value="handleJsonInput"
          />
          <div class="min-h-[240px] overflow-auto bg-card p-4">
            <div v-if="!jsonData" class="flex h-full min-h-[200px] items-center justify-center">
              <EmptyState title="暂无可解析的 JSON" description="在左侧输入合法 JSON 后将自动显示树形结构" compact>
                <template #icon>
                  <FileJson class="size-5 text-muted-foreground" />
                </template>
              </EmptyState>
            </div>
            <div v-else class="font-mono text-[13px] leading-relaxed">
              <div
                v-for="node in visibleTreeNodes"
                :key="node.key"
                class="flex items-start gap-1.5 rounded-none py-0.5 pr-2 transition-colors hover:bg-muted/60"
                :style="{ paddingLeft: node.depth * 18 + 4 + 'px' }"
              >
                <button
                  v-if="node.children && node.children.length"
                  type="button"
                  class="mt-1 flex size-3.5 shrink-0 items-center justify-center text-muted-foreground hover:text-foreground"
                  :aria-label="isExpanded(node.key) ? '收起节点' : '展开节点'"
                  @click="toggleNode(node.key)"
                >
                  <ChevronRight
                    class="size-3.5 transition-transform duration-150"
                    :class="{ 'rotate-90': isExpanded(node.key) }"
                  />
                </button>
                <span v-else class="mt-1 size-3.5 shrink-0" />
                <template v-if="!isObject(node.value)">
                  <span class="shrink-0 font-medium text-primary dark:text-sky-300">{{ node.title }}</span>
                  <span class="text-muted-foreground/70">:</span>
                  <span
                    class="whitespace-pre-wrap break-words"
                    :class="getValueClass(node.value)"
                  >{{ formatValue(node.value) }}</span>
                </template>
                <template v-else>
                  <span class="shrink-0 font-medium text-primary dark:text-sky-300">{{ node.title }}</span>
                  <span class="ml-1 mt-0.5 rounded-none border border-border-strong/50 bg-muted px-1.5 py-0.5 font-mono text-[11px] tabular-nums text-muted-foreground">
                    {{ Array.isArray(node.value) ? `Array(${node.value.length})` : `Object(${Object.keys(node.value as Record<string, unknown>).length})` }}
                  </span>
                </template>
              </div>
            </div>
          </div>
        </div>
      </DialogContent>
    </Dialog>
  </div>
</template>

<script lang="ts" setup>
import { ref, computed, watch } from 'vue'
import { toast } from 'vue-sonner'
import {
  Braces,
  ChevronRight,
  ChevronsDownUp,
  ChevronsUpDown,
  Copy,
  Eye,
  EyeOff,
  FileJson,
  KeyRound,
  Lock,
  Minimize2,
  Trash2,
  Unlock,
} from '@lucide/vue'
import CryptoCore from 'crypto-js/core'
import AES from 'crypto-js/aes'
import Utf8 from 'crypto-js/enc-utf8'
import Pkcs7 from 'crypto-js/pad-pkcs7'
import { sm4 } from 'sm-crypto'
import PageHeader from '@/components/common/PageHeader.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { Textarea } from '@/components/ui/textarea'

const activeTab = ref('1')
const showKey = ref(true)

// AES
const aesKey = ref('')
const aesEncryptInput = ref('')
const aesEncryptResult = ref('')
const aesDecryptInput = ref('')
const aesDecryptResult = ref('')

// SM4
const sm4Key = ref('')
const sm4EncryptInput = ref('')
const sm4EncryptResult = ref('')
const sm4DecryptInput = ref('')
const sm4DecryptResult = ref('')

// JSON 格式化相关
const showJsonModal = ref(false)
const jsonContent = ref('')
const jsonData = ref<any>(null)
const expandedKeys = ref<string[]>([])

// 将 JSON 数据转换为树形结构
const convertToTree = (data: any, parentKey = 'root'): any[] => {
  if (typeof data !== 'object' || data === null) {
    return []
  }

  return Object.entries(data).map(([key, value], index) => {
    const nodeKey = `${parentKey}-${key}-${index}`
    const isObject = typeof value === 'object' && value !== null

    return {
      key: nodeKey,
      title: key,
      value: value,
      children: isObject ? convertToTree(value, nodeKey) : undefined
    }
  })
}

const treeData = computed(() => {
  if (!jsonData.value) return []
  return convertToTree(jsonData.value)
})

interface JsonTreeNode {
  key: string
  title: string
  value: unknown
  children?: JsonTreeNode[]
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
  flattenNodes(treeData.value, expandedKeys.value)
)

const isExpanded = (key: string) => expandedKeys.value.includes(key)

const toggleNode = (key: string) => {
  expandedKeys.value = isExpanded(key)
    ? expandedKeys.value.filter((k) => k !== key)
    : [...expandedKeys.value, key]
}

const handleJsonInput = (value?: string | number) => {
  if (typeof value === 'string') {
    jsonContent.value = value
  }
  try {
    if (!jsonContent.value.trim()) {
      jsonData.value = null
      return
    }
    const obj = JSON.parse(jsonContent.value)
    jsonData.value = obj
    expandAll()
  } catch (error) {
    // 解析错误时不更新树形结构
  }
}

const formatJson = () => {
  try {
    if (!jsonContent.value) {
      toast.warning('请输入 JSON 内容')
      return
    }
    const obj = JSON.parse(jsonContent.value)
    jsonContent.value = JSON.stringify(obj, null, 2)
    jsonData.value = obj
    toast.success('格式化成功')
  } catch (error) {
    toast.error('无效的 JSON 格式')
  }
}

const compressJson = () => {
  try {
    if (!jsonContent.value) {
      toast.warning('请输入 JSON 内容')
      return
    }
    const obj = JSON.parse(jsonContent.value)
    jsonContent.value = JSON.stringify(obj)
    jsonData.value = obj
    toast.success('压缩成功')
  } catch (error) {
    toast.error('无效的 JSON 格式')
  }
}

const clearJsonContent = () => {
  jsonContent.value = ''
  jsonData.value = null
  toast.success('已清空')
}

const copyJsonContent = async () => {
  if (!jsonContent.value) {
    toast.warning('没有可复制的内容')
    return
  }
  try {
    await navigator.clipboard.writeText(jsonContent.value)
    toast.success('复制成功')
  } catch (error) {
    toast.error('复制失败')
  }
}

const expandAll = () => {
  expandedKeys.value = treeData.value
    .map(node => getAllKeys(node))
    .flat()
}

const collapseAll = () => {
  expandedKeys.value = []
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

const getValueType = (value: any): string => {
  if (value === null) return 'null'
  if (Array.isArray(value)) return 'array'
  return typeof value
}

const getValueClass = (value: unknown): string => {
  if (value === null) return 'italic text-rose-600 dark:text-rose-400'
  if (typeof value === 'string') return 'text-emerald-600 dark:text-emerald-400'
  if (typeof value === 'number') return 'text-sky-600 dark:text-sky-400'
  if (typeof value === 'boolean') return 'text-amber-600 dark:text-amber-400'
  return 'text-muted-foreground'
}

const formatValue = (value: any): string => {
  if (value === null) return 'null'
  if (typeof value === 'object') return ''
  if (typeof value === 'string') return `"${value}"`
  return String(value)
}

const isObject = (value: any): boolean => {
  return typeof value === 'object' && value !== null
}

const closeJsonModal = () => {
  showJsonModal.value = false
  jsonContent.value = ''
  jsonData.value = null
}

const onJsonModalOpen = (open: boolean) => {
  if (!open) closeJsonModal()
}

const isJsonString = (text: string): boolean => {
  if (!text || !text.trim()) return false
  try {
    const parsed = JSON.parse(text)
    return typeof parsed === 'object' && parsed !== null
  } catch {
    return false
  }
}

const openJsonPreview = (text: string) => {
  jsonContent.value = text
  handleJsonInput()
  showJsonModal.value = true
}

// 复制到剪贴板
const copyToClipboard = async (text: string) => {
  if (!text) return

  try {
    // 首先尝试使用 navigator.clipboard API
    if (navigator.clipboard && window.isSecureContext) {
      await navigator.clipboard.writeText(text)
      toast.success('复制成功')
      return
    }

    // 备选方案：创建临时文本区域
    const textArea = document.createElement('textarea')
    textArea.value = text
    textArea.style.position = 'fixed'
    textArea.style.left = '-999999px'
    textArea.style.top = '-999999px'
    document.body.appendChild(textArea)
    textArea.focus()
    textArea.select()

    try {
      document.execCommand('copy')
      textArea.remove()
      toast.success('复制成功')
    } catch (error) {
      textArea.remove()
      toast.error('复制失败')
    }
  } catch (error) {
    toast.error('复制失败')
  }
}

// AES 加密
const handleAesEncrypt = () => {
  try {
    if (!aesEncryptInput.value) {
      toast.warning('请输入需要加密的内容')
      return
    }
    if (!aesKey.value) {
      toast.warning('请输入 AES 密钥')
      return
    }
    const key = Utf8.parse(aesKey.value)
    const iv = Utf8.parse(aesKey.value)

    const encrypted = AES.encrypt(aesEncryptInput.value, key, {
      iv: iv,
      mode: CryptoCore.mode.CBC,
      padding: Pkcs7
    })

    aesEncryptResult.value = encrypted.toString()
    toast.success('加密成功')
  } catch (error) {
    toast.error('加密失败')
  }
}

// AES 解密
const handleAesDecrypt = () => {
  try {
    if (!aesDecryptInput.value) {
      toast.warning('请输入需要解密的内容')
      return
    }
    if (!aesKey.value) {
      toast.warning('请输入 AES 密钥')
      return
    }
    const key = Utf8.parse(aesKey.value)
    const iv = Utf8.parse(aesKey.value)

    const decrypted = AES.decrypt(aesDecryptInput.value, key, {
      iv: iv,
      mode: CryptoCore.mode.CBC,
      padding: Pkcs7
    })

    aesDecryptResult.value = decrypted.toString(Utf8)
    toast.success('解密成功')

    // 尝试解析 JSON
    try {
      JSON.parse(aesDecryptResult.value)
      jsonContent.value = aesDecryptResult.value
      handleJsonInput()
      showJsonModal.value = true
    } catch (error) {
      // 不是有效的 JSON，不显示格式化弹窗
    }
  } catch (error) {
    console.error('解密失败:', error)
    toast.error('解密失败，请检查密文格式是否正确')
  }
}

// SM4 加密
const handleSm4Encrypt = () => {
  try {
    if (!sm4EncryptInput.value) {
      toast.warning('请输入需要加密的内容')
      return
    }
    if (!sm4Key.value) {
      toast.warning('请输入SM4加密key')
      return
    }

    const encrypted = sm4.encrypt(sm4EncryptInput.value, sm4Key.value)
    sm4EncryptResult.value = encrypted
    toast.success('加密成功')
  } catch (error) {
    toast.error('加密失败')
  }
}

// SM4 解密
const handleSm4Decrypt = () => {
  try {
    if (!sm4DecryptInput.value) {
      toast.warning('请输入需要解密的内容')
      return
    }
    if (!sm4Key.value) {
      toast.warning('请输入SM4加密key')
      return
    }

    const decrypted = sm4.decrypt(sm4DecryptInput.value, sm4Key.value)
    sm4DecryptResult.value = decrypted
    toast.success('解密成功')

    // 尝试解析 JSON
    try {
      JSON.parse(sm4DecryptResult.value)
      jsonContent.value = sm4DecryptResult.value
      handleJsonInput()
      showJsonModal.value = true
    } catch (error) {
      // 不是有效的 JSON，不显示格式化弹窗
    }
  } catch (error) {
    toast.error('解密失败')
  }
}

// 监听 treeData 变化，自动展开所有节点
watch(treeData, () => {
  if (treeData.value.length > 0) {
    expandAll()
  }
}, { immediate: true })
</script>
