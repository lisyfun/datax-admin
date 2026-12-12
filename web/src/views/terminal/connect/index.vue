<template>
  <div class="terminal-connect" :class="{ 'fullscreen-mode': isFullscreen }">
    <div class="flex h-full min-h-0 flex-col overflow-hidden">
      <!-- 顶部工作台工具栏 -->
      <header class="terminal-toolbar flex shrink-0 flex-wrap items-center justify-between gap-3 border-b border-border-strong bg-table-header px-4 py-2.5">
        <div class="flex min-w-0 items-center gap-3">
          <Button
            variant="ghost"
            size="icon-sm"
            class="terminal-back-btn text-muted-foreground hover:text-foreground"
            title="返回终端列表"
            aria-label="返回终端列表"
            @click="handleBack"
          >
            <ArrowLeft class="size-4" />
          </Button>
          <span class="terminal-emblem shrink-0">
            <TerminalIcon class="size-4" />
          </span>
          <div class="min-w-0">
            <div class="flex flex-wrap items-center gap-2">
              <span class="terminal-kicker">SSH SESSION</span>
              <span class="terminal-kicker-sep">//</span>
              <span class="terminal-kicker terminal-kicker-id">
                {{ terminalInfo ? `#${String(terminalInfo.id).padStart(2, '0')}` : '#--' }}
              </span>
              <Badge
                :variant="connected ? 'success' : connecting ? 'info' : 'neutral'"
                class="gap-1.5"
              >
                <span
                  class="terminal-status-dot"
                  :class="
                    connected
                      ? 'is-online'
                      : connecting
                        ? 'is-connecting'
                        : 'is-offline'
                  "
                />
                {{ connected ? '已连接' : connecting ? '连接中…' : '未连接' }}
              </Badge>
            </div>
            <div class="mt-1 flex min-w-0 flex-wrap items-center gap-x-2.5 gap-y-1">
              <span class="truncate text-sm leading-none font-semibold text-foreground">
                {{ terminalInfo?.name || 'SSH 终端' }}
              </span>
              <span
                v-if="terminalInfo"
                class="terminal-host-chip code-inline hidden max-w-[300px] truncate tabular-nums sm:inline-flex"
              >
                <Server class="size-3 shrink-0 text-muted-foreground" />
                <span class="truncate">
                  {{ terminalInfo.username }}@{{ terminalInfo.host }}:{{ terminalInfo.port }}
                </span>
              </span>
            </div>
          </div>
        </div>

        <div class="flex flex-wrap items-center gap-1.5">
          <!-- 终端设置：字体、光标、滚动、配色统一在设置面板中修改 -->
          <Button
            :variant="settingsOpen ? 'secondary' : 'outline'"
            size="sm"
            title="终端设置"
            aria-label="终端设置"
            @click="settingsOpen = true"
          >
            <Settings2 class="size-3.5" />
            <span class="hidden sm:inline">终端设置</span>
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

          <Separator orientation="vertical" class="mx-1 h-5" />

          <!-- 连接控制 -->
          <Button
            v-if="!connected"
            class="terminal-connect-btn"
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
        <dl class="terminal-metrics">
          <div v-for="item in terminalInfoData" :key="item.label" class="terminal-metric min-w-0">
            <dt class="terminal-metric-label">{{ item.label }}</dt>
            <dd
              class="terminal-metric-value truncate"
              :class="{ 'is-mono': item.mono }"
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
        @focusin="terminalFocused = true"
        @focusout="terminalFocused = false"
      >
        <div v-if="connecting" class="terminal-progress" aria-hidden="true"></div>
        <template v-if="!connected">
          <div class="terminal-placeholder">
            <div class="terminal-frame">
              <div class="terminal-frame-bar">
                <span class="terminal-frame-dots" aria-hidden="true">
                  <i class="bg-red-400/80"></i>
                  <i class="bg-amber-400/80"></i>
                  <i class="bg-emerald-400/80"></i>
                </span>
                <span class="terminal-frame-title">
                  ssh://{{ terminalInfo?.host || 'pending' }}
                </span>
                <span class="terminal-frame-state" :class="{ 'is-busy': connecting }">
                  {{ connecting ? 'DIALING' : 'STANDBY' }}
                </span>
              </div>

              <div class="terminal-frame-body">
                <div class="terminal-emblem terminal-emblem-lg mx-auto">
                  <TerminalIcon class="size-6" />
                </div>
                <p class="terminal-kicker mt-4">AWAITING CONNECTION</p>
                <h2 class="mt-1.5 text-lg leading-tight font-semibold text-zinc-100">
                  {{ terminalInfo?.name || '准备建立 SSH 会话' }}
                </h2>
                <p v-if="terminalInfo" class="terminal-command">
                  <span class="text-emerald-400/90">$</span>
                  <span>ssh {{ terminalInfo.username }}@{{ terminalInfo.host }} -p {{ terminalInfo.port }}</span>
                  <span class="terminal-caret" aria-hidden="true"></span>
                </p>
                <p v-else class="mt-2 text-xs text-zinc-400">
                  正在读取主机配置…
                </p>

                <div v-if="terminalInfo" class="terminal-chip-row">
                  <span class="terminal-chip">USER <b>{{ terminalInfo.username }}</b></span>
                  <span class="terminal-chip">PORT <b>{{ terminalInfo.port }}</b></span>
                  <span class="terminal-chip">
                    AUTH <b>{{ terminalInfo.authType === 'key' ? 'KEY' : 'PASSWORD' }}</b>
                  </span>
                </div>

                <div class="mt-6 flex items-center justify-center">
                  <Button
                    class="terminal-connect-btn"
                    size="sm"
                    :disabled="connecting || !terminalInfo"
                    @click.stop="handleConnect"
                  >
                    <Loader2 v-if="connecting" class="size-3.5 animate-spin" />
                    <CirclePlay v-else class="size-3.5" />
                    {{ connecting ? '正在连接…' : '连接终端' }}
                  </Button>
                </div>

                <div class="terminal-shortcuts">
                  <span><kbd>选中</kbd> 自动复制</span>
                  <span><kbd>右键</kbd> 快速粘贴</span>
                  <span><kbd>F11</kbd> 切换全屏</span>
                </div>
              </div>
            </div>
          </div>
        </template>
        <template v-else>
          <div id="terminal" ref="terminalMountRef" class="terminal-content"></div>
        </template>

        <!-- 操作提示 -->
        <div
          v-if="showCopyTip"
          class="action-feedback copy-feedback"
          role="status"
          aria-live="polite"
        >
          <CircleCheck class="size-3.5 shrink-0 text-emerald-400" />
          <span class="action-feedback-label">COPIED</span>
          <span class="action-feedback-text">
            已复制{{ copiedChars ? ` ${copiedChars} 字符` : '到剪贴板' }}
          </span>
        </div>
        <div
          v-if="showPasteTip"
          class="action-feedback paste-feedback"
          role="status"
          aria-live="polite"
        >
          <CircleCheck class="size-3.5 shrink-0 text-emerald-400" />
          <span class="action-feedback-label">PASTED</span>
          <span class="action-feedback-text">
            已粘贴{{ pastedChars ? ` ${pastedChars} 字符` : '' }}
          </span>
        </div>
      </div>

      <!-- 底部终端状态栏 -->
      <footer class="terminal-statusbar flex h-8 shrink-0 items-center justify-between gap-4 px-4 font-mono text-[11px] text-zinc-400">
        <div class="flex min-w-0 items-center gap-2.5">
          <span
            class="terminal-status-dot"
            :class="connected ? 'is-online' : connecting ? 'is-connecting' : 'is-offline'"
          />
          <span
            class="terminal-statusbar-state"
            :class="connected ? 'is-online' : connecting ? 'is-connecting' : 'is-offline'"
          >
            {{ connected ? 'SSH CONNECTED' : connecting ? 'CONNECTING' : 'DISCONNECTED' }}
          </span>
          <span class="terminal-statusbar-sep">|</span>
          <span v-if="terminalInfo" class="truncate tabular-nums">
            <span class="mr-1.5 text-zinc-600">SESSION</span>
            {{ terminalInfo.username }}@{{ terminalInfo.host }}:{{ terminalInfo.port }}
          </span>
        </div>
        <div class="hidden shrink-0 items-center gap-2 tabular-nums sm:flex">
          <span
            class="terminal-statusbar-chip"
            :class="connected ? (terminalFocused ? 'is-focus' : 'is-warn') : 'is-muted'"
          >
            {{ connected ? (terminalFocused ? 'FOCUSED' : 'CLICK TO FOCUS') : 'STANDBY' }}
          </span>
          <span class="terminal-statusbar-chip">UTF-8</span>
          <span class="terminal-statusbar-chip">{{ fontSize }}px / {{ lineHeight.toFixed(1) }}×</span>
          <span class="terminal-statusbar-chip is-muted">选中复制 · 右键粘贴</span>
        </div>
      </footer>
    </div>

    <!-- 终端设置面板 -->
    <div v-if="settingsOpen" class="terminal-settings-layer" @click.self="settingsOpen = false">
      <aside class="terminal-settings-panel" role="dialog" aria-modal="true" aria-label="终端设置">
        <header class="terminal-settings-header">
          <div class="flex min-w-0 items-center gap-2.5">
            <span class="terminal-emblem shrink-0">
              <Settings2 class="size-4" />
            </span>
            <div class="min-w-0">
              <h2 class="text-sm leading-none font-semibold text-foreground">终端设置</h2>
              <p class="terminal-kicker mt-1.5">XTERM OPTIONS</p>
            </div>
          </div>
          <Button variant="ghost" size="icon-sm" aria-label="关闭设置" @click="settingsOpen = false">
            <X class="size-4" />
          </Button>
        </header>

        <div class="terminal-settings-body">
          <!-- 字体 -->
          <section class="terminal-settings-section">
            <div class="terminal-settings-section-head">
              <span class="terminal-settings-section-title">字体</span>
              <span class="terminal-settings-section-index">01</span>
            </div>

            <div class="terminal-settings-field">
              <Label class="terminal-settings-label">字体族</Label>
              <NativeSelect v-model="fontFamilyModel" class="w-full" aria-label="字体族">
                <NativeSelectOption
                  v-for="item in FONT_FAMILY_OPTIONS"
                  :key="item.value"
                  :value="item.value"
                >
                  {{ item.label }}
                </NativeSelectOption>
              </NativeSelect>
            </div>

            <div class="terminal-settings-field">
              <div class="flex items-center justify-between gap-3">
                <Label class="terminal-settings-label">字号</Label>
                <span class="terminal-settings-value">{{ fontSize }} px</span>
              </div>
              <input
                v-model.number="fontSize"
                class="terminal-range"
                type="range"
                min="8"
                max="32"
                step="1"
                aria-label="字号"
              />
            </div>

            <div class="flex items-center justify-between gap-4">
              <div class="min-w-0">
                <Label class="terminal-settings-label">粗体显示</Label>
                <p class="terminal-settings-hint">加粗终端字体笔画</p>
              </div>
              <Switch v-model="isBold" aria-label="粗体显示" />
            </div>

            <div class="terminal-settings-field">
              <div class="flex items-center justify-between gap-3">
                <Label class="terminal-settings-label">行高</Label>
                <span class="terminal-settings-value">{{ lineHeight.toFixed(1) }}×</span>
              </div>
              <input
                v-model.number="lineHeight"
                class="terminal-range"
                type="range"
                min="1"
                max="2"
                step="0.1"
                aria-label="行高"
              />
            </div>

            <div class="terminal-settings-field">
              <div class="flex items-center justify-between gap-3">
                <Label class="terminal-settings-label">字间距</Label>
                <span class="terminal-settings-value">{{ letterSpacing.toFixed(1) }} px</span>
              </div>
              <input
                v-model.number="letterSpacing"
                class="terminal-range"
                type="range"
                min="0"
                max="2"
                step="0.1"
                aria-label="字间距"
              />
            </div>
          </section>

          <!-- 光标 -->
          <section class="terminal-settings-section">
            <div class="terminal-settings-section-head">
              <span class="terminal-settings-section-title">光标</span>
              <span class="terminal-settings-section-index">02</span>
            </div>

            <div class="terminal-settings-field">
              <Label class="terminal-settings-label">光标样式</Label>
              <NativeSelect v-model="cursorStyleModel" class="w-full" aria-label="光标样式">
                <NativeSelectOption value="block">方块</NativeSelectOption>
                <NativeSelectOption value="bar">竖线</NativeSelectOption>
                <NativeSelectOption value="underline">下划线</NativeSelectOption>
              </NativeSelect>
            </div>

            <div class="flex items-center justify-between gap-4">
              <div class="min-w-0">
                <Label class="terminal-settings-label">光标闪烁</Label>
                <p class="terminal-settings-hint">关闭后光标保持常亮</p>
              </div>
              <Switch v-model="cursorBlink" aria-label="光标闪烁" />
            </div>

            <div class="terminal-settings-field">
              <Label class="terminal-settings-label">失焦时光标样式</Label>
              <NativeSelect v-model="cursorInactiveStyleModel" class="w-full" aria-label="失焦时光标样式">
                <NativeSelectOption value="outline">空心</NativeSelectOption>
                <NativeSelectOption value="block">方块</NativeSelectOption>
                <NativeSelectOption value="bar">竖线</NativeSelectOption>
                <NativeSelectOption value="underline">下划线</NativeSelectOption>
                <NativeSelectOption value="none">隐藏</NativeSelectOption>
              </NativeSelect>
            </div>
          </section>

          <!-- 滚动 -->
          <section class="terminal-settings-section">
            <div class="terminal-settings-section-head">
              <span class="terminal-settings-section-title">滚动</span>
              <span class="terminal-settings-section-index">03</span>
            </div>

            <div class="terminal-settings-field">
              <div class="flex items-center justify-between gap-3">
                <Label class="terminal-settings-label">回滚行数</Label>
                <span class="terminal-settings-value">{{ scrollback }} 行</span>
              </div>
              <input
                v-model.number="scrollback"
                class="terminal-range"
                type="range"
                min="100"
                max="10000"
                step="100"
                aria-label="回滚行数"
              />
            </div>

            <div class="terminal-settings-field">
              <div class="flex items-center justify-between gap-3">
                <Label class="terminal-settings-label">滚轮灵敏度</Label>
                <span class="terminal-settings-value">{{ scrollSensitivity.toFixed(1) }}×</span>
              </div>
              <input
                v-model.number="scrollSensitivity"
                class="terminal-range"
                type="range"
                min="0.5"
                max="3"
                step="0.1"
                aria-label="滚轮灵敏度"
              />
            </div>

            <div class="terminal-settings-field">
              <div class="flex items-center justify-between gap-3">
                <Label class="terminal-settings-label">平滑滚动时长</Label>
                <span class="terminal-settings-value">{{ smoothScrollDuration }} ms</span>
              </div>
              <input
                v-model.number="smoothScrollDuration"
                class="terminal-range"
                type="range"
                min="0"
                max="500"
                step="10"
                aria-label="平滑滚动时长"
              />
            </div>
          </section>

          <!-- 渲染与配色 -->
          <section class="terminal-settings-section">
            <div class="terminal-settings-section-head">
              <span class="terminal-settings-section-title">渲染与配色</span>
              <span class="terminal-settings-section-index">04</span>
            </div>

            <div class="terminal-settings-field">
              <div class="flex items-center justify-between gap-3">
                <Label class="terminal-settings-label">最小对比度</Label>
                <span class="terminal-settings-value">{{ minimumContrastRatio.toFixed(1) }}:1</span>
              </div>
              <input
                v-model.number="minimumContrastRatio"
                class="terminal-range"
                type="range"
                min="1"
                max="21"
                step="0.5"
                aria-label="最小对比度"
              />
            </div>

            <div class="terminal-settings-field">
              <Label class="terminal-settings-label">配色主题</Label>
              <NativeSelect v-model="themeModel" class="w-full" aria-label="配色主题">
                <NativeSelectOption
                  v-for="item in TERMINAL_THEME_OPTIONS"
                  :key="item.value"
                  :value="item.value"
                >
                  {{ item.label }}
                </NativeSelectOption>
              </NativeSelect>
            </div>
          </section>
        </div>

        <footer class="terminal-settings-footer">
          <p class="terminal-settings-note">设置按终端保存在当前浏览器，修改后立即生效。</p>
          <div class="flex items-center gap-2">
            <Button variant="outline" size="sm" @click="resetTerminalSettings">
              <RotateCcw class="size-3.5" />
              恢复默认
            </Button>
            <Button size="sm" @click="settingsOpen = false">完成</Button>
          </div>
        </footer>
      </aside>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { ref, computed, watch, onMounted, onBeforeUnmount, nextTick } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { toast } from 'vue-sonner';
import {
  ArrowLeft,
  CirclePlay,
  Terminal as TerminalIcon,
  ChevronUp,
  ChevronDown,
  X,
  CircleCheck,
  Loader2,
  RotateCcw,
  Server,
  Settings2,
} from '@lucide/vue';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Label } from '@/components/ui/label';
import { Separator } from '@/components/ui/separator';
import { Switch } from '@/components/ui/switch';
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select';
import type { TerminalInfo } from '@/types/terminal';
import terminalApi from '@/api/terminal';
import { Terminal, type ITheme } from '@xterm/xterm';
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

type TerminalFontFamilyKey = 'jetbrains' | 'menlo' | 'monaco' | 'consolas' | 'courier' | 'system';
type TerminalThemeKey = 'industrial' | 'midnight' | 'contrast';
type TerminalCursorStyle = 'block' | 'bar' | 'underline';
type TerminalCursorInactiveStyle = 'outline' | 'block' | 'bar' | 'underline' | 'none';

const FONT_FAMILY_OPTIONS: Array<{
  value: TerminalFontFamilyKey;
  label: string;
  stack: string;
}> = [
  {
    value: 'jetbrains',
    label: 'JetBrains Mono / SF Mono',
    stack: '"JetBrains Mono", "SF Mono", Menlo, Monaco, Consolas, "Courier New", monospace',
  },
  { value: 'menlo', label: 'Menlo', stack: 'Menlo, Monaco, "Courier New", monospace' },
  { value: 'monaco', label: 'Monaco', stack: 'Monaco, Menlo, "Courier New", monospace' },
  { value: 'consolas', label: 'Consolas', stack: 'Consolas, "Courier New", monospace' },
  { value: 'courier', label: 'Courier New', stack: '"Courier New", monospace' },
  {
    value: 'system',
    label: '系统等宽字体',
    stack: 'ui-monospace, SFMono-Regular, Menlo, Consolas, monospace',
  },
];

const FONT_FAMILY_STACKS = Object.fromEntries(
  FONT_FAMILY_OPTIONS.map((item) => [item.value, item.stack]),
) as Record<TerminalFontFamilyKey, string>;

const TERMINAL_THEME_OPTIONS: Array<{ value: TerminalThemeKey; label: string }> = [
  { value: 'industrial', label: '工业暗色' },
  { value: 'midnight', label: '深海蓝' },
  { value: 'contrast', label: '高对比' },
];

const TERMINAL_THEMES: Record<TerminalThemeKey, ITheme> = {
  industrial: {
    background: '#0b0e14',
    foreground: '#dbe3ef',
    cursor: '#7dd3fc',
    cursorAccent: '#0b0e14',
    selectionBackground: 'rgba(56, 132, 255, 0.32)',
    selectionInactiveBackground: 'rgba(148, 163, 184, 0.18)',
    black: '#171c26',
    red: '#f87171',
    green: '#4ade80',
    yellow: '#facc15',
    blue: '#60a5fa',
    magenta: '#c084fc',
    cyan: '#22d3ee',
    white: '#dbe3ef',
    brightBlack: '#5b6678',
    brightRed: '#fca5a5',
    brightGreen: '#86efac',
    brightYellow: '#fde047',
    brightBlue: '#93c5fd',
    brightMagenta: '#d8b4fe',
    brightCyan: '#67e8f9',
    brightWhite: '#f8fafc',
  },
  midnight: {
    background: '#081018',
    foreground: '#cfe3f5',
    cursor: '#38bdf8',
    cursorAccent: '#081018',
    selectionBackground: 'rgba(56, 189, 248, 0.3)',
    selectionInactiveBackground: 'rgba(125, 211, 252, 0.16)',
    black: '#0d1722',
    red: '#fb7185',
    green: '#34d399',
    yellow: '#fbbf24',
    blue: '#60a5fa',
    magenta: '#a78bfa',
    cyan: '#22d3ee',
    white: '#cfe3f5',
    brightBlack: '#5b7385',
    brightRed: '#fda4af',
    brightGreen: '#6ee7b7',
    brightYellow: '#fde68a',
    brightBlue: '#93c5fd',
    brightMagenta: '#c4b5fd',
    brightCyan: '#67e8f9',
    brightWhite: '#f0f9ff',
  },
  contrast: {
    background: '#000000',
    foreground: '#ffffff',
    cursor: '#00ff9d',
    cursorAccent: '#000000',
    selectionBackground: 'rgba(0, 255, 157, 0.28)',
    selectionInactiveBackground: 'rgba(255, 255, 255, 0.16)',
    black: '#000000',
    red: '#ff5555',
    green: '#00ff9d',
    yellow: '#ffff5f',
    blue: '#5fafff',
    magenta: '#ff5fff',
    cyan: '#5fffff',
    white: '#ffffff',
    brightBlack: '#808080',
    brightRed: '#ff8080',
    brightGreen: '#80ffb0',
    brightYellow: '#ffffa0',
    brightBlue: '#a0d0ff',
    brightMagenta: '#ffa0ff',
    brightCyan: '#a0ffff',
    brightWhite: '#ffffff',
  },
};

const DEFAULT_TERMINAL_SETTINGS = {
  fontFamilyKey: 'jetbrains' as TerminalFontFamilyKey,
  fontSize: 14,
  isBold: false,
  lineHeight: 1.3,
  letterSpacing: 0.4,
  cursorStyle: 'block' as TerminalCursorStyle,
  cursorBlink: true,
  cursorInactiveStyle: 'outline' as TerminalCursorInactiveStyle,
  scrollback: 1000,
  scrollSensitivity: 1.15,
  smoothScrollDuration: 120,
  minimumContrastRatio: 4.5,
  themeKey: 'industrial' as TerminalThemeKey,
};

// 字体与 xterm 可设定项
const settingsOpen = ref(false);
const fontSize = ref(DEFAULT_TERMINAL_SETTINGS.fontSize);
const isBold = ref(DEFAULT_TERMINAL_SETTINGS.isBold);
const lineHeight = ref(DEFAULT_TERMINAL_SETTINGS.lineHeight);
const fontFamilyKey = ref<TerminalFontFamilyKey>(DEFAULT_TERMINAL_SETTINGS.fontFamilyKey);
const letterSpacing = ref(DEFAULT_TERMINAL_SETTINGS.letterSpacing);
const cursorStyle = ref<TerminalCursorStyle>(DEFAULT_TERMINAL_SETTINGS.cursorStyle);
const cursorBlink = ref(DEFAULT_TERMINAL_SETTINGS.cursorBlink);
const cursorInactiveStyle = ref<TerminalCursorInactiveStyle>(
  DEFAULT_TERMINAL_SETTINGS.cursorInactiveStyle,
);
const scrollback = ref(DEFAULT_TERMINAL_SETTINGS.scrollback);
const scrollSensitivity = ref(DEFAULT_TERMINAL_SETTINGS.scrollSensitivity);
const smoothScrollDuration = ref(DEFAULT_TERMINAL_SETTINGS.smoothScrollDuration);
const minimumContrastRatio = ref(DEFAULT_TERMINAL_SETTINGS.minimumContrastRatio);
const themeKey = ref<TerminalThemeKey>(DEFAULT_TERMINAL_SETTINGS.themeKey);
const hasSelection = ref(false);
const terminalFocused = ref(false);

const fontFamilyModel = computed({
  get: () => fontFamilyKey.value,
  set: (value) => {
    fontFamilyKey.value = value as TerminalFontFamilyKey;
  },
});

const cursorStyleModel = computed({
  get: () => cursorStyle.value,
  set: (value) => {
    cursorStyle.value = value as TerminalCursorStyle;
  },
});

const cursorInactiveStyleModel = computed({
  get: () => cursorInactiveStyle.value,
  set: (value) => {
    cursorInactiveStyle.value = value as TerminalCursorInactiveStyle;
  },
});

const themeModel = computed({
  get: () => themeKey.value,
  set: (value) => {
    themeKey.value = value as TerminalThemeKey;
  },
});

const clampNumber = (value: unknown, min: number, max: number, fallback: number) => {
  const parsed = Number(value);
  if (!Number.isFinite(parsed)) return fallback;
  return Math.min(max, Math.max(min, parsed));
};

const isFontFamilyKey = (value: unknown): value is TerminalFontFamilyKey =>
  FONT_FAMILY_OPTIONS.some((item) => item.value === value);

const isCursorStyle = (value: unknown): value is TerminalCursorStyle =>
  value === 'block' || value === 'bar' || value === 'underline';

const isCursorInactiveStyle = (value: unknown): value is TerminalCursorInactiveStyle =>
  value === 'outline' || value === 'block' || value === 'bar' || value === 'underline' || value === 'none';

const isThemeKey = (value: unknown): value is TerminalThemeKey =>
  TERMINAL_THEME_OPTIONS.some((item) => item.value === value);

// 显示气泡提示的配置
const showCopyTip = ref(false);
const showPasteTip = ref(false);
const copiedChars = ref(0);
const pastedChars = ref(0);

const triggerCopyTip = () => {
  showCopyTip.value = true;
  if (copyTipTimer) clearTimeout(copyTipTimer);
  copyTipTimer = window.setTimeout(() => {
    showCopyTip.value = false;
    copyTipTimer = null;
  }, 1000);
};

const triggerPasteTip = (text?: string) => {
  pastedChars.value = text?.length ?? 0;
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

// 恢复默认终端设置（不落盘，由 watcher 统一保存）
const applyDefaultTerminalSettings = () => {
  const defaults = DEFAULT_TERMINAL_SETTINGS;
  fontSize.value = defaults.fontSize;
  isBold.value = defaults.isBold;
  lineHeight.value = defaults.lineHeight;
  fontFamilyKey.value = defaults.fontFamilyKey;
  letterSpacing.value = defaults.letterSpacing;
  cursorStyle.value = defaults.cursorStyle;
  cursorBlink.value = defaults.cursorBlink;
  cursorInactiveStyle.value = defaults.cursorInactiveStyle;
  scrollback.value = defaults.scrollback;
  scrollSensitivity.value = defaults.scrollSensitivity;
  smoothScrollDuration.value = defaults.smoothScrollDuration;
  minimumContrastRatio.value = defaults.minimumContrastRatio;
  themeKey.value = defaults.themeKey;
};

// 从本地存储加载终端设置（按终端 ID 独立保存）
const loadTerminalSettings = () => {
  if (!Number.isFinite(terminalId.value) || terminalId.value <= 0) return;
  const savedSettings = localStorage.getItem(`terminal_settings_${terminalId.value}`);
  if (!savedSettings) return;
  try {
    const settings = JSON.parse(savedSettings);
    const defaults = DEFAULT_TERMINAL_SETTINGS;
    fontSize.value = Math.round(clampNumber(settings?.fontSize, 8, 32, defaults.fontSize));
    isBold.value = settings?.fontWeight === 'bold';
    lineHeight.value =
      Math.round(clampNumber(settings?.lineHeight, 1.0, 2.0, defaults.lineHeight) * 10) / 10;
    fontFamilyKey.value = isFontFamilyKey(settings?.fontFamilyKey)
      ? settings.fontFamilyKey
      : defaults.fontFamilyKey;
    letterSpacing.value =
      Math.round(clampNumber(settings?.letterSpacing, 0, 2, defaults.letterSpacing) * 10) / 10;
    cursorStyle.value = isCursorStyle(settings?.cursorStyle)
      ? settings.cursorStyle
      : defaults.cursorStyle;
    cursorBlink.value =
      typeof settings?.cursorBlink === 'boolean' ? settings.cursorBlink : defaults.cursorBlink;
    cursorInactiveStyle.value = isCursorInactiveStyle(settings?.cursorInactiveStyle)
      ? settings.cursorInactiveStyle
      : defaults.cursorInactiveStyle;
    scrollback.value = Math.round(clampNumber(settings?.scrollback, 100, 10000, defaults.scrollback));
    scrollSensitivity.value =
      Math.round(
        clampNumber(settings?.scrollSensitivity, 0.5, 3, defaults.scrollSensitivity) * 10,
      ) / 10;
    smoothScrollDuration.value = Math.round(
      clampNumber(settings?.smoothScrollDuration, 0, 500, defaults.smoothScrollDuration),
    );
    minimumContrastRatio.value =
      Math.round(
        clampNumber(settings?.minimumContrastRatio, 1, 21, defaults.minimumContrastRatio) * 2,
      ) / 2;
    themeKey.value = isThemeKey(settings?.themeKey) ? settings.themeKey : defaults.themeKey;
  } catch {
    // 本地存储损坏时回退默认值
    applyDefaultTerminalSettings();
  }
};

// 保存终端设置到本地存储
const saveTerminalSettings = () => {
  if (!Number.isFinite(terminalId.value) || terminalId.value <= 0) return;
  localStorage.setItem(
    `terminal_settings_${terminalId.value}`,
    JSON.stringify({
      fontFamilyKey: fontFamilyKey.value,
      fontSize: fontSize.value,
      fontWeight: isBold.value ? 'bold' : 'normal',
      lineHeight: lineHeight.value,
      letterSpacing: letterSpacing.value,
      cursorStyle: cursorStyle.value,
      cursorBlink: cursorBlink.value,
      cursorInactiveStyle: cursorInactiveStyle.value,
      scrollback: scrollback.value,
      scrollSensitivity: scrollSensitivity.value,
      smoothScrollDuration: smoothScrollDuration.value,
      minimumContrastRatio: minimumContrastRatio.value,
      themeKey: themeKey.value,
    }),
  );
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

// 应用全部 xterm 可设定项到终端
const applyTerminalSettings = () => {
  if (!terminal) return;
  terminal.options.fontFamily = FONT_FAMILY_STACKS[fontFamilyKey.value];
  terminal.options.fontSize = fontSize.value;
  terminal.options.fontWeight = isBold.value ? 'bold' : 'normal';
  terminal.options.lineHeight = lineHeight.value;
  terminal.options.letterSpacing = letterSpacing.value;
  terminal.options.cursorStyle = cursorStyle.value;
  terminal.options.cursorBlink = cursorBlink.value;
  terminal.options.cursorInactiveStyle = cursorInactiveStyle.value;
  terminal.options.scrollback = scrollback.value;
  terminal.options.scrollSensitivity = scrollSensitivity.value;
  terminal.options.smoothScrollDuration = smoothScrollDuration.value;
  terminal.options.minimumContrastRatio = minimumContrastRatio.value;
  terminal.options.theme = { ...TERMINAL_THEMES[themeKey.value] };

  // 字体/行高/字间距变化后需要重新计算尺寸；字体加载是异步的，补一次延迟 fit。
  nextTick(() => {
    fitTerminal();
    window.setTimeout(fitTerminal, 60);
  });
};

// 恢复默认设置
const resetTerminalSettings = () => {
  applyDefaultTerminalSettings();
  toast.success('终端设置已恢复默认');
};

// 任意外观设置变化时实时应用并持久化（未连接时仅保存，连接后由 initTerminal 读取）
watch(
  [
    fontFamilyKey,
    fontSize,
    isBold,
    lineHeight,
    letterSpacing,
    cursorStyle,
    cursorBlink,
    cursorInactiveStyle,
    scrollback,
    scrollSensitivity,
    smoothScrollDuration,
    minimumContrastRatio,
    themeKey,
  ],
  () => {
    applyTerminalSettings();
    saveTerminalSettings();
  },
);

// 全局快捷键：F11 切换全屏，Esc 关闭设置面板
const handleGlobalKeyDown = (e: KeyboardEvent) => {
  if (e.key === 'Escape' && settingsOpen.value) {
    e.preventDefault();
    settingsOpen.value = false;
    return;
  }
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
    cursorBlink: cursorBlink.value,
    cursorStyle: cursorStyle.value,
    cursorInactiveStyle: cursorInactiveStyle.value,
    theme: { ...TERMINAL_THEMES[themeKey.value] },
    fontSize: fontSize.value,
    fontFamily: FONT_FAMILY_STACKS[fontFamilyKey.value],
    fontWeight: isBold.value ? 'bold' : 'normal',
    scrollback: scrollback.value,
    convertEol: true,
    lineHeight: lineHeight.value,
    letterSpacing: letterSpacing.value,
    smoothScrollDuration: smoothScrollDuration.value,
    scrollSensitivity: scrollSensitivity.value,
    fastScrollModifier: 'alt',
    fastScrollSensitivity: 5,
    minimumContrastRatio: minimumContrastRatio.value,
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
        showCopiedFeedback(selection);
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
      showCopiedFeedback(text);
    } else {
      toast.error('复制失败，请手动复制');
    }
  } catch (err) {
    toast.error('复制失败，请手动复制');
  }
  document.body.removeChild(textArea);
}

// 显示复制成功的反馈
const showCopiedFeedback = (text?: string) => {
  copiedChars.value = text?.length ?? 0;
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
        triggerPasteTip(text);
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
        triggerPasteTip(text);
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
        triggerPasteTip(text);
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
          triggerPasteTip(text);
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
        triggerPasteTip(text);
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
  loadTerminalSettings();
  const info = await fetchTerminalInfo();
  if (!isUnmounted && info?.status === 'online') {
    handleConnect();
  }
});

// 组件挂载
onMounted(async () => {
  const info = await fetchTerminalInfo();
  loadTerminalSettings(); // 加载终端设置

  // 自动触发连接
  if (!isUnmounted && info?.status === 'online') {
    handleConnect();
  }

  // 监听粘贴与快捷键事件
  if (terminalContainer.value) {
    terminalContainer.value.addEventListener('paste', handlePasteEvent);
    terminalContainer.value.addEventListener('keydown', handleKeyDown);
  }
  window.addEventListener('keydown', handleGlobalKeyDown);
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
  window.removeEventListener('keydown', handleGlobalKeyDown);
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
  isolation: isolate;
  background-color: #0b0e14;
  background-image:
    radial-gradient(circle at 50% 42%, rgba(56, 132, 255, 0.1), transparent 58%),
    radial-gradient(circle at 12% 6%, rgba(34, 211, 238, 0.06), transparent 42%),
    linear-gradient(rgba(148, 163, 184, 0.055) 1px, transparent 1px),
    linear-gradient(90deg, rgba(148, 163, 184, 0.055) 1px, transparent 1px);
  background-size:
    100% 100%,
    100% 100%,
    32px 32px,
    32px 32px;
  overflow: hidden;
  display: flex;
  flex-direction: column;
  min-height: 0;
}

/* 暗色画布上的暗角，让终端内容更聚焦 */
.terminal-container::after {
  content: '';
  position: absolute;
  inset: 0;
  z-index: 0;
  pointer-events: none;
  background: radial-gradient(ellipse at center, transparent 42%, rgba(0, 0, 0, 0.5) 100%);
}

.terminal-container.connected {
  padding: 0;
  transition: box-shadow 0.2s ease;
}

.terminal-container.connected:focus-within {
  box-shadow:
    inset 0 0 0 1px rgba(96, 165, 250, 0.36),
    inset 0 0 48px rgba(56, 132, 255, 0.05);
}

/* 连接中的顶部进度条 */
.terminal-progress {
  position: absolute;
  top: 0;
  right: 0;
  left: 0;
  z-index: 3;
  height: 2px;
  overflow: hidden;
  background: rgba(56, 132, 255, 0.12);
  pointer-events: none;
}

.terminal-progress::after {
  content: '';
  position: absolute;
  top: 0;
  bottom: 0;
  width: 36%;
  background: linear-gradient(90deg, transparent, #38bdf8, #22d3ee, transparent);
  animation: terminal-progress-slide 1.1s ease-in-out infinite;
}

@keyframes terminal-progress-slide {
  0% {
    left: -36%;
  }
  100% {
    left: 100%;
  }
}

.terminal-container .terminal-placeholder {
  position: absolute;
  top: 50%;
  left: 50%;
  z-index: 2;
  transform: translate(-50%, -50%);
  width: min(520px, calc(100% - 32px));
  text-align: center;
}

.terminal-container .terminal-content {
  position: relative;
  z-index: 1;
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
  padding-left: 0;
}

.terminal-container .terminal-content :deep(.xterm .xterm-viewport) {
  flex: 1;
}

.terminal-container .terminal-content :deep(.xterm canvas) {
  padding: 0;
  margin: 0;
}

/* 终端滚动条：细窄、半透明，融入暗色画布 */
.terminal-container .terminal-content :deep(.xterm-viewport) {
  scrollbar-width: thin;
  scrollbar-color: rgba(148, 163, 184, 0.35) transparent;
}

.terminal-container .terminal-content :deep(.xterm-viewport::-webkit-scrollbar) {
  width: 8px;
}

.terminal-container .terminal-content :deep(.xterm-viewport::-webkit-scrollbar-track) {
  background: transparent;
}

.terminal-container .terminal-content :deep(.xterm-viewport::-webkit-scrollbar-thumb) {
  background: rgba(148, 163, 184, 0.24);
  background-clip: content-box;
  border: 2px solid transparent;
}

.terminal-container .terminal-content :deep(.xterm-viewport::-webkit-scrollbar-thumb:hover) {
  background: rgba(148, 163, 184, 0.45);
  background-clip: content-box;
}

/* ===== 顶部会话工具栏 ===== */
.terminal-toolbar {
  position: relative;
}

.terminal-toolbar::after {
  content: '';
  position: absolute;
  right: 0;
  bottom: -1px;
  left: 0;
  height: 1px;
  pointer-events: none;
  background: linear-gradient(
    90deg,
    var(--industrial-signal),
    transparent 28%,
    transparent 72%,
    var(--industrial-signal)
  );
  opacity: 0.35;
}

.terminal-back-btn {
  border: 1px solid transparent;
}

.terminal-back-btn:hover {
  border-color: var(--border-strong);
  background: var(--surface-subtle);
}

.terminal-emblem {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 2rem;
  height: 2rem;
  border: 1px solid var(--border-strong);
  background: linear-gradient(135deg, var(--surface-subtle), var(--card));
  color: var(--industrial-signal);
  box-shadow: 2px 2px 0 0 color-mix(in srgb, var(--border-strong) 60%, transparent);
}

.terminal-emblem-lg {
  width: 3.25rem;
  height: 3.25rem;
  border-color: rgba(148, 163, 184, 0.22);
  background: rgba(255, 255, 255, 0.03);
  color: #d7dce7;
  box-shadow: 4px 4px 0 0 rgba(0, 0, 0, 0.45);
}

.terminal-kicker {
  font-family: var(--font-mono);
  font-size: 10px;
  line-height: 1;
  letter-spacing: 0.14em;
  text-transform: uppercase;
  color: var(--muted-foreground);
}

.terminal-kicker-id {
  font-weight: 700;
  color: var(--foreground);
}

.terminal-kicker-sep {
  font-family: var(--font-mono);
  font-size: 10px;
  color: var(--industrial-signal);
  opacity: 0.8;
}

.terminal-host-chip {
  align-items: center;
  gap: 0.35rem;
}

.terminal-status-dot {
  display: inline-block;
  width: 6px;
  height: 6px;
  flex-shrink: 0;
  background: var(--muted-foreground);
}

.terminal-status-dot.is-online {
  background: #34d399;
  box-shadow: 0 0 0 3px rgba(52, 211, 153, 0.14);
}

.terminal-status-dot.is-connecting {
  background: #38bdf8;
  animation: terminal-pulse 1s ease-in-out infinite;
}

.terminal-status-dot.is-offline {
  background: var(--muted-foreground);
  opacity: 0.55;
}

.terminal-connect-btn {
  letter-spacing: 0.02em;
  box-shadow: 2px 2px 0 0 var(--border-strong);
}

/* ===== 主机信息条 ===== */
.terminal-metrics {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0.5rem 1.5rem;
}

@media (min-width: 640px) {
  .terminal-metrics {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
}

@media (min-width: 1024px) {
  .terminal-metrics {
    grid-template-columns: repeat(6, minmax(0, 1fr));
  }
}

.terminal-metric {
  padding-left: 0.65rem;
  border-left: 1px solid color-mix(in srgb, var(--border-strong) 32%, transparent);
}

.terminal-metric-label {
  font-family: var(--font-mono);
  font-size: 10px;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  color: var(--muted-foreground);
}

.terminal-metric-value {
  margin-top: 0.15rem;
  font-size: 0.75rem;
  font-weight: 600;
  color: var(--foreground);
}

.terminal-metric-value.is-mono {
  font-family: var(--font-mono);
  font-variant-numeric: tabular-nums;
}

/* ===== 未连接时的会话卡片 ===== */
.terminal-frame {
  position: relative;
  border: 1px solid rgba(148, 163, 184, 0.28);
  background: linear-gradient(180deg, rgba(18, 23, 33, 0.96), rgba(10, 13, 19, 0.97));
  box-shadow:
    0 0 0 1px rgba(0, 0, 0, 0.5),
    8px 8px 0 0 rgba(0, 0, 0, 0.35),
    0 24px 80px -20px rgba(0, 0, 0, 0.85);
  animation: terminal-frame-in 0.35s ease-out both;
}

.terminal-frame::before {
  content: '';
  position: absolute;
  inset: -7px;
  pointer-events: none;
  border: 1px solid rgba(148, 163, 184, 0.12);
}

.terminal-frame-bar {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  padding: 0.5rem 0.85rem;
  border-bottom: 1px solid rgba(148, 163, 184, 0.16);
  background: rgba(255, 255, 255, 0.02);
  font-family: var(--font-mono);
  font-size: 10px;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  color: #8b95a7;
}

.terminal-frame-dots {
  display: inline-flex;
  gap: 5px;
}

.terminal-frame-dots i {
  display: block;
  width: 7px;
  height: 7px;
}

.terminal-frame-title {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: #aab3c2;
}

.terminal-frame-state {
  color: #6b7688;
}

.terminal-frame-state.is-busy {
  color: #38bdf8;
  animation: terminal-pulse 1s ease-in-out infinite;
}

.terminal-frame-body {
  padding: 1.6rem 1.75rem 1.5rem;
  text-align: center;
}

.terminal-frame .terminal-kicker {
  color: #7c8798;
}

.terminal-command {
  display: inline-flex;
  align-items: center;
  gap: 0.5rem;
  max-width: 100%;
  margin-top: 0.75rem;
  padding: 0.45rem 0.7rem;
  overflow: hidden;
  border: 1px solid rgba(148, 163, 184, 0.18);
  background: rgba(0, 0, 0, 0.35);
  font-family: var(--font-mono);
  font-size: 11px;
  color: #c3cad6;
}

.terminal-command > span:nth-child(2) {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.terminal-caret {
  display: inline-block;
  width: 6px;
  height: 12px;
  flex-shrink: 0;
  background: #34d399;
  opacity: 0.85;
  animation: terminal-blink 1.1s steps(1) infinite;
}

.terminal-chip-row {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 0.4rem;
  margin-top: 1.1rem;
}

.terminal-chip {
  padding: 0.2rem 0.45rem;
  border: 1px solid rgba(148, 163, 184, 0.18);
  background: rgba(255, 255, 255, 0.02);
  font-family: var(--font-mono);
  font-size: 10px;
  letter-spacing: 0.06em;
  color: #7d8798;
}

.terminal-chip b {
  font-weight: 600;
  color: #cbd3df;
}

.terminal-shortcuts {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: center;
  gap: 0.35rem 1rem;
  margin-top: 1.4rem;
  font-size: 10px;
  color: #5f6a7c;
}

.terminal-shortcuts kbd {
  margin-right: 3px;
  padding: 1px 4px;
  border: 1px solid rgba(148, 163, 184, 0.22);
  background: rgba(255, 255, 255, 0.03);
  font-family: var(--font-mono);
  font-size: 9px;
  color: #9aa4b4;
}

/* ===== 底部状态栏 ===== */
.terminal-statusbar {
  border-top: 1px solid rgba(148, 163, 184, 0.14);
  background: linear-gradient(180deg, #0a0d13, #07090d);
}

.terminal-statusbar-state.is-online {
  color: #6ee7b7;
}

.terminal-statusbar-state.is-connecting {
  color: #7dd3fc;
}

.terminal-statusbar-state.is-offline {
  color: #7c8798;
}

.terminal-statusbar-sep {
  color: #313846;
}

.terminal-statusbar-chip {
  padding: 1px 6px;
  border: 1px solid rgba(148, 163, 184, 0.14);
  color: #98a2b3;
}

.terminal-statusbar-chip.is-muted {
  color: #6b7688;
}

.terminal-statusbar-chip.is-focus {
  border-color: rgba(52, 211, 153, 0.32);
  color: #6ee7b7;
}

.terminal-statusbar-chip.is-warn {
  border-color: rgba(250, 204, 21, 0.32);
  color: #d6b25e;
}

/* ===== 终端设置面板 ===== */
.terminal-settings-layer {
  position: absolute;
  inset: 0;
  z-index: 60;
  display: flex;
  justify-content: flex-end;
  background: rgba(5, 8, 12, 0.5);
  backdrop-filter: blur(2px);
}

.terminal-settings-panel {
  display: flex;
  width: min(400px, 100%);
  height: 100%;
  flex-direction: column;
  border-left: 1px solid var(--border-strong);
  background: var(--background);
  color: var(--foreground);
  box-shadow: -16px 0 48px rgba(0, 0, 0, 0.45);
  animation: terminal-settings-in 0.22s ease-out both;
}

.terminal-settings-header {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  padding: 0.95rem 1rem 0.95rem 1.1rem;
  border-bottom: 1px solid var(--border-strong);
  background: var(--table-header-bg);
}

.terminal-settings-body {
  min-height: 0;
  flex: 1;
  overflow-y: auto;
  padding: 1rem 1.1rem 1.4rem;
}

.terminal-settings-section {
  display: flex;
  flex-direction: column;
  gap: 0.85rem;
  padding-bottom: 1.1rem;
  border-bottom: 1px solid color-mix(in srgb, var(--border-strong) 22%, transparent);
}

.terminal-settings-section + .terminal-settings-section {
  padding-top: 1.1rem;
}

.terminal-settings-section:last-child {
  padding-bottom: 0;
  border-bottom: none;
}

.terminal-settings-section-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 0.75rem;
}

.terminal-settings-section-title {
  font-family: var(--font-mono);
  font-size: 11px;
  font-weight: 700;
  letter-spacing: 0.14em;
  text-transform: uppercase;
  color: var(--foreground);
}

.terminal-settings-section-index {
  font-family: var(--font-mono);
  font-size: 10px;
  color: var(--muted-foreground);
}

.terminal-settings-field {
  display: flex;
  flex-direction: column;
  gap: 0.45rem;
}

.terminal-settings-label {
  font-size: 12px;
  font-weight: 500;
  color: var(--foreground);
}

.terminal-settings-hint {
  margin-top: 0.15rem;
  font-size: 11px;
  line-height: 1.4;
  color: var(--muted-foreground);
}

.terminal-settings-value {
  font-family: var(--font-mono);
  font-size: 11px;
  font-variant-numeric: tabular-nums;
  color: var(--muted-foreground);
}

.terminal-settings-note {
  flex: 1;
  min-width: 0;
  font-size: 10px;
  line-height: 1.5;
  color: var(--muted-foreground);
}

.terminal-settings-footer {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  padding: 0.85rem 1.1rem;
  border-top: 1px solid var(--border-strong);
  background: var(--surface-subtle);
}

.terminal-range {
  width: 100%;
  height: 4px;
  margin: 0.25rem 0;
  accent-color: var(--industrial-signal);
  cursor: pointer;
}

@keyframes terminal-settings-in {
  from {
    opacity: 0;
    transform: translateX(24px);
  }
  to {
    opacity: 1;
    transform: translateX(0);
  }
}

@keyframes terminal-pulse {
  0%,
  100% {
    opacity: 0.4;
  }
  50% {
    opacity: 1;
  }
}

@keyframes terminal-blink {
  0%,
  49% {
    opacity: 1;
  }
  50%,
  100% {
    opacity: 0;
  }
}

@keyframes terminal-frame-in {
  from {
    opacity: 0;
    transform: translateY(8px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

@media (prefers-reduced-motion: reduce) {
  .terminal-frame,
  .terminal-caret,
  .terminal-status-dot,
  .terminal-frame-state,
  .terminal-progress::after,
  .terminal-settings-panel,
  .action-feedback {
    animation: none !important;
  }
}

/* 复制粘贴操作反馈 */
.action-feedback {
  position: absolute;
  z-index: 100;
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 7px 12px 7px 10px;
  border: 1px solid rgba(110, 231, 183, 0.32);
  border-left: 3px solid #34d399;
  background: linear-gradient(180deg, rgba(15, 20, 28, 0.98), rgba(9, 12, 17, 0.98));
  color: #f8fafc;
  font-family: var(--font-mono);
  font-size: 11px;
  letter-spacing: 0.04em;
  box-shadow: 3px 3px 0 0 rgba(0, 0, 0, 0.7);
  pointer-events: none;
  animation: terminal-feedback-in 0.18s ease-out both;
}

.action-feedback-label {
  font-size: 9px;
  font-weight: 700;
  letter-spacing: 0.16em;
  color: #6ee7b7;
}

.action-feedback-text {
  font-weight: 500;
  color: #cbd3df;
}

.action-feedback.copy-feedback {
  top: 16px;
  right: 16px;
}

.action-feedback.paste-feedback {
  right: 16px;
  bottom: 16px;
  animation-name: terminal-feedback-in-up;
}

@keyframes terminal-feedback-in {
  from {
    opacity: 0;
    transform: translateY(-4px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

@keyframes terminal-feedback-in-up {
  from {
    opacity: 0;
    transform: translateY(4px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}
</style>
