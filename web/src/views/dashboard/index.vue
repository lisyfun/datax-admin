<template>
  <div class="flex flex-col gap-3 pb-4 lg:h-full lg:min-h-0 lg:flex-1 lg:overflow-hidden lg:pb-0">
    <!-- 顶部概览头 -->
    <PageHeader :title="`${greeting}，${displayName}`" :description="overviewDescription">
      <template #badge>
        <Badge v-if="stats.failedCount > 0" variant="warning">
          <span class="size-1.5 rounded-full bg-current" />
          {{ stats.failedCount }} 项失败
        </Badge>
        <Badge v-else variant="success">
          <span class="size-1.5 rounded-full bg-current" />
          运行平稳
        </Badge>
      </template>

      <template #actions>
        <div
          class="hidden items-center gap-3 rounded-xl border border-border/80 bg-card px-3 py-1.5 text-xs shadow-xs sm:flex"
        >
          <div class="flex items-center gap-1.5 text-muted-foreground">
            <span class="size-1.5 rounded-full bg-success" />
            <span>在线</span>
            <span class="font-medium text-foreground tabular-nums">{{ stats.onlineCount }}</span>
          </div>
          <Separator orientation="vertical" class="h-3.5" />
          <div class="flex items-center gap-1.5 text-muted-foreground">
            <Clock class="size-3.5" />
            <span>运行</span>
            <span class="font-mono font-medium text-foreground tabular-nums">
              {{ systemInfo.uptime || '-' }}
            </span>
          </div>
        </div>

        <Button variant="outline" :disabled="refreshing" @click="fetchDashboardData">
          <RefreshCw class="size-3.5" :class="refreshing && 'animate-spin'" />
          刷新数据
        </Button>
      </template>
    </PageHeader>

    <!-- 核心 KPI 指标条：1024px+ 单行 5 列均衡排布 -->
    <div class="grid shrink-0 grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-5">
      <Card class="gap-0 py-0 transition-all duration-150 hover:border-border hover:shadow-card-hover">
        <CardContent class="px-3.5 py-2.5 xl:p-3.5">
          <div class="flex items-center justify-between gap-2">
            <span class="text-xs font-medium text-muted-foreground">用户总数</span>
            <div
              class="flex size-7 items-center justify-center rounded-lg border border-border/70 bg-muted/70 text-foreground/80"
            >
              <Users class="size-3.5" />
            </div>
          </div>
          <div class="mt-1.5 text-xl leading-none font-semibold tracking-tight tabular-nums xl:mt-2 xl:text-2xl">
            {{ stats.userCount }}
          </div>
          <p class="mt-1 text-[11.5px] text-muted-foreground tabular-nums xl:text-xs">
            当前在线 {{ stats.onlineCount }} 人
          </p>
        </CardContent>
      </Card>

      <Card class="gap-0 py-0 transition-all duration-150 hover:border-border hover:shadow-card-hover">
        <CardContent class="px-3.5 py-2.5 xl:p-3.5">
          <div class="flex items-center justify-between gap-2">
            <span class="text-xs font-medium text-muted-foreground">角色总数</span>
            <div
              class="flex size-7 items-center justify-center rounded-lg border border-border/70 bg-muted/70 text-foreground/80"
            >
              <UserRound class="size-3.5" />
            </div>
          </div>
          <div class="mt-1.5 text-xl leading-none font-semibold tracking-tight tabular-nums xl:mt-2 xl:text-2xl">
            {{ stats.roleCount }}
          </div>
          <p class="mt-1 text-[11.5px] text-muted-foreground xl:text-xs">系统角色分组</p>
        </CardContent>
      </Card>

      <Card class="gap-0 py-0 transition-all duration-150 hover:border-border hover:shadow-card-hover">
        <CardContent class="px-3.5 py-2.5 xl:p-3.5">
          <div class="flex items-center justify-between gap-2">
            <span class="text-xs font-medium text-muted-foreground">权限总数</span>
            <div
              class="flex size-7 items-center justify-center rounded-lg border border-border/70 bg-muted/70 text-foreground/80"
            >
              <ShieldCheck class="size-3.5" />
            </div>
          </div>
          <div class="mt-1.5 text-xl leading-none font-semibold tracking-tight tabular-nums xl:mt-2 xl:text-2xl">
            {{ stats.permissionCount }}
          </div>
          <p class="mt-1 text-[11.5px] text-muted-foreground xl:text-xs">菜单与按钮节点</p>
        </CardContent>
      </Card>

      <Card class="gap-0 py-0 transition-all duration-150 hover:border-border hover:shadow-card-hover">
        <CardContent class="px-3.5 py-2.5 xl:p-3.5">
          <div class="flex items-center justify-between gap-2">
            <span class="text-xs font-medium text-muted-foreground">成功任务</span>
            <div class="flex size-7 items-center justify-center rounded-lg bg-success/10 text-success">
              <CheckCircle2 class="size-3.5" />
            </div>
          </div>
          <div class="mt-1.5 text-xl leading-none font-semibold tracking-tight tabular-nums xl:mt-2 xl:text-2xl">
            {{ stats.successCount }}
          </div>
          <p class="mt-1 text-[11.5px] text-muted-foreground tabular-nums xl:text-xs">
            成功率
            <span class="font-medium text-success">{{ successRate }}%</span>
          </p>
        </CardContent>
      </Card>

      <Card
        role="button"
        tabindex="0"
        class="group col-span-2 cursor-pointer gap-0 py-0 transition-all duration-150 hover:border-destructive/40 hover:shadow-card-hover focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring sm:col-span-1"
        @click="handleFailedTaskClick"
        @keydown.enter="handleFailedTaskClick"
        @keydown.space.prevent="handleFailedTaskClick"
      >
        <CardContent class="px-3.5 py-2.5 xl:p-3.5">
          <div class="flex items-center justify-between gap-2">
            <span class="text-xs font-medium text-muted-foreground">失败任务</span>
            <div
              class="flex size-7 items-center justify-center rounded-lg bg-destructive/10 text-destructive"
            >
              <XCircle class="size-3.5" />
            </div>
          </div>
          <div
            class="mt-1.5 text-xl leading-none font-semibold tracking-tight tabular-nums xl:mt-2 xl:text-2xl"
            :class="stats.failedCount > 0 && 'text-destructive'"
          >
            {{ stats.failedCount }}
          </div>
          <div
            class="mt-1 flex items-center gap-1 text-[11.5px] text-muted-foreground transition-colors group-hover:text-destructive xl:text-xs"
          >
            <span>查看失败记录</span>
            <ArrowUpRight
              class="size-3.5 transition-transform duration-150 group-hover:translate-x-0.5 group-hover:-translate-y-0.5"
            />
          </div>
        </CardContent>
      </Card>
    </div>

    <!-- 自适应主内容区：桌面端按剩余视口高度弹性分配两行，无整页滚动条 -->
    <div class="grid grid-cols-1 gap-3 lg:min-h-0 lg:flex-1 lg:grid-rows-[minmax(0,1.12fr)_minmax(0,0.88fr)]">
      <!-- 主分析行：8 列执行趋势 + 4 列资源负载 -->
      <div class="grid min-h-0 grid-cols-1 items-stretch gap-3 lg:grid-cols-12">
        <Card class="flex min-h-0 flex-col gap-0 py-0 lg:col-span-8">
          <CardHeader
            class="flex shrink-0 flex-row flex-wrap items-center justify-between gap-2 border-b border-border/70 px-4 py-2.5 xl:px-5 xl:py-3"
          >
            <div class="flex items-center gap-2.5">
              <div
                class="flex size-7 items-center justify-center rounded-lg border border-border/70 bg-muted/70 text-foreground/80"
              >
                <BarChart3 class="size-3.5" />
              </div>
              <div>
                <CardTitle class="text-sm font-semibold">任务执行趋势</CardTitle>
                <p class="text-[11.5px] text-muted-foreground xl:text-xs">周期内成功与失败任务执行频次</p>
              </div>
            </div>

            <div class="flex items-center gap-4 text-xs text-muted-foreground">
              <span class="flex items-center gap-1.5">
                <span class="size-2 rounded-full bg-success" />
                成功
              </span>
              <span class="flex items-center gap-1.5">
                <span class="size-2 rounded-full bg-destructive" />
                失败
              </span>
            </div>
          </CardHeader>

          <CardContent class="relative flex min-h-0 flex-1 flex-col p-3 xl:p-4">
            <div ref="chartRef" class="h-[240px] w-full flex-1 lg:h-full lg:min-h-0" />
            <div
              v-if="!refreshing && trendData.length === 0"
              class="absolute inset-0 flex items-center justify-center bg-card/85"
            >
              <EmptyState
                compact
                title="暂无趋势数据"
                description="任务开始调度运行后，将在此展示每日执行趋势。"
              />
            </div>
          </CardContent>
        </Card>

        <!-- 节点资源负载面板 -->
        <Card class="flex min-h-0 flex-col gap-0 py-0 lg:col-span-4">
          <CardHeader
            class="flex shrink-0 flex-row items-center justify-between gap-2 border-b border-border/70 px-4 py-2.5 xl:px-5 xl:py-3"
          >
            <div class="flex items-center gap-2.5">
              <div
                class="flex size-7 items-center justify-center rounded-lg border border-border/70 bg-muted/70 text-foreground/80"
              >
                <Activity class="size-3.5" />
              </div>
              <div>
                <CardTitle class="text-sm font-semibold">系统资源负载</CardTitle>
                <p class="text-[11.5px] text-muted-foreground xl:text-xs">实时计算与存储水位</p>
              </div>
            </div>
            <Badge variant="neutral" class="font-mono text-[11px] tabular-nums">
              {{ systemInfo.numCPU || 0 }}C
            </Badge>
          </CardHeader>

          <CardContent class="flex min-h-0 flex-1 flex-col justify-between overflow-hidden p-0">
            <div class="flex min-h-0 flex-1 flex-col justify-evenly divide-y divide-border/70 overflow-hidden">
              <div
                v-for="metric in resourceMetrics"
                :key="metric.label"
                class="space-y-1 px-4 py-1.5 xl:space-y-1.5 xl:px-5 xl:py-2.5"
              >
                <div class="flex items-baseline justify-between gap-2">
                  <div class="flex items-center gap-2 text-xs font-medium text-muted-foreground">
                    <component :is="metric.icon" class="size-3.5" />
                    <span>{{ metric.label }}</span>
                  </div>
                  <span class="text-sm font-semibold tracking-tight text-foreground tabular-nums">
                    {{ metric.displayValue }}
                  </span>
                </div>

                <div class="h-1.5 w-full overflow-hidden rounded-full bg-muted">
                  <div
                    class="h-full rounded-full transition-all duration-300"
                    :class="getUsageBarClass(metric.percent)"
                    :style="{ width: `${metric.percent}%` }"
                  />
                </div>

                <p class="text-[11px] text-muted-foreground tabular-nums">{{ metric.detail }}</p>
              </div>
            </div>

            <div
              class="flex shrink-0 items-center justify-between border-t border-border/70 bg-table-header/60 px-4 py-2 text-xs text-muted-foreground xl:px-5"
            >
              <span>活跃 Goroutines</span>
              <span class="font-mono font-medium text-foreground tabular-nums">
                {{ systemInfo.numGoroutine || 0 }}
              </span>
            </div>
          </CardContent>
        </Card>
      </div>

      <!-- 次级运维行：7 列最近登录 + 5 列运行环境 -->
      <div class="grid min-h-0 grid-cols-1 items-stretch gap-3 lg:grid-cols-12">
        <Card class="flex min-h-0 flex-col gap-0 py-0 lg:col-span-7">
          <CardHeader
            class="flex shrink-0 flex-row items-center justify-between gap-2 border-b border-border/70 px-4 py-2.5 xl:px-5 xl:py-3"
          >
            <div class="flex items-center gap-2.5">
              <div
                class="flex size-7 items-center justify-center rounded-lg border border-border/70 bg-muted/70 text-foreground/80"
              >
                <History class="size-3.5" />
              </div>
              <div>
                <CardTitle class="text-sm font-semibold">最近登录</CardTitle>
                <p class="text-[11.5px] text-muted-foreground xl:text-xs">近期控制台访问记录</p>
              </div>
            </div>
            <Badge variant="neutral" class="tabular-nums">
              {{ displayedLogins.length > 0 ? `最近 ${displayedLogins.length} 条` : '0 条' }}
            </Badge>
          </CardHeader>

          <CardContent
            ref="loginCardBodyRef"
            class="flex min-h-0 flex-1 flex-col overflow-hidden p-0"
          >
            <div v-if="recentLogins.length === 0" class="flex flex-1 items-center justify-center">
              <EmptyState compact title="暂无登录记录" description="尚无用户登录活动数据。" />
            </div>
            <Table v-else container-class="overflow-hidden">
              <TableHeader>
                <TableRow>
                  <TableHead class="h-9 pl-5">用户</TableHead>
                  <TableHead class="h-9">登录时间</TableHead>
                  <TableHead class="h-9 pr-5 text-right">IP 地址</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                <TableRow
                  v-for="(record, index) in displayedLogins"
                  :key="`${record.username}-${index}`"
                >
                  <TableCell class="py-2 pl-5">
                    <div class="flex items-center gap-2.5">
                      <span
                        class="flex size-6.5 shrink-0 items-center justify-center rounded-full border border-border/80 bg-muted text-[11px] font-semibold text-foreground/80 uppercase"
                      >
                        {{ record.username.charAt(0) }}
                      </span>
                      <span class="font-medium text-foreground">{{ record.username }}</span>
                    </div>
                  </TableCell>
                  <TableCell class="py-2 text-xs text-muted-foreground tabular-nums">
                    {{ formatDateTime(record.loginTime) }}
                  </TableCell>
                  <TableCell
                    class="py-2 pr-5 text-right font-mono text-xs text-muted-foreground tabular-nums"
                  >
                    <span :title="formatDisplayIP(record.ip)">{{ formatDisplayIP(record.ip) }}</span>
                  </TableCell>
                </TableRow>
              </TableBody>
            </Table>
          </CardContent>
        </Card>

        <Card class="flex min-h-0 flex-col gap-0 py-0 lg:col-span-5">
          <CardHeader
            class="flex shrink-0 flex-row items-center justify-between gap-2 border-b border-border/70 px-4 py-2.5 xl:px-5 xl:py-3"
          >
            <div class="flex items-center gap-2.5">
              <div
                class="flex size-7 items-center justify-center rounded-lg border border-border/70 bg-muted/70 text-foreground/80"
              >
                <Monitor class="size-3.5" />
              </div>
              <div>
                <CardTitle class="text-sm font-semibold">运行环境</CardTitle>
                <p class="text-[11.5px] text-muted-foreground xl:text-xs">服务版本与基础运行时参数</p>
              </div>
            </div>
            <span v-if="systemInfo.version" class="code-inline">{{ systemInfo.version }}</span>
          </CardHeader>

          <CardContent class="flex min-h-0 flex-1 flex-col overflow-hidden p-0">
            <dl class="grid h-full grid-cols-2 grid-rows-4 divide-y divide-border/70">
              <div
                v-for="(item, idx) in envSpecs"
                :key="item.label"
                class="flex min-w-0 flex-col justify-center gap-0.5 px-4 py-1 xl:px-5 xl:py-2"
                :class="idx % 2 === 1 && 'border-l border-border/70'"
              >
                <dt class="text-[11px] leading-tight text-muted-foreground xl:text-xs">{{ item.label }}</dt>
                <dd
                  class="truncate text-xs leading-tight font-medium text-foreground tabular-nums xl:text-[13px]"
                  :class="item.mono && 'font-mono text-[11.5px] xl:text-xs'"
                  :title="item.value"
                >
                  {{ item.value || '-' }}
                </dd>
              </div>
            </dl>
          </CardContent>
        </Card>
      </div>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { ref, onMounted, onUnmounted, computed, nextTick } from 'vue';
import { useRouter } from 'vue-router';
import {
  Activity,
  ArrowUpRight,
  BarChart3,
  CheckCircle2,
  Clock,
  Cpu,
  HardDrive,
  History,
  MemoryStick,
  Monitor,
  RefreshCw,
  ShieldCheck,
  UserRound,
  Users,
  XCircle,
} from '@lucide/vue';
import * as echarts from 'echarts/core';
import { LineChart } from 'echarts/charts';
import { TooltipComponent, GridComponent, DataZoomComponent } from 'echarts/components';
import { CanvasRenderer } from 'echarts/renderers';

echarts.use([LineChart, TooltipComponent, GridComponent, DataZoomComponent, CanvasRenderer]);
import { getDashboard } from '@/api/dashboard';
import { useUserStore } from '@/stores/user';
import { formatDateTime } from '@/utils/date';
import PageHeader from '@/components/common/PageHeader.vue';
import EmptyState from '@/components/common/EmptyState.vue';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Separator } from '@/components/ui/separator';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';

interface Stats {
  userCount: number;
  roleCount: number;
  permissionCount: number;
  onlineCount: number;
  successCount: number;
  failedCount: number;
}

interface RecentLogin {
  username: string;
  loginTime: string;
  ip: string;
}

interface JobExecutionTrend {
  date: string;
  successCount: number;
  failedCount: number;
}

interface SystemInfo {
  systemName: string;
  version: string;
  os: string;
  goVersion: string;
  dbVersion: string;
  uptime: string;
  cpuUsage: string;
  memoryTotal: string;
  memoryUsed: string;
  memoryUsage: string;
  diskTotal: string;
  diskUsed: string;
  diskUsage: string;
  numGoroutine: number;
  numCPU: number;
}

const stats = ref<Stats>({
  userCount: 0,
  roleCount: 0,
  permissionCount: 0,
  onlineCount: 0,
  successCount: 0,
  failedCount: 0,
});

const router = useRouter();
const userStore = useUserStore();
const refreshing = ref(false);

const displayName = computed(
  () => userStore.userInfo?.nickname || userStore.userInfo?.username || '管理员'
);

const todayLabel = computed(() =>
  new Date().toLocaleDateString('zh-CN', {
    year: 'numeric',
    month: 'long',
    day: 'numeric',
    weekday: 'long',
  })
);

const greeting = computed(() => {
  const hour = new Date().getHours();
  if (hour < 6) return '夜深了';
  if (hour < 12) return '上午好';
  if (hour < 14) return '中午好';
  if (hour < 18) return '下午好';
  return '晚上好';
});

const totalRuns = computed(() => stats.value.successCount + stats.value.failedCount);

const successRate = computed(() => {
  if (totalRuns.value === 0) return '100';
  return ((stats.value.successCount / totalRuns.value) * 100).toFixed(1).replace(/\.0$/, '');
});

const overviewDescription = computed(
  () =>
    `${todayLabel.value} · 累计执行 ${totalRuns.value} 次任务，成功 ${stats.value.successCount} 次，失败 ${stats.value.failedCount} 次`
);

const recentLogins = ref<RecentLogin[]>([]);
const visibleLoginCount = ref(4);
const displayedLogins = computed(() => recentLogins.value.slice(0, visibleLoginCount.value));
const loginCardBodyRef = ref<{ $el?: HTMLElement } | HTMLElement | null>(null);
const LOGIN_TABLE_HEADER_HEIGHT = 36;
const LOGIN_TABLE_ROW_HEIGHT = 43;
const MAX_VISIBLE_LOGINS = 6;
let loginResizeObserver: ResizeObserver | null = null;

const resolveLoginBodyEl = (): HTMLElement | null => {
  const target = loginCardBodyRef.value;
  if (!target) return null;
  if (target instanceof HTMLElement) return target;
  return target.$el instanceof HTMLElement ? target.$el : null;
};

const updateVisibleLoginCount = (height: number) => {
  if (height <= 0) return;
  const available = Math.max(0, height - LOGIN_TABLE_HEADER_HEIGHT);
  const count = Math.floor(available / LOGIN_TABLE_ROW_HEIGHT);
  visibleLoginCount.value = Math.min(MAX_VISIBLE_LOGINS, Math.max(1, count));
};

const trendData = ref<JobExecutionTrend[]>([]);
const systemInfo = ref<SystemInfo>({
  systemName: '',
  version: '',
  os: '',
  goVersion: '',
  dbVersion: '',
  uptime: '',
  cpuUsage: '',
  memoryTotal: '',
  memoryUsed: '',
  memoryUsage: '',
  diskTotal: '',
  diskUsed: '',
  diskUsage: '',
  numGoroutine: 0,
  numCPU: 0,
});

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

const parsePercent = (raw?: string): number => {
  if (!raw) return 0;
  const parsed = Number.parseFloat(raw.replace('%', '').trim());
  if (Number.isNaN(parsed)) return 0;
  return Math.min(100, Math.max(0, parsed));
};

const getUsageBarClass = (percent: number) => {
  if (percent >= 85) return 'bg-destructive';
  if (percent >= 70) return 'bg-warning';
  return 'bg-primary';
};

const resourceMetrics = computed(() => [
  {
    label: 'CPU 负载',
    icon: Cpu,
    displayValue: systemInfo.value.cpuUsage || '0%',
    percent: parsePercent(systemInfo.value.cpuUsage),
    detail: `${systemInfo.value.numCPU || 0} 核处理器`,
  },
  {
    label: '内存占用',
    icon: MemoryStick,
    displayValue: systemInfo.value.memoryUsage || '0%',
    percent: parsePercent(systemInfo.value.memoryUsage),
    detail: `${systemInfo.value.memoryUsed || '-'} / ${systemInfo.value.memoryTotal || '-'}`,
  },
  {
    label: '磁盘占用',
    icon: HardDrive,
    displayValue: systemInfo.value.diskUsage || '0%',
    percent: parsePercent(systemInfo.value.diskUsage),
    detail: `${systemInfo.value.diskUsed || '-'} / ${systemInfo.value.diskTotal || '-'}`,
  },
]);

const envSpecs = computed(() => [
  { label: '系统名称', value: systemInfo.value.systemName, mono: false },
  { label: '系统版本', value: systemInfo.value.version, mono: true },
  { label: '操作系统', value: systemInfo.value.os, mono: true },
  { label: 'Go 版本', value: systemInfo.value.goVersion, mono: true },
  { label: '数据库版本', value: systemInfo.value.dbVersion, mono: true },
  { label: '持续运行', value: systemInfo.value.uptime, mono: true },
  { label: 'CPU 核心数', value: String(systemInfo.value.numCPU || 0), mono: true },
  { label: 'Goroutines', value: String(systemInfo.value.numGoroutine || 0), mono: true },
]);

const chartRef = ref<HTMLElement>();
let chart: echarts.ECharts | null = null;
let resizeObserver: ResizeObserver | null = null;

const isDarkTheme = () => document.documentElement.classList.contains('dark');

const buildChartOption = () => {
  const dark = isDarkTheme();
  const successColor = dark ? '#34d399' : '#059669';
  const failedColor = dark ? '#f87171' : '#dc2626';
  const axisTextColor = dark ? '#94a3b8' : '#64748b';
  const splitLineColor = dark ? 'rgba(148, 163, 184, 0.12)' : 'rgba(148, 163, 184, 0.22)';
  const axisLineColor = dark ? 'rgba(148, 163, 184, 0.16)' : 'rgba(148, 163, 184, 0.28)';
  const tooltipBg = dark ? '#181e2c' : '#ffffff';
  const tooltipBorder = dark ? 'rgba(255, 255, 255, 0.12)' : '#e2e8f0';
  const tooltipText = dark ? '#f1f5f9' : '#0f172a';

  const maxValue = trendData.value.reduce(
    (max, item) => Math.max(max, item.successCount, item.failedCount),
    0
  );
  const yAxisMax = Math.max(10, Math.ceil(maxValue * 1.2));

  return {
    color: [successColor, failedColor],
    backgroundColor: 'transparent',
    tooltip: {
      trigger: 'axis',
      backgroundColor: tooltipBg,
      borderColor: tooltipBorder,
      borderWidth: 1,
      padding: [10, 12],
      textStyle: {
        color: tooltipText,
        fontSize: 12,
      },
      axisPointer: {
        type: 'line',
        lineStyle: {
          color: dark ? 'rgba(148, 163, 184, 0.3)' : 'rgba(100, 116, 139, 0.3)',
          type: 'dashed',
        },
      },
    },
    grid: {
      left: 10,
      right: 14,
      bottom: 6,
      top: 14,
      containLabel: true,
    },
    dataZoom: [
      {
        type: 'inside',
        start: 0,
        end: 100,
        zoomOnMouseWheel: 'shift',
        moveOnMouseMove: true,
        preventDefaultMouseMove: false,
      },
    ],
    xAxis: {
      type: 'category',
      boundaryGap: false,
      data: trendData.value.map((item) => item.date),
      axisLine: {
        lineStyle: { color: axisLineColor },
      },
      axisTick: { show: false },
      axisLabel: {
        color: axisTextColor,
        fontSize: 11,
        margin: 10,
      },
    },
    yAxis: {
      type: 'value',
      min: 0,
      max: yAxisMax,
      minInterval: 1,
      splitNumber: 5,
      axisLine: { show: false },
      axisTick: { show: false },
      splitLine: {
        lineStyle: {
          color: splitLineColor,
          type: 'dashed',
        },
      },
      axisLabel: {
        color: axisTextColor,
        fontSize: 11,
        margin: 10,
      },
    },
    series: [
      {
        name: '成功次数',
        type: 'line',
        data: trendData.value.map((item) => item.successCount),
        smooth: 0.32,
        showSymbol: trendData.value.length <= 1,
        symbol: 'circle',
        symbolSize: 6,
        lineStyle: {
          width: 2,
          color: successColor,
        },
        itemStyle: {
          color: successColor,
          borderColor: dark ? '#181e2c' : '#ffffff',
          borderWidth: 1.5,
        },
        areaStyle: {
          color: {
            type: 'linear' as const,
            x: 0,
            y: 0,
            x2: 0,
            y2: 1,
            colorStops: [
              { offset: 0, color: dark ? 'rgba(52, 211, 153, 0.22)' : 'rgba(5, 150, 105, 0.16)' },
              { offset: 1, color: dark ? 'rgba(52, 211, 153, 0)' : 'rgba(5, 150, 105, 0)' },
            ],
          },
        },
      },
      {
        name: '失败次数',
        type: 'line',
        data: trendData.value.map((item) => item.failedCount),
        smooth: 0.32,
        showSymbol: trendData.value.length <= 1,
        symbol: 'circle',
        symbolSize: 6,
        lineStyle: {
          width: 2,
          color: failedColor,
        },
        itemStyle: {
          color: failedColor,
          borderColor: dark ? '#181e2c' : '#ffffff',
          borderWidth: 1.5,
        },
        areaStyle: {
          color: {
            type: 'linear' as const,
            x: 0,
            y: 0,
            x2: 0,
            y2: 1,
            colorStops: [
              { offset: 0, color: dark ? 'rgba(248, 113, 113, 0.2)' : 'rgba(220, 38, 38, 0.14)' },
              { offset: 1, color: dark ? 'rgba(248, 113, 113, 0)' : 'rgba(220, 38, 38, 0)' },
            ],
          },
        },
      },
    ],
  };
};

const ensureChart = () => {
  if (!chartRef.value) return;
  if (!chart) {
    chart = echarts.init(chartRef.value, undefined, {
      renderer: 'canvas',
      useDirtyRect: true,
      devicePixelRatio: window.devicePixelRatio,
    });
  }
  chart.setOption(buildChartOption(), true);
  chart.resize();
};

const handleResize = () => {
  chart?.resize();
};

// 获取仪表盘数据
const fetchDashboardData = async () => {
  refreshing.value = true;
  try {
    const res = await getDashboard();
    stats.value = res.data.stats;
    recentLogins.value = res.data.recentLogins || [];
    trendData.value = res.data.trendData || [];
    systemInfo.value = res.data.systemInfo;
    await nextTick();
    ensureChart();
  } catch {
    // 获取仪表盘数据失败，静默处理
  } finally {
    refreshing.value = false;
  }
};

// 监听刷新事件
const handlePageRefresh = () => {
  fetchDashboardData();
};

// 处理失败任务点击事件
const handleFailedTaskClick = () => {
  router.push({
    path: '/job/history',
    query: {
      status: '0',
    },
  });
};

// 监听主题变化，无缝重绘图表配色
const themeObserver = new MutationObserver(() => {
  if (chart) {
    chart.setOption(buildChartOption(), true);
  }
});

onMounted(() => {
  nextTick(() => {
    ensureChart();
    if (chartRef.value && typeof ResizeObserver !== 'undefined') {
      resizeObserver = new ResizeObserver(() => {
        chart?.resize();
      });
      resizeObserver.observe(chartRef.value);
    }
    const loginBodyEl = resolveLoginBodyEl();
    if (loginBodyEl) {
      updateVisibleLoginCount(loginBodyEl.clientHeight);
      if (typeof ResizeObserver !== 'undefined') {
        loginResizeObserver = new ResizeObserver((entries) => {
          const entry = entries[0];
          if (entry) {
            updateVisibleLoginCount(entry.contentRect.height);
          }
        });
        loginResizeObserver.observe(loginBodyEl);
      }
    }
    fetchDashboardData();
  });

  themeObserver.observe(document.documentElement, {
    attributes: true,
    attributeFilter: ['class'],
  });

  window.addEventListener('resize', handleResize, { passive: true });
  window.addEventListener('page-refresh', handlePageRefresh);
});

onUnmounted(() => {
  resizeObserver?.disconnect();
  resizeObserver = null;
  loginResizeObserver?.disconnect();
  loginResizeObserver = null;
  window.removeEventListener('resize', handleResize);
  window.removeEventListener('page-refresh', handlePageRefresh);
  themeObserver.disconnect();
  if (chart) {
    chart.dispose();
    chart = null;
  }
});
</script>
