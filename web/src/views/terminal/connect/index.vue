<template>
  <div class="terminal-connect" :class="{ 'fullscreen-mode': isFullscreen }">
    <div class="flex h-full min-h-0 flex-col overflow-hidden">
      <!-- 顶部工作台工具栏 -->
      <header class="flex shrink-0 flex-wrap items-center justify-between gap-3 border-b border-border-strong bg-table-header px-4 py-2.5">
        <div class="flex min-w-0 items-center gap-2.5">
          <Button
            variant="ghost"
            size="icon-sm"
            class="text-muted-foreground hover:text-foreground"
            title="返回终端列表"
            aria-label="返回终端列表"
            @click="handleBack"
          >
            <ArrowLeft class="size-4" />
          </Button>
          <span
            class="flex size-7 shrink-0 items-center justify-center rounded-none border border-border-strong bg-card text-foreground"
          >
            <TerminalIcon class="size-3.5" />
          </span>
          <div class="flex min-w-0 flex-wrap items-center gap-2">
            <span class="truncate text-sm font-semibold text-foreground">
              {{ terminalInfo?.name || 'SSH 终端' }}
            </span>
            <span
              v-if="terminalInfo"
              class="code-inline hidden max-w-[260px] truncate tabular-nums text-muted-foreground sm:inline-flex"
            >
              {{ terminalInfo.username }}@{{ terminalInfo.host }}:{{ terminalInfo.port }}
            </span>
            <Badge
              :variant="connected ? 'success' : connecting ? 'info' : 'neutral'"
              class="gap-1.5"
            >
              <span
                class="size-1.5 rounded-none"
                :class="
                  connected
                    ? 'bg-success'
                    : connecting
                      ? 'bg-info'
                      : 'bg-muted-foreground/60'
                "
              />
              {{ connected ? '已连接' : connecting ? '连接中…' : '未连接' }}
            </Badge>
          </div>
        </div>

        <div class="flex flex-wrap items-center gap-1.5">
          <!-- 字号控制组 -->
          <div
            class="inline-flex items-center rounded-none border border-border-strong/80 bg-card p-0.5"
            title="字体大小"
          >
            <Button
              variant="ghost"
              size="icon-xs"
              title="减小字体"
              aria-label="减小字体"
              :disabled="!connected || fontSize <= 8"
              @click="decreaseFontSize"
            >
              <Minus class="size-3" />
            </Button>
            <span class="min-w-[40px] px-1 text-center font-mono text-[11px] tabular-nums text-muted-foreground">
              {{ fontSize }}px
            </span>
            <Button
              variant="ghost"
              size="icon-xs"
              title="增大字体"
              aria-label="增大字体"
              :disabled="!connected || fontSize >= 32"
              @click="increaseFontSize"
            >
              <Plus class="size-3" />
            </Button>
          </div>

          <!-- 行高控制组 -->
          <div
            class="hidden items-center rounded-none border border-border-strong/80 bg-card p-0.5 sm:inline-flex"
            title="行高"
          >
            <Button
              variant="ghost"
              size="icon-xs"
              title="减小行高"
              aria-label="减小行高"
              :disabled="!connected || lineHeight <= 1.0"
              @click="decreaseLineHeight"
            >
              <Minus class="size-3" />
            </Button>
            <span class="min-w-[36px] px-1 text-center font-mono text-[11px] tabular-nums text-muted-foreground">
              {{ lineHeight.toFixed(1) }}×
            </span>
            <Button
              variant="ghost"
              size="icon-xs"
              title="增大行高"
              aria-label="增大行高"
              :disabled="!connected || lineHeight >= 2.0"
              @click="increaseLineHeight"
            >
              <Plus class="size-3" />
            </Button>
          </div>

          <!-- 粗体切换 -->
          <Button
            :variant="isBold ? 'secondary' : 'outline'"
            size="icon-sm"
            title="切换粗体显示"
            aria-label="切换粗体显示"
            :disabled="!connected"
            @click="toggleFontWeight"
          >
            <Bold class="size-3.5" />
          </Button>

          <Separator orientation="vertical" class="mx-1 h-5" />

          <!-- 信息与全屏 -->
          <Button
            v-if="terminalInfo"
            :variant="showInfoPanel ? 'secondary' : 'outline'"
            size="sm"
            @click="toggleInfoPanel"
          >
            <ChevronUp v-if="showInfoPanel" class="size-3.5" />
            <ChevronDown v-else class="size-3.5" />
            <span class="hidden sm:inline">{{ showInfoPanel ? '收起详情' : '主机详情' }}</span>
          </Button>

          <Button
            variant="outline"
            size="icon-sm"
            :title="isFullscreen ? '退出全屏 (F11)' : '全屏模式 (F11)'"
            :aria-label="isFullscreen ? '退出全屏' : '全屏模式'"
            @click="toggleFullscreen"
          >
            <Minimize2 v-if="isFullscreen" class="size-3.5" />
            <Maximize2 v-else class="size-3.5" />
          </Button>

          <Separator orientation="vertical" class="mx-1 h-5" />

          <!-- 连接控制 -->
          <Button
            v-if="!connected"
            size="sm"
            :disabled="connecting || !terminalInfo"
            @click="handleConnect"
          >
            <Loader2 v-if="connecting" class="size-3.5 animate-spin" />
            <CirclePlay v-else class="size-3.5" />
            {{ connecting ? '连接中…' : '连接' }}
          </Button>
          <Button
            v-else
            variant="destructive-soft"
            size="sm"
            @click="handleDisconnect"
          >
            <X class="size-3.5" />
            断开连接
          </Button>
        </div>
      </header>

      <!-- 主机元信息条 -->
      <div
        v-if="terminalInfo && showInfoPanel"
        class="terminal-info shrink-0 border-b border-border-strong/80 bg-surface-subtle px-4 py-2.5"
      >
        <dl class="grid grid-cols-2 gap-x-6 gap-y-2 text-xs sm:grid-cols-3 lg:grid-cols-6">
          <div v-for="item in terminalInfoData" :key="item.label" class="min-w-0">
            <dt class="text-[11px] text-muted-foreground">{{ item.label }}</dt>
            <dd
              class="mt-0.5 truncate font-medium text-foreground"
              :class="{ 'font-mono tabular-nums': item.mono }"
            >
              {{ item.value }}
            </dd>
          </div>
        </dl>
      </div>

      <!-- 终端画布：保持 ref 与 DOM 层级不变，避免影响 FitAddon -->
      <div
        ref="terminalContainer"
        class="terminal-container"
        :class="{ connected }"
        tabindex="0"
        @click="handleTerminalClick"
        @contextmenu.prevent="handleRightClick"
        @focus="handleTerminalFocus"
      >
        <template v-if="!connected">
          <div class="terminal-placeholder">
            <div class="mx-auto mb-4 flex size-14 items-center justify-center rounded-none border border-white/25 bg-white/[0.04] text-zinc-300">
              <TerminalIcon class="size-6" />
            </div>
            <h2 class="text-base font-medium text-zinc-100">
              {{ terminalInfo?.name || '准备建立 SSH 会话' }}
            </h2>
            <p
              v-if="terminalInfo"
              class="mt-1.5 font-mono text-xs tabular-nums text-zinc-400"
            >
              ssh {{ terminalInfo.username }}@{{ terminalInfo.host }} -p {{ terminalInfo.port }}
            </p>
            <p v-else class="mt-1.5 text-xs text-zinc-400">
              正在读取主机配置…
            </p>
            <div class="mt-5 flex items-center justify-center gap-2">
              <Button
                size="sm"
                :disabled="connecting || !terminalInfo"
                @click.stop="handleConnect"
              >
                <Loader2 v-if="connecting" class="size-3.5 animate-spin" />
                <CirclePlay v-else class="size-3.5" />
                {{ connecting ? '正在连接…' : '连接终端' }}
              </Button>
            </div>
            <div class="mt-6 flex flex-wrap items-center justify-center gap-x-4 gap-y-1.5 text-[11px] text-zinc-500">
              <span>选中即自动复制</span>
              <span>·</span>
              <span>右键快速粘贴</span>
              <span>·</span>
              <span>F11 切换全屏</span>
            </div>
          </div>
        </template>
        <template v-else>
          <div id="terminal" ref="terminalMountRef" class="terminal-content"></div>
        </template>

        <!-- 操作提示 -->
        <div v-if="showCopyTip" class="action-feedback copy-feedback">
          <CircleCheck class="size-3.5 text-emerald-400" />
          <span>已复制到剪贴板</span>
        </div>
        <div v-if="showPasteTip" class="action-feedback paste-feedback">
          <CircleCheck class="size-3.5 text-emerald-400" />
          <span>已粘贴</span>
        </div>
      </div>

      <!-- 底部终端状态栏 -->
      <footer class="flex h-7 shrink-0 items-center justify-between gap-4 border-t border-white/10 bg-[#090b10] px-4 font-mono text-[11px] text-zinc-400">
        <div class="flex min-w-0 items-center gap-2.5">
          <span class="inline-flex items-center gap-1.5">
            <span
              class="size-1.5 rounded-none"
              :class="connected ? 'bg-emerald-400' : connecting ? 'bg-sky-400' : 'bg-zinc-500'"
            />
            <span class="text-zinc-300">{{ connected ? 'SSH CONNECTED' : connecting ? 'CONNECTING' : 'DISCONNECTED' }}</span>
          </span>
          <span class="text-zinc-600">|</span>
          <span v-if="terminalInfo" class="truncate tabular-nums">
            {{ terminalInfo.username }}@{{ terminalInfo.host }}:{{ terminalInfo.port }}
          </span>
        </div>
        <div class="hidden shrink-0 items-center gap-3 tabular-nums sm:flex">
          <span>UTF-8</span>
          <span class="text-zinc-600">·</span>
          <span>{{ fontSize }}px / {{ lineHeight.toFixed(1) }}×</span>
          <span class="text-zinc-600">·</span>
          <span class="text-zinc-500">选中复制 · 右键粘贴</span>
        </div>
      </footer>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { ref, computed, watch, onMounted, onBeforeUnmount, nextTick } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { toast } from 'vue-sonner';
import {
  ArrowLeft,
  Bold,
  CirclePlay,
  Terminal as TerminalIcon,
  ChevronUp,
  ChevronDown,
  X,
  Minus,
  Plus,
  Maximize2,
  Minimize2,
  CircleCheck,
  Loader2,
} from '@lucide/vue';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Separator } from '@/components/ui/separator';
import type { TerminalInfo } from '@/types/terminal';
import terminalApi from '@/api/terminal';
import { Terminal } from '@xterm/xterm';
import { FitAddon } from '@xterm/addon-fit';
import { WebLinksAddon } from '@xterm/addon-web-links';
import { WebglAddon } from '@xterm/addon-webgl';
import '@xterm/xterm/css/xterm.css';

const route = useRoute();
const router = useRouter();
const terminalId = computed(() => Number(route.params.id));

const terminalInfo = ref<TerminalInfo>();
const connecting = ref(false);
const connected = ref(false);
const isFullscreen = ref(false);
const showInfoPanel = ref(true);
const terminalContainer = ref<HTMLElement>();
const terminalMountRef = ref<HTMLElement>();
let terminal: Terminal | null = null;
let fitAddon: FitAddon | null = null;
let webglAddon: WebglAddon | null = null;
let socket: WebSocket | null = null;
let resizeTimer: number | null = null;
let reconnectTimer: number | null = null;
let fullscreenFitTimer: number | null = null;
let copyTipTimer: number | null = null;
let pasteTipTimer: number | null = null;
let resizeObserver: ResizeObserver | null = null;
let reconnectAttempts = 0;
let isUnmounted = false;

const RECONNECT_INTERVAL = 3000; // 3秒后尝试重连
const MAX_RECONNECT_ATTEMPTS = 3; // 最大重连次数

// 字体设置相关
const fontSize = ref(14);
const isBold = ref(false);
const lineHeight = ref(1.3);
const hasSelection = ref(false);

// 显示气泡提示的配置
const showCopyTip = ref(false);
const showPasteTip = ref(false);

const triggerCopyTip = () => {
  showCopyTip.value = true;
  if (copyTipTimer) clearTimeout(copyTipTimer);
  copyTipTimer = window.setTimeout(() => {
    showCopyTip.value = false;
    copyTipTimer = null;
  }, 1000);
};

const triggerPasteTip = () => {
  showPasteTip.value = true;
  if (pasteTipTimer) clearTimeout(pasteTipTimer);
  pasteTipTimer = window.setTimeout(() => {
    showPasteTip.value = false;
    pasteTipTimer = null;
  }, 1000);
};

const removeFullscreenClasses = () => {
  document.documentElement.classList.remove('terminal-fullscreen');
  document.body.classList.remove('terminal-fullscreen-body');
};

// 从本地存储加载字体设置
const loadFontSettings = () => {
  if (!Number.isFinite(terminalId.value) || terminalId.value <= 0) return;
  const savedSettings = localStorage.getItem(`terminal_settings_${terminalId.value}`);
  if (!savedSettings) return;
  try {
    const settings = JSON.parse(savedSettings);
    const parsedSize = Number(settings?.fontSize);
    const parsedLineHeight = Number(settings?.lineHeight);
    fontSize.value =
      Number.isFinite(parsedSize) && parsedSize >= 8 && parsedSize <= 32 ? parsedSize : 14;
    isBold.value = settings?.fontWeight === 'bold';
    lineHeight.value =
      Number.isFinite(parsedLineHeight) && parsedLineHeight >= 1.0 && parsedLineHeight <= 2.0
        ? Math.round(parsedLineHeight * 10) / 10
        : 1.3;
  } catch {
    // 本地存储损坏时回退默认值
    fontSize.value = 14;
    isBold.value = false;
    lineHeight.value = 1.3;
  }
};

// 保存字体设置到本地存储
const saveFontSettings = () => {
  if (Number.isFinite(terminalId.value) && terminalId.value > 0) {
    localStorage.setItem(
      `terminal_settings_${terminalId.value}`,
      JSON.stringify({
        fontSize: fontSize.value,
        fontWeight: isBold.value ? 'bold' : 'normal',
        lineHeight: lineHeight.value
      })
    );
  }
};

const fitTerminal = () => {
  if (!terminal || !fitAddon) return;
  try {
    fitAddon.fit();
  } catch {
    // 容器未挂载或尺寸为 0 时忽略
  }
};

const sendTerminalResize = () => {
  if (socket?.readyState === WebSocket.OPEN && terminal) {
    socket.send(JSON.stringify({
      type: 'resize',
      data: JSON.stringify({
        cols: terminal.cols,
        rows: terminal.rows,
      }),
    }));
  }
};

// 应用字体设置到终端
const applyFontSettings = () => {
  if (terminal) {
    terminal.options.fontSize = fontSize.value;
    terminal.options.fontWeight = isBold.value ? 'bold' : 'normal';
    terminal.options.lineHeight = lineHeight.value;
    fitTerminal();
  }
};

// 增大字体
const increaseFontSize = () => {
  if (fontSize.value < 32) {
    fontSize.value += 1;
    applyFontSettings();
    saveFontSettings();
  }
};

// 减小字体
const decreaseFontSize = () => {
  if (fontSize.value > 8) {
    fontSize.value -= 1;
    applyFontSettings();
    saveFontSettings();
  }
};

// 切换字体粗细
const toggleFontWeight = () => {
  isBold.value = !isBold.value;
  applyFontSettings();
  saveFontSettings();
};

// 增大行高
const increaseLineHeight = () => {
  if (lineHeight.value < 2.0) {
    lineHeight.value = Math.round((lineHeight.value + 0.1) * 10) / 10;
    applyFontSettings();
    saveFontSettings();
  }
};

// 减小行高
const decreaseLineHeight = () => {
  if (lineHeight.value > 1.0) {
    lineHeight.value = Math.round((lineHeight.value - 0.1) * 10) / 10;
    applyFontSettings();
    saveFontSettings();
  }
};

// 处理F11键全屏切换
const handleF11KeyDown = (e: KeyboardEvent) => {
  if (e.key === 'F11') {
    e.preventDefault();
    toggleFullscreen();
  }
};

// 终端信息展示数据
const terminalInfoData = computed(() => {
  if (!terminalInfo.value) return [];
  return [
    {
      label: '终端名称',
      value: terminalInfo.value.name,
      mono: false,
    },
    {
      label: '主机地址',
      value: terminalInfo.value.host,
      mono: true,
    },
    {
      label: 'SSH 端口',
      value: terminalInfo.value.port.toString(),
      mono: true,
    },
    {
      label: '用户名',
      value: terminalInfo.value.username,
      mono: true,
    },
    {
      label: '最后在线',
      value: formatDate(terminalInfo.value.lastSeen),
      mono: true,
    },
    {
      label: '创建时间',
      value: formatDate(terminalInfo.value.createdAt),
      mono: true,
    },
  ];
});

// 格式化日期
const formatDate = (date: string) => {
  if (!date) return '-';
  return new Date(date).toLocaleString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
    hour12: false
  });
};

// 获取终端信息
const fetchTerminalInfo = async (): Promise<TerminalInfo | undefined> => {
  if (!Number.isFinite(terminalId.value) || terminalId.value <= 0) return undefined;
  try {
    const res = await terminalApi.getTerminalById(terminalId.value);
    terminalInfo.value = res.data;
    return res.data;
  } catch {
    if (isUnmounted) return undefined;
    toast.error('获取终端信息失败');
    router.push('/terminal/list');
    return undefined;
  }
};

const buildWsUrl = () => {
  const wsProtocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
  const wsHost = window.location.host;
  const basePath = window.location.pathname.split('/')[1] || '';
  return `${wsProtocol}//${wsHost}/${basePath ? basePath + '/' : ''}ws/terminals/${terminalId.value}`;
};

// 清理 xterm 实例、addon 与 ResizeObserver
const disposeTerminal = () => {
  if (resizeTimer) {
    clearTimeout(resizeTimer);
    resizeTimer = null;
  }
  if (fullscreenFitTimer) {
    clearTimeout(fullscreenFitTimer);
    fullscreenFitTimer = null;
  }
  resizeObserver?.disconnect();
  resizeObserver = null;

  if (webglAddon) {
    try {
      webglAddon.dispose();
    } catch {
      // 忽略已释放的 WebGL 上下文
    }
    webglAddon = null;
  }
  if (fitAddon) {
    try {
      fitAddon.dispose();
    } catch {
      // ignore
    }
    fitAddon = null;
  }
  if (terminal) {
    terminal.dispose();
    terminal = null;
  }
};

// 统一清理会话（定时器 + WebSocket + xterm + ResizeObserver）
const cleanupSession = (closeReason = '清理会话') => {
  if (reconnectTimer) {
    clearTimeout(reconnectTimer);
    reconnectTimer = null;
  }
  if (socket) {
    const existing = socket;
    socket = null;
    existing.onopen = null;
    existing.onmessage = null;
    existing.onclose = null;
    existing.onerror = null;
    if (existing.readyState === WebSocket.OPEN || existing.readyState === WebSocket.CONNECTING) {
      existing.close(1000, closeReason);
    }
  }
  disposeTerminal();
};

// 初始化终端
const initTerminal = () => {
  if (!terminalContainer.value) return;

  // 等待DOM元素准备好
  const terminalElement = terminalMountRef.value || document.getElementById('terminal');
  if (!terminalElement) {
    return;
  }

  disposeTerminal();

  // 创建终端实例
  terminal = new Terminal({
    cursorBlink: true,
    theme: {
      background: '#0c0f16',
      foreground: '#e4e8f1',
      cursor: '#60a5fa',
      cursorAccent: '#0c0f16',
      selectionBackground: 'rgba(96, 165, 250, 0.28)',
      black: '#1e2433',
      red: '#f87171',
      green: '#4ade80',
      yellow: '#facc15',
      blue: '#60a5fa',
      magenta: '#c084fc',
      cyan: '#22d3ee',
      white: '#e4e8f1',
      brightBlack: '#64748b',
      brightRed: '#fca5a5',
      brightGreen: '#86efac',
      brightYellow: '#fde047',
      brightBlue: '#93c5fd',
      brightMagenta: '#d8b4fe',
      brightCyan: '#67e8f9',
      brightWhite: '#f8fafc',
    },
    fontSize: fontSize.value,
    fontFamily: '"JetBrains Mono", "SF Mono", Menlo, Monaco, Consolas, "Courier New", monospace',
    fontWeight: isBold.value ? 'bold' : 'normal',
    scrollback: 1000,
    convertEol: true,
    lineHeight: lineHeight.value,
    letterSpacing: 0.4,
    allowTransparency: true,
    rightClickSelectsWord: true, // 右键选中单词
  });

  // 添加插件（复用单一 FitAddon 实例）
  fitAddon = new FitAddon();
  terminal.loadAddon(fitAddon);
  terminal.loadAddon(new WebLinksAddon());

  // 添加WebGL渲染插件提高性能
  try {
    const addon = new WebglAddon();
    addon.onContextLoss(() => {
      addon.dispose();
      if (webglAddon === addon) {
        webglAddon = null;
      }
    });
    terminal.loadAddon(addon);
    webglAddon = addon;
  } catch {
    // WebGL渲染初始化失败，将使用Canvas渲染
  }

  // 监听选择事件，自动复制选中的内容
  terminal.onSelectionChange(() => {
    const hasTextSelected = terminal?.hasSelection() || false;
    hasSelection.value = hasTextSelected;

    if (hasTextSelected) {
      copySelectionToClipboard();
    }
  });

  // 挂载终端
  terminal.open(terminalElement);

  // 调整终端大小
  fitTerminal();

  // 全屏模式下调整xterm元素样式
  if (isFullscreen.value) {
    const xtermElement = terminalElement.querySelector('.xterm');
    if (xtermElement) {
      (xtermElement as HTMLElement).style.height = '100%';
    }
  }

  // 监听窗口大小变化
  resizeObserver?.disconnect();
  resizeObserver = new ResizeObserver(() => {
    if (resizeTimer) {
      clearTimeout(resizeTimer);
    }

    resizeTimer = window.setTimeout(() => {
      resizeTimer = null;
      if (isUnmounted) return;
      fitTerminal();
      sendTerminalResize();
    }, 100);
  });
  resizeObserver.observe(terminalContainer.value);

  // 监听终端输入
  terminal.onData((data) => {
    if (socket?.readyState === WebSocket.OPEN) {
      socket.send(JSON.stringify({ type: 'input', data }));
    }
  });

  // 监听终端大小变化
  terminal.onResize((size) => {
    if (socket?.readyState === WebSocket.OPEN) {
      socket.send(JSON.stringify({
        type: 'resize',
        data: JSON.stringify({
          cols: size.cols,
          rows: size.rows,
        }),
      }));
    }
  });

  // 聚焦终端
  terminal.focus();

  // 全屏模式下需要额外调整布局
  if (isFullscreen.value && terminal) {
    fullscreenFitTimer = window.setTimeout(() => {
      fullscreenFitTimer = null;
      if (!isUnmounted) {
        fitTerminal();
      }
    }, 100);
  }
};

// 为新建和重连的 WebSocket 统一绑定事件处理
const attachSocketHandlers = (ws: WebSocket, isReconnect = false) => {
  ws.onopen = async () => {
    if (isUnmounted || socket !== ws) {
      ws.onclose = null;
      ws.close(1000, '组件卸载');
      return;
    }

    reconnectAttempts = 0;
    connected.value = true;
    connecting.value = false;

    if (!terminal) {
      await nextTick();
      if (isUnmounted || socket !== ws) return;
      initTerminal();
    }

    toast.success(isReconnect ? '终端重新连接成功' : '终端连接成功');
    terminal?.focus();
    sendTerminalResize();
  };

  ws.onmessage = (event) => {
    if (isUnmounted || socket !== ws) return;
    try {
      const data = JSON.parse(event.data);
      switch (data.type) {
        case 'output':
          terminal?.write(data.data);
          break;
        case 'error':
          toast.error(data.data);
          break;
        default:
          break;
      }
    } catch {
      // 解析WebSocket消息失败，静默处理
    }
  };

  ws.onclose = (event) => {
    if (isUnmounted || socket !== ws) return;
    socket = null;
    connected.value = false;
    connecting.value = false;
    disposeTerminal();

    if (event.code !== 1000) {
      if (!isReconnect) {
        toast.warning('终端连接已断开，正在尝试重新连接...');
      }
      scheduleReconnect();
    } else if (event.reason !== '用户主动关闭连接') {
      toast.warning('终端连接已断开');
    }
  };

  ws.onerror = () => {
    if (isUnmounted || socket !== ws) return;
    if (!isReconnect) {
      toast.error('终端连接失败');
    }
  };
};

// 重连调度
const scheduleReconnect = () => {
  if (isUnmounted || !Number.isFinite(terminalId.value) || terminalId.value <= 0) {
    return;
  }
  if (reconnectAttempts >= MAX_RECONNECT_ATTEMPTS) {
    reconnectAttempts = 0;
    toast.error('重连失败，请手动重新连接');
    return;
  }

  if (reconnectTimer) {
    clearTimeout(reconnectTimer);
  }

  reconnectAttempts += 1;
  reconnectTimer = window.setTimeout(() => {
    reconnectTimer = null;
    if (isUnmounted || !Number.isFinite(terminalId.value) || terminalId.value <= 0) {
      return;
    }
    connecting.value = true;
    const ws = new WebSocket(buildWsUrl());
    socket = ws;
    attachSocketHandlers(ws, true);
  }, RECONNECT_INTERVAL);
};

// 连接终端
const handleConnect = async () => {
  if (!terminalInfo.value || !Number.isFinite(terminalId.value) || terminalId.value <= 0) {
    return;
  }

  try {
    connecting.value = true;
    reconnectAttempts = 0;

    // 统一清理旧连接、旧终端与定时器
    cleanupSession('重新连接');

    // 先设置连接状态，让DOM元素显示出来
    connected.value = true;
    await nextTick();
    if (isUnmounted) return;

    // 初始化终端
    initTerminal();
    if (!terminal) {
      throw new Error('终端初始化失败');
    }

    const ws = new WebSocket(buildWsUrl());
    socket = ws;
    attachSocketHandlers(ws, false);
  } catch {
    cleanupSession('连接失败');
    toast.error('连接终端失败');
    connected.value = false;
    connecting.value = false;
  }
};

// 切换信息面板显示/隐藏
const toggleInfoPanel = () => {
  showInfoPanel.value = !showInfoPanel.value;

  nextTick(() => {
    fitTerminal();
  });
};

// 切换全屏
const toggleFullscreen = () => {
  isFullscreen.value = !isFullscreen.value;

  // 全屏模式下默认隐藏信息面板
  if (isFullscreen.value) {
    showInfoPanel.value = false;
    document.documentElement.classList.add('terminal-fullscreen');
    document.body.classList.add('terminal-fullscreen-body');
  } else {
    showInfoPanel.value = true;
    removeFullscreenClasses();
  }

  nextTick(() => {
    if (terminal) {
      fitTerminal();

      const terminalElement = terminalMountRef.value || document.getElementById('terminal');
      if (terminalElement) {
        const xtermElement = terminalElement.querySelector('.xterm');
        if (xtermElement) {
          (xtermElement as HTMLElement).style.height = '100%';
        }
      }
    }
  });
};

// 返回列表
const handleBack = () => {
  router.push('/terminal/list');
};

// 关闭终端连接
const handleDisconnect = () => {
  reconnectAttempts = 0;
  cleanupSession('用户主动关闭连接');
  connected.value = false;
  connecting.value = false;
  toast.success('终端连接已关闭');
};

// 自动复制选中内容到剪贴板
const copySelectionToClipboard = () => {
  if (!terminal || !terminal.hasSelection()) return;

  const selection = terminal.getSelection();
  if (!selection) return;

  // 优先使用 Clipboard API
  if (navigator.clipboard && window.isSecureContext) {
    navigator.clipboard.writeText(selection)
      .then(() => {
        showCopiedFeedback();
      })
      .catch(() => {
        // 降级处理
        fallbackCopyTextToClipboard(selection);
      });
  } else {
    // 不支持 Clipboard API，直接降级
    fallbackCopyTextToClipboard(selection);
  }
};

// 降级方案
function fallbackCopyTextToClipboard(text: string) {
  const textArea = document.createElement("textarea");
  textArea.value = text;
  // 避免页面滚动
  textArea.style.position = "fixed";
  textArea.style.top = "0";
  textArea.style.left = "0";
  textArea.style.width = "2em";
  textArea.style.height = "2em";
  textArea.style.padding = "0";
  textArea.style.border = "none";
  textArea.style.outline = "none";
  textArea.style.boxShadow = "none";
  textArea.style.background = "transparent";
  document.body.appendChild(textArea);
  textArea.focus();
  textArea.select();

  try {
    const successful = document.execCommand('copy');
    if (successful) {
      showCopiedFeedback();
    } else {
      toast.error('复制失败，请手动复制');
    }
  } catch (err) {
    toast.error('复制失败，请手动复制');
  }
  document.body.removeChild(textArea);
}

// 显示复制成功的反馈
const showCopiedFeedback = () => {
  triggerCopyTip();
};

// 处理右键点击，直接粘贴
const handleRightClick = async (e: MouseEvent) => {
  if (!connected.value || !terminal) return;

  // 1. 优先 Clipboard API
  if (navigator.clipboard && navigator.clipboard.readText) {
    try {
      const text = await navigator.clipboard.readText();
      if (text && socket?.readyState === WebSocket.OPEN) {
        socket.send(JSON.stringify({ type: 'input', data: text }));
        triggerPasteTip();
      } else {
        toast.warning('剪贴板为空，请先复制内容');
      }
      return;
    } catch {
      // 失败降级
    }
  }

  // 2. 尝试 execCommand（大概率无效，但可尝试）
  let pasted = false;
  try {
    const textArea = document.createElement('textarea');
    textArea.style.position = 'fixed';
    textArea.style.opacity = '0';
    document.body.appendChild(textArea);
    textArea.focus();
    if (document.execCommand('paste')) {
      const text = textArea.value;
      if (text && socket?.readyState === WebSocket.OPEN) {
        socket.send(JSON.stringify({ type: 'input', data: text }));
        triggerPasteTip();
        pasted = true;
      }
    }
    document.body.removeChild(textArea);
  } catch {
    // 失败
  }

  if (!pasted) {
    // 3. 最终提示用户手动粘贴
    toast.warning('浏览器限制，无法自动粘贴，请使用快捷键 shift+insert 粘贴');
    terminal.focus();
  }
};

// 粘贴事件处理
const handlePasteEvent = async (event: ClipboardEvent) => {
  if (!connected.value || !terminal) return;

  event.preventDefault();
  event.stopPropagation();

  try {
    // 优先从事件中获取数据
    let text = event.clipboardData?.getData('text') || '';

    // 如果事件中没有数据，尝试其他方法
    if (!text || !text.trim()) {
      text = await readClipboard();
    }

    if (text && text.trim()) {
      if (socket?.readyState === WebSocket.OPEN) {
        socket.send(JSON.stringify({ type: 'input', data: text }));
        triggerPasteTip();
      } else {
        toast.warning('终端连接已断开');
      }
    } else {
      toast.warning('剪贴板内容为空');
    }
  } catch (e) {
    console.error('粘贴事件处理失败:', e);
    toast.warning('粘贴失败');
  }
};

// 请求剪贴板权限
const requestClipboardPermission = async () => {
  try {
    if (navigator.permissions) {
      const permission = await navigator.permissions.query({ name: 'clipboard-read' as PermissionName });
      return permission.state === 'granted';
    }
    return false;
  } catch (e) {
    console.warn('无法检查剪贴板权限:', e);
    return false;
  }
};

// 更可靠的剪贴板读取函数
const readClipboard = async (): Promise<string> => {
  let text = '';

  try {
    // 方法1: 现代剪贴板API（需要HTTPS或localhost）
    if (navigator.clipboard && navigator.clipboard.readText) {
      // 检查权限
      const hasPermission = await requestClipboardPermission();
      if (hasPermission || location.protocol === 'https:' || location.hostname === 'localhost') {
        text = await navigator.clipboard.readText();
        if (text) return text;
      }
    }
  } catch (e) {
    console.warn('现代剪贴板API失败:', e);
  }

  try {
    // 方法2: 使用execCommand降级方案
    const textArea = document.createElement('textarea');
    textArea.style.position = 'fixed';
    textArea.style.left = '-999999px';
    textArea.style.top = '-999999px';
    textArea.style.opacity = '0';
    textArea.style.pointerEvents = 'none';
    document.body.appendChild(textArea);

    textArea.focus();
    textArea.select();

    // 尝试执行粘贴命令
    const success = document.execCommand('paste');
    if (success && textArea.value) {
      text = textArea.value;
    }

    document.body.removeChild(textArea);

    if (text) return text;
  } catch (e) {
    console.warn('execCommand粘贴失败:', e);
  }

  // 方法3: 尝试从事件中获取（如果有的话）
  try {
    // 创建一个隐藏的可编辑元素来捕获粘贴事件
    const hiddenInput = document.createElement('div');
    hiddenInput.contentEditable = 'true';
    hiddenInput.style.position = 'fixed';
    hiddenInput.style.left = '-999999px';
    hiddenInput.style.top = '-999999px';
    hiddenInput.style.opacity = '0';
    hiddenInput.style.pointerEvents = 'none';
    document.body.appendChild(hiddenInput);

    return new Promise((resolve) => {
      const pasteHandler = (e: ClipboardEvent) => {
        e.preventDefault();
        const clipboardText = e.clipboardData?.getData('text') || '';
        hiddenInput.removeEventListener('paste', pasteHandler);
        document.body.removeChild(hiddenInput);
        resolve(clipboardText);
      };

      hiddenInput.addEventListener('paste', pasteHandler);
      hiddenInput.focus();

      // 模拟Ctrl+V
      const pasteEvent = new KeyboardEvent('keydown', {
        key: 'v',
        ctrlKey: true,
        bubbles: true
      });
      hiddenInput.dispatchEvent(pasteEvent);

      // 超时处理
      setTimeout(() => {
        hiddenInput.removeEventListener('paste', pasteHandler);
        if (document.body.contains(hiddenInput)) {
          document.body.removeChild(hiddenInput);
        }
        resolve('');
      }, 1000);
    });
  } catch (e) {
    console.warn('事件捕获粘贴失败:', e);
  }

  return '';
};

// 监听 Ctrl+V/⌘+V 粘贴
const handleKeyDown = async (event: KeyboardEvent) => {
  if (!connected.value || !terminal) return;

  // Windows/Linux: Ctrl+V，Mac: Meta+V (Cmd+V)
  if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 'v') {
    event.preventDefault();
    event.stopPropagation();

    try {
      const text = await readClipboard();

      if (text && text.trim()) {
        if (socket?.readyState === WebSocket.OPEN) {
          socket.send(JSON.stringify({ type: 'input', data: text }));
          triggerPasteTip();
        } else {
          toast.warning('终端连接已断开');
        }
      } else {
        toast.warning('剪贴板内容为空或无法访问，请尝试右键粘贴');
      }
    } catch (e) {
      console.error('粘贴失败:', e);
      toast.warning('粘贴失败，请尝试右键粘贴或检查浏览器权限');
    }
  }

  // 支持 Shift+Insert 粘贴（Linux/Windows 传统快捷键）
  if (event.shiftKey && event.key === 'Insert') {
    event.preventDefault();
    event.stopPropagation();

    try {
      const text = await readClipboard();
      if (text && text.trim() && socket?.readyState === WebSocket.OPEN) {
        socket.send(JSON.stringify({ type: 'input', data: text }));
        triggerPasteTip();
      } else if (!text || !text.trim()) {
        toast.warning('剪贴板内容为空');
      }
    } catch (e) {
      console.error('Shift+Insert 粘贴失败:', e);
      toast.warning('无法读取剪贴板内容，请检查浏览器权限');
    }
  }
};

// 监听路由终端 ID 变化，切换时自动清理并重连
watch(terminalId, async (newId, oldId) => {
  if (newId === oldId || isUnmounted) return;
  reconnectAttempts = 0;
  cleanupSession('切换终端');
  connected.value = false;
  connecting.value = false;
  terminalInfo.value = undefined;
  loadFontSettings();
  const info = await fetchTerminalInfo();
  if (!isUnmounted && info?.status === 'online') {
    handleConnect();
  }
});

// 组件挂载
onMounted(async () => {
  const info = await fetchTerminalInfo();
  loadFontSettings(); // 加载字体设置

  // 自动触发连接
  if (!isUnmounted && info?.status === 'online') {
    handleConnect();
  }

  // 监听粘贴与快捷键事件
  if (terminalContainer.value) {
    terminalContainer.value.addEventListener('paste', handlePasteEvent);
    terminalContainer.value.addEventListener('keydown', handleKeyDown);
  }
  window.addEventListener('keydown', handleF11KeyDown);
});

// 处理终端容器点击事件
const handleTerminalClick = () => {
  if (terminal && connected.value) {
    terminal.focus();
  }
};

// 处理终端容器焦点事件
const handleTerminalFocus = () => {
  if (terminal && connected.value) {
    terminal.focus();
  }
};

// 组件卸载前清理
onBeforeUnmount(() => {
  isUnmounted = true;
  reconnectAttempts = 0;
  cleanupSession('组件卸载');
  removeFullscreenClasses();

  if (copyTipTimer) {
    clearTimeout(copyTipTimer);
    copyTipTimer = null;
  }
  if (pasteTipTimer) {
    clearTimeout(pasteTipTimer);
    pasteTipTimer = null;
  }

  // 移除事件监听
  if (terminalContainer.value) {
    terminalContainer.value.removeEventListener('paste', handlePasteEvent);
    terminalContainer.value.removeEventListener('keydown', handleKeyDown);
  }
  window.removeEventListener('keydown', handleF11KeyDown);
});
</script>

<style>
html.terminal-fullscreen,
body.terminal-fullscreen-body {
  overflow: hidden !important;
  margin: 0 !important;
  padding: 0 !important;
}

body.terminal-fullscreen-body {
  height: 100vh !important;
  width: 100vw !important;
}
</style>

<style scoped>
.terminal-connect {
  padding: 0;
  height: 100dvh;
  width: 100vw;
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  z-index: 1000;
  background-color: var(--background);
  margin: 0;
  border: none;
  border-radius: 0;
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

.terminal-container {
  flex: 1;
  position: relative;
  background-color: #0c0f16;
  overflow: hidden;
  display: flex;
  flex-direction: column;
  min-height: 0;
}

.terminal-container.connected {
  padding: 10px 12px;
}

.terminal-container .terminal-placeholder {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  width: min(440px, calc(100% - 32px));
  text-align: center;
}

.terminal-container .terminal-content {
  width: 100%;
  height: 100%;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  background-color: #0c0f16;
}

.terminal-container .terminal-content :deep(.xterm) {
  height: 100% !important;
  display: flex;
  flex-direction: column;
  padding-left: 6px;
}

.terminal-container .terminal-content :deep(.xterm .xterm-viewport) {
  flex: 1;
}

.terminal-container .terminal-content :deep(.xterm canvas) {
  padding: 0;
  margin: 0;
}

/* 复制粘贴操作反馈 */
.action-feedback {
  position: absolute;
  background-color: #0f131a;
  border: 1px solid rgba(255, 255, 255, 0.28);
  color: #f8fafc;
  padding: 6px 12px;
  border-radius: 0px;
  font-family: var(--font-mono);
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.04em;
  display: flex;
  align-items: center;
  gap: 6px;
  z-index: 100;
  box-shadow: 3px 3px 0 0 #000000;
}

.action-feedback.copy-feedback {
  top: 16px;
  right: 16px;
}

.action-feedback.paste-feedback {
  bottom: 16px;
  right: 16px;
}
</style>
