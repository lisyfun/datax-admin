<template>
  <div class="flex h-full min-h-0 flex-1 flex-col gap-5">
    <PageHeader title="集群管理" description="管理 Kafka 集群连接、安全协议与节点运行状态" class="shrink-0">
      <template #badge>
        <Badge v-if="pagination.total > 0" variant="neutral" class="tabular-nums">
          {{ pagination.total }} 个集群
        </Badge>
      </template>
      <template #actions>
        <Button variant="outline" :disabled="loading" @click="fetchData">
          <RefreshCw class="size-4" :class="loading ? 'animate-spin' : ''" />
          刷新
        </Button>
        <Button v-permission="'tools.kafka.cluster.create'" @click="openForm()">
          <Plus class="size-4" />
          新增集群
        </Button>
      </template>
    </PageHeader>

    <Card class="flex min-h-0 flex-1 flex-col gap-0 overflow-hidden py-0">
      <CardHeader
        class="flex shrink-0 flex-col gap-3 border-b border-border/70 py-3.5 sm:flex-row sm:items-center sm:justify-between"
      >
        <div class="flex flex-wrap items-center gap-2">
          <div class="relative w-full sm:w-60 lg:w-68">
            <Search
              class="pointer-events-none absolute left-2.5 top-1/2 size-4 -translate-y-1/2 text-muted-foreground"
            />
            <Input
              v-model="searchForm.search"
              placeholder="搜索集群名称..."
              class="pl-8 pr-8"
              @keyup.enter="search"
            />
            <button
              v-if="searchForm.search"
              type="button"
              class="absolute right-2 top-1/2 -translate-y-1/2 rounded-sm p-0.5 text-muted-foreground transition-colors hover:text-foreground"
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

        <div class="flex items-center gap-2 text-xs text-muted-foreground tabular-nums">
          <Loader2 v-if="loading" class="size-3.5 animate-spin" />
          <span>共 {{ pagination.total }} 个集群</span>
        </div>
      </CardHeader>

      <CardContent class="flex min-h-0 flex-1 flex-col p-0">
        <Table>
            <TableHeader>
              <TableRow>
                <TableHead>集群名称</TableHead>
                <TableHead class="w-[82px]">状态</TableHead>
                <TableHead>Broker 服务器</TableHead>
                <TableHead class="w-[72px] text-right">主题</TableHead>
                <TableHead class="w-[80px] text-right">Broker</TableHead>
                <TableHead class="w-[116px]">安全协议</TableHead>
                <TableHead class="w-[108px]">SASL 机制</TableHead>
                <TableHead class="w-[112px] text-right">操作</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow v-if="loading && renderData.length === 0">
                <TableCell :colspan="8" class="h-44 text-center">
                  <div class="flex flex-col items-center justify-center gap-2 py-8 text-muted-foreground">
                    <Loader2 class="size-5 animate-spin" />
                    <span class="text-xs">加载集群列表...</span>
                  </div>
                </TableCell>
              </TableRow>
              <TableRow v-else-if="renderData.length === 0">
                <TableCell :colspan="8" class="p-0">
                  <EmptyState
                    title="暂无 Kafka 集群"
                    :description="
                      searchForm.search
                        ? '没有匹配该名称的 Kafka 集群，请尝试其他关键词'
                        : '点击右上角「新增集群」配置 Broker 地址与安全认证信息'
                    "
                    compact
                  >
                    <template #icon>
                      <Server class="size-5 text-muted-foreground" />
                    </template>
                    <template v-if="searchForm.search" #action>
                      <Button variant="outline" size="sm" @click="reset">重置筛选</Button>
                    </template>
                  </EmptyState>
                </TableCell>
              </TableRow>
              <TableRow v-for="record in renderData" :key="record.id">
                <TableCell>
                  <Button
                    v-if="record.status"
                    variant="link"
                    class="group h-auto max-w-[140px] gap-1.5 p-0 font-medium text-foreground hover:text-primary xl:max-w-[164px] 2xl:max-w-[220px]"
                    @click="goToTopics(record)"
                  >
                    <Server class="size-3.5 shrink-0 text-primary" />
                    <span class="truncate" :title="record.name">{{ record.name }}</span>
                    <ArrowUpRight class="size-3 shrink-0 text-muted-foreground transition-transform group-hover:translate-x-0.5 group-hover:-translate-y-0.5 group-hover:text-primary" />
                  </Button>
                  <div
                    v-else
                    class="inline-flex max-w-[140px] items-center gap-1.5 font-medium text-muted-foreground xl:max-w-[164px] 2xl:max-w-[220px]"
                    title="集群当前不可用"
                  >
                    <ServerOff class="size-3.5 shrink-0" />
                    <span class="truncate">{{ record.name }}</span>
                  </div>
                </TableCell>
                <TableCell>
                  <Badge :variant="record.status ? 'success' : 'danger'">
                    <span
                      class="size-1.5 rounded-full"
                      :class="record.status ? 'bg-success' : 'bg-destructive'"
                    />
                    {{ record.status ? '正常' : '不可用' }}
                  </Badge>
                </TableCell>
                <TableCell>
                  <code
                    class="code-inline inline-block max-w-[136px] truncate align-middle tabular-nums xl:max-w-[164px] 2xl:max-w-[260px]"
                    :title="record.brokerServers"
                  >
                    {{ record.brokerServers }}
                  </code>
                </TableCell>
                <TableCell class="text-right">
                  <Badge variant="info" class="font-mono tabular-nums">
                    {{ record.topicCount || 0 }}
                  </Badge>
                </TableCell>
                <TableCell class="text-right">
                  <Badge variant="neutral" class="font-mono tabular-nums">
                    {{ record.brokerCount || 0 }}
                  </Badge>
                </TableCell>
                <TableCell>
                  <Badge variant="neutral" class="font-mono text-[11px]">
                    {{ record.securityProtocol }}
                  </Badge>
                </TableCell>
                <TableCell class="font-mono text-xs text-muted-foreground">
                  <span class="block max-w-[100px] truncate" :title="record.saslMechanism || '-'">
                    {{ record.saslMechanism || '-' }}
                  </span>
                </TableCell>
                <TableCell class="text-right">
                  <div class="flex items-center justify-end gap-0.5">
                    <Tooltip v-if="record.status">
                      <TooltipTrigger as-child>
                        <Button
                          variant="ghost"
                          size="icon-sm"
                          aria-label="查看主题"
                          @click="goToTopics(record)"
                        >
                          <Layers class="size-3.5" />
                        </Button>
                      </TooltipTrigger>
                      <TooltipContent side="top">管理主题</TooltipContent>
                    </Tooltip>
                    <Tooltip>
                      <TooltipTrigger as-child>
                        <Button
                          v-permission="'tools.kafka.cluster.update'"
                          variant="ghost"
                          size="icon-sm"
                          aria-label="编辑集群"
                          @click="openForm(record)"
                        >
                          <Pencil class="size-3.5" />
                        </Button>
                      </TooltipTrigger>
                      <TooltipContent side="top">编辑</TooltipContent>
                    </Tooltip>
                    <Tooltip>
                      <TooltipTrigger as-child>
                        <Button
                          v-permission="'tools.kafka.cluster.delete'"
                          variant="ghost"
                          size="icon-sm"
                          class="text-destructive hover:bg-destructive/10 hover:text-destructive"
                          aria-label="删除集群"
                          @click="requestDelete(record)"
                        >
                          <Trash2 class="size-3.5" />
                        </Button>
                      </TooltipTrigger>
                      <TooltipContent side="top">删除</TooltipContent>
                    </Tooltip>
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

    <Dialog :open="visible" @update:open="handleDialogOpenChange">
      <DialogContent class="flex max-h-[86dvh] flex-col gap-0 overflow-hidden p-0 sm:max-w-xl">
        <DialogHeader class="shrink-0 border-b border-border/70 px-6 py-4 pr-12">
          <DialogTitle>{{ form.id ? '编辑集群' : '新增集群' }}</DialogTitle>
          <DialogDescription>配置 Kafka 集群连接地址、安全协议与认证凭据</DialogDescription>
        </DialogHeader>

        <form class="flex min-h-0 flex-1 flex-col overflow-hidden" novalidate @submit.prevent="handleSubmit">
          <div class="min-h-0 flex-1 space-y-5 overflow-y-auto px-6 py-5">
            <!-- 基础连接 -->
            <section class="space-y-4">
              <h4 class="text-xs font-semibold tracking-wider text-muted-foreground uppercase">
                基础连接
              </h4>

              <div class="space-y-2">
                <Label for="cluster-name">
                  集群名称 <span class="text-destructive">*</span>
                </Label>
                <Input
                  id="cluster-name"
                  v-model="form.name"
                  placeholder="例如：prod-kafka-01"
                  :aria-invalid="!!errors.name"
                  @input="errors.name = ''"
                />
                <p v-if="errors.name" class="text-xs text-destructive">{{ errors.name }}</p>
              </div>

              <div class="space-y-2">
                <Label for="broker-servers">
                  Broker 服务器 <span class="text-destructive">*</span>
                </Label>
                <Input
                  id="broker-servers"
                  v-model="form.brokerServers"
                  placeholder="多个地址用逗号分隔，例如：10.0.0.1:9092,10.0.0.2:9092"
                  class="font-mono text-xs"
                  :aria-invalid="!!errors.brokerServers"
                  @input="errors.brokerServers = ''"
                />
                <p v-if="errors.brokerServers" class="text-xs text-destructive">
                  {{ errors.brokerServers }}
                </p>
              </div>

              <div class="space-y-2">
                <Label for="cluster-description">描述</Label>
                <Textarea
                  id="cluster-description"
                  v-model="form.description"
                  placeholder="记录集群所属环境或用途（可选）"
                  :rows="2"
                />
              </div>
            </section>

            <!-- 安全认证 -->
            <section class="space-y-4 border-t border-border/70 pt-4">
              <div class="flex items-center justify-between">
                <h4 class="text-xs font-semibold tracking-wider text-muted-foreground uppercase">
                  安全认证
                </h4>
                <span v-if="form.securityProtocol === 'PLAINTEXT'" class="text-[11px] text-muted-foreground">
                  PLAINTEXT 模式无需认证凭据
                </span>
              </div>

              <div class="grid gap-4 sm:grid-cols-2">
                <div class="space-y-2">
                  <Label for="security-protocol">
                    安全协议 <span class="text-destructive">*</span>
                  </Label>
                  <Select v-model="form.securityProtocol">
                    <SelectTrigger id="security-protocol" class="w-full font-mono text-xs">
                      <SelectValue placeholder="请选择安全协议" />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem value="PLAINTEXT">PLAINTEXT</SelectItem>
                      <SelectItem value="SASL_PLAINTEXT">SASL_PLAINTEXT</SelectItem>
                      <SelectItem value="SSL">SSL</SelectItem>
                      <SelectItem value="SASL_SSL">SASL_SSL</SelectItem>
                    </SelectContent>
                  </Select>
                  <p v-if="errors.securityProtocol" class="text-xs text-destructive">
                    {{ errors.securityProtocol }}
                  </p>
                </div>

                <div class="space-y-2">
                  <Label for="sasl-mechanism">SASL 机制</Label>
                  <Select
                    v-model="form.saslMechanism"
                    :disabled="form.securityProtocol === 'PLAINTEXT'"
                  >
                    <SelectTrigger id="sasl-mechanism" class="w-full font-mono text-xs">
                      <SelectValue placeholder="请选择 SASL 机制" />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem value="PLAIN">PLAIN</SelectItem>
                      <SelectItem value="SCRAM-SHA-256">SCRAM-SHA-256</SelectItem>
                      <SelectItem value="SCRAM-SHA-512">SCRAM-SHA-512</SelectItem>
                    </SelectContent>
                  </Select>
                  <p v-if="errors.saslMechanism" class="text-xs text-destructive">
                    {{ errors.saslMechanism }}
                  </p>
                </div>
              </div>

              <div
                class="grid gap-4 transition-opacity sm:grid-cols-2"
                :class="form.securityProtocol === 'PLAINTEXT' ? 'opacity-60' : ''"
              >
                <div class="space-y-2">
                  <Label for="cluster-username">用户名</Label>
                  <Input
                    id="cluster-username"
                    v-model="form.username"
                    placeholder="请输入用户名"
                    :disabled="form.securityProtocol === 'PLAINTEXT'"
                    :aria-invalid="!!errors.username"
                    @input="errors.username = ''"
                  />
                  <p v-if="errors.username" class="text-xs text-destructive">{{ errors.username }}</p>
                </div>

                <div class="space-y-2">
                  <Label for="cluster-password">密码</Label>
                  <div class="relative">
                    <Input
                      id="cluster-password"
                      v-model="form.password"
                      :type="showPassword ? 'text' : 'password'"
                      placeholder="请输入密码"
                      class="pr-10"
                      :disabled="form.securityProtocol === 'PLAINTEXT'"
                      :aria-invalid="!!errors.password"
                      @input="errors.password = ''"
                    />
                    <button
                      type="button"
                      class="absolute right-1.5 top-1/2 flex size-7 -translate-y-1/2 items-center justify-center rounded-md text-muted-foreground transition-colors hover:bg-muted hover:text-foreground disabled:pointer-events-none disabled:opacity-50"
                      :disabled="form.securityProtocol === 'PLAINTEXT'"
                      :aria-label="showPassword ? '隐藏密码' : '显示密码'"
                      @click="showPassword = !showPassword"
                    >
                      <EyeOff v-if="showPassword" class="size-4" />
                      <Eye v-else class="size-4" />
                    </button>
                  </div>
                  <p v-if="errors.password" class="text-xs text-destructive">{{ errors.password }}</p>
                </div>
              </div>
            </section>

            <div
              class="flex items-center justify-between gap-4 rounded-lg border border-border/80 bg-surface-subtle p-3.5"
            >
              <div class="space-y-0.5">
                <Label for="cluster-status">启用集群</Label>
                <p class="text-xs text-muted-foreground">
                  关闭后该集群不可用于主题管理与消息消费操作
                </p>
              </div>
              <Switch id="cluster-status" v-model="form.status" />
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

    <ConfirmDialog
      v-model:open="deleteOpen"
      title="删除集群"
      :description="`确定要删除集群「${deleteTarget?.name ?? ''}」吗？`"
      confirm-text="删除"
      destructive
      :loading="deleting"
      @confirm="confirmDelete"
    />
  </div>
</template>

<script lang="ts" setup>
import { ref, reactive, watch } from 'vue';
import { useRouter } from 'vue-router';
import { toast } from 'vue-sonner';
import {
  ArrowUpRight,
  Eye,
  EyeOff,
  Layers,
  Loader2,
  Pencil,
  Plus,
  RefreshCw,
  RotateCcw,
  Search,
  Server,
  ServerOff,
  Trash2,
  XIcon,
} from '@lucide/vue';
import useLoading from '@/hooks/loading';
import { queryClusterList, createCluster, updateCluster, deleteCluster } from '@/api/kafka';
import PageHeader from '@/components/common/PageHeader.vue';
import DataPagination from '@/components/common/DataPagination.vue';
import ConfirmDialog from '@/components/common/ConfirmDialog.vue';
import EmptyState from '@/components/common/EmptyState.vue';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Textarea } from '@/components/ui/textarea';
import { Label } from '@/components/ui/label';
import { Badge } from '@/components/ui/badge';
import { Switch } from '@/components/ui/switch';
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
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip';

interface KafkaCluster {
  id: number;
  name: string;
  brokerServers: string;
  securityProtocol: string;
  saslMechanism: string;
  username: string;
  password: string;
  description: string;
  topicCount: number;
  brokerCount: number;
  consumerGroupCount: number;
  status: boolean;
}

interface SearchForm {
  search: string;
}

interface Pagination {
  total: number;
  current: number;
  pageSize: number;
}

const router = useRouter();
const { loading, setLoading } = useLoading(true);
const renderData = ref<KafkaCluster[]>([]);
const visible = ref(false);
const submitting = ref(false);
const showPassword = ref(false);
const deleteOpen = ref(false);
const deleting = ref(false);
const deleteTarget = ref<KafkaCluster | null>(null);

const searchForm = reactive<SearchForm>({
  search: '',
});

const basePagination: Pagination = {
  total: 0,
  current: 1,
  pageSize: 10,
};

const pagination = reactive<Pagination>({
  ...basePagination,
});

const form = reactive<KafkaCluster>({
  id: 0,
  name: '',
  brokerServers: '',
  securityProtocol: 'PLAINTEXT',
  saslMechanism: 'PLAIN',
  username: '',
  password: '',
  description: '',
  topicCount: 0,
  brokerCount: 0,
  consumerGroupCount: 0,
  status: true,
});

const errors = reactive({
  name: '',
  brokerServers: '',
  securityProtocol: '',
  saslMechanism: '',
  username: '',
  password: '',
});

const fetchData = async () => {
  setLoading(true);
  try {
    const res = await queryClusterList({
      page: pagination.current,
      pageSize: pagination.pageSize,
      search: searchForm.search,
    });
    if (res.data.code === 0) {
      renderData.value = res.data.data.items;
      pagination.total = res.data.data.total;
    } else {
      toast.error(res.data.message);
    }
  } catch (err) {
    toast.error('获取数据失败');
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
  pagination.current = 1;
  pagination.pageSize = pageSize;
  fetchData();
};

const openForm = (record?: KafkaCluster) => {
  if (record) {
    Object.assign(form, record);
  }
  showPassword.value = false;
  visible.value = true;
};

const closeForm = () => {
  form.id = 0;
  form.name = '';
  form.brokerServers = '';
  form.securityProtocol = 'PLAINTEXT';
  form.saslMechanism = 'PLAIN';
  form.username = '';
  form.password = '';
  form.description = '';
  form.topicCount = 0;
  form.brokerCount = 0;
  form.consumerGroupCount = 0;
  form.status = true;
  errors.name = '';
  errors.brokerServers = '';
  errors.securityProtocol = '';
  errors.saslMechanism = '';
  errors.username = '';
  errors.password = '';
  showPassword.value = false;
  visible.value = false;
};

const handleDialogOpenChange = (open: boolean) => {
  if (open) {
    visible.value = true;
  } else {
    closeForm();
  }
};

const validateForm = () => {
  const needAuth = form.securityProtocol !== 'PLAINTEXT';

  errors.name = form.name ? '' : '请输入集群名称';
  errors.brokerServers = form.brokerServers ? '' : '请输入 Broker 服务器地址';
  errors.securityProtocol = form.securityProtocol ? '' : '请选择安全协议';
  errors.saslMechanism = needAuth && !form.saslMechanism ? '请选择 SASL 机制' : '';
  errors.username = needAuth && !form.username ? '请输入用户名' : '';
  errors.password = needAuth && !form.password ? '请输入密码' : '';

  return !Object.values(errors).some(Boolean);
};

const handleSubmit = async () => {
  if (!validateForm()) return;

  submitting.value = true;
  try {
    if (form.id) {
      await updateCluster(form);
      toast.success('更新成功');
    } else {
      await createCluster(form);
      toast.success('创建成功');
    }
    closeForm();
    fetchData();
  } catch (err: any) {
    toast.error(err.response?.data?.message || '操作失败');
  } finally {
    submitting.value = false;
  }
};

const handleDelete = async (record: KafkaCluster) => {
  try {
    await deleteCluster(record.id);
    toast.success('删除成功');
    fetchData();
  } catch (err: any) {
    toast.error(err.response?.data?.message || '删除失败');
  }
};

const requestDelete = (record: KafkaCluster) => {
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

const goToTopics = (record: KafkaCluster) => {
  router.push({
    name: 'KafkaTopic',
    params: { clusterId: record.id },
    query: { clusterName: record.name }
  });
};

// 监听安全协议变更
watch(() => form.securityProtocol, (newValue) => {
  // 清除相关字段的校验错误
  errors.saslMechanism = '';
  errors.username = '';
  errors.password = '';

  // 如果切换到 PLAINTEXT，清空认证相关字段
  if (newValue === 'PLAINTEXT') {
    form.saslMechanism = '';
    form.username = '';
    form.password = '';
  }
});

fetchData();
</script>
