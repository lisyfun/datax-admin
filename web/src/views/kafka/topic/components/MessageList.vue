<template>
  <div class="flex flex-col gap-4">
    <PageHeader :title="topicName" description="浏览、筛选、格式化并复制 Kafka 分区消息" class="shrink-0">
      <template #badge>
        <Badge v-if="clusterName" variant="neutral" class="font-mono">
          {{ clusterName }}
        </Badge>
        <Badge variant="info" class="font-mono tabular-nums">
          Partition {{ searchForm.partition }}
        </Badge>
      </template>
      <template #actions>
        <Button variant="outline" @click="handleBack">
          <ArrowLeft class="size-4" />
          返回主题
        </Button>
      </template>
    </PageHeader>

    <!-- 主题偏移量概览 -->
    <div class="grid shrink-0 gap-3 sm:grid-cols-3">
      <Card class="gap-0 py-0">
        <CardContent class="flex items-center justify-between px-4 py-3">
          <div class="space-y-0.5">
            <span class="brutalist-kicker">01 / 起始偏移量</span>
            <div class="font-mono text-xl font-bold tracking-tight text-foreground tabular-nums">
              {{ topicInfoLoaded ? topicInfo.beginningOffset.toLocaleString() : '-' }}
            </div>
          </div>
          <div class="flex size-8 items-center justify-center rounded-none border border-border-strong/70 bg-surface-subtle text-foreground">
            <ArrowRightFromLine class="size-4" />
          </div>
        </CardContent>
      </Card>

      <Card class="gap-0 py-0">
        <CardContent class="flex items-center justify-between px-4 py-3">
          <div class="space-y-0.5">
            <span class="brutalist-kicker">02 / 结束偏移量</span>
            <div class="font-mono text-xl font-bold tracking-tight text-foreground tabular-nums">
              {{ topicInfoLoaded ? topicInfo.endOffset.toLocaleString() : '-' }}
            </div>
          </div>
          <div class="flex size-8 items-center justify-center rounded-none border border-border-strong/70 bg-surface-subtle text-foreground">
            <ArrowRightToLine class="size-4" />
          </div>
        </CardContent>
      </Card>

      <Card class="gap-0 py-0">
        <CardContent class="flex items-center justify-between px-4 py-3">
          <div class="space-y-0.5">
            <span class="brutalist-kicker">03 / 消息总数</span>
            <div class="font-mono text-xl font-bold tracking-tight text-foreground tabular-nums">
              {{ topicInfoLoaded ? topicInfo.size.toLocaleString() : '-' }}
            </div>
          </div>
          <div class="flex size-8 items-center justify-center rounded-none border border-border-strong/70 bg-surface-subtle text-foreground">
            <MessageSquareText class="size-4" />
          </div>
        </CardContent>
      </Card>
    </div>

    <!-- 消息筛选与结果列表 -->
    <Card class="flex flex-col gap-0 overflow-hidden py-0">
      <CardHeader class="shrink-0 border-b border-border-strong/75 bg-table-header py-3">
        <div class="flex items-center justify-between gap-2">
          <div class="flex items-center gap-2">
            <Filter class="size-4 text-foreground" />
            <span class="text-[13px] font-bold tracking-[0.04em] uppercase text-foreground">消息筛选</span>
          </div>
          <TooltipProvider>
            <Tooltip>
              <TooltipTrigger as-child>
                <button
                  type="button"
                  class="inline-flex size-7 items-center justify-center rounded-none text-muted-foreground transition-colors hover:bg-muted hover:text-foreground"
                  aria-label="筛选说明"
                >
                  <HelpCircle class="size-4" />
                </button>
              </TooltipTrigger>
              <TooltipContent class="flex-col items-start gap-1 text-left">
                <p>分区：选择要查询的 Kafka 分区</p>
                <p>偏移量模式：选择从最新或最早的消息开始</p>
                <p>偏移量：指定具体的偏移量位置</p>
                <p>消息数量：限制返回的消息数量（最大 100 条）</p>
                <p>消息键/值：根据关键字过滤消息</p>
              </TooltipContent>
            </Tooltip>
          </TooltipProvider>
        </div>
      </CardHeader>

      <CardContent class="flex flex-col p-0">
        <!-- 筛选工作区 -->
        <div class="shrink-0 space-y-3 border-b border-border-strong/75 bg-surface-subtle/60 px-4 py-3.5">
          <div class="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
            <div class="space-y-1">
              <Label class="text-xs text-muted-foreground">分区</Label>
              <Select
                :model-value="String(searchForm.partition)"
                @update:model-value="handlePartitionSelectChange"
              >
                <SelectTrigger class="w-full font-mono text-xs tabular-nums">
                  <SelectValue placeholder="请选择分区" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem v-for="p in partitions" :key="p" :value="String(p)">
                    Partition {{ p }}
                  </SelectItem>
                </SelectContent>
              </Select>
            </div>

            <div class="space-y-1">
              <Label class="text-xs text-muted-foreground">偏移量模式</Label>
              <div
                class="grid h-8 grid-cols-2 items-center rounded-none border border-border-strong/80 bg-background p-0.5"
              >
                <button
                  type="button"
                  class="h-full rounded-none text-xs font-medium transition-colors"
                  :class="
                    offsetReset === 'earliest'
                      ? 'bg-primary text-primary-foreground'
                      : 'text-muted-foreground hover:text-foreground'
                  "
                  @click="handleOffsetSwitchChange(false)"
                >
                  最早
                </button>
                <button
                  type="button"
                  class="h-full rounded-none text-xs font-medium transition-colors"
                  :class="
                    offsetReset === 'latest'
                      ? 'bg-primary text-primary-foreground'
                      : 'text-muted-foreground hover:text-foreground'
                  "
                  @click="handleOffsetSwitchChange(true)"
                >
                  最新
                </button>
              </div>
            </div>

            <div class="space-y-1">
              <Label class="text-xs text-muted-foreground">起始偏移量</Label>
              <Input
                type="number"
                class="font-mono text-xs tabular-nums"
                :model-value="searchForm.offset ?? ''"
                placeholder="自动计算"
                @update:model-value="handleOffsetInputChange"
              />
            </div>

            <div class="space-y-1">
              <Label class="text-xs text-muted-foreground">消息数量 (1-100)</Label>
              <Input
                type="number"
                class="font-mono text-xs tabular-nums"
                :min="1"
                :max="100"
                :model-value="searchForm.count"
                placeholder="10"
                @update:model-value="handleCountInputChange"
              />
            </div>
          </div>

          <div class="grid gap-3 lg:grid-cols-[1fr_1fr_auto]">
            <div class="space-y-1">
              <Label class="text-xs text-muted-foreground">消息键过滤</Label>
              <div class="relative">
                <Search
                  class="pointer-events-none absolute left-2.5 top-1/2 size-4 -translate-y-1/2 text-muted-foreground"
                />
                <Input
                  v-model="searchForm.keyFilter"
                  placeholder="输入关键字过滤消息 Key..."
                  class="pl-8 pr-8 font-mono text-xs"
                  @keyup.enter="handleSearch"
                />
                <button
                  v-if="searchForm.keyFilter"
                  type="button"
                  class="absolute right-2 top-1/2 -translate-y-1/2 rounded-none p-0.5 text-muted-foreground transition-colors hover:text-foreground"
                  aria-label="清空消息键过滤"
                  @click="searchForm.keyFilter = ''"
                >
                  <XIcon class="size-3.5" />
                </button>
              </div>
            </div>

            <div class="space-y-1">
              <Label class="text-xs text-muted-foreground">消息内容过滤</Label>
              <div class="relative">
                <Search
                  class="pointer-events-none absolute left-2.5 top-1/2 size-4 -translate-y-1/2 text-muted-foreground"
                />
                <Input
                  v-model="searchForm.valueFilter"
                  placeholder="输入关键字过滤消息内容..."
                  class="pl-8 pr-8 font-mono text-xs"
                  @keyup.enter="handleSearch"
                />
                <button
                  v-if="searchForm.valueFilter"
                  type="button"
                  class="absolute right-2 top-1/2 -translate-y-1/2 rounded-none p-0.5 text-muted-foreground transition-colors hover:text-foreground"
                  aria-label="清空消息内容过滤"
                  @click="searchForm.valueFilter = ''"
                >
                  <XIcon class="size-3.5" />
                </button>
              </div>
            </div>

            <div class="flex items-end gap-2">
              <Button :disabled="loading" title="拉取符合条件的消息" @click="handleSearch">
                <Loader2 v-if="loading" class="size-4 animate-spin" />
                <Search v-else class="size-4" />
                拉取消息
              </Button>
              <Button variant="outline" :disabled="loading" title="重置筛选条件" @click="handleReset">
                <RotateCcw class="size-3.5" />
                重置
              </Button>
            </div>
          </div>
        </div>

        <!-- 结果统计条 -->
        <div
          v-if="!loading && messages.length > 0"
          class="flex shrink-0 flex-wrap items-center justify-between gap-2 border-b border-border-strong/75 bg-table-header/60 px-4 py-2 text-xs text-muted-foreground"
        >
          <div class="flex flex-wrap items-center gap-2 font-mono tabular-nums">
            <span>共拉取 <strong class="text-foreground">{{ messages.length }}</strong> 条消息</span>
            <span class="text-border">·</span>
            <span>Offset {{ offsetRangeLabel }}</span>
          </div>
          <Button variant="ghost" size="xs" @click="toggleExpandAll">
            <ChevronsDownUp v-if="allExpanded" class="size-3.5" />
            <ChevronsUpDown v-else class="size-3.5" />
            {{ allExpanded ? '全部收起' : '全部展开' }}
          </Button>
        </div>

        <!-- 消息列表 -->
        <div>
          <div v-if="loading" class="flex flex-col items-center justify-center gap-2 py-16 text-muted-foreground">
            <Loader2 class="size-5 animate-spin" />
            <span class="text-xs">正在拉取分区消息...</span>
          </div>

          <EmptyState
            v-else-if="messages.length === 0"
            title="暂无匹配消息"
            description="请尝试调整分区、起始偏移量或关键字过滤条件后点击「拉取消息」"
            compact
          >
            <template #icon>
              <Inbox class="size-5 text-muted-foreground" />
            </template>
            <template #action>
              <Button variant="outline" size="sm" @click="handleReset">重置并重新拉取</Button>
            </template>
          </EmptyState>

          <div v-else class="divide-y divide-border/70">
            <div
              v-for="(message, index) in messages"
              :key="`${message.partition}-${message.offset}-${index}`"
              class="space-y-2.5 px-4 py-3.5 transition-colors hover:bg-muted/25"
            >
              <div class="flex flex-wrap items-center justify-between gap-2">
                <div class="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
                  <Badge variant="info" class="font-mono tabular-nums">
                    <Layers class="size-3" />
                    P{{ message.partition }}
                  </Badge>
                  <Badge variant="neutral" class="font-mono tabular-nums">
                    <Hash class="size-3" />
                    {{ message.offset }}
                  </Badge>
                  <span class="inline-flex items-center gap-1 font-mono">
                    <KeyRound class="size-3 text-muted-foreground" />
                    <span class="max-w-[200px] truncate text-foreground" :title="message.key || '-'">
                      {{ message.key || '-' }}
                    </span>
                  </span>
                  <span class="inline-flex items-center gap-1 font-mono tabular-nums">
                    <Calendar class="size-3" />
                    {{ formatDateTime(String(message.timestamp)) }}
                  </span>
                </div>

                <div class="flex items-center gap-1">
                  <Button
                    variant="ghost"
                    size="xs"
                    @click="toggleMessageExpand(index)"
                  >
                    <ChevronUp v-if="expandedMessages[index]" class="size-3.5" />
                    <ChevronDown v-else class="size-3.5" />
                    {{ expandedMessages[index] ? '收起' : '展开' }}
                  </Button>
                  <Button
                    variant="ghost"
                    size="xs"
                    @click="copyMessageContent(message.value, index)"
                  >
                    <Check v-if="copiedIndex === index" class="size-3.5 text-success" />
                    <Copy v-else class="size-3.5" />
                    {{ copiedIndex === index ? '已复制' : '复制' }}
                  </Button>
                </div>
              </div>

              <pre
                v-if="!expandedMessages[index]"
                class="code-block max-h-11 cursor-pointer overflow-x-auto whitespace-nowrap px-3.5 py-2.5 text-foreground"
                @click="toggleMessageExpand(index)"
              >{{ getPreviewContent(message.value) }}</pre>
              <pre
                v-else
                class="code-block max-h-96 overflow-auto px-3.5 py-3 leading-relaxed text-foreground"
              >{{ formatValue(message.value) }}</pre>
            </div>
          </div>
        </div>
      </CardContent>
    </Card>
  </div>
</template>

<script lang="ts" setup>
import { ref, reactive, computed, onMounted, onBeforeUnmount } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import axios from 'axios';
import { toast } from 'vue-sonner';
import type { AcceptableValue } from 'reka-ui';
import {
  ArrowLeft,
  ArrowRightFromLine,
  ArrowRightToLine,
  Calendar,
  Check,
  ChevronDown,
  ChevronUp,
  ChevronsDownUp,
  ChevronsUpDown,
  Copy,
  Filter,
  Hash,
  HelpCircle,
  Inbox,
  KeyRound,
  Layers,
  Loader2,
  MessageSquareText,
  RotateCcw,
  Search,
  XIcon,
} from '@lucide/vue';
import {
  consumeMessages,
  getTopicPartitions,
  getTopicInfo,
  getPartitionOffset,
  type KafkaMessage,
} from '@/api/kafka';
import { formatDateTime } from '@/utils/date';
import PageHeader from '@/components/common/PageHeader.vue';
import EmptyState from '@/components/common/EmptyState.vue';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardHeader } from '@/components/ui/card';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip';

const route = useRoute();
const router = useRouter();
const loading = ref(false);
const messages = ref<KafkaMessage[]>([]);
const partitions = ref<number[]>([]);
const offsetReset = ref('latest');
const expandedMessages = ref<boolean[]>([]);
const topicInfoLoaded = ref(false);
const copiedIndex = ref<number | null>(null);
let copyTimer: ReturnType<typeof setTimeout> | undefined;
let activeAbortController: AbortController | null = null;
let isUnmounted = false;

// 从路由参数中获取信息
const clusterId = parseInt(route.params.clusterId as string, 10);
const topicName = route.params.topicName as string;
const clusterName = computed(() => (route.query.clusterName as string) || '');

const allExpanded = computed(
  () => messages.value.length > 0 && expandedMessages.value.every(Boolean),
);

const offsetRangeLabel = computed(() => {
  if (messages.value.length === 0) return '-';
  const first = messages.value[0].offset;
  const last = messages.value[messages.value.length - 1].offset;
  return first === last ? `${first}` : `${first} ~ ${last}`;
});

const toggleExpandAll = () => {
  const next = !allExpanded.value;
  expandedMessages.value = new Array(messages.value.length).fill(next);
};

// 主题信息
const topicInfo = reactive({
  beginningOffset: 0,
  endOffset: 0,
  size: 0,
});

// 搜索表单
const searchForm = reactive({
  partition: parseInt(route.query.partition as string, 10) || 0,
  offset: route.query.offset ? parseInt(route.query.offset as string, 10) : undefined,
  count: 10,
  keyFilter: '',
  valueFilter: '',
  groupId: 'datax-admin', // 添加默认消费者组
  offsetReset: 'latest', // 添加偏移量重置模式字段
});

// 格式化消息内容（展开时使用）
const formatValue = (value: string) => {
  try {
    const parsed = JSON.parse(value);
    return JSON.stringify(parsed, null, 2);
  } catch {
    return value;
  }
};

// 获取主题分区信息
const fetchPartitions = async () => {
  try {
    const res = await getTopicPartitions(clusterId, topicName);
    if (res.data.code === 0) {
      // 直接使用后端返回的分区数组
      partitions.value = res.data.data;
      console.log('获取到的分区列表:', partitions.value);
      if (!searchForm.partition && partitions.value.length > 0) {
        searchForm.partition = partitions.value[0];
      }

      // 获取主题信息
      await fetchTopicInfo();

      // 初始化时获取最新偏移量
      const offsetRes = await getPartitionOffset(clusterId, topicName, searchForm.partition, 'latest');
      if (offsetRes.data.code === 0) {
        const latestOffset = offsetRes.data.data;
        console.log('初始化获取到最新偏移量:', latestOffset);

        // 计算起始偏移量，确保能获取到最新的消息
        const startOffset = Math.max(0, latestOffset - searchForm.count);
        searchForm.offset = startOffset;

        // 获取消息
        fetchMessages();
      } else {
        toast.error(offsetRes.data.message || '获取最新偏移量失败');
      }
    } else {
      toast.error(res.data.message || '获取分区信息失败');
    }
  } catch (err: any) {
    toast.error(err.response?.data?.message || '获取分区信息失败');
  }
};

// 获取主题信息（起始偏移量、结束偏移量、消息数量）
const fetchTopicInfo = async () => {
  try {
    // 假设后端提供了获取主题信息的API
    // 这里需要根据实际API调整
    const res = await getTopicInfo(clusterId, topicName);
    if (res.data.code === 0) {
      const data = res.data.data;
      topicInfo.beginningOffset = data.beginningOffset;
      topicInfo.endOffset = data.endOffset;
      topicInfo.size = data.size;
      topicInfoLoaded.value = true;
    } else {
      toast.error(res.data.message || '获取主题信息失败');
    }
  } catch (err: any) {
    console.error('获取主题信息失败:', err);
    toast.error(err.response?.data?.message || '获取主题信息失败');
  }
};

// 获取消息列表
const fetchMessages = async () => {
  // 中止之前的未完成请求，避免并发竞态
  if (activeAbortController) {
    activeAbortController.abort();
    activeAbortController = null;
  }

  const controller = new AbortController();
  activeAbortController = controller;
  let timedOut = false;
  let timeoutId: ReturnType<typeof setTimeout> | undefined;

  loading.value = true;
  messages.value = []; // 清空之前的消息
  expandedMessages.value = []; // 清空展开状态

  try {
    // 确保偏移量有效
    let actualOffset: number;
    if (searchForm.offset !== undefined && searchForm.offset !== null) {
      actualOffset = searchForm.offset;
    } else if (offsetReset.value === 'latest') {
      // 如果没有指定偏移量，但选择了"最新"模式，先获取最新偏移量
      const latestOffset = await getPartitionOffset(clusterId, topicName, searchForm.partition, 'latest');
      if (isUnmounted || activeAbortController !== controller) return;
      if (latestOffset.data && latestOffset.data.code === 0) {
        // 调整偏移量以获取最新的消息
        actualOffset = Math.max(0, latestOffset.data.data - searchForm.count);
      } else {
        actualOffset = 0;
      }
    } else {
      // 如果是"最早"模式且没有指定偏移量，使用0
      actualOffset = 0;
    }

    // 设置请求超时
    timeoutId = setTimeout(() => {
      timedOut = true;
      controller.abort();
    }, 15000); // 15秒超时

    const res = await consumeMessages(clusterId, topicName, {
      partition: searchForm.partition,
      offset: actualOffset,
      count: searchForm.count,
      keyFilter: searchForm.keyFilter,
      valueFilter: searchForm.valueFilter,
      groupId: searchForm.groupId,
    }, { signal: controller.signal });

    if (isUnmounted || activeAbortController !== controller) return;

    if (res.data.code === 0) {
      messages.value = res.data.data || ([] as KafkaMessage[]);
      // 初始化所有消息为未展开状态
      expandedMessages.value = new Array(messages.value.length).fill(false);

      if (messages.value.length === 0) {
        toast.info('没有找到符合条件的消息');
      } else {
        toast.success(`成功获取 ${messages.value.length} 条消息`);
      }
    } else {
      toast.error(res.data.message || '获取消息失败');
    }
  } catch (err: any) {
    if (axios.isCancel(err) || err?.name === 'AbortError' || err?.code === 'ERR_CANCELED') {
      if (timedOut && !isUnmounted) {
        toast.error('请求超时，请尝试减少消息数量或使用更精确的过滤条件');
      }
      return;
    }
    if (!isUnmounted) {
      console.error('获取消息失败:', err);
      toast.error(err.response?.data?.message || '获取消息失败，请检查网络连接或服务器状态');
    }
  } finally {
    if (timeoutId !== undefined) {
      clearTimeout(timeoutId);
    }
    if (activeAbortController === controller) {
      activeAbortController = null;
      loading.value = false;
    }
  }
};

// 分区变更（Select 值转换）
const handlePartitionSelectChange = (value: AcceptableValue) => {
  if (typeof value !== 'string' && typeof value !== 'number' && typeof value !== 'bigint') return;
  searchForm.partition = Number(value);
  handlePartitionChange();
};

// 分区变更
const handlePartitionChange = async () => {
  try {
    // 根据当前的offsetReset模式获取相应的偏移量
    const res = await getPartitionOffset(clusterId, topicName, searchForm.partition, searchForm.offsetReset);
    if (isUnmounted) return;
    if (res.data.code === 0) {
      const actualOffset = res.data.data;

      if (searchForm.offsetReset === 'latest') {
        // 如果是最新模式，计算起始偏移量以获取最新的消息
        searchForm.offset = Math.max(0, actualOffset - searchForm.count);
      } else {
        // 如果是最早模式，直接使用返回的偏移量
        searchForm.offset = actualOffset;
      }

      // 获取消息
      fetchMessages();
    } else {
      toast.error(res.data.message || `获取${searchForm.offsetReset}偏移量失败`);
    }
  } catch (err: any) {
    if (!isUnmounted) {
      toast.error(err?.response?.data?.message || `获取${searchForm.offsetReset}偏移量失败`);
    }
  }
};

// 偏移量重置选项变更
const handleOffsetSwitchChange = async (value: string | number | boolean) => {
  const checked = Boolean(value);
  const newMode = checked ? 'latest' : 'earliest';

  offsetReset.value = newMode;
  searchForm.offsetReset = newMode;

  try {
    // 通过API获取实际偏移量
    const res = await getPartitionOffset(clusterId, topicName, searchForm.partition, newMode);
    if (isUnmounted) return;
    if (res.data.code === 0) {
      const actualOffset = res.data.data;

      if (newMode === 'latest') {
        // 如果是最新模式，计算起始偏移量以获取最新的消息
        searchForm.offset = Math.max(0, actualOffset - searchForm.count);
      } else {
        // 如果是最早模式，直接使用返回的偏移量
        searchForm.offset = actualOffset;
      }

      // 获取消息
      fetchMessages();
    } else {
      toast.error(res.data.message || `获取${newMode}偏移量失败`);
    }
  } catch (err: any) {
    if (!isUnmounted) {
      toast.error(err?.response?.data?.message || `获取${newMode}偏移量失败`);
    }
  }
};

// 偏移量输入（Input 值转换）
const handleOffsetInputChange = (value: string | number) => {
  if (value === '') {
    searchForm.offset = undefined;
    return;
  }
  const num = Number(value);
  if (Number.isFinite(num)) {
    searchForm.offset = num;
  }
};

// 消息数量输入（Input 值转换）
const handleCountInputChange = (value: string | number) => {
  const num = Number(value);
  if (Number.isFinite(num) && num >= 1) {
    searchForm.count = Math.min(100, num);
  }
};

// 搜索
const handleSearch = () => {
  fetchMessages();
};

// 重置
const handleReset = () => {
  offsetReset.value = 'latest';
  searchForm.offsetReset = 'latest';
  searchForm.offset = undefined; // 重置为undefined，让系统根据offsetReset模式自动计算
  searchForm.count = 10;
  searchForm.keyFilter = '';
  searchForm.valueFilter = '';
  fetchMessages();
};

// 返回主题列表
const handleBack = () => {
  router.push({
    name: 'KafkaTopic',
    params: { clusterId },
    query: { clusterName: route.query.clusterName as string }
  });
};

// 获取消息预览内容（压缩JSON）
const getPreviewContent = (value: string) => {
  try {
    // 尝试解析 JSON
    const parsed = JSON.parse(value);

    // 压缩JSON，不添加空格和换行
    const compressed = JSON.stringify(parsed);

    // 如果压缩后的内容过长，添加省略号
    if (compressed.length > 200) {
      return compressed.slice(0, 200) + '...';
    }
    return compressed;
  } catch {
    // 非 JSON 内容，返回前 200 个字符
    if (value.length > 200) {
      return value.slice(0, 200) + '...';
    }
    return value;
  }
};

// 展开或收起消息内容
const toggleMessageExpand = (index: number) => {
  // 确保expandedMessages数组已初始化
  if (!expandedMessages.value) {
    expandedMessages.value = new Array(messages.value.length).fill(false);
  }
  // 切换指定索引的消息展开状态
  expandedMessages.value[index] = !expandedMessages.value[index];
};

const markCopied = (index?: number) => {
  if (index === undefined) return;
  copiedIndex.value = index;
  clearTimeout(copyTimer);
  copyTimer = setTimeout(() => {
    copiedIndex.value = null;
  }, 1800);
};

// 复制消息内容（支持不安全环境）
const copyMessageContent = (content: string, index?: number) => {
  // 尝试使用现代Clipboard API
  if (navigator.clipboard && window.isSecureContext) {
    navigator.clipboard.writeText(content)
      .then(() => {
        markCopied(index);
        toast.success('消息内容已复制到剪贴板');
      })
      .catch(() => {
        // 如果Clipboard API失败，回退到传统方法
        fallbackCopyTextToClipboard(content, index);
      });
  } else {
    // 在不安全上下文中使用传统方法
    fallbackCopyTextToClipboard(content, index);
  }
};

// 传统复制方法（兼容性支持）
const fallbackCopyTextToClipboard = (text: string, index?: number) => {
  try {
    // 创建临时文本区域
    const textArea = document.createElement('textarea');
    textArea.value = text;

    // 设置样式使其不可见
    textArea.style.position = 'fixed';
    textArea.style.top = '0';
    textArea.style.left = '0';
    textArea.style.width = '2em';
    textArea.style.height = '2em';
    textArea.style.padding = '0';
    textArea.style.border = 'none';
    textArea.style.outline = 'none';
    textArea.style.boxShadow = 'none';
    textArea.style.background = 'transparent';

    document.body.appendChild(textArea);
    textArea.focus();
    textArea.select();

    // 尝试执行复制命令
    const successful = document.execCommand('copy');
    if (successful) {
      markCopied(index);
      toast.success('消息内容已复制到剪贴板');
    } else {
      toast.error('复制失败，请手动复制');
    }

    // 清理
    document.body.removeChild(textArea);
  } catch (err) {
    toast.error('复制失败，请手动复制');
    console.error('复制失败:', err);
  }
};

onMounted(() => {
  fetchPartitions();
  // 在获取分区信息后，会自动调用fetchTopicInfo
  // 然后在获取到分区和主题信息后，根据当前的offsetReset模式获取偏移量
});

onBeforeUnmount(() => {
  isUnmounted = true;
  if (activeAbortController) {
    activeAbortController.abort();
    activeAbortController = null;
  }
  clearTimeout(copyTimer);
});
</script>
