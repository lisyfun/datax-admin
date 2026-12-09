<template>
  <div class="flex min-h-0 flex-1 flex-col overflow-hidden bg-card">
    <!-- 顶部快捷命令条 -->
    <div class="flex shrink-0 flex-wrap items-center justify-between gap-2 border-b border-border-strong/75 bg-table-header px-4 py-2">
      <div class="flex flex-wrap items-center gap-2">
        <span class="inline-flex items-center gap-1.5 text-xs font-medium text-foreground">
          <Terminal class="size-3.5 text-primary" />
          Redis CLI
        </span>
        <Badge variant="info" class="font-mono text-[11px] tabular-nums">
          DB{{ db ?? 0 }}
        </Badge>
        <div class="hidden flex-wrap items-center gap-1 sm:flex">
          <button
            v-for="cmd in quickCommands"
            :key="cmd"
            type="button"
            class="rounded-none border border-border-strong/70 bg-background px-2 py-0.5 font-mono text-[11px] text-muted-foreground transition-colors duration-150 hover:border-border-strong hover:text-foreground"
            @click="applyQuickCommand(cmd)"
          >
            {{ cmd }}
          </button>
        </div>
      </div>

      <Button variant="ghost" size="xs" :disabled="!history.length && !output && !line" @click="clear">
        <Eraser class="size-3.5" />
        清空
      </Button>
    </div>

    <!-- 终端输出视口 -->
    <div
      ref="outputViewport"
      class="min-h-0 flex-1 overflow-y-auto bg-[#0c0f16] px-4 py-3.5 font-mono text-[13px] leading-relaxed text-zinc-100"
    >
      <div v-if="!history.length" class="space-y-1 text-zinc-500">
        <div>// Redis 交互式命令行就绪（当前库 DB{{ db ?? 0 }}）</div>
        <div>// 输入命令后按 Enter 执行，支持方向键 ↑ / ↓ 回溯历史命令</div>
      </div>

      <div v-else class="space-y-3">
        <div v-for="(entry, idx) in history" :key="idx" class="space-y-1">
          <div class="flex items-center gap-2 text-xs">
            <span class="font-semibold text-sky-400">DB{{ entry.db }} &gt;</span>
            <span class="text-zinc-100">{{ entry.cmd }}</span>
            <span class="ml-auto text-[11px] tabular-nums text-zinc-500">{{ entry.time }}</span>
          </div>
          <pre
            class="m-0 whitespace-pre-wrap break-all pl-4 text-[13px]"
            :class="entry.error ? 'text-rose-400' : 'text-emerald-300/95'"
          >{{ entry.result }}</pre>
        </div>
      </div>
    </div>

    <!-- 底部命令输入栏 -->
    <div class="flex shrink-0 items-center gap-2 border-t border-border-strong/80 bg-card px-4 py-2.5">
      <span class="shrink-0 font-mono text-xs font-semibold tabular-nums text-primary">
        DB{{ db ?? 0 }} &gt;
      </span>
      <Input
        v-model="line"
        placeholder="输入命令，例如：GET foo、LRANGE mylist 0 10 或 INFO server"
        class="h-8 flex-1 font-mono text-xs"
        @keyup.enter="run"
        @keydown.up.prevent="navigateHistory(-1)"
        @keydown.down.prevent="navigateHistory(1)"
      />
      <Button size="sm" :disabled="running || !line.trim()" @click="run">
        <Loader2 v-if="running" class="size-3.5 animate-spin" />
        <Play v-else class="size-3.5" />
        执行
      </Button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { nextTick, ref } from 'vue'
import { Eraser, Loader2, Play, Terminal } from '@lucide/vue'
import { toast } from 'vue-sonner'
import { execCommand } from '@/api/redis'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'

interface ConsoleEntry {
  db: number
  cmd: string
  result: string
  error?: boolean
  time: string
}

const props = defineProps<{ connId?: number; db?: number }>()
const line = ref('')
const output = ref('')
const running = ref(false)
const history = ref<ConsoleEntry[]>([])
const commandHistory = ref<string[]>([])
const historyIndex = ref(-1)
const outputViewport = ref<HTMLElement>()

const quickCommands = ['PING', 'DBSIZE', 'INFO server', 'KEYS *']

function formatNow() {
  return new Date().toLocaleTimeString('zh-CN', { hour12: false })
}

function applyQuickCommand(cmd: string) {
  line.value = cmd
  run()
}

function navigateHistory(delta: number) {
  if (!commandHistory.value.length) return
  const nextIdx =
    historyIndex.value === -1
      ? commandHistory.value.length - 1
      : Math.max(0, Math.min(commandHistory.value.length, historyIndex.value + delta))
  historyIndex.value = nextIdx
  line.value = commandHistory.value[nextIdx] ?? ''
}

function clear() {
  line.value = ''
  output.value = ''
  history.value = []
}

async function scrollToBottom() {
  await nextTick()
  if (outputViewport.value) {
    outputViewport.value.scrollTop = outputViewport.value.scrollHeight
  }
}

async function run() {
  const cmd = line.value.trim()
  if (!props.connId || !cmd) return
  running.value = true
  commandHistory.value.push(cmd)
  historyIndex.value = -1
  try {
    const { data } = await execCommand({ conn_id: props.connId!, db: props.db, line: cmd })
    const res = data.result
    const formatted = typeof res === 'string' ? res : JSON.stringify(res, null, 2)
    output.value = formatted
    history.value.push({
      db: props.db ?? 0,
      cmd,
      result: formatted || '(empty)',
      time: formatNow(),
    })
    line.value = ''
    toast.success('执行成功')
  } catch (e: any) {
    const errMsg = e?.response?.data?.error || String(e)
    output.value = errMsg
    history.value.push({
      db: props.db ?? 0,
      cmd,
      result: errMsg,
      error: true,
      time: formatNow(),
    })
    toast.error('执行失败')
  } finally {
    running.value = false
    await scrollToBottom()
  }
}
</script>
