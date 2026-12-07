<template>
  <div class="flex h-full min-h-0 flex-1 flex-col gap-5">
    <PageHeader title="执行历史" description="查看任务执行记录、耗时统计与实时运行日志" class="shrink-0">
      <template #badge>
        <Badge v-if="pagination.total > 0" variant="neutral" class="tabular-nums">
          {{ pagination.total }} 条记录
        </Badge>
      </template>
      <template #actions>
        <DropdownMenu>
          <DropdownMenuTrigger as-child>
            <Button v-permission="'job.history.delete'" variant="outline">
              <Trash2 class="size-4" />
              清理日志
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end" class="w-40">
            <DropdownMenuItem
              v-for="option in cleanRangeOptions"
              :key="option.days"
              @select="handleClean(option.days)"
            >
              {{ option.label }}
            </DropdownMenuItem>
            <DropdownMenuSeparator />
            <DropdownMenuItem
              class="text-destructive focus:text-destructive"
              @select="handleClean(-1)"
            >
              清理全部
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
        <Button variant="outline" :disabled="loading" @click="fetchData">
          <RefreshCw class="size-4" :class="loading ? 'animate-spin' : ''" />
          刷新
        </Button>
      </template>
    </PageHeader>

    <Card class="flex min-h-0 flex-1 flex-col gap-0 overflow-hidden py-0">
      <CardHeader
        class="flex shrink-0 flex-col gap-3 border-b border-border-strong/75 bg-table-header py-3.5 sm:flex-row sm:items-center sm:justify-between"
      >
        <div class="flex flex-wrap items-center gap-2">
          <div class="relative w-full sm:w-64 lg:w-72">
            <Search
              class="pointer-events-none absolute left-2.5 top-1/2 size-4 -translate-y-1/2 text-muted-foreground"
            />
            <Input
              v-model="searchForm.jobName"
              placeholder="搜索任务名称..."
              class="pl-8 pr-8"
              @keyup.enter="handleSearch"
            />
            <button
              v-if="searchForm.jobName"
              type="button"
              class="absolute right-2 top-1/2 -translate-y-1/2 rounded-none p-0.5 text-muted-foreground transition-colors hover:text-foreground"
              aria-label="清空任务名称"
              @click="handleClearKeyword"
            >
              <XIcon class="size-3.5" />
            </button>
          </div>

          <Select
            :model-value="statusFilterValue"
            @update:model-value="handleStatusFilterChange"
          >
            <SelectTrigger class="w-[124px]">
              <SelectValue placeholder="全部状态" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="all">全部状态</SelectItem>
              <SelectItem value="-1">执行中</SelectItem>
              <SelectItem value="1">成功</SelectItem>
              <SelectItem value="0">失败</SelectItem>
            </SelectContent>
          </Select>

          <Badge
            v-if="searchForm.jobId"
            variant="info"
            class="gap-1.5 font-mono tabular-nums"
          >
            任务 #{{ searchForm.jobId }}
            <button
              type="button"
              class="rounded-none transition-opacity hover:opacity-70"
              aria-label="清除任务筛选"
              @click="handleClearJobId"
            >
              <XIcon class="size-3" />
            </button>
          </Badge>
        </div>

        <div class="flex items-center gap-2">
          <Button
            v-if="hasActiveFilters"
            variant="ghost"
            size="sm"
            @click="handleSearchClear"
          >
            <RotateCcw class="size-3.5" />
            重置筛选
          </Button>
          <span class="brutalist-telemetry text-muted-foreground">
            共 {{ pagination.total }} 条
          </span>
        </div>
      </CardHeader>

      <CardContent class="flex min-h-0 flex-1 flex-col p-0">
        <Table class="min-w-[880px] table-fixed">
          <TableHeader>
            <TableRow>
              <TableHead class="w-[80px] pl-4 2xl:w-[96px]">记录 ID</TableHead>
              <TableHead>任务名称</TableHead>
              <TableHead class="w-[104px] 2xl:w-[124px]">状态</TableHead>
              <TableHead class="w-[172px] 2xl:w-[212px]">开始时间</TableHead>
              <TableHead class="w-[172px] 2xl:w-[212px]">结束时间</TableHead>
              <TableHead class="w-[108px] pr-4 text-right 2xl:w-[136px]">执行耗时</TableHead>
              <TableHead class="w-[160px] pr-4 text-right 2xl:w-[172px]">操作</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-if="loading && renderData.length === 0">
              <TableCell :colspan="7" class="h-44 text-center">
                <div class="flex flex-col items-center justify-center gap-2 py-8 text-muted-foreground">
                  <Loader2 class="size-5 animate-spin" />
                  <span class="text-xs">加载执行历史...</span>
                </div>
              </TableCell>
            </TableRow>
            <TableRow v-else-if="renderData.length === 0">
              <TableCell :colspan="7" class="p-0">
                <EmptyState
                  title="暂无执行记录"
                  :description="
                    hasActiveFilters
                      ? '当前筛选条件下没有找到执行历史，尝试重置筛选条件'
                      : '任务触发执行后，将在此展示运行状态与详细日志'
                  "
                  compact
                >
                  <template #icon>
                    <ScrollText class="size-5 text-muted-foreground" />
                  </template>
                  <template v-if="hasActiveFilters" #action>
                    <Button variant="outline" size="sm" @click="handleSearchClear">
                      重置筛选
                    </Button>
                  </template>
                </EmptyState>
              </TableCell>
            </TableRow>
            <template v-else>
              <TableRow
                v-for="record in renderData"
                :key="record.id"
                class="cursor-pointer"
                @click="handleView(record)"
              >
                <TableCell class="pl-4 font-mono text-xs text-muted-foreground tabular-nums">
                  #{{ record.id }}
                </TableCell>
                <TableCell class="min-w-0 font-medium text-foreground">
                  <span class="block truncate" :title="record.job_name">
                    {{ record.job_name }}
                  </span>
                </TableCell>
                <TableCell>
                  <Badge :variant="getStatusVariant(record.status)">
                    <Loader2 v-if="record.status === -1" class="size-3 animate-spin" />
                    <span
                      v-else-if="record.status === 1"
                      class="size-1.5 rounded-none bg-success"
                    />
                    <span
                      v-else-if="record.status === 0"
                      class="size-1.5 rounded-none bg-destructive"
                    />
                    {{ getStatusText(record.status) }}
                  </Badge>
                </TableCell>
                <TableCell class="font-mono text-xs text-muted-foreground tabular-nums">
                  {{ formatDateTime(record.start_time) }}
                </TableCell>
                <TableCell class="font-mono text-xs text-muted-foreground tabular-nums">
                  <span v-if="record.end_time">{{ formatDateTime(record.end_time) }}</span>
                  <span v-else-if="record.status === -1" class="text-info">进行中...</span>
                  <span v-else>-</span>
                </TableCell>
                <TableCell class="pr-4 text-right font-mono text-xs text-foreground/85 tabular-nums">
                  {{ formatDuration(record.duration) }}
                </TableCell>
                <TableCell class="pr-4 text-right">
                  <div class="inline-flex items-center justify-end gap-1">
                    <Button
                      v-if="record.status === -1"
                      v-permission="'job.list.execute'"
                      variant="destructive-soft"
                      size="xs"
                      :disabled="cancellingId === record.id"
                      @click.stop="requestCancelExecution(record)"
                    >
                      <Loader2 v-if="cancellingId === record.id" class="size-3 animate-spin" />
                      <Square v-else class="size-3" />
                      停止
                    </Button>
                    <Button
                      variant="ghost"
                      size="xs"
                      @click.stop="handleView(record)"
                    >
                      <Eye class="size-3.5" />
                      查看日志
                    </Button>
                  </div>
                </TableCell>
              </TableRow>
            </template>
          </TableBody>
        </Table>

        <Separator class="shrink-0" />

        <DataPagination
          class="shrink-0"
          :page="pagination.current"
          :page-size="pagination.pageSize"
          :total="pagination.total"
          @update:page="onPageChange"
          @update:page-size="onPageSizeChange"
        />
      </CardContent>
    </Card>

    <Sheet :open="showLogModal" @update:open="handleLogSheetOpenChange">
      <SheetContent
        side="right"
        class="gap-0 p-0 data-[side=right]:w-full data-[side=right]:sm:max-w-[960px]"
      >
        <SheetHeader class="border-b border-border-strong/75 bg-table-header px-6 py-4 pr-14">
          <div class="flex flex-wrap items-center justify-between gap-2.5">
            <div class="flex min-w-0 flex-wrap items-center gap-2">
              <SheetTitle class="truncate">
                {{ currentRecord?.job_name || '执行日志' }}
              </SheetTitle>
              <Badge v-if="currentRecord" :variant="getStatusVariant(currentRecord.status)">
                <Loader2 v-if="currentRecord.status === -1" class="size-3 animate-spin" />
                <span
                  v-else-if="currentRecord.status === 1"
                  class="size-1.5 rounded-none bg-success"
                />
                <span
                  v-else-if="currentRecord.status === 0"
                  class="size-1.5 rounded-none bg-destructive"
                />
                {{ getStatusText(currentRecord.status) }}
              </Badge>
              <Badge v-if="streamConnected" variant="info" class="gap-1.5">
                <span class="size-1.5 rounded-none bg-info" />
                实时推送
              </Badge>
            </div>
            <Button
              v-if="currentRecord?.status === -1"
              v-permission="'job.list.execute'"
              variant="destructive-soft"
              size="xs"
              :disabled="cancellingId === currentRecord.id"
              @click="requestCancelExecution(currentRecord)"
            >
              <Loader2 v-if="cancellingId === currentRecord.id" class="size-3 animate-spin" />
              <Square v-else class="size-3" />
              停止执行
            </Button>
          </div>
          <SheetDescription v-if="currentRecord" class="font-mono text-xs tabular-nums">
            执行记录 #{{ currentRecord.id }}
            <template v-if="currentRecord.job_id"> · 任务 #{{ currentRecord.job_id }}</template>
          </SheetDescription>
        </SheetHeader>

        <div class="flex min-h-0 flex-1 flex-col gap-4 overflow-hidden px-6 py-4">
          <!-- 元信息条 -->
          <div
            class="grid grid-cols-1 divide-y divide-border/70 rounded-none border border-border-strong/80 bg-surface-subtle sm:grid-cols-3 sm:divide-x sm:divide-y-0"
          >
            <div class="flex flex-col gap-0.5 px-3.5 py-2.5">
              <span class="text-[11px] font-medium text-muted-foreground">开始时间</span>
              <span class="font-mono text-xs font-medium text-foreground tabular-nums">
                {{ currentRecord?.start_time ? formatDateTime(currentRecord.start_time) : '-' }}
              </span>
            </div>
            <div class="flex flex-col gap-0.5 px-3.5 py-2.5">
              <span class="text-[11px] font-medium text-muted-foreground">结束时间</span>
              <span class="font-mono text-xs font-medium text-foreground tabular-nums">
                {{ currentRecord?.end_time ? formatDateTime(currentRecord.end_time) : '-' }}
              </span>
            </div>
            <div class="flex flex-col gap-0.5 px-3.5 py-2.5">
              <span class="text-[11px] font-medium text-muted-foreground">执行耗时</span>
              <span class="font-mono text-xs font-medium text-foreground tabular-nums">
                {{ formatDuration(currentRecord?.duration) }}
              </span>
            </div>
          </div>

          <!-- 日志控制台容器 -->
          <div class="flex min-h-0 flex-1 flex-col overflow-hidden rounded-none border border-border-strong/80 bg-surface-subtle">
            <div
              class="flex flex-wrap items-center justify-between gap-2 border-b border-border-strong/70 bg-table-header px-3.5 py-2"
            >
              <div class="flex items-center gap-2 text-xs text-muted-foreground">
                <Terminal class="size-3.5" />
                <span class="font-medium text-foreground">控制台输出</span>
                <span class="font-mono tabular-nums">· {{ logLineCount }} 行</span>
              </div>
              <div class="flex items-center gap-1">
                <Button
                  variant="ghost"
                  size="xs"
                  :class="wrapLines ? 'bg-muted text-foreground' : 'text-muted-foreground'"
                  @click="wrapLines = !wrapLines"
                >
                  <WrapText class="size-3.5" />
                  换行
                </Button>
                <Button
                  variant="ghost"
                  size="xs"
                  class="text-muted-foreground"
                  @click="scrollToBottom"
                >
                  <ArrowDownToLine class="size-3.5" />
                  底部
                </Button>
                <Button
                  variant="ghost"
                  size="xs"
                  class="text-muted-foreground"
                  :disabled="!currentLog"
                  @click="copyLog"
                >
                  <Check v-if="copiedLog" class="size-3.5 text-success" />
                  <Copy v-else class="size-3.5" />
                  {{ copiedLog ? '已复制' : '复制' }}
                </Button>
                <Button
                  v-if="currentRecord?.status === -1"
                  size="xs"
                  :disabled="refreshingLog"
                  @click="refreshLog"
                >
                  <Loader2 v-if="refreshingLog" class="size-3.5 animate-spin" />
                  <RefreshCw v-else class="size-3.5" />
                  刷新日志
                </Button>
              </div>
            </div>

            <div
              ref="logContentRef"
              class="min-h-[240px] flex-1 overflow-auto bg-background/60 dark:bg-background/40"
              @scroll="handleLogScroll"
            >
              <pre
                class="m-0 p-4 font-mono text-[12.5px] leading-relaxed text-foreground tabular-nums"
                :class="wrapLines ? 'whitespace-pre-wrap break-words' : 'whitespace-pre'"
              >{{ currentLog }}</pre>
            </div>
          </div>
        </div>
      </SheetContent>
    </Sheet>

    <ConfirmDialog
      v-model:open="cancelOpen"
      title="停止执行"
      :description="`确定要强制停止任务「${cancelTarget?.job_name || ''}」的本次执行（#${cancelTarget?.id || ''}）吗？`"
      confirm-text="确认停止"
      destructive
      :loading="cancellingId !== null"
      @confirm="confirmCancelExecution"
    />
  </div>
</template>

<script lang="ts" setup>
import { ref, reactive, computed, onBeforeUnmount, onMounted, nextTick } from 'vue';
import { toast } from 'vue-sonner';
import {
  ArrowDownToLine,
  Check,
  Copy,
  Eye,
  Loader2,
  RefreshCw,
  RotateCcw,
  ScrollText,
  Search,
  Square,
  Terminal,
  Trash2,
  WrapText,
  XIcon,
} from '@lucide/vue';
import {
  getJobHistoryList,
  getJobHistoryDetail,
  cleanJobHistory,
  cancelJobHistory,
  getJobHistoryStreamUrl,
} from '@/api/job';
import type { JobHistory } from '@/api/types';
import { formatDateTime } from '@/utils/date';
import { useRoute, useRouter } from 'vue-router';
import { usePageRefresh } from '@/composables/usePageRefresh';
import PageHeader from '@/components/common/PageHeader.vue';
import DataPagination from '@/components/common/DataPagination.vue';
import ConfirmDialog from '@/components/common/ConfirmDialog.vue';
import EmptyState from '@/components/common/EmptyState.vue';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardHeader } from '@/components/ui/card';
import { Separator } from '@/components/ui/separator';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet';

const route = useRoute();
const router = useRouter();
const loading = ref(false);
const renderData = ref<JobHistory[]>([]);
const showLogModal = ref(false);
const currentLog = ref('');
const currentRecord = ref<JobHistory | null>(null);
const refreshingLog = ref(false);
const logContentRef = ref<HTMLElement>();
const wrapLines = ref(true);
const copiedLog = ref(false);
const streamConnected = ref(false);
const autoScroll = ref(true);
const cancelOpen = ref(false);
const cancelTarget = ref<JobHistory | null>(null);
const cancellingId = ref<number | null>(null);
let logEventSource: EventSource | null = null;
let copyTimer: ReturnType<typeof setTimeout> | undefined;
let isUnmounted = false;

interface SearchFormState {
  jobName: string;
  status: string;
  jobId?: number;
}

const searchForm = reactive<SearchFormState>({
  jobName: '',
  status: '',
  jobId: undefined,
});

const statusFilterValue = computed(() => (searchForm.status === '' ? 'all' : searchForm.status));
const hasActiveFilters = computed(
  () => Boolean(searchForm.jobName.trim()) || searchForm.status !== '' || Boolean(searchForm.jobId),
);
const logLineCount = computed(() => (currentLog.value ? currentLog.value.split('\n').length : 0));

const cleanRangeOptions = [
  { days: 7, label: '清理一周前' },
  { days: 15, label: '清理半个月前' },
  { days: 30, label: '清理一个月前' },
  { days: 90, label: '清理三个月前' },
  { days: 180, label: '清理半年前' },
];

// 使用页面刷新功能
usePageRefresh(() => {
  fetchData();
});

// 初始化查询参数
onMounted(() => {
  const { job_id, job_name, status } = route.query;
  if (job_id) {
    searchForm.jobId = parseInt(job_id as string);
  }
  if (job_name) {
    searchForm.jobName = job_name as string;
  }
  if (status) {
    searchForm.status = status as string;
  }
  fetchData();
});

const pagination = reactive({
  total: 0,
  current: 1,
  pageSize: 20,
});

// 获取历史数据
const fetchData = async () => {
  if (isUnmounted) return;

  try {
    loading.value = true;
    const { data } = await getJobHistoryList({
      page: pagination.current,
      page_size: pagination.pageSize,
      keyword: searchForm.jobName || undefined,
      status: searchForm.status !== '' ? Number(searchForm.status) : undefined,
      job_id: searchForm.jobId,
    });

    if (!isUnmounted) {
      renderData.value = data.items;
      pagination.total = data.total;
    }
  } catch (err) {
    if (!isUnmounted) {
      toast.error('获取执行历史失败');
    }
  } finally {
    if (!isUnmounted) {
      loading.value = false;
    }
  }
};

// 清除筛选条件
const handleClear = () => {
  searchForm.status = '';
  searchForm.jobId = undefined;
  pagination.current = 1;
  // 清除URL中的查询参数
  router.replace({
    path: route.path,
  });
  fetchData();
};

// 清空搜索框
const handleClearKeyword = () => {
  searchForm.jobName = '';
  handleSearch();
};

// 清除任务 ID 筛选
const handleClearJobId = () => {
  searchForm.jobId = undefined;
  handleSearch();
};

// 清空全部筛选
const handleSearchClear = () => {
  searchForm.jobName = '';
  handleClear();
};

// 搜索
const handleSearch = () => {
  if (isUnmounted) return;
  pagination.current = 1;
  // 更新URL查询参数
  const query: Record<string, string> = {};
  if (searchForm.jobId) {
    query.job_id = searchForm.jobId.toString();
  }
  if (searchForm.jobName) {
    query.job_name = searchForm.jobName;
  }
  if (searchForm.status) {
    query.status = searchForm.status;
  }
  router.replace({
    path: route.path,
    query,
  });
  fetchData();
};

const handleStatusFilterChange = (value: unknown) => {
  const next = typeof value === 'string' || typeof value === 'number' ? String(value) : 'all';
  searchForm.status = next === 'all' ? '' : next;
  handleSearch();
};

// 分页变化
const onPageChange = (current: number) => {
  if (isUnmounted) return;
  pagination.current = current;
  fetchData();
};

const onPageSizeChange = (pageSize: number) => {
  if (isUnmounted) return;
  pagination.current = 1;
  pagination.pageSize = pageSize;
  fetchData();
};

const getStatusVariant = (status: number): 'info' | 'success' | 'danger' | 'neutral' => {
  switch (status) {
    case -1:
      return 'info';
    case 1:
      return 'success';
    case 0:
      return 'danger';
    default:
      return 'neutral';
  }
};

// 获取状态文本
const getStatusText = (status: number) => {
  switch (status) {
    case -1:
      return '执行中';
    case 1:
      return '成功';
    case 0:
      return '失败';
    default:
      return '未知';
  }
};

const formatDuration = (duration?: number) => {
  if (!duration) return '-';
  if (duration < 1000) return `${duration} ms`;
  if (duration < 60000) return `${(duration / 1000).toFixed(2)} s`;
  const mins = Math.floor(duration / 60000);
  const secs = ((duration % 60000) / 1000).toFixed(1);
  return `${mins}m ${secs}s`;
};

const copyLog = async () => {
  if (!currentLog.value) return;
  try {
    await navigator.clipboard.writeText(currentLog.value);
    copiedLog.value = true;
    clearTimeout(copyTimer);
    copyTimer = setTimeout(() => {
      copiedLog.value = false;
    }, 1800);
    toast.success('日志已复制到剪贴板');
  } catch {
    toast.error('复制失败');
  }
};

const formatLogText = (output?: string, error?: string) => {
  let text = output || '无输出';
  if (error) {
    text += `\n\n错误信息：\n${error}`;
  }
  return text;
};

const handleLogScroll = () => {
  const el = logContentRef.value;
  if (!el) return;
  const distanceToBottom = el.scrollHeight - el.scrollTop - el.clientHeight;
  autoScroll.value = distanceToBottom < 48;
};

const closeLogStream = () => {
  if (logEventSource) {
    logEventSource.close();
    logEventSource = null;
  }
  streamConnected.value = false;
};

const startLogStream = (historyId: number) => {
  closeLogStream();
  if (typeof EventSource === 'undefined') return;

  try {
    const es = new EventSource(getJobHistoryStreamUrl(historyId), { withCredentials: true });
    logEventSource = es;

    es.onopen = () => {
      if (!isUnmounted && logEventSource === es) {
        streamConnected.value = true;
      }
    };

    const applyStreamPayload = (event: MessageEvent, isDone: boolean) => {
      if (isUnmounted || logEventSource !== es) return;
      try {
        const payload = JSON.parse(event.data || '{}');
        if (currentRecord.value) {
          currentRecord.value = {
            ...currentRecord.value,
            status: typeof payload.status === 'number' ? payload.status : currentRecord.value.status,
            duration:
              typeof payload.duration === 'number' ? payload.duration : currentRecord.value.duration,
            end_time: payload.end_time ?? currentRecord.value.end_time,
            output: payload.output ?? currentRecord.value.output,
            error: payload.error ?? currentRecord.value.error,
          };
        }
        if (payload.output !== undefined || payload.error !== undefined) {
          currentLog.value = formatLogText(payload.output, payload.error);
          if (autoScroll.value) {
            scrollToBottom();
          }
        }
        if (isDone || (typeof payload.status === 'number' && payload.status !== -1)) {
          closeLogStream();
          fetchData();
          if (currentRecord.value && !currentRecord.value.end_time) {
            getJobHistoryDetail(historyId)
              .then(({ data }) => {
                if (!isUnmounted && currentRecord.value?.id === historyId) {
                  currentRecord.value = data;
                  currentLog.value = formatLogText(data.output, data.error);
                }
              })
              .catch(() => {});
          }
        }
      } catch {
        // 忽略非 JSON 心跳帧
      }
    };

    es.addEventListener('log', (e) => applyStreamPayload(e as MessageEvent, false));
    es.addEventListener('done', (e) => applyStreamPayload(e as MessageEvent, true));
    es.onmessage = (e) => applyStreamPayload(e, false);

    es.onerror = () => {
      // 优雅降级为手动刷新，不刷屏报错
      if (logEventSource === es) {
        closeLogStream();
      }
    };
  } catch {
    closeLogStream();
  }
};

// 查看日志
const handleView = async (record: JobHistory) => {
  if (isUnmounted) return;
  closeLogStream();
  autoScroll.value = true;
  currentRecord.value = record;
  currentLog.value = '加载中...';
  showLogModal.value = true;
  scrollToBottom();

  // 列表接口不再携带完整日志，这里按需获取详情
  try {
    const { data } = await getJobHistoryDetail(record.id);
    if (isUnmounted) return;
    currentRecord.value = data;
    currentLog.value = formatLogText(data.output, data.error);
    scrollToBottom();

    if (data.status === -1 && showLogModal.value) {
      startLogStream(data.id);
    }
  } catch (err) {
    if (!isUnmounted) {
      currentLog.value = '日志加载失败';
    }
  }
};

const requestCancelExecution = (record: JobHistory) => {
  cancelTarget.value = record;
  cancelOpen.value = true;
};

const confirmCancelExecution = async () => {
  if (!cancelTarget.value) {
    cancelOpen.value = false;
    return;
  }
  const target = cancelTarget.value;
  cancellingId.value = target.id;
  try {
    await cancelJobHistory(target.id);
    toast.success('已发送停止指令');
    cancelOpen.value = false;
    cancelTarget.value = null;
    fetchData();
    if (currentRecord.value?.id === target.id) {
      await refreshLog();
    }
  } catch (err: any) {
    const msg = err?.response?.data?.error || err?.response?.data?.message || '停止任务失败';
    toast.error(msg);
  } finally {
    cancellingId.value = null;
  }
};

// 滚动到日志底部
const scrollToBottom = () => {
  nextTick(() => {
    if (logContentRef.value) {
      logContentRef.value.scrollTop = logContentRef.value.scrollHeight;
    }
  });
};

// 刷新日志
const refreshLog = async () => {
  if (!currentRecord.value || refreshingLog.value) return;

  try {
    refreshingLog.value = true;
    const { data } = await getJobHistoryDetail(currentRecord.value.id);

    // 更新当前记录
    currentRecord.value = data;

    // 更新日志内容
    currentLog.value = formatLogText(data.output, data.error);

    // 如果任务已完成，同时刷新列表数据
    if (data.status !== -1) {
      closeLogStream();
      fetchData();
    }

    // 滚动到底部
    scrollToBottom();

    toast.success('日志已刷新');
  } catch (err) {
    toast.error('刷新日志失败');
  } finally {
    refreshingLog.value = false;
  }
};

// 关闭日志对话框
const handleLogModalClose = () => {
  if (isUnmounted) return;
  closeLogStream();
  showLogModal.value = false;
  currentLog.value = '';
  currentRecord.value = null;
  refreshingLog.value = false;
  copiedLog.value = false;
};

const handleLogSheetOpenChange = (open: boolean) => {
  if (!open) {
    handleLogModalClose();
  }
};

// 清理日志
const handleClean = async (days: number) => {
  try {
    await cleanJobHistory(days);
    toast.success('清理成功');
    fetchData();
  } catch (err) {
    toast.error('清理失败');
  }
};

onBeforeUnmount(() => {
  isUnmounted = true;
  closeLogStream();
  clearTimeout(copyTimer);
  renderData.value = [];
  currentLog.value = '';
  currentRecord.value = null;
  refreshingLog.value = false;
  showLogModal.value = false;
});
</script>
