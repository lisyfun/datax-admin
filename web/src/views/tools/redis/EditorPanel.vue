<template>
  <div class="flex flex-col overflow-hidden rounded-xl border border-border/80 bg-card">
    <!-- 顶部键值与操作栏 -->
    <div class="flex flex-wrap items-center justify-between gap-2.5 border-b border-border/70 bg-surface-subtle/60 px-4 py-2.5">
      <div class="flex min-w-0 flex-1 flex-wrap items-center gap-2">
        <Badge v-if="type" :variant="typeBadgeVariant" class="font-mono text-[11px] uppercase">
          {{ type }}
        </Badge>
        <Input
          :model-value="keyNameLocal"
          placeholder="Key 名称"
          disabled
          class="h-8 min-w-[200px] max-w-[320px] flex-1 bg-background font-mono text-xs"
        />
        <div class="flex items-center gap-1.5">
          <Input
            type="number"
            :min="-1"
            :model-value="ttlInput ?? ''"
            placeholder="TTL 秒（-1 永久）"
            class="h-8 w-[140px] bg-background font-mono text-xs tabular-nums"
            @update:model-value="onTtlInput"
          />
          <Button variant="outline" size="sm" @click="applyTTL">应用 TTL</Button>
        </div>
      </div>

      <div class="flex items-center gap-1.5">
        <Button variant="outline" size="sm" @click="refresh">
          <RefreshCw class="size-3.5" />
          刷新
        </Button>
        <Button variant="destructive-soft" size="sm" @click="openDeleteConfirm">
          <Trash2 class="size-3.5" />
          删除
        </Button>
        <Button size="sm" @click="save">
          <Save class="size-3.5" />
          保存
        </Button>
      </div>
    </div>

    <!-- 内容编辑区 -->
    <div class="p-4">
      <template v-if="type === 'set'">
        <div class="mb-2.5 flex items-center justify-between">
          <span class="text-xs font-medium text-foreground">Set 成员列表</span>
          <span class="font-mono text-xs tabular-nums text-muted-foreground">
            共 {{ members.length }} 项
          </span>
        </div>
        <div class="overflow-hidden rounded-lg border border-border/80">
          <Table>
            <TableHeader>
              <TableRow class="bg-surface-subtle/50 hover:bg-surface-subtle/50">
                <TableHead>Member</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow v-for="(member, index) in members" :key="index">
                <TableCell class="font-mono text-xs">{{ member }}</TableCell>
              </TableRow>
              <TableRow v-if="!members.length" class="hover:bg-transparent">
                <TableCell class="p-0">
                  <EmptyState title="当前 Set 为空" compact />
                </TableCell>
              </TableRow>
            </TableBody>
          </Table>
        </div>
      </template>
      <template v-else>
        <Textarea
          v-model="textValue"
          rows="16"
          spellcheck="false"
          placeholder="键值内容"
          class="min-h-[360px] resize-y bg-surface-subtle/35 font-mono text-[13px] leading-relaxed text-foreground field-sizing-fixed dark:bg-[#0d1017]"
        />
      </template>
    </div>

    <ConfirmDialog
      v-model:open="confirmDeleteOpen"
      title="删除 Key"
      :description="`确定删除 Key「${keyNameLocal}」吗？此操作不可撤销。`"
      confirm-text="删除"
      destructive
      @confirm="del"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, watch, computed } from 'vue'
import { RefreshCw, Save, Trash2 } from '@lucide/vue'
import { toast } from 'vue-sonner'
import { getKey, deleteKey, setKey, getTTL, setTTL } from '@/api/redis'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { Textarea } from '@/components/ui/textarea'

const props = defineProps<{ connId?: number; db?: number; keyName?: string }>()
const emit = defineEmits(['refresh'])
const type = ref('')
const ttl = ref<number>(-1)
const textValue = ref('')
const members = ref<string[]>([])
const ttlInput = ref<number | undefined>(undefined)
const confirmDeleteOpen = ref(false)
const keyNameLocal = computed(() => props.keyName || '')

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

async function load() {
  if (!props.connId || !props.keyName) return
  const { data } = await getKey({ conn_id: props.connId!, db: props.db, key: props.keyName! })
  type.value = data.type
  if (data.type === 'set') {
    members.value = Array.isArray(data.value) ? data.value : []
    textValue.value = ''
  } else {
    textValue.value = data.type === 'string' ? (data.value || '') : JSON.stringify(data.value, null, 2)
    members.value = []
  }
  const { data: t } = await getTTL({ conn_id: props.connId!, db: props.db, key: props.keyName! })
  ttl.value = t.ttl
  ttlInput.value = t.ttl
}

watch(() => [props.connId, props.keyName], () => load())
load()

async function save() {
  if (!props.connId || !props.keyName) return
  let v: any = textValue.value
  if (type.value !== 'string') {
    try {
      v = JSON.parse(textValue.value)
    } catch {
      /* 保持原值 */
    }
  }
  await setKey({ conn_id: props.connId!, db: props.db, type: type.value, key: props.keyName!, value: v })
  toast.success('保存成功')
}

function openDeleteConfirm() {
  confirmDeleteOpen.value = true
}
async function del() {
  if (!props.connId || !props.keyName) return
  await deleteKey({ conn_id: props.connId!, db: props.db, key: props.keyName! })
  confirmDeleteOpen.value = false
  toast.success('删除成功')
  emit('refresh')
}
async function applyTTL() {
  if (!props.connId || !props.keyName || ttlInput.value === undefined) return
  await setTTL({ conn_id: props.connId!, db: props.db, key: props.keyName!, seconds: ttlInput.value! })
  ttl.value = ttlInput.value
  toast.success('TTL 已更新')
}
async function refresh() {
  await load()
  toast.success('已刷新')
}
</script>
