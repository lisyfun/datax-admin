<template>
  <div class="flex min-h-0 flex-1 flex-col gap-4">
    <PageHeader title="操作管理" description="查看、筛选与清理系统操作审计日志">
      <template #badge>
        <Badge variant="neutral" class="tabular-nums">{{ pagination.total }} 条记录</Badge>
      </template>
      <template #actions>
        <Button
          v-permission="'system.logs.delete'"
          variant="outline"
          :disabled="selectedRowKeys.length === 0"
          @click="handleBatchDelete"
        >
          <Trash2 class="size-4" />
          批量删除
          <span
            v-if="selectedRowKeys.length > 0"
            class="ml-0.5 rounded-none border border-border-strong/70 bg-surface-subtle px-1.5 py-0.5 font-mono text-[11px] leading-none font-semibold tabular-nums"
          >
            {{ selectedRowKeys.length }}
          </span>
        </Button>
        <Button v-permission="'system.logs.delete'" variant="destructive-soft" @click="handleClearLogs">
          <Eraser class="size-4" />
          清空记录
        </Button>
      </template>
    </PageHeader>

    <Card class="flex min-h-0 flex-1 flex-col gap-0 py-0">
      <CardHeader class="shrink-0 border-b border-border-strong/75 bg-table-header py-3">
        <div class="flex flex-wrap items-center gap-2">
          <div class="relative w-full sm:w-40">
            <Search
              class="pointer-events-none absolute left-2.5 top-1/2 size-4 -translate-y-1/2 text-muted-foreground"
            />
            <Input
              id="log-username"
              v-model="searchForm.username"
              class="pl-8"
              placeholder="用户名…"
              @keyup.enter="handleSearch"
            />
          </div>

          <Select v-model="moduleModel">
            <SelectTrigger class="w-[120px]">
              <SelectValue placeholder="全部模块" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="all">全部模块</SelectItem>
              <SelectItem value="user">用户管理</SelectItem>
              <SelectItem value="role">角色管理</SelectItem>
              <SelectItem value="permission">权限管理</SelectItem>
              <SelectItem value="menu">菜单管理</SelectItem>
              <SelectItem value="job">任务管理</SelectItem>
              <SelectItem value="terminal">终端管理</SelectItem>
              <SelectItem value="kafka">Kafka管理</SelectItem>
              <SelectItem value="system">系统管理</SelectItem>
            </SelectContent>
          </Select>

          <Select v-model="actionModel">
            <SelectTrigger class="w-[108px]">
              <SelectValue placeholder="全部动作" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="all">全部动作</SelectItem>
              <SelectItem value="create">创建</SelectItem>
              <SelectItem value="update">更新</SelectItem>
              <SelectItem value="delete">删除</SelectItem>
              <SelectItem value="view">查看</SelectItem>
              <SelectItem value="login">登录</SelectItem>
              <SelectItem value="logout">登出</SelectItem>
              <SelectItem value="export">导出</SelectItem>
              <SelectItem value="import">导入</SelectItem>
            </SelectContent>
          </Select>

          <Select v-model="statusModel">
            <SelectTrigger class="w-[104px]">
              <SelectValue placeholder="全部状态" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="all">全部状态</SelectItem>
              <SelectItem value="1">成功</SelectItem>
              <SelectItem value="0">失败</SelectItem>
            </SelectContent>
          </Select>

          <div class="flex items-center gap-1.5">
            <Input
              v-model="startDate"
              type="date"
              aria-label="开始日期"
              class="w-[132px] tabular-nums"
            />
            <span class="font-mono text-xs text-muted-foreground">至</span>
            <Input
              v-model="endDate"
              type="date"
              aria-label="结束日期"
              class="w-[132px] tabular-nums"
            />
          </div>

          <div class="flex items-center gap-2 lg:ml-auto">
            <Button @click="handleSearch">
              <Search class="size-3.5" />
              搜索
            </Button>
            <Button variant="outline" @click="handleReset">
              <RotateCcw class="size-3.5" />
              重置
            </Button>
          </div>
        </div>
      </CardHeader>

      <CardContent class="flex min-h-0 flex-1 flex-col overflow-hidden p-0">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead class="w-9 pl-4 pr-0">
                <Checkbox
                  :model-value="allSelected"
                  @update:model-value="(checked) => toggleAll(Boolean(checked))"
                />
              </TableHead>
              <TableHead class="hidden w-14 2xl:table-cell">ID</TableHead>
              <TableHead class="w-[116px]">用户名</TableHead>
              <TableHead class="w-[92px]">模块</TableHead>
              <TableHead class="w-[68px]">动作</TableHead>
              <TableHead>操作描述</TableHead>
              <TableHead class="hidden w-[116px] 2xl:table-cell">IP 地址</TableHead>
              <TableHead class="w-[64px] text-center">状态</TableHead>
              <TableHead class="w-[144px]">操作时间</TableHead>
              <TableHead class="w-[96px] pr-4 text-right">操作</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-if="loading">
              <TableCell :colspan="10" class="h-32 text-center">
                <div class="flex items-center justify-center gap-2 text-xs text-muted-foreground">
                  <Loader2 class="size-4 animate-spin text-primary" />
                  正在加载操作日志…
                </div>
              </TableCell>
            </TableRow>
            <template v-else>
              <TableRow v-for="record in logList" :key="record.id">
                <TableCell class="pl-4 pr-0">
                  <Checkbox
                    :model-value="selectedRowKeys.includes(record.id)"
                    @update:model-value="(checked) => toggleRow(record.id, Boolean(checked))"
                  />
                </TableCell>
                <TableCell class="hidden font-mono text-xs text-muted-foreground tabular-nums 2xl:table-cell">
                  {{ record.id }}
                </TableCell>
                <TableCell class="max-w-[116px]">
                  <div class="truncate font-medium text-foreground" :title="record.username">
                    {{ record.username }}
                  </div>
                  <div
                    v-if="record.ip"
                    class="truncate font-mono text-[11px] text-muted-foreground tabular-nums 2xl:hidden"
                    :title="formatDisplayIP(record.ip)"
                  >
                    {{ formatDisplayIP(record.ip) }}
                  </div>
                </TableCell>
                <TableCell>
                  <Badge variant="neutral">{{ getModuleText(record.module) }}</Badge>
                </TableCell>
                <TableCell>
                  <Badge :variant="getActionBadgeVariant(record.action)">
                    {{ getActionText(record.action) }}
                  </Badge>
                </TableCell>
                <TableCell>
                  <span
                    class="block max-w-[150px] truncate text-foreground/90 xl:max-w-[200px] 2xl:max-w-[240px]"
                    :title="record.description"
                  >
                    {{ record.description || '-' }}
                  </span>
                </TableCell>
                <TableCell class="hidden font-mono text-xs text-muted-foreground tabular-nums 2xl:table-cell">
                  {{ formatDisplayIP(record.ip) }}
                </TableCell>
                <TableCell class="text-center">
                  <Badge :variant="record.status === 1 ? 'success' : 'danger'">
                    {{ record.status === 1 ? '成功' : '失败' }}
                  </Badge>
                </TableCell>
                <TableCell class="font-mono text-xs text-muted-foreground tabular-nums">
                  {{ formatTime(record.created_at) }}
                </TableCell>
                <TableCell class="pr-4">
                  <div class="flex items-center justify-end gap-0.5">
                    <Button variant="ghost" size="xs" @click="handleViewDetail(record)">
                      <FileText class="size-3" />
                      详情
                    </Button>
                    <Button
                      v-permission="'system.logs.delete'"
                      variant="ghost"
                      size="xs"
                      class="text-destructive hover:bg-destructive/10 hover:text-destructive"
                      @click="handleDelete(record)"
                    >
                      删除
                    </Button>
                  </div>
                </TableCell>
              </TableRow>

              <TableRow v-if="!logList.length">
                <TableCell :colspan="10" class="p-0">
                  <EmptyState
                    compact
                    title="暂无操作日志"
                    description="当前筛选条件下没有匹配的操作审计记录。"
                  />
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
          @update:page="handlePageChange"
          @update:page-size="handlePageSizeChange"
        />
      </CardContent>
    </Card>

    <!-- 详情对话框（固定头尾 + 内部滚动） -->
    <Dialog :open="detailVisible" @update:open="detailVisible = $event">
      <DialogContent class="flex max-h-[85dvh] flex-col gap-0 overflow-hidden p-0 sm:max-w-2xl">
        <DialogHeader class="shrink-0 border-b border-border-strong/75 bg-table-header px-5 py-4">
          <div class="flex flex-wrap items-center gap-2 pr-8">
            <DialogTitle>操作日志详情</DialogTitle>
            <Badge v-if="detailRecord" :variant="detailRecord.status === 1 ? 'success' : 'danger'">
              {{ detailRecord.status === 1 ? '成功' : '失败' }}
            </Badge>
            <Badge v-if="detailRecord" variant="neutral">
              {{ getModuleText(detailRecord.module) }}
            </Badge>
            <Badge v-if="detailRecord" :variant="getActionBadgeVariant(detailRecord.action)">
              {{ getActionText(detailRecord.action) }}
            </Badge>
          </div>
          <DialogDescription v-if="detailRecord" class="font-mono text-xs tabular-nums">
            #{{ detailRecord.id }} · {{ formatTime(detailRecord.created_at) }}
          </DialogDescription>
        </DialogHeader>

        <div v-if="detailRecord" class="min-h-0 flex-1 space-y-4 overflow-y-auto px-5 py-4 text-[13px]">
          <!-- 基础元数据 -->
          <dl class="grid grid-cols-1 gap-x-6 gap-y-3 rounded-none border border-border-strong/80 bg-surface-subtle p-4 sm:grid-cols-3">
            <div class="space-y-1">
              <dt class="brutalist-kicker">操作用户</dt>
              <dd class="font-medium text-foreground">{{ detailRecord.username || '-' }}</dd>
            </div>
            <div class="space-y-1">
              <dt class="brutalist-kicker">来源 IP</dt>
              <dd class="font-mono text-xs text-foreground tabular-nums">
                {{ formatDisplayIP(detailRecord.ip) }}
              </dd>
            </div>
            <div class="space-y-1">
              <dt class="brutalist-kicker">操作时间</dt>
              <dd class="font-mono text-xs text-foreground tabular-nums">
                {{ formatTime(detailRecord.created_at) }}
              </dd>
            </div>
            <div class="space-y-1 border-t border-border-strong/60 pt-3 sm:col-span-3">
              <dt class="brutalist-kicker">操作描述</dt>
              <dd class="text-foreground">{{ detailRecord.description || '-' }}</dd>
            </div>
          </dl>

          <!-- 错误信息（若存在） -->
          <div
            v-if="detailRecord.error_msg"
            class="space-y-1.5 rounded-none border border-destructive bg-destructive/12 p-3.5 text-destructive"
          >
            <div class="flex items-center gap-1.5 font-mono text-xs font-semibold uppercase">
              <TriangleAlert class="size-3.5 shrink-0" />
              <span>错误信息</span>
            </div>
            <p class="break-all font-mono text-xs leading-relaxed">{{ detailRecord.error_msg }}</p>
          </div>

          <!-- 请求数据 -->
          <div class="space-y-1.5">
            <div class="brutalist-kicker">请求数据</div>
            <pre
              class="code-block max-h-56 overflow-auto p-3 whitespace-pre-wrap break-all"
            >{{ formattedRequestData }}</pre>
          </div>

          <!-- User-Agent -->
          <div class="space-y-1.5">
            <div class="brutalist-kicker">User-Agent</div>
            <div class="code-block break-all px-3 py-2 text-muted-foreground">
              {{ detailRecord.user_agent || '-' }}
            </div>
          </div>
        </div>

        <DialogFooter class="m-0 px-5 py-3.5">
          <Button variant="outline" @click="detailVisible = false">关闭</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <!-- 清空记录对话框 -->
    <Dialog :open="clearVisible" @update:open="clearVisible = $event">
      <DialogContent class="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>清空操作记录</DialogTitle>
          <DialogDescription>指定保留天数，系统将永久清理早于该范围的审计日志</DialogDescription>
        </DialogHeader>

        <div class="space-y-4">
          <div class="space-y-1.5">
            <Label for="clear-before-days">清理多少天前的记录</Label>
            <div class="flex items-center gap-2">
              <Input
                id="clear-before-days"
                :model-value="clearForm.beforeDays"
                type="number"
                min="1"
                max="365"
                class="w-36 tabular-nums"
                placeholder="请输入天数"
                @update:model-value="
                  (value) => (clearForm.beforeDays = Math.min(365, Math.max(1, Number(value) || 0)))
                "
              />
              <span class="text-sm text-muted-foreground">天前的历史日志</span>
            </div>
          </div>

          <div
            class="flex items-start gap-2.5 rounded-none border border-destructive bg-destructive/12 p-3 text-xs leading-relaxed text-destructive"
          >
            <TriangleAlert class="mt-0.5 size-4 shrink-0" />
            <span>
              此操作将永久删除 <strong class="tabular-nums">{{ clearForm.beforeDays }}</strong> 天前的所有操作记录，删除后无法恢复。
            </span>
          </div>
        </div>

        <DialogFooter>
          <Button variant="outline" :disabled="clearLoading" @click="clearVisible = false">
            取消
          </Button>
          <Button variant="destructive" :disabled="clearLoading" @click="confirmClearLogs">
            <Loader2 v-if="clearLoading" class="size-4 animate-spin" />
            确认清空
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <ConfirmDialog
      v-model:open="showDeleteConfirm"
      title="确认删除"
      description="确定要删除这条操作记录吗？删除后无法恢复。"
      confirm-text="删除"
      destructive
      :loading="deleteLoading"
      @confirm="confirmDelete"
    />

    <ConfirmDialog
      v-model:open="showBatchConfirm"
      title="确认批量删除"
      :description="`确定要删除选中的 ${selectedRowKeys.length} 条操作记录吗？删除后无法恢复。`"
      confirm-text="删除"
      destructive
      :loading="batchLoading"
      @confirm="confirmBatchDelete"
    />
  </div>
</template>

<script lang="ts" setup>
import { ref, reactive, computed, onMounted } from 'vue';
import { toast } from 'vue-sonner';
import {
  Trash2,
  Search,
  RotateCcw,
  TriangleAlert,
  Loader2,
  FileText,
  Eraser,
} from '@lucide/vue';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Checkbox } from '@/components/ui/checkbox';
import { Badge, type BadgeVariants } from '@/components/ui/badge';
import { Card, CardContent, CardHeader } from '@/components/ui/card';
import { Separator } from '@/components/ui/separator';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import PageHeader from '@/components/common/PageHeader.vue';
import DataPagination from '@/components/common/DataPagination.vue';
import ConfirmDialog from '@/components/common/ConfirmDialog.vue';
import EmptyState from '@/components/common/EmptyState.vue';
import {
  getOperationLogs,
  deleteOperationLog,
  batchDeleteOperationLogs,
  clearOperationLogs,
  type OperationLog,
} from '@/api/operation_log';

// 响应式数据
const loading = ref(false);
const logList = ref<OperationLog[]>([]);
const selectedRowKeys = ref<number[]>([]);
const detailVisible = ref(false);
const clearVisible = ref(false);
const detailRecord = ref<OperationLog | null>(null);

// 删除确认
const showDeleteConfirm = ref(false);
const deleteTarget = ref<OperationLog | null>(null);
const deleteLoading = ref(false);

// 批量删除确认
const showBatchConfirm = ref(false);
const batchLoading = ref(false);

// 清空记录
const clearLoading = ref(false);

// 搜索表单
const searchForm = reactive<{
  username: string;
  module: string;
  action: string;
  status: number | undefined;
  timeRange: string[];
}>({
  username: '',
  module: '',
  action: '',
  status: undefined,
  timeRange: [],
});

// 清空表单
const clearForm = reactive({
  beforeDays: 30,
});

// 分页配置
const pagination = reactive({
  current: 1,
  pageSize: 20,
  total: 0,
  showSizeChanger: true,
  showTotal: true,
});

// 下拉筛选模型（Select 需要非空字符串值）
const moduleModel = computed({
  get: () => searchForm.module || 'all',
  set: (value: string) => {
    searchForm.module = value === 'all' ? '' : value;
  },
});

const actionModel = computed({
  get: () => searchForm.action || 'all',
  set: (value: string) => {
    searchForm.action = value === 'all' ? '' : value;
  },
});

const statusModel = computed({
  get: () => (searchForm.status === undefined ? 'all' : `${searchForm.status}`),
  set: (value: string) => {
    searchForm.status = value === 'all' ? undefined : Number(value);
  },
});

// 时间范围输入
const startDate = computed({
  get: () => searchForm.timeRange[0] || '',
  set: (value: string) => {
    searchForm.timeRange = [value, searchForm.timeRange[1] || ''];
  },
});

const endDate = computed({
  get: () => searchForm.timeRange[1] || '',
  set: (value: string) => {
    searchForm.timeRange = [searchForm.timeRange[0] || '', value];
  },
});

// 行选择
const allSelected = computed(
  () =>
    logList.value.length > 0 &&
    logList.value.every((log) => selectedRowKeys.value.includes(log.id))
);

const toggleAll = (checked: boolean) => {
  selectedRowKeys.value = checked ? logList.value.map((log) => log.id) : [];
};

const toggleRow = (id: number, checked: boolean) => {
  const selected = new Set(selectedRowKeys.value);
  if (checked) selected.add(id);
  else selected.delete(id);
  selectedRowKeys.value = [...selected];
};

// 获取模块文本
const getModuleText = (module: string) => {
  const texts: Record<string, string> = {
    user: '用户管理',
    role: '角色管理',
    permission: '权限管理',
    menu: '菜单管理',
    job: '任务管理',
    terminal: '终端管理',
    kafka: 'Kafka管理',
    system: '系统管理',
  };
  return texts[module] || module;
};

// 获取动作语义徽标样式
const getActionBadgeVariant = (action: string): BadgeVariants['variant'] => {
  const variants: Record<string, BadgeVariants['variant']> = {
    create: 'success',
    update: 'info',
    delete: 'danger',
    view: 'neutral',
    login: 'info',
    logout: 'warning',
    export: 'secondary',
    import: 'secondary',
  };
  return variants[action] || 'neutral';
};

// 获取动作文本
const getActionText = (action: string) => {
  const texts: Record<string, string> = {
    create: '创建',
    update: '更新',
    delete: '删除',
    view: '查看',
    login: '登录',
    logout: '登出',
    export: '导出',
    import: '导入',
  };
  return texts[action] || action;
};

// 格式化请求数据（若是 JSON 字符串则自动美化）
const formattedRequestData = computed(() => {
  const raw = detailRecord.value?.request_data;
  if (!raw) return '无请求载荷';
  try {
    return JSON.stringify(JSON.parse(raw), null, 2);
  } catch {
    return raw;
  }
});

// IP 展示规范化：将 IPv6 回环与 IPv4 映射地址统一展示为 IPv4
const formatDisplayIP = (ip?: string): string => {
  if (!ip) return '-';
  let normalized = ip.trim();
  if (!normalized) return '-';

  const bracketMatch = normalized.match(/^\[([^\]]+)\](?::\d+)?$/);
  if (bracketMatch) {
    normalized = bracketMatch[1];
  } else {
    const ipv4PortMatch = normalized.match(/^(\d{1,3}(?:\.\d{1,3}){3}):\d+$/);
    if (ipv4PortMatch) {
      normalized = ipv4PortMatch[1];
    }
  }

  if (/^(?:::1|(?:0{1,4}:){7}0{0,3}1)$/i.test(normalized)) {
    return '127.0.0.1';
  }

  const mappedMatch = normalized.match(/^(?:::ffff:|(?:0{1,4}:){5}ffff:)(\d{1,3}(?:\.\d{1,3}){3})$/i);
  if (mappedMatch) {
    return mappedMatch[1];
  }

  return normalized;
};

// 格式化时间
const formatTime = (time: string) => {
  return new Date(time).toLocaleString('zh-CN');
};

// 获取操作记录列表
const fetchLogs = async () => {
  loading.value = true;
  try {
    const params = {
      page: pagination.current,
      page_size: pagination.pageSize,
      username: searchForm.username,
      module: searchForm.module,
      action: searchForm.action,
      status: searchForm.status,
      start_time: searchForm.timeRange[0] ? new Date(searchForm.timeRange[0]).toISOString() : '',
      end_time: searchForm.timeRange[1] ? new Date(searchForm.timeRange[1]).toISOString() : '',
    };

    const { data } = await getOperationLogs(params);
    logList.value = data.list || [];
    pagination.total = data.total || 0;
  } catch (error: any) {
    toast.error(error.message || '获取操作记录失败');
  } finally {
    loading.value = false;
  }
};

// 搜索
const handleSearch = () => {
  pagination.current = 1;
  fetchLogs();
};

// 重置
const handleReset = () => {
  Object.assign(searchForm, {
    username: '',
    module: '',
    action: '',
    status: undefined,
    timeRange: [],
  });
  pagination.current = 1;
  fetchLogs();
};

// 分页变化
const handlePageChange = (page: number) => {
  pagination.current = page;
  fetchLogs();
};

const handlePageSizeChange = (pageSize: number) => {
  pagination.pageSize = pageSize;
  pagination.current = 1;
  fetchLogs();
};

// 查看详情
const handleViewDetail = (record: OperationLog) => {
  detailRecord.value = record;
  detailVisible.value = true;
};

// 删除单个记录
const handleDelete = (record: OperationLog) => {
  deleteTarget.value = record;
  showDeleteConfirm.value = true;
};

const confirmDelete = async () => {
  if (!deleteTarget.value) return;
  try {
    deleteLoading.value = true;
    await deleteOperationLog(deleteTarget.value.id);
    toast.success('删除成功');
    showDeleteConfirm.value = false;
    deleteTarget.value = null;
    fetchLogs();
  } catch (error: any) {
    toast.error(error.message || '删除失败');
  } finally {
    deleteLoading.value = false;
  }
};

// 批量删除
const handleBatchDelete = () => {
  showBatchConfirm.value = true;
};

const confirmBatchDelete = async () => {
  try {
    batchLoading.value = true;
    await batchDeleteOperationLogs({ ids: selectedRowKeys.value });
    toast.success('批量删除成功');
    selectedRowKeys.value = [];
    showBatchConfirm.value = false;
    fetchLogs();
  } catch (error: any) {
    toast.error(error.message || '批量删除失败');
  } finally {
    batchLoading.value = false;
  }
};

// 清空操作记录
const handleClearLogs = () => {
  clearVisible.value = true;
};

const confirmClearLogs = async () => {
  try {
    clearLoading.value = true;
    await clearOperationLogs({ before_days: clearForm.beforeDays });
    toast.success('清空操作记录成功');
    clearVisible.value = false;
    fetchLogs();
  } catch (error: any) {
    toast.error(error.message || '清空操作记录失败');
  } finally {
    clearLoading.value = false;
  }
};

// 页面加载时获取数据
onMounted(() => {
  fetchLogs();
});
</script>
