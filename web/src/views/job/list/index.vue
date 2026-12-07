<template>
  <div class="flex h-full min-h-0 flex-1 flex-col gap-5">
    <PageHeader title="任务列表" description="管理数据同步任务与定时调度规则" class="shrink-0">
      <template #badge>
        <Badge v-if="pagination.total > 0" variant="neutral" class="tabular-nums">
          {{ pagination.total }} 个任务
        </Badge>
      </template>
      <template #actions>
        <Button
          v-if="canViewShellPolicy"
          variant="outline"
          @click="showShellPolicy = true"
        >
          <ShieldCheck class="size-4" />
          Shell 安全策略
        </Button>
        <Button v-permission="'job.list.create'" @click="handleCreate">
          <Plus class="size-4" />
          新建任务
        </Button>
      </template>
    </PageHeader>

    <Card class="flex min-h-0 flex-1 flex-col gap-0 overflow-hidden py-0">
      <CardHeader
        class="flex shrink-0 flex-col gap-3 border-b border-border-strong/75 bg-table-header py-3.5 sm:flex-row sm:items-center sm:justify-between"
      >
        <div class="flex flex-wrap items-center gap-2">
          <div class="relative w-full sm:w-60 lg:w-68">
            <Search
              class="pointer-events-none absolute left-2.5 top-1/2 size-4 -translate-y-1/2 text-muted-foreground"
            />
            <Input
              v-model="searchForm.name"
              placeholder="搜索任务名称..."
              class="pl-8 pr-8"
              @keyup.enter="handleSearch"
            />
            <button
              v-if="searchForm.name"
              type="button"
              class="absolute right-2 top-1/2 -translate-y-1/2 rounded-none p-0.5 text-muted-foreground transition-colors hover:text-foreground"
              aria-label="清空任务名称"
              @click="handleClearName"
            >
              <XIcon class="size-3.5" />
            </button>
          </div>

          <Select
            :model-value="statusFilterValue"
            @update:model-value="handleStatusFilterChange"
          >
            <SelectTrigger class="w-[120px]">
              <SelectValue placeholder="全部状态" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="1">运行中</SelectItem>
              <SelectItem value="0">已停止</SelectItem>
            </SelectContent>
          </Select>

          <Button
            v-if="searchForm.status !== ''"
            variant="ghost"
            size="icon-sm"
            aria-label="清除状态筛选"
            @click="handleClearStatusFilter"
          >
            <XIcon class="size-4" />
          </Button>
        </div>

        <div class="flex flex-wrap items-center gap-2">
          <span
            v-if="selectedKeys.length > 0"
            class="text-xs text-muted-foreground tabular-nums"
          >
            已选 <span class="font-medium text-foreground">{{ selectedKeys.length }}</span> 项
          </span>
          <Button
            variant="outline"
            :class="
              selectedKeys.length
                ? 'border-success/30 text-success hover:bg-success/10 hover:text-success'
                : ''
            "
            :disabled="!selectedKeys.length || batchExecuting"
            v-permission="'job.list.execute'"
            @click="handleBatchExecute"
          >
            <Loader2 v-if="batchExecuting" class="size-4 animate-spin" />
            <PlayCircle v-else class="size-4" />
            批量执行一次
          </Button>
          <Button variant="outline" :disabled="loading" @click="fetchData">
            <RefreshCw class="size-4" :class="loading ? 'animate-spin' : ''" />
            刷新
          </Button>
        </div>
      </CardHeader>

      <CardContent class="flex min-h-0 flex-1 flex-col p-0">
        <Table>
            <TableHeader>
              <TableRow>
                <TableHead class="w-10 px-3">
                  <Checkbox
                    :model-value="headerCheckboxState"
                    aria-label="全选当前页任务"
                    @update:model-value="toggleSelectAll"
                  />
                </TableHead>
                <TableHead>任务名称</TableHead>
                <TableHead class="w-[104px]">类型</TableHead>
                <TableHead class="hidden 2xl:table-cell">任务描述</TableHead>
                <TableHead class="w-[132px]">Cron 表达式</TableHead>
                <TableHead class="w-[84px]">状态</TableHead>
                <TableHead class="w-[148px]">创建时间</TableHead>
                <TableHead class="w-[132px] text-right">操作</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow v-if="loading && renderData.length === 0">
                <TableCell :colspan="8" class="h-44 text-center">
                  <div class="flex flex-col items-center justify-center gap-2 py-8 text-muted-foreground">
                    <Loader2 class="size-5 animate-spin" />
                    <span class="text-xs">加载任务列表...</span>
                  </div>
                </TableCell>
              </TableRow>
              <TableRow v-else-if="renderData.length === 0">
                <TableCell :colspan="8" class="p-0">
                  <EmptyState
                    title="暂无任务"
                    :description="
                      hasActiveFilters
                        ? '没有符合当前筛选条件的任务，尝试调整关键词或状态筛选'
                        : '点击右上角「新建任务」创建你的第一个调度任务'
                    "
                    compact
                  >
                    <template #icon>
                      <CalendarClock class="size-5 text-muted-foreground" />
                    </template>
                    <template v-if="hasActiveFilters" #action>
                      <Button variant="outline" size="sm" @click="handleResetFilters">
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
                  :data-state="selectedKeys.includes(record.id) ? 'selected' : undefined"
                >
                  <TableCell class="px-3">
                    <Checkbox
                      :model-value="selectedKeys.includes(record.id)"
                      :aria-label="`选择任务 ${record.name}`"
                      @update:model-value="(value) => toggleRowSelection(record.id, value)"
                    />
                  </TableCell>
                  <TableCell class="font-medium text-foreground">
                    <div class="max-w-[200px] xl:max-w-[240px]">
                      <span class="block truncate" :title="record.name">
                        {{ record.name }}
                      </span>
                      <span
                        v-if="record.description"
                        class="block truncate text-xs font-normal text-muted-foreground 2xl:hidden"
                        :title="record.description"
                      >
                        {{ record.description }}
                      </span>
                    </div>
                  </TableCell>
                  <TableCell>
                    <Badge
                      :variant="getJobTypeVariant(record.type)"
                      :class="record.type === 'datax' ? 'border-primary/25 bg-primary/10 text-primary' : ''"
                    >
                      <Terminal v-if="record.type === 'shell'" class="size-3" />
                      <Globe v-else-if="record.type === 'http'" class="size-3" />
                      <Database v-else-if="record.type === 'datax'" class="size-3" />
                      {{ getJobTypeText(record.type) }}
                    </Badge>
                  </TableCell>
                  <TableCell class="hidden 2xl:table-cell">
                    <span
                      class="block max-w-[220px] truncate text-muted-foreground"
                      :title="record.description"
                    >
                      {{ record.description || '-' }}
                    </span>
                  </TableCell>
                  <TableCell>
                    <code
                      class="code-inline inline-block max-w-[120px] truncate align-middle tabular-nums"
                      :title="record.cron_expr"
                    >
                      {{ record.cron_expr }}
                    </code>
                  </TableCell>
                  <TableCell>
                    <Badge v-if="record.status === 1" variant="success">
                      <span class="size-1.5 rounded-none bg-success" />
                      运行中
                    </Badge>
                    <Badge v-else variant="neutral">
                      <span class="size-1.5 rounded-none bg-muted-foreground/60" />
                      已停止
                    </Badge>
                  </TableCell>
                  <TableCell
                    class="font-mono text-xs text-muted-foreground tabular-nums"
                    :title="formatDateTime(record.created_at)"
                  >
                    {{ formatCompactDateTime(record.created_at) }}
                  </TableCell>
                  <TableCell class="text-right">
                    <div class="flex items-center justify-end gap-0.5">
                      <Tooltip>
                        <TooltipTrigger as-child>
                          <Button
                            variant="ghost"
                            size="icon-sm"
                            aria-label="立即执行一次"
                            :disabled="executingIds.has(record.id)"
                            v-permission="'job.list.execute'"
                            @click="handleExecute(record)"
                          >
                            <Loader2 v-if="executingIds.has(record.id)" class="size-3.5 animate-spin" />
                            <Play v-else class="size-3.5" />
                          </Button>
                        </TooltipTrigger>
                        <TooltipContent side="top">
                          {{ executingIds.has(record.id) ? '正在触发...' : '执行一次' }}
                        </TooltipContent>
                      </Tooltip>

                      <Tooltip v-if="record.status === 0">
                        <TooltipTrigger as-child>
                          <Button
                            variant="ghost"
                            size="icon-sm"
                            class="text-success hover:bg-success/10 hover:text-success"
                            aria-label="启动任务"
                            v-permission="'job.list.update'"
                            @click="handleStart(record)"
                          >
                            <PlayCircle class="size-3.5" />
                          </Button>
                        </TooltipTrigger>
                        <TooltipContent side="top">启动</TooltipContent>
                      </Tooltip>
                      <Tooltip v-else>
                        <TooltipTrigger as-child>
                          <Button
                            variant="ghost"
                            size="icon-sm"
                            class="text-warning hover:bg-warning/10 hover:text-warning"
                            aria-label="停止任务"
                            v-permission="'job.list.update'"
                            @click="handleStop(record)"
                          >
                            <PauseCircle class="size-3.5" />
                          </Button>
                        </TooltipTrigger>
                        <TooltipContent side="top">停止</TooltipContent>
                      </Tooltip>

                      <Tooltip>
                        <TooltipTrigger as-child>
                          <Button
                            variant="ghost"
                            size="icon-sm"
                            aria-label="编辑任务"
                            v-permission="'job.list.update'"
                            @click="handleEdit(record)"
                          >
                            <Pencil class="size-3.5" />
                          </Button>
                        </TooltipTrigger>
                        <TooltipContent side="top">编辑</TooltipContent>
                      </Tooltip>

                      <DropdownMenu>
                        <DropdownMenuTrigger as-child>
                          <Button
                            variant="ghost"
                            size="icon-sm"
                            aria-label="更多操作"
                          >
                            <MoreHorizontal class="size-3.5" />
                          </Button>
                        </DropdownMenuTrigger>
                        <DropdownMenuContent align="end" class="w-36">
                          <DropdownMenuItem
                            v-permission="'job.history.query'"
                            @select="handleHistory(record)"
                          >
                            <History class="size-3.5 text-muted-foreground" />
                            执行历史
                          </DropdownMenuItem>
                          <DropdownMenuSeparator />
                          <DropdownMenuItem
                            class="text-destructive focus:bg-destructive/10 focus:text-destructive"
                            v-permission="'job.list.delete'"
                            @select="requestDelete(record)"
                          >
                            <Trash2 class="size-3.5" />
                            删除任务
                          </DropdownMenuItem>
                        </DropdownMenuContent>
                      </DropdownMenu>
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

    <!-- 任务表单对话框 -->
    <job-form
      v-model:visible="showForm"
      :is-edit="isEdit"
      :job-data="currentJob"
      :can-view-shell-policy="canViewShellPolicy"
      :can-manage-shell-policy="isAdmin"
      :shell-policy-version="shellPolicyVersion"
      @success="handleFormSuccess"
      @open-shell-policy="showShellPolicy = true"
    />

    <!-- Shell 安全策略对话框 -->
    <ShellPolicyDialog
      v-model:open="showShellPolicy"
      :can-edit="isAdmin"
      @saved="handleShellPolicySaved"
    />

    <ConfirmDialog
      v-model:open="deleteOpen"
      title="删除任务"
      :description="`确定要删除任务「${deleteTarget?.name || ''}」吗？此操作不可撤销。`"
      confirm-text="删除"
      destructive
      :loading="deleteLoading"
      @confirm="confirmDelete"
    />
  </div>
</template>

<script lang="ts" setup>
import { ref, reactive, computed } from 'vue';
import { toast } from 'vue-sonner';
import { useRouter } from 'vue-router';
import {
  CalendarClock,
  Database,
  Globe,
  History,
  Loader2,
  MoreHorizontal,
  PauseCircle,
  Pencil,
  Play,
  PlayCircle,
  Plus,
  RefreshCw,
  Search,
  ShieldCheck,
  Terminal,
  Trash2,
  XIcon,
} from '@lucide/vue';
import { usePageRefresh } from '@/composables/usePageRefresh';
import { useUserStore } from '@/stores/user';
import { usePermissionStore } from '@/stores/permission';
import PageHeader from '@/components/common/PageHeader.vue';
import DataPagination from '@/components/common/DataPagination.vue';
import ConfirmDialog from '@/components/common/ConfirmDialog.vue';
import EmptyState from '@/components/common/EmptyState.vue';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardHeader } from '@/components/ui/card';
import { Checkbox } from '@/components/ui/checkbox';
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
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip';
import type { Job, JobStatus, JobListRequest } from '@/api/types';
import {
  getJobList,
  getJobDetail,
  startJob,
  stopJob,
  deleteJob,
  executeJob,
  executeJobs,
} from '@/api/job';
import JobForm from './components/JobForm.vue';
import ShellPolicyDialog from './components/ShellPolicyDialog.vue';

const router = useRouter();
const userStore = useUserStore();
const permissionStore = usePermissionStore();

const isAdmin = computed(() => {
  const info = userStore.userInfo;
  if (info?.roles?.some((r) => r.code === 'admin')) return true;
  if (info?.username === 'admin') return true;
  return (
    permissionStore.hasPermissionCode('system.roles.permission') &&
    permissionStore.hasPermissionCode('system.permissions.update')
  );
});

const canViewShellPolicy = computed(
  () => isAdmin.value || permissionStore.hasPermissionCode('job.shell.execute'),
);

const showShellPolicy = ref(false);
const shellPolicyVersion = ref(0);

const handleShellPolicySaved = () => {
  shellPolicyVersion.value += 1;
};

const loading = ref(false);
const renderData = ref<Job[]>([]);
const selectedKeys = ref<number[]>([]);
const showForm = ref(false);
const isEdit = ref(false);
const currentJob = ref<Job>();
const deleteOpen = ref(false);
const deleteTarget = ref<Job>();
const deleteLoading = ref(false);
const executingIds = ref<Set<number>>(new Set());
const batchExecuting = ref(false);

interface SearchFormState {
  name: string;
  status: JobStatus | '';
}

const searchForm = reactive<SearchFormState>({
  name: '',
  status: '',
});

const statusFilterValue = computed(() => (searchForm.status === '' ? undefined : String(searchForm.status)));
const hasActiveFilters = computed(() => Boolean(searchForm.name.trim()) || searchForm.status !== '');

const allSelected = computed(
  () => renderData.value.length > 0 && renderData.value.every(item => selectedKeys.value.includes(item.id)),
);
const someSelected = computed(() => selectedKeys.value.length > 0 && !allSelected.value);
const headerCheckboxState = computed<boolean | 'indeterminate'>(() =>
  allSelected.value ? true : someSelected.value ? 'indeterminate' : false,
);

const pagination = reactive({
  total: 0,
  current: 1,
  pageSize: 10,
});

// 获取任务列表数据
const fetchData = async () => {
  try {
    loading.value = true;
    const { data } = await getJobList({
      page: pagination.current,
      page_size: pagination.pageSize,
      keyword: searchForm.name,
      status: searchForm.status !== '' ? (searchForm.status as JobStatus) : undefined,
    } as JobListRequest);
    renderData.value = data.items;
    pagination.total = data.total;
  } catch (err) {
    toast.error('获取任务列表失败');
  } finally {
    loading.value = false;
  }
};

// 搜索
const handleSearch = () => {
  pagination.current = 1;
  fetchData();
};

const handleClearName = () => {
  searchForm.name = '';
  handleSearch();
};

const handleStatusFilterChange = (value: unknown) => {
  searchForm.status =
    typeof value === 'string' || typeof value === 'number' ? (Number(value) as JobStatus) : '';
  handleSearch();
};

const handleClearStatusFilter = () => {
  searchForm.status = '';
  handleSearch();
};

const handleResetFilters = () => {
  searchForm.name = '';
  searchForm.status = '';
  handleSearch();
};

const toggleRowSelection = (id: number, checked: boolean | 'indeterminate') => {
  if (checked) {
    if (!selectedKeys.value.includes(id)) {
      selectedKeys.value = [...selectedKeys.value, id];
    }
  } else {
    selectedKeys.value = selectedKeys.value.filter(key => key !== id);
  }
};

const toggleSelectAll = (checked: boolean | 'indeterminate') => {
  selectedKeys.value = checked ? renderData.value.map(item => item.id) : [];
};

// 分页变化
const onPageChange = (current: number) => {
  pagination.current = current;
  fetchData();
};

const onPageSizeChange = (pageSize: number) => {
  pagination.current = 1;
  pagination.pageSize = pageSize;
  fetchData();
};

// 创建任务
const handleCreate = () => {
  isEdit.value = false;
  currentJob.value = undefined;
  showForm.value = true;
};

// 编辑任务
const handleEdit = async (record: Job) => {
  try {
    if (!record || !record.id) {
      toast.error('任务数据无效');
      return;
    }

    // 列表接口不再返回任务参数，编辑时从详情接口获取；
    // 无 job.list.params 权限时 params 为空，禁止进入编辑以避免覆盖真实参数。
    const { data } = await getJobDetail(record.id);
    if (!data.params) {
      toast.error('无权查看该任务参数（需要 job.list.params 权限）');
      return;
    }

    isEdit.value = true;
    currentJob.value = JSON.parse(JSON.stringify(data));
    showForm.value = true;
  } catch (err) {
    console.error('编辑任务失败:', err);
    toast.error('获取任务详情失败');
  }
};

// 执行一次任务
const handleExecute = async (record: Job) => {
  if (executingIds.value.has(record.id)) return;
  const next = new Set(executingIds.value);
  next.add(record.id);
  executingIds.value = next;

  try {
    await executeJob(record.id);
    toast.success(`已触发执行「${record.name}」`, {
      description: '任务正在后台运行，可前往执行历史查看实时日志',
      action: {
        label: '查看历史',
        onClick: () => handleHistory(record),
      },
    });
  } catch (err: any) {
    const msg = err?.response?.data?.error || err?.response?.data?.message;
    toast.error(msg ? `执行任务失败：${msg}` : '执行任务失败');
  } finally {
    const remaining = new Set(executingIds.value);
    remaining.delete(record.id);
    executingIds.value = remaining;
  }
};

// 批量执行任务
const handleBatchExecute = async () => {
  if (!selectedKeys.value.length) {
    toast.warning('请选择要执行的任务');
    return;
  }
  if (batchExecuting.value) return;

  const count = selectedKeys.value.length;
  batchExecuting.value = true;
  try {
    await executeJobs(selectedKeys.value);
    toast.success(`已触发执行 ${count} 个任务`, {
      description: '任务正在后台运行，可前往执行历史查看实时日志',
      action: {
        label: '查看历史',
        onClick: () => router.push({ path: '/job/history' }),
      },
    });
  } catch (err: any) {
    const msg = err?.response?.data?.error || err?.response?.data?.message;
    toast.error(msg ? `批量执行任务失败：${msg}` : '批量执行任务失败');
  } finally {
    batchExecuting.value = false;
  }
};

// 启动任务
const handleStart = async (record: Job) => {
  try {
    await startJob(record.id);
    toast.success('启动任务成功');
    fetchData();
  } catch (err) {
    toast.error('启动任务失败');
  }
};

// 停止任务
const handleStop = async (record: Job) => {
  try {
    await stopJob(record.id);
    toast.success('停止任务成功');
    fetchData();
  } catch (err) {
    toast.error('停止任务失败');
  }
};

// 删除任务
const handleDelete = async (record: Job) => {
  try {
    await deleteJob(record.id);
    toast.success('删除任务成功');
    fetchData();
  } catch (err) {
    toast.error('删除任务失败');
  }
};

const requestDelete = (record: Job) => {
  deleteTarget.value = record;
  deleteOpen.value = true;
};

const confirmDelete = async () => {
  if (!deleteTarget.value) {
    deleteOpen.value = false;
    return;
  }
  deleteLoading.value = true;
  try {
    await handleDelete(deleteTarget.value);
  } finally {
    deleteLoading.value = false;
    deleteOpen.value = false;
  }
};

// 表单提交成功
const handleFormSuccess = () => {
  fetchData();
};

// 添加任务类型相关的工具函数
const getJobTypeText = (type: string) => {
  switch (type) {
    case 'shell':
      return 'Shell脚本';
    case 'http':
      return 'HTTP请求';
    case 'datax':
      return 'DataX任务';
    default:
      return '未知类型';
  }
};

const getJobTypeVariant = (type: string): 'info' | 'success' | 'outline' | 'neutral' => {
  switch (type) {
    case 'shell':
      return 'info';
    case 'http':
      return 'success';
    case 'datax':
      return 'outline';
    default:
      return 'neutral';
  }
};

// 添加时间格式化函数
const formatDateTime = (dateStr: string) => {
  if (!dateStr) return '-';
  const date = new Date(dateStr);
  return date.toLocaleString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
    hour12: false,
  });
};

const formatCompactDateTime = (dateStr: string) => {
  if (!dateStr) return '-';
  const date = new Date(dateStr);
  const y = date.getFullYear();
  const m = String(date.getMonth() + 1).padStart(2, '0');
  const d = String(date.getDate()).padStart(2, '0');
  const hh = String(date.getHours()).padStart(2, '0');
  const mm = String(date.getMinutes()).padStart(2, '0');
  return `${y}-${m}-${d} ${hh}:${mm}`;
};

// 跳转到执行历史
const handleHistory = (record: Job) => {
  router.push({
    path: '/job/history',
    query: {
      job_id: record.id.toString(),
      job_name: record.name,
    },
  });
};

// 使用页面刷新功能
usePageRefresh(() => {
  fetchData();
});

// 初始化加载数据
fetchData();
</script>
