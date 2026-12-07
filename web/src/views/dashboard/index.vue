<template>
  <div class="flex flex-col gap-3 pb-4 lg:h-full lg:min-h-0 lg:flex-1 lg:overflow-hidden lg:pb-0">
    <!-- 顶部概览头 -->
    <PageHeader :title="`${greeting}，${displayName}`" :description="overviewDescription">
      <template #badge>
        <Badge v-if="stats.failedCount > 0" variant="warning">
          <span class="size-1.5 rounded-none bg-current" />
          {{ stats.failedCount }} 项失败
        </Badge>
        <Badge v-else variant="success">
          <span class="size-1.5 rounded-none bg-current" />
          STATUS: OK
        </Badge>
      </template>

      <template #actions>
        <div
          class="hidden items-center gap-3 rounded-none border border-border-strong bg-card px-3 py-1.5 font-mono text-[11px] uppercase shadow-xs sm:flex"
        >
          <div class="flex items-center gap-1.5 text-muted-foreground">
            <span class="size-2 rounded-none bg-success" />
            <span>ONLINE</span>
            <span class="font-bold text-foreground tabular-nums">{{ stats.onlineCount }}</span>
          </div>
          <Separator orientation="vertical" class="h-3.5 bg-border-strong/50" />
          <div class="flex items-center gap-1.5 text-muted-foreground">
            <Clock class="size-3.5" />
            <span>UPTIME</span>
            <span class="font-bold text-foreground tabular-nums">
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

    <!-- 核心 KPI 指标条：1024px+ 单行 5 列刚性工业网格 -->
    <div class="grid shrink-0 grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-5">
      <Card class="gap-0 py-0 transition-[transform,box-shadow,border-color] duration-100 hover:-translate-x-px hover:-translate-y-px hover:border-border-strong hover:shadow-card-hover">
        <CardContent class="px-3.5 py-2.5 xl:p-3.5">
          <div class="flex items-center justify-between gap-2">
            <span class="brutalist-kicker">01 / 用户总数</span>
            <div
              class="flex size-6.5 items-center justify-center rounded-none border border-border-strong/70 bg-surface-subtle text-foreground"
            >
              <Users class="size-3.5" />
            </div>
          </div>
          <div class="mt-2 font-mono text-2xl leading-none font-bold tracking-tight tabular-nums xl:mt-2.5 xl:text-[26px]">
            {{ stats.userCount }}
          </div>
          <p class="mt-1.5 font-mono text-[11px] text-muted-foreground tabular-nums">
            ONLINE // {{ stats.onlineCount }} 人
          </p>
        </CardContent>
      </Card>

      <Card class="gap-0 py-0 transition-[transform,box-shadow,border-color] duration-100 hover:-translate-x-px hover:-translate-y-px hover:border-border-strong hover:shadow-card-hover">
        <CardContent class="px-3.5 py-2.5 xl:p-3.5">
          <div class="flex items-center justify-between gap-2">
            <span class="brutalist-kicker">02 / 角色总数</span>
            <div
              class="flex size-6.5 items-center justify-center rounded-none border border-border-strong/70 bg-surface-subtle text-foreground"
            >
              <UserRound class="size-3.5" />
            </div>
          </div>
          <div class="mt-2 font-mono text-2xl leading-none font-bold tracking-tight tabular-nums xl:mt-2.5 xl:text-[26px]">
            {{ stats.roleCount }}
          </div>
          <p class="mt-1.5 font-mono text-[11px] text-muted-foreground">RBAC 角色分组</p>
        </CardContent>
      </Card>

      <Card class="gap-0 py-0 transition-[transform,box-shadow,border-color] duration-100 hover:-translate-x-px hover:-translate-y-px hover:border-border-strong hover:shadow-card-hover">
        <CardContent class="px-3.5 py-2.5 xl:p-3.5">
          <div class="flex items-center justify-between gap-2">
            <span class="brutalist-kicker">03 / 权限总数</span>
            <div
              class="flex size-6.5 items-center justify-center rounded-none border border-border-strong/70 bg-surface-subtle text-foreground"
            >
              <ShieldCheck class="size-3.5" />
            </div>
          </div>
          <div class="mt-2 font-mono text-2xl leading-none font-bold tracking-tight tabular-nums xl:mt-2.5 xl:text-[26px]">
            {{ stats.permissionCount }}
          </div>
          <p class="mt-1.5 font-mono text-[11px] text-muted-foreground">菜单与按钮节点</p>
        </CardContent>
      </Card>

      <Card class="gap-0 py-0 transition-[transform,box-shadow,border-color] duration-100 hover:-translate-x-px hover:-translate-y-px hover:border-border-strong hover:shadow-card-hover">
        <CardContent class="px-3.5 py-2.5 xl:p-3.5">
          <div class="flex items-center justify-between gap-2">
            <span class="brutalist-kicker">04 / 成功任务</span>
            <div class="flex size-6.5 items-center justify-center rounded-none border border-success bg-success/12 text-success">
              <CheckCircle2 class="size-3.5" />
            </div>
          </div>
          <div class="mt-2 font-mono text-2xl leading-none font-bold tracking-tight tabular-nums xl:mt-2.5 xl:text-[26px]">
            {{ stats.successCount }}
          </div>
          <p class="mt-1.5 font-mono text-[11px] text-muted-foreground tabular-nums">
            RATE //
            <span class="font-bold text-success">{{ successRate }}%</span>
          </p>
        </CardContent>
      </Card>

      <Card
        role="button"
        tabindex="0"
        class="group col-span-2 cursor-pointer gap-0 py-0 transition-[transform,box-shadow,border-color] duration-100 hover:-translate-x-px hover:-translate-y-px hover:border-industrial-signal hover:shadow-[3px_3px_0_0_var(--industrial-signal)] focus-visible:outline-2 focus-visible:outline-industrial-signal sm:col-span-1"
        :class="stats.failedCount > 0 && 'border-industrial-signal'"
        @click="handleFailedTaskClick"
        @keydown.enter="handleFailedTaskClick"
        @keydown.space.prevent="handleFailedTaskClick"
      >
        <CardContent class="px-3.5 py-2.5 xl:p-3.5">
          <div class="flex items-center justify-between gap-2">
            <span class="brutalist-kicker">05 / 失败任务</span>
            <div
              class="flex size-6.5 items-center justify-center rounded-none border border-destructive bg-destructive/12 text-destructive"
            >
              <XCircle class="size-3.5" />
            </div>
          </div>
          <div
            class="mt-2 font-mono text-2xl leading-none font-bold tracking-tight tabular-nums xl:mt-2.5 xl:text-[26px]"
            :class="stats.failedCount > 0 && 'text-destructive'"
          >
            {{ stats.failedCount }}
          </div>
          <div
            class="mt-1.5 flex items-center gap-1 font-mono text-[11px] text-muted-foreground transition-colors group-hover:text-destructive"
          >
            <span>查看失败记录</span>
            <ArrowUpRight
              class="size-3.5 transition-transform duration-100 group-hover:translate-x-0.5 group-hover:-translate-y-0.5"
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
            class="flex shrink-0 flex-row flex-wrap items-center justify-between gap-2 border-b border-border-strong/75 bg-table-header px-4 py-2.5 xl:px-5 xl:py-2.5"
          >
            <div class="flex items-center gap-2.5">
              <div
                class="flex size-7 items-center justify-center rounded-none border border-border-strong bg-card text-foreground"
              >
                <BarChart3 class="size-3.5" />
              </div>
              <div>
                <CardTitle class="text-[13px] font-bold tracking-[0.04em] uppercase">任务执行趋势</CardTitle>
                <p class="font-mono text-[11px] text-muted-foreground">EXECUTION TELEMETRY // 周期频次</p>
              </div>
            </div>

            <div class="flex items-center gap-4 font-mono text-[11px] uppercase text-muted-foreground">
              <span class="flex items-center gap-1.5">
                <span class="size-2 rounded-none bg-success" />
                成功
              </span>
              <span class="flex items-center gap-1.5">
                <span class="size-2 rounded-none bg-destructive" />
                失败
              </span>
            </div>
          </CardHeader>

          <CardContent class="relative flex min-h-0 flex-1 flex-col p-3 xl:p-4">
            <div ref="chartRef" class="h-[240px] w-full flex-1 lg:h-full lg:min-h-0" />
            <div
              v-if="!refreshing && trendData.length === 0"
              class="absolute inset-0 flex items-center justify-center bg-card/90"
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
            class="flex shrink-0 flex-row items-center justify-between gap-2 border-b border-border-strong/75 bg-table-header px-4 py-2.5 xl:px-5 xl:py-2.5"
          >
            <div class="flex items-center gap-2.5">
              <div
                class="flex size-7 items-center justify-center rounded-none border border-border-strong bg-card text-foreground"
              >
                <Activity class="size-3.5" />
              </div>
              <div>
                <CardTitle class="text-[13px] font-bold tracking-[0.04em] uppercase">系统资源负载</CardTitle>
                <p class="font-mono text-[11px] text-muted-foreground">NODE LOAD // 实时水位</p>
              </div>
            </div>
            <Badge variant="neutral" class="font-mono text-[11px] tabular-nums">
              {{ systemInfo.numCPU || 0 }}C
            </Badge>
          </CardHeader>

          <CardContent class="flex min-h-0 flex-1 flex-col justify-between overflow-hidden p-0">
            <div class="flex min-h-0 flex-1 flex-col justify-evenly divide-y divide-border/80 overflow-hidden">
              <div
                v-for="metric in resourceMetrics"
                :key="metric.label"
                class="space-y-1.5 px-4 py-1.5 xl:px-5 xl:py-2.5"
              >
                <div class="flex items-baseline justify-between gap-2">
                  <div class="flex items-center gap-2 font-mono text-[11.5px] font-semibold uppercase text-muted-foreground">
                    <component :is="metric.icon" class="size-3.5 text-foreground/80" />
                    <span>{{ metric.label }}</span>
                  </div>
                  <span class="font-mono text-sm font-bold tracking-tight text-foreground tabular-nums">
                    {{ metric.displayValue }}
                  </span>
                </div>

                <div class="h-2 w-full overflow-hidden rounded-none border border-border-strong/60 bg-surface-subtle">
                  <div
                    class="h-full rounded-none transition-all duration-200"
                    :class="getUsageBarClass(metric.percent)"
                    :style="{ width: `${metric.percent}%` }"
                  />
                </div>

                <p class="font-mono text-[11px] text-muted-foreground tabular-nums">{{ metric.detail }}</p>
              </div>
            </div>

            <div
              class="flex shrink-0 items-center justify-between border-t border-border-strong/75 bg-table-header px-4 py-2 font-mono text-[11px] uppercase text-muted-foreground xl:px-5"
            >
              <span>GOROUTINES</span>
              <span class="font-bold text-foreground tabular-nums">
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
            class="flex shrink-0 flex-row items-center justify-between gap-2 border-b border-border-strong/75 bg-table-header px-4 py-2.5 xl:px-5 xl:py-2.5"
          >
            <div class="flex items-center gap-2.5">
              <div
                class="flex size-7 items-center justify-center rounded-none border border-border-strong bg-card text-foreground"
              >
                <History class="size-3.5" />
              </div>
              <div>
                <CardTitle class="text-[13px] font-bold tracking-[0.04em] uppercase">最近登录</CardTitle>
                <p class="font-mono text-[11px] text-muted-foreground">ACCESS LOG // 控制台记录</p>
              </div>
            </div>
            <Badge variant="neutral" class="tabular-nums">
              {{ displayedLogins.length > 0 ? `RECENT ${displayedLogins.length}` : '0' }}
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
                        class="flex size-6 shrink-0 items-center justify-center rounded-none border border-border-strong bg-surface-subtle font-mono text-[11px] font-bold text-foreground uppercase"
                      >
                        {{ record.username.charAt(0) }}
                      </span>
                      <span class="font-mono text-[12.5px] font-semibold text-foreground">{{ record.username }}</span>
                    </div>
                  </TableCell>
                  <TableCell class="py-2 font-mono text-xs text-muted-foreground tabular-nums">
                    {{ formatDateTime(record.loginTime) }}
                  </TableCell>
                  <TableCell
                    class="py-2 pr-5 text-right font-mono text-xs text-foreground/85 tabular-nums"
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
            class="flex shrink-0 flex-row items-center justify-between gap-2 border-b border-border-strong/75 bg-table-header px-4 py-2.5 xl:px-5 xl:py-2.5"
          >
            <div class="flex items-center gap-2.5">
              <div
                class="flex size-7 items-center justify-center rounded-none border border-border-strong bg-card text-foreground"
              >
                <Monitor class="size-3.5" />
              </div>
              <div>
                <CardTitle class="text-[13px] font-bold tracking-[0.04em] uppercase">运行环境</CardTitle>
                <p class="font-mono text-[11px] text-muted-foreground">RUNTIME SPEC // 基础参数</p>
              </div>
            </div>
            <span v-if="systemInfo.version" class="code-inline">{{ systemInfo.version }}</span>
          </CardHeader>

          <CardContent class="flex min-h-0 flex-1 flex-col overflow-hidden p-0">
            <dl class="grid h-full grid-cols-2 grid-rows-4 divide-y divide-border/80">
              <div
                v-for="(item, idx) in envSpecs"
                :key="item.label"
                class="flex min-w-0 flex-col justify-center gap-0.5 px-4 py-1 xl:px-5 xl:py-2"
                :class="idx % 2 === 1 && 'border-l border-border/80'"
              >
                <dt class="font-mono text-[10px] leading-tight font-semibold tracking-[0.08em] uppercase text-muted-foreground">{{ item.label }}</dt>
                <dd
                  class="truncate text-xs leading-tight font-semibold text-foreground tabular-nums xl:text-[13px]"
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
  const monoFont = 'JetBrains Mono, IBM Plex Mono, ui-monospace, SFMono-Regular, monospace';
  const successColor = dark ? '#34d399' : '#15803d';
  const failedColor = dark ? '#ff4d2e' : '#d93025';
  const axisTextColor = dark ? '#9ca3af' : '#4b4842';
  const splitLineColor = dark ? 'rgba(148, 163, 184, 0.16)' : 'rgba(24, 24, 24, 0.14)';
  const axisLineColor = dark ? '#474e59' : '#181818';
  const tooltipBg = dark ? '#161a1f' : '#faf8f4';
  const tooltipBorder = dark ? '#474e59' : '#181818';
  const tooltipText = dark ? '#ebece8' : '#121212';
  const tooltipShadow = dark ? '3px 3px 0 0 #000000' : '3px 3px 0 0 #181818';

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
      padding: [8, 10],
      extraCssText: `border-radius: 0; box-shadow: ${tooltipShadow};`,
      textStyle: {
        color: tooltipText,
        fontSize: 11,
        fontFamily: monoFont,
      },
      axisPointer: {
        type: 'line',
        lineStyle: {
          color: dark ? '#ff4d2e' : '#181818',
          width: 1,
          type: 'solid',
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
        lineStyle: { color: axisLineColor, width: 1 },
      },
      axisTick: {
        show: true,
        length: 4,
        lineStyle: { color: axisLineColor },
      },
      axisLabel: {
        color: axisTextColor,
        fontSize: 10.5,
        fontFamily: monoFont,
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
        fontSize: 10.5,
        fontFamily: monoFont,
        margin: 10,
      },
    },
    series: [
      {
        name: '成功次数',
        type: 'line',
        data: trendData.value.map((item) => item.successCount),
        smooth: 0,
        showSymbol: true,
        symbol: 'rect',
        symbolSize: 5,
        lineStyle: {
          width: 2,
          color: successColor,
        },
        itemStyle: {
          color: successColor,
          borderColor: tooltipBg,
          borderWidth: 1,
        },
        areaStyle: {
          color: dark ? 'rgba(52, 211, 153, 0.1)' : 'rgba(21, 128, 61, 0.08)',
        },
      },
      {
        name: '失败次数',
        type: 'line',
        data: trendData.value.map((item) => item.failedCount),
        smooth: 0,
        showSymbol: true,
        symbol: 'rect',
        symbolSize: 5,
        lineStyle: {
          width: 2,
          color: failedColor,
        },
        itemStyle: {
          color: failedColor,
          borderColor: tooltipBg,
          borderWidth: 1,
        },
        areaStyle: {
          color: dark ? 'rgba(255, 77, 46, 0.12)' : 'rgba(217, 48, 37, 0.09)',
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
