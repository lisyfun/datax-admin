<template>
  <Sheet :open="visible" @update:open="onOpenChange">
    <SheetContent
      side="right"
      class="flex flex-col gap-0 p-0 data-[side=right]:w-full data-[side=right]:sm:max-w-[700px]"
    >
      <SheetHeader class="shrink-0 border-b border-border/70 px-5 py-4 pr-12">
        <div class="flex flex-wrap items-center gap-2">
          <Badge :variant="typeBadgeVariant" class="font-mono text-[11px] uppercase">
            {{ type || '-' }}
          </Badge>
          <Badge variant="neutral" class="gap-1 font-mono text-[11px] tabular-nums">
            <Clock class="size-3" />
            TTL: {{ ttlText }}
          </Badge>
        </div>
        <div class="mt-1 flex items-start gap-2">
          <SheetTitle class="min-w-0 flex-1 break-all font-mono text-sm font-semibold leading-snug">
            {{ keyName }}
          </SheetTitle>
          <Button
            variant="ghost"
            size="icon-xs"
            title="复制 Key"
            aria-label="复制 Key"
            @click="copyText(keyName, '已复制 Key 名称')"
          >
            <Copy class="size-3.5" />
          </Button>
        </div>
        <SheetDescription class="sr-only">查看并编辑 Key 的值与 TTL</SheetDescription>
      </SheetHeader>

      <!-- TTL 内联控制栏 -->
      <div class="flex shrink-0 flex-wrap items-center justify-between gap-2 border-b border-border/70 bg-surface-subtle/60 px-5 py-2.5">
        <div class="flex items-center gap-2 text-xs text-muted-foreground">
          <Clock class="size-3.5" />
          <span>TTL 过期时间（秒，-1 表示永久）</span>
        </div>
        <div class="flex items-center gap-1.5">
          <Input
            type="number"
            :min="-1"
            :model-value="ttlInput ?? ''"
            placeholder="例如 3600 或 -1"
            class="h-7 w-[144px] bg-background font-mono text-xs tabular-nums"
            @update:model-value="onTtlInput"
            @keyup.enter="applyTTL"
          />
          <Button variant="outline" size="xs" :disabled="ttlInput === undefined" @click="applyTTL">
            应用 TTL
          </Button>
        </div>
      </div>

      <!-- 键值编辑区 -->
      <div class="flex min-h-0 flex-1 flex-col gap-2.5 overflow-y-auto p-5">
        <div class="flex items-center justify-between gap-2">
          <div class="flex items-center gap-2">
            <span class="text-xs font-medium text-foreground">键值内容</span>
            <span class="font-mono text-[11px] tabular-nums text-muted-foreground">
              {{ textValue.length }} 字符
            </span>
          </div>
          <div class="flex items-center gap-1">
            <Button variant="ghost" size="xs" @click="formatValueAsJson">
              <Braces class="size-3" />
              格式化 JSON
            </Button>
            <Button
              variant="ghost"
              size="xs"
              :disabled="!textValue"
              @click="copyText(textValue, '已复制键值')"
            >
              <Copy class="size-3" />
              复制值
            </Button>
          </div>
        </div>

        <Textarea
          v-model="textValue"
          rows="18"
          spellcheck="false"
          placeholder="键值内容"
          class="min-h-[360px] flex-1 resize-y bg-surface-subtle/35 font-mono text-[13px] leading-relaxed text-foreground field-sizing-fixed dark:bg-[#0d1017]"
        />
      </div>

      <!-- 底部操作栏 -->
      <div class="flex shrink-0 items-center justify-between gap-2 border-t border-border/70 bg-card px-5 py-3">
        <Button variant="destructive-soft" size="sm" @click="openDeleteConfirm">
          <Trash2 class="size-3.5" />
          删除 Key
        </Button>
        <div class="flex items-center gap-2">
          <Button variant="outline" size="sm" @click="close">取消</Button>
          <Button size="sm" @click="save">
            <Save class="size-3.5" />
            保存修改
          </Button>
        </div>
      </div>
    </SheetContent>
  </Sheet>

  <ConfirmDialog
    v-model:open="confirmDeleteOpen"
    title="删除 Key"
    :description="`确定删除 Key「${keyName}」吗？此操作不可撤销。`"
    confirm-text="删除"
    destructive
    @confirm="del"
  />
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { Braces, Clock, Copy, Save, Trash2 } from '@lucide/vue'
import { toast } from 'vue-sonner'
import { getKey, deleteKey, setKey, getTTL, setTTL } from '@/api/redis'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { Textarea } from '@/components/ui/textarea'

const props = defineProps<{ visible: boolean; connId?: number; db?: number; keyName: string }>()
const emit = defineEmits(['update:visible', 'refresh'])
const type = ref('')
const ttl = ref<number | undefined>(undefined)
const textValue = ref('')
const ttlInput = ref<number | undefined>(undefined)
const confirmDeleteOpen = ref(false)

const ttlText = computed(() => {
  if (ttl.value === undefined || ttl.value === null || !Number.isFinite(ttl.value)) return '—'
  return ttl.value === -1 ? '永久' : `${ttl.value}s`
})

const typeBadgeVariant = computed(() => {
  switch (type.value.toLowerCase()) {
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
})

function onTtlInput(value: string | number) {
  const n = Number(value)
  ttlInput.value = value === '' || Number.isNaN(n) ? undefined : n
}

function onOpenChange(open: boolean) {
  if (!open) close()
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

function formatValueAsJson() {
  if (!textValue.value.trim()) return
  try {
    textValue.value = JSON.stringify(JSON.parse(textValue.value), null, 2)
    toast.success('已格式化 JSON')
  } catch {
    toast.warning('当前键值不是有效的 JSON 字符串')
  }
}

watch(
  () => props.visible,
  async (v) => {
    if (v && props.connId && props.keyName) {
      const { data } = await getKey({ conn_id: props.connId!, db: props.db, key: props.keyName })
      type.value = data.type
      if (data.type === 'string') {
        textValue.value = data.value || ''
      } else {
        textValue.value = JSON.stringify(data.value, null, 2)
      }
      const { data: t } = await getTTL({ conn_id: props.connId!, db: props.db, key: props.keyName })
      const rawTtl = t?.ttl
      ttl.value = typeof rawTtl === 'number' && Number.isFinite(rawTtl) ? rawTtl : undefined
      ttlInput.value = ttl.value
    }
  },
)

function close() {
  emit('update:visible', false)
}

async function save() {
  if (!props.connId) return
  let v: any = textValue.value
  if (type.value !== 'string') {
    try {
      v = JSON.parse(textValue.value)
    } catch {
      /* 保持原值 */
    }
  }
  await setKey({ conn_id: props.connId!, db: props.db, type: type.value, key: props.keyName, value: v })
  toast.success('保存成功')
  close()
}

function openDeleteConfirm() {
  confirmDeleteOpen.value = true
}

async function del() {
  if (!props.connId) return
  await deleteKey({ conn_id: props.connId!, db: props.db, key: props.keyName })
  confirmDeleteOpen.value = false
  toast.success('删除成功')
  emit('refresh')
  close()
}

async function applyTTL() {
  if (!props.connId || ttlInput.value === undefined) return
  await setTTL({ conn_id: props.connId!, db: props.db, key: props.keyName, seconds: ttlInput.value })
  ttl.value = ttlInput.value
  toast.success('TTL 已更新')
}
</script>
