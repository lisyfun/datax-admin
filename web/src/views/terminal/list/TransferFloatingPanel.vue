<template>
  <div
    v-if="shouldShowFloating"
    ref="containerRef"
    class="fixed z-50 flex flex-col items-end"
    :class="[
      position ? '' : 'right-6 bottom-6',
      isDragging ? 'select-none' : '',
    ]"
    :style="containerStyle"
  >
    <!-- 展开的传输管理面板 -->
    <div
      v-if="panelExpanded"
      class="flex max-h-[520px] w-[440px] max-w-[calc(100vw-2rem)] flex-col overflow-hidden rounded-none border-2 border-border-strong bg-card text-card-foreground shadow-[6px_6px_0_0_var(--border-strong)]"
    >
      <!-- 顶部栏 -->
      <div
        class="flex shrink-0 cursor-grab touch-none items-center justify-between gap-2 border-b border-border-strong/75 bg-table-header px-3.5 py-2.5 active:cursor-grabbing"
        @pointerdown="onHeaderPointerDown"
      >
        <div class="flex min-w-0 items-center gap-2">
          <Loader2 v-if="activeCount > 0" class="size-4 shrink-0 animate-spin text-primary" />
          <ArrowUpDown v-else class="size-4 shrink-0 text-muted-foreground" />
          <span class="truncate text-sm font-semibold">传输管理器</span>
          <Badge variant="neutral" class="font-mono text-[11px] tabular-nums">
            <template v-if="activeCount > 0">进行中 {{ activeCount }} / {{ tasks.length }}</template>
            <template v-else>{{ tasks.length }} 项</template>
          </Badge>
        </div>

        <div class="flex shrink-0 items-center gap-1">
          <Button
            v-if="activeCount > 0"
            type="button"
            variant="ghost"
            size="xs"
            class="h-7 px-2 text-destructive hover:bg-destructive/10 hover:text-destructive"
            @click="cancelAllActive"
          >
            全部取消
          </Button>
          <Button
            v-if="finishedCount > 0"
            type="button"
            variant="ghost"
            size="xs"
            class="h-7 px-2 text-muted-foreground hover:text-foreground"
            @click="clearFinished"
          >
            清空已完成
          </Button>
          <Button
            type="button"
            variant="ghost"
            size="icon-xs"
            class="size-7 text-muted-foreground hover:text-foreground"
            title="最小化为悬浮按钮"
            aria-label="最小化为悬浮按钮"
            @click="panelExpanded = false"
          >
            <Minus class="size-4" />
          </Button>
        </div>
      </div>

      <!-- 恢复已最小化窗口快捷条 -->
      <div
        v-if="canRestoreUpload || canRestoreFileBrowser"
        class="flex shrink-0 flex-wrap items-center gap-2 border-b border-border-strong/60 bg-surface-subtle/75 px-3.5 py-2"
      >
        <span class="text-[11px] text-muted-foreground">已挂起窗口：</span>
        <Button
          v-if="canRestoreUpload"
          type="button"
          variant="outline"
          size="xs"
          class="h-6 gap-1 bg-card px-2 text-[11px]"
          @click="restoreUpload"
        >
          <Upload class="size-3" />
          恢复上传窗口
        </Button>
        <Button
          v-if="canRestoreFileBrowser"
          type="button"
          variant="outline"
          size="xs"
          class="h-6 gap-1 bg-card px-2 text-[11px]"
          @click="restoreFileBrowser"
        >
          <FolderOpen class="size-3" />
          恢复文件浏览
        </Button>
      </div>

      <!-- 总体进度条 -->
      <div
        v-if="activeCount > 0"
        class="shrink-0 space-y-1.5 border-b border-border-strong/60 bg-surface-subtle/40 px-3.5 py-2"
      >
        <div class="flex items-center justify-between text-[11px] text-muted-foreground">
          <span class="font-mono tabular-nums">
            <template v-if="activeUploadCount > 0">上传 {{ activeUploadCount }}</template>
            <template v-if="activeUploadCount > 0 && activeDownloadCount > 0"> · </template>
            <template v-if="activeDownloadCount > 0">下载 {{ activeDownloadCount }}</template>
          </span>
          <span class="font-mono font-semibold tabular-nums text-foreground">
            总进度 {{ overallProgress }}%
          </span>
        </div>
        <Progress :model-value="overallProgress" class="h-1.5" />
      </div>

      <!-- 任务列表 -->
      <div class="min-h-0 flex-1 overflow-y-auto divide-y divide-border/70">
        <div v-if="tasks.length === 0" class="px-4 py-8 text-center text-xs text-muted-foreground">
          暂无传输任务，可点击上方按钮恢复已挂起的窗口
        </div>

        <div
          v-for="task in tasks"
          :key="task.id"
          class="space-y-1.5 px-3.5 py-2.5 text-xs transition-colors hover:bg-surface-subtle/40"
        >
          <div class="flex items-start justify-between gap-2">
            <div class="flex min-w-0 flex-1 items-center gap-1.5">
              <Badge
                :variant="task.direction === 'upload' ? 'info' : 'neutral'"
                class="shrink-0 gap-1 px-1.5 py-0 text-[10px]"
              >
                <Upload v-if="task.direction === 'upload'" class="size-2.5" />
                <Download v-else class="size-2.5" />
                {{ task.direction === 'upload' ? '上传' : '下载' }}
              </Badge>
              <span
                class="max-w-[110px] shrink-0 truncate font-medium text-foreground"
                :title="task.terminalHost ? `${task.terminalName} (${task.terminalHost})` : task.terminalName"
              >
                {{ task.terminalName }}
              </span>
              <span class="min-w-0 flex-1 truncate font-mono text-muted-foreground" :title="task.fileName">
                {{ task.fileName }}
              </span>
            </div>

            <div class="flex shrink-0 items-center gap-1">
              <Badge :variant="getTaskBadgeVariant(task.status)" class="px-1.5 py-0 text-[10px]">
                {{ getTaskStatusText(task) }}
              </Badge>
              <Button
                v-if="task.status === 'running'"
                type="button"
                variant="ghost"
                size="xs"
                class="h-5 px-1.5 text-[11px] text-muted-foreground hover:bg-destructive/10 hover:text-destructive"
                title="取消任务"
                @click="cancelTask(task.id)"
              >
                取消
              </Button>
              <Button
                v-else
                type="button"
                variant="ghost"
                size="icon-xs"
                class="size-5 text-muted-foreground hover:text-foreground"
                title="移除记录"
                aria-label="移除记录"
                @click="removeTask(task.id)"
              >
                <X class="size-3" />
              </Button>
            </div>
          </div>

          <div
            class="truncate font-mono text-[11px] text-muted-foreground/85"
            :title="task.remotePath"
          >
            {{ task.remotePath }}
          </div>

          <!-- 进行中进度 -->
          <div v-if="task.status === 'running'" class="space-y-1">
            <div class="flex items-center gap-2">
              <Progress :model-value="task.progress" class="h-1.5" />
              <span class="w-9 shrink-0 text-right font-mono text-[10px] tabular-nums text-muted-foreground">
                {{ task.progress }}%
              </span>
            </div>
            <div class="flex items-center justify-between font-mono text-[11px] tabular-nums text-muted-foreground">
              <span class="inline-flex items-center gap-1">
                <Loader2 class="size-3 animate-spin" />
                {{ task.message || formatTransferBytes(task) }}
              </span>
            </div>
          </div>

          <!-- 完成/失败/取消详情 -->
          <div v-else-if="task.status === 'error'" class="truncate text-[11px] text-destructive" :title="task.error">
            {{ task.error || '传输失败' }}
          </div>
          <div
            v-else-if="task.status === 'success' && task.totalBytes > 0"
            class="font-mono text-[11px] tabular-nums text-muted-foreground"
          >
            {{ formatFileSize(task.totalBytes) }}
          </div>
        </div>
      </div>
    </div>

    <!-- 最小化圆形进度环悬浮按钮 -->
    <button
      v-else
      type="button"
      class="group relative flex size-[60px] cursor-grab touch-none items-center justify-center rounded-full border-2 border-border-strong bg-card text-foreground shadow-lg active:cursor-grabbing focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 dark:shadow-black/50"
      :class="isDragging ? 'select-none' : 'transition-transform duration-150 hover:scale-105'"
      :title="ringTooltip"
      :aria-label="ringTooltip"
      @pointerdown="onPillPointerDown"
      @click="onPillClick"
    >
      <!-- SVG 进度圆环 -->
      <svg
        class="pointer-events-none size-full -rotate-90"
        viewBox="0 0 60 60"
        aria-hidden="true"
      >
        <circle
          cx="30"
          cy="30"
          :r="RING_RADIUS"
          fill="none"
          stroke="currentColor"
          :stroke-width="RING_STROKE_WIDTH"
          class="text-muted-foreground/20 dark:text-muted-foreground/25"
        />
        <circle
          cx="30"
          cy="30"
          :r="RING_RADIUS"
          fill="none"
          stroke="currentColor"
          :stroke-width="RING_STROKE_WIDTH"
          stroke-linecap="round"
          :stroke-dasharray="RING_CIRCUMFERENCE"
          :stroke-dashoffset="ringDashOffset"
          class="transition-[stroke-dashoffset,color] duration-300 ease-out"
          :class="ringColorClass"
        />
      </svg>

      <!-- 圆环中心内容：进度百分比或状态图标 -->
      <span class="pointer-events-none absolute inset-0 flex flex-col items-center justify-center">
        <template v-if="activeCount > 0">
          <span class="font-mono text-[13px] font-bold leading-none tabular-nums text-foreground">
            {{ overallProgress }}%
          </span>
          <span class="mt-0.5 font-mono text-[9px] leading-none tabular-nums text-muted-foreground">
            <template v-if="activeUploadCount > 0">↑{{ activeUploadCount }}</template>
            <template v-if="activeUploadCount > 0 && activeDownloadCount > 0"> </template>
            <template v-if="activeDownloadCount > 0">↓{{ activeDownloadCount }}</template>
          </span>
        </template>
        <AlertCircle v-else-if="failedCount > 0" class="size-5 text-destructive" />
        <CheckCircle2 v-else-if="successCount > 0" class="size-5 text-emerald-500" />
        <ArrowUpDown v-else class="size-4 text-muted-foreground" />
      </span>

      <!-- 右上角数量徽标 -->
      <span
        v-if="badgeCount > 0"
        class="pointer-events-none absolute -top-1 -right-1 flex h-5 min-w-5 items-center justify-center rounded-full border-2 border-card px-1 font-mono text-[10px] font-bold leading-none tabular-nums shadow-sm"
        :class="badgeColorClass"
      >
        {{ badgeCount > 99 ? '99+' : badgeCount }}
      </span>
    </button>
  </div>
</template>

<script lang="ts" setup>
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch, type CSSProperties } from 'vue';
import {
  AlertCircle,
  ArrowUpDown,
  CheckCircle2,
  Download,
  FolderOpen,
  Loader2,
  Minus,
  Upload,
  X,
} from '@lucide/vue';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Progress } from '@/components/ui/progress';
import { useTransferManager, type TransferStatus, type TransferTask } from './useTransferManager';

const {
  tasks,
  panelExpanded,
  floatingPosition: position,
  canRestoreUpload,
  canRestoreFileBrowser,
  activeCount,
  activeUploadCount,
  activeDownloadCount,
  finishedCount,
  overallProgress,
  shouldShowFloating,
  cancelTask,
  cancelAllActive,
  removeTask,
  clearFinished,
  restoreUpload,
  restoreFileBrowser,
  formatFileSize,
} = useTransferManager();

const failedCount = computed(() => tasks.value.filter((t) => t.status === 'error').length);
const successCount = computed(() => tasks.value.filter((t) => t.status === 'success').length);

const RING_RADIUS = 23;
const RING_STROKE_WIDTH = 4;
const RING_CIRCUMFERENCE = 2 * Math.PI * RING_RADIUS;

const ringProgress = computed(() => {
  if (activeCount.value > 0) {
    return Math.max(4, Math.min(100, overallProgress.value));
  }
  if (tasks.value.length > 0 && (successCount.value > 0 || failedCount.value > 0)) {
    return 100;
  }
  return 0;
});

const ringDashOffset = computed(
  () => RING_CIRCUMFERENCE * (1 - ringProgress.value / 100),
);

const ringColorClass = computed(() => {
  if (activeCount.value > 0) return 'text-primary';
  if (failedCount.value > 0) return 'text-destructive';
  if (successCount.value > 0) return 'text-emerald-500';
  return 'text-muted-foreground';
});

const badgeCount = computed(() => {
  if (activeCount.value > 0) return activeCount.value;
  if (tasks.value.length > 0) return tasks.value.length;
  return (canRestoreUpload.value ? 1 : 0) + (canRestoreFileBrowser.value ? 1 : 0);
});

const badgeColorClass = computed(() => {
  if (activeCount.value > 0) return 'bg-primary text-primary-foreground';
  if (failedCount.value > 0) return 'bg-destructive text-destructive-foreground';
  if (successCount.value > 0) return 'bg-emerald-500 text-white';
  return 'bg-muted text-muted-foreground';
});

const ringTooltip = computed(() => {
  if (activeCount.value > 0) {
    return `传输中：${activeCount.value} 项进行中 · 总进度 ${overallProgress.value}%（点击展开，拖动移动）`;
  }
  if (failedCount.value > 0 && successCount.value > 0) {
    return `部分失败：共 ${tasks.value.length} 项（${failedCount.value} 项失败），点击查看详情`;
  }
  if (failedCount.value > 0) {
    return `传输失败：${failedCount.value} 项失败，点击查看详情`;
  }
  if (successCount.value > 0) {
    return `传输完成：共 ${tasks.value.length} 项已完成，点击查看详情`;
  }
  if (tasks.value.length > 0) {
    return `已取消：共 ${tasks.value.length} 项，点击查看详情`;
  }
  return '传输窗口已最小化，点击展开或恢复窗口';
});

const VIEWPORT_PADDING = 12;
const DRAG_THRESHOLD = 5;

const containerRef = ref<HTMLElement | null>(null);
const isDragging = ref(false);

let dragPointerId: number | null = null;
let dragStartX = 0;
let dragStartY = 0;
let dragOriginLeft = 0;
let dragOriginTop = 0;
let hasMovedBeyondThreshold = false;
let suppressNextClick = false;
let suppressClickTimer: number | null = null;

const containerStyle = computed<CSSProperties>(() => {
  if (!position.value) return {};
  return {
    left: `${position.value.left}px`,
    top: `${position.value.top}px`,
  };
});

const clampPosition = (left: number, top: number): { left: number; top: number } => {
  const el = containerRef.value;
  if (!el) return { left, top };
  const rect = el.getBoundingClientRect();
  const maxLeft = Math.max(VIEWPORT_PADDING, window.innerWidth - rect.width - VIEWPORT_PADDING);
  const maxTop = Math.max(VIEWPORT_PADDING, window.innerHeight - rect.height - VIEWPORT_PADDING);
  return {
    left: Math.min(Math.max(VIEWPORT_PADDING, left), maxLeft),
    top: Math.min(Math.max(VIEWPORT_PADDING, top), maxTop),
  };
};

const clampCurrentPosition = () => {
  if (!position.value) return;
  const clamped = clampPosition(position.value.left, position.value.top);
  if (clamped.left !== position.value.left || clamped.top !== position.value.top) {
    position.value = clamped;
  }
};

const stopDragging = () => {
  window.removeEventListener('pointermove', onWindowPointerMove);
  window.removeEventListener('pointerup', onWindowPointerUp);
  window.removeEventListener('pointercancel', onWindowPointerUp);
  dragPointerId = null;
  hasMovedBeyondThreshold = false;
  isDragging.value = false;
};

const onWindowPointerMove = (event: PointerEvent) => {
  if (dragPointerId !== null && event.pointerId !== dragPointerId) return;
  const dx = event.clientX - dragStartX;
  const dy = event.clientY - dragStartY;
  if (!hasMovedBeyondThreshold) {
    if (Math.hypot(dx, dy) < DRAG_THRESHOLD) return;
    hasMovedBeyondThreshold = true;
    isDragging.value = true;
  }
  position.value = clampPosition(dragOriginLeft + dx, dragOriginTop + dy);
};

const onWindowPointerUp = (event: PointerEvent) => {
  if (dragPointerId !== null && event.pointerId !== dragPointerId) return;
  if (hasMovedBeyondThreshold) {
    suppressNextClick = true;
    if (suppressClickTimer !== null) {
      window.clearTimeout(suppressClickTimer);
    }
    suppressClickTimer = window.setTimeout(() => {
      suppressNextClick = false;
      suppressClickTimer = null;
    }, 0);
  }
  stopDragging();
};

const startPointerTracking = (event: PointerEvent) => {
  if (event.button !== 0 || dragPointerId !== null) return;
  const el = containerRef.value;
  if (!el) return;
  const rect = el.getBoundingClientRect();
  dragPointerId = event.pointerId;
  dragStartX = event.clientX;
  dragStartY = event.clientY;
  dragOriginLeft = rect.left;
  dragOriginTop = rect.top;
  hasMovedBeyondThreshold = false;
  window.addEventListener('pointermove', onWindowPointerMove);
  window.addEventListener('pointerup', onWindowPointerUp);
  window.addEventListener('pointercancel', onWindowPointerUp);
};

const onHeaderPointerDown = (event: PointerEvent) => {
  const target = event.target as HTMLElement | null;
  if (target?.closest('button, a, input, select, textarea, [role="button"]')) {
    return;
  }
  startPointerTracking(event);
};

const onPillPointerDown = (event: PointerEvent) => {
  startPointerTracking(event);
};

const onPillClick = () => {
  if (suppressNextClick) {
    suppressNextClick = false;
    if (suppressClickTimer !== null) {
      window.clearTimeout(suppressClickTimer);
      suppressClickTimer = null;
    }
    return;
  }
  panelExpanded.value = true;
};

watch([panelExpanded, shouldShowFloating], async ([, visible]) => {
  if (!visible || !position.value) return;
  await nextTick();
  clampCurrentPosition();
});

onMounted(() => {
  window.addEventListener('resize', clampCurrentPosition);
  if (shouldShowFloating.value && position.value) {
    void nextTick(() => clampCurrentPosition());
  }
});

onBeforeUnmount(() => {
  stopDragging();
  if (suppressClickTimer !== null) {
    window.clearTimeout(suppressClickTimer);
    suppressClickTimer = null;
  }
  window.removeEventListener('resize', clampCurrentPosition);
});

const getTaskStatusText = (task: TransferTask): string => {
  switch (task.status) {
    case 'running':
      return task.direction === 'upload' ? '上传中' : '下载中';
    case 'success':
      return '已完成';
    case 'error':
      return '失败';
    case 'canceled':
      return '已取消';
  }
};

const getTaskBadgeVariant = (status: TransferStatus) => {
  switch (status) {
    case 'running':
      return 'info' as const;
    case 'success':
      return 'success' as const;
    case 'error':
      return 'danger' as const;
    case 'canceled':
      return 'neutral' as const;
  }
};

const formatTransferBytes = (task: TransferTask): string => {
  if (task.totalBytes > 0) {
    return `${formatFileSize(task.transferredBytes)} / ${formatFileSize(task.totalBytes)}`;
  }
  if (task.transferredBytes > 0) {
    return `已传输 ${formatFileSize(task.transferredBytes)}`;
  }
  return task.direction === 'upload' ? '准备上传...' : '准备下载...';
};
</script>
