<template>
  <div class="flex h-full min-h-0 flex-1 flex-col gap-5">
    <PageHeader
      title="主题管理"
      description="管理 Kafka 主题分区、副本配置并浏览分区消息"
      class="shrink-0"
    >
      <template #badge>
        <Badge v-if="clusterName" variant="info" class="font-mono">
          {{ clusterName }}
        </Badge>
      </template>
      <template #actions>
        <Button variant="outline" @click="handleBack">
          <ArrowLeft class="size-4" />
          返回集群
        </Button>
        <Button @click="openForm()">
          <Plus class="size-4" />
          新增主题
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
              v-model="searchForm.search"
              placeholder="搜索主题名称..."
              class="pl-8 pr-8"
              @keyup.enter="search"
            />
            <button
              v-if="searchForm.search"
              type="button"
              class="absolute right-2 top-1/2 -translate-y-1/2 rounded-none p-0.5 text-muted-foreground transition-colors hover:text-foreground"
              aria-label="清空搜索"
              @click="reset"
            >
              <XIcon class="size-3.5" />
            </button>
          </div>
          <Button variant="secondary" @click="search">
            <Search class="size-4" />
            搜索
          </Button>
          <Button variant="outline" @click="reset">
            <RotateCcw class="size-3.5" />
            重置
          </Button>
        </div>

        <div class="flex items-center gap-2">
          <span class="brutalist-telemetry text-muted-foreground">
            共 {{ pagination.total }} 个主题
          </span>
          <Button variant="outline" size="sm" :disabled="loading" @click="fetchData">
            <RefreshCw class="size-3.5" :class="loading ? 'animate-spin' : ''" />
            刷新
          </Button>
        </div>
      </CardHeader>

      <CardContent class="flex min-h-0 flex-1 flex-col p-0">
        <Table>
            <TableHeader>
              <TableRow>
                <TableHead>主题名称</TableHead>
                <TableHead class="w-[84px] text-right">分区数</TableHead>
                <TableHead class="w-[84px] text-right">副本数</TableHead>
                <TableHead class="w-[128px] text-right">平均日志大小</TableHead>
                <TableHead class="w-[128px] text-right">总日志大小</TableHead>
                <TableHead class="w-[184px] text-right">操作</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow v-if="loading && renderData.length === 0">
                <TableCell :colspan="6" class="h-44 text-center">
                  <div class="flex flex-col items-center justify-center gap-2 py-8 text-muted-foreground">
                    <Loader2 class="size-5 animate-spin" />
                    <span class="text-xs">加载主题列表...</span>
                  </div>
                </TableCell>
              </TableRow>
              <TableRow v-else-if="renderData.length === 0">
                <TableCell :colspan="6" class="p-0">
                  <EmptyState
                    title="暂无 Kafka 主题"
                    :description="
                      searchForm.search
                        ? '没有匹配该名称的主题，尝试更换搜索关键词'
                        : '当前集群还没有主题，点击右上角「新增主题」创建'
                    "
                    compact
                  >
                    <template #icon>
                      <Layers class="size-5 text-muted-foreground" />
                    </template>
                    <template v-if="searchForm.search" #action>
                      <Button variant="outline" size="sm" @click="reset">重置筛选</Button>
                    </template>
                  </EmptyState>
                </TableCell>
              </TableRow>
              <TableRow v-for="record in renderData" :key="record.name">
                <TableCell>
                  <Button
                    variant="link"
                    class="group h-auto max-w-[260px] gap-1.5 p-0 font-mono text-xs font-medium text-foreground hover:text-primary 2xl:max-w-[380px]"
                    @click="goToMessages(record)"
                  >
                    <Layers class="size-3.5 shrink-0 text-primary" />
                    <span class="truncate" :title="record.name">{{ record.name }}</span>
                    <ArrowUpRight class="size-3 shrink-0 text-muted-foreground transition-transform group-hover:translate-x-0.5 group-hover:-translate-y-0.5 group-hover:text-primary" />
                  </Button>
                </TableCell>
                <TableCell class="text-right">
                  <Badge variant="info" class="font-mono tabular-nums">{{ record.partitions }}</Badge>
                </TableCell>
                <TableCell class="text-right">
                  <Badge variant="neutral" class="font-mono tabular-nums">{{ record.replicas }}</Badge>
                </TableCell>
                <TableCell class="text-right font-mono text-xs text-muted-foreground tabular-nums">
                  {{ record.avgLogSize }}
                </TableCell>
                <TableCell class="text-right font-mono text-xs text-muted-foreground tabular-nums">
                  {{ record.logSize }}
                </TableCell>
                <TableCell class="text-right">
                  <div class="flex items-center justify-end gap-0.5">
                    <Button variant="ghost" size="xs" @click="openConsumer(record)">
                      <Play class="size-3.5" />
                      消费
                    </Button>
                    <Button variant="ghost" size="xs" @click="openForm(record)">
                      <Pencil class="size-3.5" />
                      编辑
                    </Button>
                    <Button
                      variant="ghost"
                      size="xs"
                      class="text-destructive hover:bg-destructive/10 hover:text-destructive"
                      @click="requestDelete(record)"
                    >
                      <Trash2 class="size-3.5" />
                      删除
                    </Button>
                  </div>
                </TableCell>
              </TableRow>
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

    <!-- 新建 / 编辑主题 -->
    <Dialog :open="visible" @update:open="handleTopicDialogOpenChange">
      <DialogContent class="flex max-h-[85dvh] flex-col gap-0 overflow-hidden p-0 sm:max-w-md">
        <DialogHeader class="shrink-0 border-b border-border-strong/75 bg-table-header px-6 py-4 pr-12">
          <DialogTitle>{{ isEditTopic ? '编辑主题' : '新增主题' }}</DialogTitle>
          <DialogDescription>
            {{ isEditTopic ? '仅支持增加该主题的分区数。' : '在当前集群创建一个新的 Kafka 主题。' }}
          </DialogDescription>
        </DialogHeader>

        <form class="flex min-h-0 flex-1 flex-col overflow-hidden" novalidate @submit.prevent="handleSubmit">
          <div class="min-h-0 flex-1 space-y-4 overflow-y-auto px-6 py-5">
            <div class="space-y-2">
              <Label for="topic-name">
                主题名称 <span class="text-destructive">*</span>
              </Label>
              <Input
                id="topic-name"
                v-model="form.name"
                placeholder="例如：order.events.v1"
                class="font-mono text-xs"
                :disabled="isEditTopic"
                :aria-invalid="!!errors.name"
                @input="errors.name = ''"
              />
              <p v-if="errors.name" class="text-xs text-destructive">{{ errors.name }}</p>
            </div>

            <div class="grid gap-4" :class="!isEditTopic ? 'sm:grid-cols-2' : ''">
              <div class="space-y-2">
                <Label for="topic-partitions">分区数</Label>
                <Input
                  id="topic-partitions"
                  type="number"
                  class="font-mono tabular-nums"
                  :min="1"
                  :model-value="form.partitions"
                  placeholder="请输入分区数"
                  :aria-invalid="!!errors.partitions"
                  @update:model-value="handlePartitionsChange"
                />
                <p v-if="errors.partitions" class="text-xs text-destructive">
                  {{ errors.partitions }}
                </p>
              </div>

              <div v-if="!isEditTopic" class="space-y-2">
                <Label for="topic-replicas">副本数</Label>
                <Input
                  id="topic-replicas"
                  type="number"
                  class="font-mono tabular-nums"
                  :min="1"
                  :model-value="form.replicas"
                  placeholder="请输入副本数"
                  :aria-invalid="!!errors.replicas"
                  @update:model-value="handleReplicasChange"
                />
                <p v-if="errors.replicas" class="text-xs text-destructive">{{ errors.replicas }}</p>
              </div>
            </div>
          </div>

          <DialogFooter class="m-0 shrink-0 px-6 py-3.5">
            <Button type="button" variant="outline" :disabled="submitting" @click="closeForm">
              取消
            </Button>
            <Button type="submit" :disabled="submitting">
              <Loader2 v-if="submitting" class="size-4 animate-spin" />
              保存
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>

    <!-- 消费消息 -->
    <Dialog :open="consumerVisible" @update:open="handleConsumerDialogOpenChange">
      <DialogContent class="flex max-h-[86dvh] flex-col gap-0 overflow-hidden p-0 sm:max-w-2xl">
        <DialogHeader class="shrink-0 border-b border-border-strong/75 bg-table-header px-6 py-4 pr-12">
          <DialogTitle>消费消息</DialogTitle>
          <DialogDescription>
            为 <code class="code-inline">{{ consumerForm.name || '当前主题' }}</code> 指定分区与起始偏移量并跳转浏览
          </DialogDescription>
        </DialogHeader>

        <form class="flex min-h-0 flex-1 flex-col overflow-hidden" novalidate @submit.prevent="handleConsume">
          <div class="min-h-0 flex-1 space-y-4 overflow-y-auto px-6 py-5">
            <div class="grid gap-4 sm:grid-cols-3">
              <div class="space-y-2">
                <Label for="consumer-partition">分区</Label>
                <Select
                  :model-value="String(consumerForm.partition)"
                  @update:model-value="handleConsumerPartitionChange"
                >
                  <SelectTrigger id="consumer-partition" class="w-full font-mono text-xs tabular-nums">
                    <SelectValue placeholder="请选择分区" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem v-for="p in partitions" :key="p" :value="String(p)">
                      Partition {{ p }}
                    </SelectItem>
                  </SelectContent>
                </Select>
                <p v-if="consumerErrors.partition" class="text-xs text-destructive">
                  {{ consumerErrors.partition }}
                </p>
              </div>

              <div class="space-y-2">
                <Label for="consumer-offset">偏移量</Label>
                <Input
                  id="consumer-offset"
                  type="number"
                  class="font-mono tabular-nums"
                  :min="-1"
                  :model-value="consumerForm.offset"
                  placeholder="-1 表示最新位置"
                  :aria-invalid="!!consumerErrors.offset"
                  @update:model-value="handleConsumerOffsetChange"
                />
                <p v-if="consumerErrors.offset" class="text-xs text-destructive">
                  {{ consumerErrors.offset }}
                </p>
              </div>

              <div class="space-y-2">
                <Label for="consumer-count">消息数量</Label>
                <Input
                  id="consumer-count"
                  type="number"
                  class="font-mono tabular-nums"
                  :min="1"
                  :max="100"
                  :model-value="consumerForm.count"
                  placeholder="1-100"
                  :aria-invalid="!!consumerErrors.count"
                  @update:model-value="handleConsumerCountChange"
                />
                <p v-if="consumerErrors.count" class="text-xs text-destructive">
                  {{ consumerErrors.count }}
                </p>
              </div>
            </div>

            <div class="grid gap-4 sm:grid-cols-2">
              <div class="space-y-2">
                <Label for="consumer-key-filter">消息 Key 过滤</Label>
                <Input
                  id="consumer-key-filter"
                  v-model="consumerForm.keyFilter"
                  placeholder="输入 Key 关键字（可选）"
                  class="font-mono text-xs"
                />
              </div>

              <div class="space-y-2">
                <Label for="consumer-value-filter">消息内容过滤</Label>
                <Input
                  id="consumer-value-filter"
                  v-model="consumerForm.valueFilter"
                  placeholder="输入内容关键字（可选）"
                  class="font-mono text-xs"
                />
              </div>
            </div>

            <template v-if="messages.length > 0">
              <Separator />
              <div class="max-h-64 space-y-2 overflow-auto">
                <div
                  v-for="(message, index) in messages"
                  :key="index"
                  class="space-y-2 rounded-none border border-border-strong/80 bg-surface-subtle p-3 text-xs"
                >
                  <div class="flex flex-wrap items-center gap-2 text-muted-foreground">
                    <Badge variant="info" class="font-mono tabular-nums">
                      P{{ message.partition }}
                    </Badge>
                    <Badge variant="neutral" class="font-mono tabular-nums">
                      #{{ message.offset }}
                    </Badge>
                    <span class="font-mono">key: {{ message.key || '-' }}</span>
                    <span class="ml-auto font-mono tabular-nums">{{ message.timestamp }}</span>
                  </div>
                  <pre class="code-block max-h-60 overflow-auto p-3">{{ message.value }}</pre>
                </div>
              </div>
            </template>
          </div>

          <DialogFooter class="m-0 shrink-0 px-6 py-3.5">
            <Button
              type="button"
              variant="outline"
              :disabled="submitting"
              @click="closeConsumer"
            >
              取消
            </Button>
            <Button type="submit" :disabled="submitting">
              <Loader2 v-if="submitting" class="size-4 animate-spin" />
              开始消费
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>

    <ConfirmDialog
      v-model:open="deleteOpen"
      title="删除主题"
      :description="`确定要删除主题「${deleteTarget?.name ?? ''}」吗？该操作不可恢复。`"
      confirm-text="删除"
      destructive
      :loading="deleting"
      @confirm="confirmDelete"
    />
  </div>
</template>

<script lang="ts" setup>
import { ref, reactive, computed } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { toast } from 'vue-sonner';
import type { AcceptableValue } from 'reka-ui';
import {
  ArrowLeft,
  ArrowUpRight,
  Layers,
  Loader2,
  Pencil,
  Play,
  Plus,
  RefreshCw,
  RotateCcw,
  Search,
  Trash2,
  XIcon,
} from '@lucide/vue';
import useLoading from '@/hooks/loading';
import {
  queryTopicList,
  createTopic,
  alterTopic,
  deleteTopic,
  getTopicPartitions,
} from '@/api/kafka';
import type { KafkaTopic } from '@/api/kafka';
import PageHeader from '@/components/common/PageHeader.vue';
import DataPagination from '@/components/common/DataPagination.vue';
import ConfirmDialog from '@/components/common/ConfirmDialog.vue';
import EmptyState from '@/components/common/EmptyState.vue';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardHeader } from '@/components/ui/card';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { Separator } from '@/components/ui/separator';

interface TopicMessage {
  partition: number;
  offset: number;
  key: string;
  value: string;
  timestamp: string;
}

const route = useRoute();
const router = useRouter();
const clusterId = computed(() => {
  const id = route.params.clusterId;
  return Array.isArray(id) ? parseInt(id[0], 10) : parseInt(id, 10);
});
const clusterName = computed(() => (route.query.clusterName as string) || '');
const { loading, setLoading } = useLoading(true);
const renderData = ref<KafkaTopic[]>([]);
const visible = ref(false);
const isEditTopic = ref(false);
const submitting = ref(false);
const consumerVisible = ref(false);
const partitions = ref<number[]>([]);
const messages = ref<TopicMessage[]>([]);
const deleteOpen = ref(false);
const deleting = ref(false);
const deleteTarget = ref<KafkaTopic | null>(null);

const searchForm = reactive({
  search: '',
});

const basePagination = {
  total: 0,
  current: 1,
  pageSize: 10,
};

const pagination = reactive({
  ...basePagination,
});

const form = reactive({
  name: '',
  partitions: 1,
  replicas: 1,
});

const consumerForm = reactive({
  name: '',
  partition: 0,
  offset: -1,
  count: 10,
  keyFilter: '',
  valueFilter: '',
});

const errors = reactive({
  name: '',
  partitions: '',
  replicas: '',
});

const consumerErrors = reactive({
  partition: '',
  offset: '',
  count: '',
});

const getErrorMessage = (err: unknown, fallback: string) => {
  const error = err as { response?: { data?: { message?: string } } };
  return error.response?.data?.message || fallback;
};

const fetchData = async () => {
  setLoading(true);
  try {
    const res = await queryTopicList(clusterId.value, {
      page: pagination.current,
      pageSize: pagination.pageSize,
      search: searchForm.search,
    });
    if (res.data.code === 0) {
      renderData.value = res.data.data.items;
      pagination.total = res.data.data.total;
    } else {
      toast.error(res.data.message || '获取主题列表失败');
    }
  } catch (err: any) {
    toast.error(err.response?.data?.message || '获取主题列表失败');
  } finally {
    setLoading(false);
  }
};

const search = () => {
  pagination.current = 1;
  fetchData();
};

const reset = () => {
  searchForm.search = '';
  pagination.current = 1;
  fetchData();
};

const onPageChange = (current: number) => {
  pagination.current = current;
  fetchData();
};

const onPageSizeChange = (pageSize: number) => {
  pagination.pageSize = pageSize;
  pagination.current = 1;
  fetchData();
};

const openForm = (record?: KafkaTopic) => {
  if (record) {
    isEditTopic.value = true;
    form.name = record.name;
    form.partitions = record.partitions;
  } else {
    isEditTopic.value = false;
    form.name = '';
    form.partitions = 1;
    form.replicas = 1;
  }
  errors.name = '';
  errors.partitions = '';
  errors.replicas = '';
  visible.value = true;
};

const closeForm = () => {
  isEditTopic.value = false;
  form.name = '';
  form.partitions = 1;
  form.replicas = 1;
  errors.name = '';
  errors.partitions = '';
  errors.replicas = '';
  visible.value = false;
};

const handleTopicDialogOpenChange = (open: boolean) => {
  if (open) {
    visible.value = true;
  } else {
    closeForm();
  }
};

const handlePartitionsChange = (value: string | number) => {
  const num = Number(value);
  if (Number.isFinite(num) && num >= 1) {
    form.partitions = num;
    errors.partitions = '';
  }
};

const handleReplicasChange = (value: string | number) => {
  const num = Number(value);
  if (Number.isFinite(num) && num >= 1) {
    form.replicas = num;
    errors.replicas = '';
  }
};

const validateForm = () => {
  errors.name = form.name ? '' : '请输入主题名称';
  errors.partitions = Number(form.partitions) >= 1 ? '' : '请输入分区数';
  errors.replicas = isEditTopic.value || Number(form.replicas) >= 1 ? '' : '请输入副本数';
  return !Object.values(errors).some(Boolean);
};

const handleSubmit = async () => {
  if (!validateForm()) return;

  submitting.value = true;
  try {
    if (isEditTopic.value) {
      await alterTopic(clusterId.value, form.name, {
        partitions: form.partitions,
      });
      toast.success('更新成功');
    } else {
      await createTopic(clusterId.value, {
        name: form.name,
        partitions: form.partitions,
        replicas: form.replicas,
      });
      toast.success('创建成功');
    }
    closeForm();
    fetchData();
  } catch (err) {
    toast.error(getErrorMessage(err, '操作失败'));
  } finally {
    submitting.value = false;
  }
};

const handleDelete = async (record: KafkaTopic) => {
  try {
    await deleteTopic(clusterId.value, record.name);
    toast.success('删除成功');
    fetchData();
  } catch (err) {
    toast.error(getErrorMessage(err, '删除失败'));
  }
};

const requestDelete = (record: KafkaTopic) => {
  deleteTarget.value = record;
  deleteOpen.value = true;
};

const confirmDelete = async () => {
  if (!deleteTarget.value) {
    deleteOpen.value = false;
    return;
  }

  deleting.value = true;
  try {
    await handleDelete(deleteTarget.value);
  } finally {
    deleting.value = false;
    deleteOpen.value = false;
    deleteTarget.value = null;
  }
};

const goToMessages = async (record: KafkaTopic) => {
  try {
    // 先获取分区信息
    const res = await getTopicPartitions(clusterId.value, record.name);
    if (res.data.code !== 0) {
      toast.error(res.data.message || '获取分区信息失败');
      return;
    }
    const partitionList = Array.isArray(res.data.data) ? res.data.data : [];
    const firstPartition = partitionList.length > 0 ? partitionList[0] : 0;

    // 跳转到消息列表页面
    router.push({
      name: 'KafkaMessage',
      params: {
        clusterId: clusterId.value,
        topicName: record.name,
      },
      query: {
        partition: firstPartition,
        offset: -1,
        clusterName: route.query.clusterName as string
      },
    });
  } catch (err) {
    toast.error(getErrorMessage(err, '获取分区信息失败'));
  }
};

const openConsumer = async (record: KafkaTopic) => {
  try {
    const res = await getTopicPartitions(clusterId.value, record.name);
    if (res.data.code !== 0) {
      toast.error(res.data.message || '获取分区信息失败');
      return;
    }
    const partitionList = Array.isArray(res.data.data) ? res.data.data : [];
    partitions.value = partitionList;
    consumerForm.name = record.name;
    consumerForm.partition = partitionList.length > 0 ? partitionList[0] : 0;
    consumerErrors.partition = '';
    consumerErrors.offset = '';
    consumerErrors.count = '';
    messages.value = [];
    consumerVisible.value = true;
  } catch (err) {
    toast.error(getErrorMessage(err, '获取分区信息失败'));
  }
};

const handleConsumerDialogOpenChange = (open: boolean) => {
  if (open) {
    consumerVisible.value = true;
  } else {
    closeConsumer();
  }
};

const handleConsumerPartitionChange = (value: AcceptableValue) => {
  if (typeof value !== 'string' && typeof value !== 'number' && typeof value !== 'bigint') return;
  const num = Number(value);
  consumerErrors.partition = '';
  if (Number.isFinite(num)) {
    consumerForm.partition = num;
  }
};

const handleConsumerOffsetChange = (value: string | number) => {
  const num = Number(value);
  consumerErrors.offset = '';
  if (value === '') {
    consumerForm.offset = -1;
  } else if (Number.isFinite(num)) {
    consumerForm.offset = num;
  }
};

const handleConsumerCountChange = (value: string | number) => {
  const num = Number(value);
  consumerErrors.count = '';
  if (Number.isFinite(num) && num >= 1) {
    consumerForm.count = Math.min(100, num);
  }
};

const closeConsumer = () => {
  consumerForm.name = '';
  consumerForm.partition = 0;
  consumerForm.offset = -1;
  consumerForm.count = 10;
  consumerForm.keyFilter = '';
  consumerForm.valueFilter = '';
  consumerErrors.partition = '';
  consumerErrors.offset = '';
  consumerErrors.count = '';
  messages.value = [];
  consumerVisible.value = false;
};

const validateConsumer = () => {
  consumerErrors.partition =
    consumerForm.partition === undefined || consumerForm.partition === null ? '请选择分区' : '';
  consumerErrors.offset =
    consumerForm.offset === undefined || consumerForm.offset === null ? '请输入偏移量' : '';
  consumerErrors.count =
    consumerForm.count === undefined || consumerForm.count === null ? '请输入消息数量' : '';
  return !Object.values(consumerErrors).some(Boolean);
};

const handleConsume = async () => {
  if (!validateConsumer()) return;

  try {
    // 跳转到消息列表页面
    router.push({
      name: 'KafkaMessage',
      params: {
        clusterId: clusterId.value,
        topicName: consumerForm.name,
      },
      query: {
        partition: consumerForm.partition,
        offset: consumerForm.offset,
      },
    });
    closeConsumer();
  } catch (err: any) {
    toast.error(err.response?.data?.message || '操作失败');
  }
};

// 返回集群管理页面
const handleBack = () => {
  router.push({
    name: 'KafkaCluster'
  });
};

fetchData();
</script>
