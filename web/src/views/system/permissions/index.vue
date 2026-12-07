<template>
  <div class="flex min-h-0 flex-1 flex-col gap-4">
    <PageHeader title="权限管理" description="维护菜单与按钮权限、层级关系与访问路径">
      <template #badge>
        <Badge variant="neutral" class="tabular-nums">{{ displayedPermissions.length }} 项权限</Badge>
      </template>
      <template #actions>
        <Button v-permission="'system.permissions.create'" @click="() => handleAdd()">
          <Plus class="size-4" />
          新增权限
        </Button>
      </template>
    </PageHeader>

    <Card class="flex min-h-0 flex-1 flex-col gap-0 py-0">
      <CardHeader
        class="flex shrink-0 flex-row flex-wrap items-center justify-between gap-3 border-b border-border-strong/75 bg-table-header py-3"
      >
        <div class="flex w-full flex-wrap items-center gap-2 sm:w-auto">
          <div class="relative w-full sm:w-64 lg:w-72">
            <Search
              class="pointer-events-none absolute left-2.5 top-1/2 size-4 -translate-y-1/2 text-muted-foreground"
            />
            <Input
              v-model="searchKeyword"
              class="pl-8 pr-8"
              placeholder="筛选权限名称、编码或路径…"
              @keyup.enter="handleSearch"
            />
            <button
              v-if="searchKeyword"
              type="button"
              class="absolute right-1.5 top-1/2 flex size-6 -translate-y-1/2 items-center justify-center rounded-none text-muted-foreground transition-colors hover:bg-muted hover:text-foreground"
              aria-label="清空搜索"
              @click="searchKeyword = ''"
            >
              <X class="size-3.5" />
            </button>
          </div>

          <Select v-model="typeFilter">
            <SelectTrigger class="w-[116px]">
              <SelectValue placeholder="全部类型" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="all">全部类型</SelectItem>
              <SelectItem value="menu">仅菜单</SelectItem>
              <SelectItem value="button">仅按钮</SelectItem>
            </SelectContent>
          </Select>

          <Button variant="outline" @click="handleSearch">
            <RefreshCw class="size-3.5" :class="loading && 'animate-spin'" />
            刷新
          </Button>
        </div>

        <span class="brutalist-telemetry text-muted-foreground">
          显示 {{ displayedPermissions.length }} / 共 {{ flatPermissions.length }} 项
        </span>
      </CardHeader>

      <CardContent class="flex min-h-0 flex-1 flex-col overflow-hidden p-0">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead class="pl-4">权限名称</TableHead>
              <TableHead>权限编码</TableHead>
              <TableHead class="w-16 text-center">类型</TableHead>
              <TableHead>路由 / 组件</TableHead>
              <TableHead class="w-14 text-center">排序</TableHead>
              <TableHead class="w-16 text-center">状态</TableHead>
              <TableHead v-if="showMenuFields" class="w-16 text-center">隐藏</TableHead>
              <TableHead v-if="showMenuFields" class="w-16 text-center">缓存</TableHead>
              <TableHead class="w-[96px] pr-4 text-right">操作</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-if="loading">
              <TableCell :colspan="columnCount" class="h-32 text-center">
                <div class="flex items-center justify-center gap-2 text-xs text-muted-foreground">
                  <Loader2 class="size-4 animate-spin text-primary" />
                  正在加载权限树…
                </div>
              </TableCell>
            </TableRow>
            <template v-else>
              <TableRow v-for="row in displayedPermissions" :key="row.item.id">
                <TableCell class="pl-4">
                  <div
                    class="flex items-center gap-1.5"
                    :style="{ paddingLeft: `${row.depth * 1}rem` }"
                  >
                    <span
                      v-if="row.depth > 0"
                      class="inline-block h-3.5 w-2.5 shrink-0 rounded-none border-b border-l border-border-strong/70"
                    />
                    <Folder
                      v-if="row.item.type === 'menu'"
                      class="size-3.5 shrink-0 text-info"
                    />
                    <MousePointerClick
                      v-else
                      class="size-3.5 shrink-0 text-success"
                    />
                    <span
                      class="truncate"
                      :class="
                        row.depth === 0
                          ? 'font-medium text-foreground'
                          : 'text-foreground/90'
                      "
                    >
                      {{ row.item.name }}
                    </span>
                  </div>
                </TableCell>
                <TableCell>
                  <span class="code-inline">{{ row.item.code }}</span>
                </TableCell>
                <TableCell class="text-center">
                  <Badge :variant="row.item.type === 'menu' ? 'info' : 'success'">
                    {{ row.item.type === 'menu' ? '菜单' : '按钮' }}
                  </Badge>
                </TableCell>
                <TableCell class="max-w-[230px]">
                  <div v-if="row.item.is_external === 1" class="flex items-center gap-1.5">
                    <Badge variant="warning" class="shrink-0">外链</Badge>
                    <span
                      class="truncate font-mono text-xs text-muted-foreground"
                      :title="row.item.external_url"
                    >
                      {{ row.item.external_url }}
                    </span>
                  </div>
                  <div v-else-if="row.item.path || row.item.component" class="min-w-0 space-y-0.5">
                    <div
                      v-if="row.item.path"
                      class="truncate font-mono text-xs text-foreground/85"
                      :title="row.item.path"
                    >
                      {{ row.item.path }}
                    </div>
                    <div
                      v-if="row.item.component"
                      class="truncate font-mono text-[11px] text-muted-foreground"
                      :title="row.item.component"
                    >
                      {{ row.item.component }}
                    </div>
                  </div>
                  <span v-else class="text-muted-foreground">-</span>
                </TableCell>
                <TableCell class="text-center font-mono text-xs text-muted-foreground tabular-nums">
                  {{ row.item.sort }}
                </TableCell>
                <TableCell class="text-center">
                  <Switch
                    :model-value="row.item.status === 1"
                    @update:model-value="(value) => handleStatusChange(row.item, Boolean(value))"
                  />
                </TableCell>
                <TableCell v-if="showMenuFields" class="text-center">
                  <Switch
                    :model-value="row.item.hidden === 1"
                    @update:model-value="(value) => handleHiddenChange(row.item, Boolean(value))"
                  />
                </TableCell>
                <TableCell v-if="showMenuFields" class="text-center">
                  <Switch
                    :model-value="row.item.cache === 1"
                    @update:model-value="(value) => handleCacheChange(row.item, Boolean(value))"
                  />
                </TableCell>
                <TableCell class="pr-4">
                  <div class="flex items-center justify-end gap-0.5">
                    <Button
                      v-permission="'system.permissions.create'"
                      variant="ghost"
                      size="icon-xs"
                      title="新增子权限"
                      aria-label="新增子权限"
                      @click="() => handleAdd(row.item)"
                    >
                      <Plus class="size-3.5" />
                    </Button>
                    <Button
                      v-permission="'system.permissions.update'"
                      variant="ghost"
                      size="icon-xs"
                      title="编辑"
                      aria-label="编辑"
                      @click="() => handleEdit(row.item)"
                    >
                      <Pencil class="size-3.5" />
                    </Button>
                    <Button
                      v-permission="'system.permissions.delete'"
                      variant="ghost"
                      size="icon-xs"
                      class="text-destructive hover:bg-destructive/10 hover:text-destructive"
                      title="删除"
                      aria-label="删除"
                      @click="() => handleDelete(row.item)"
                    >
                      <Trash2 class="size-3.5" />
                    </Button>
                  </div>
                </TableCell>
              </TableRow>

              <TableRow v-if="!displayedPermissions.length">
                <TableCell :colspan="columnCount" class="p-0">
                  <EmptyState
                    compact
                    title="暂无权限数据"
                    description="当前筛选条件下没有匹配的权限节点。"
                  />
                </TableCell>
              </TableRow>
            </template>
          </TableBody>
        </Table>
      </CardContent>
    </Card>

    <!-- 权限表单对话框（固定头尾 + 内部滚动） -->
    <Dialog :open="showPermissionForm" @update:open="handlePermissionFormOpenChange">
      <DialogContent class="flex max-h-[85dvh] flex-col gap-0 overflow-hidden p-0 sm:max-w-2xl">
        <DialogHeader class="shrink-0 border-b border-border-strong/75 bg-table-header px-5 py-4">
          <DialogTitle>{{ isEdit ? '编辑权限' : '新增权限' }}</DialogTitle>
          <DialogDescription>配置权限类型、层级关系与路由访问参数</DialogDescription>
        </DialogHeader>

        <div class="min-h-0 flex-1 overflow-y-auto px-5 py-4">
          <form class="space-y-5" novalidate @submit.prevent="handlePermissionFormSubmit">
            <!-- 基础信息 -->
            <div class="space-y-4">
              <div class="grid gap-4 sm:grid-cols-2">
                <div class="space-y-1.5">
                  <Label for="permission-name">权限名称 <span class="text-destructive">*</span></Label>
                  <Input
                    id="permission-name"
                    v-model="formData.name"
                    placeholder="请输入权限名称"
                    :aria-invalid="!!formErrors.name"
                    @input="formErrors.name = ''"
                  />
                  <p v-if="formErrors.name" role="alert" class="text-xs text-destructive">
                    {{ formErrors.name }}
                  </p>
                </div>

                <div class="space-y-1.5">
                  <Label for="permission-code">权限编码 <span class="text-destructive">*</span></Label>
                  <Input
                    id="permission-code"
                    v-model="formData.code"
                    class="font-mono text-xs"
                    placeholder="如：system_users"
                    :disabled="isEdit"
                    :aria-invalid="!!formErrors.code"
                    @input="formErrors.code = ''"
                  />
                  <p v-if="formErrors.code" role="alert" class="text-xs text-destructive">
                    {{ formErrors.code }}
                  </p>
                </div>
              </div>

              <div class="grid gap-4 sm:grid-cols-2">
                <div class="space-y-1.5">
                  <Label>权限类型</Label>
                  <RadioGroup v-model="typeModel" class="flex h-8 items-center gap-6">
                    <div class="flex items-center gap-2">
                      <RadioGroupItem id="permission-type-menu" value="menu" />
                      <Label for="permission-type-menu" class="cursor-pointer font-normal">菜单</Label>
                    </div>
                    <div class="flex items-center gap-2">
                      <RadioGroupItem id="permission-type-button" value="button" />
                      <Label for="permission-type-button" class="cursor-pointer font-normal">按钮</Label>
                    </div>
                  </RadioGroup>
                </div>

                <div class="space-y-1.5">
                  <Label>上级权限</Label>
                  <Select v-model="parentIdModel">
                    <SelectTrigger class="w-full">
                      <SelectValue placeholder="请选择上级权限" />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem value="root">无（顶级权限）</SelectItem>
                      <SelectItem
                        v-for="option in parentOptions"
                        :key="option.item.id"
                        :value="`${option.item.id}`"
                      >
                        {{ '— '.repeat(option.depth) }}{{ option.item.name }}
                      </SelectItem>
                    </SelectContent>
                  </Select>
                </div>
              </div>

              <div class="grid gap-4 sm:grid-cols-2">
                <div class="space-y-1.5">
                  <Label for="permission-sort">排序权重</Label>
                  <Input
                    id="permission-sort"
                    :model-value="formData.sort"
                    type="number"
                    min="0"
                    class="tabular-nums"
                    placeholder="数值越小越靠前"
                    :aria-invalid="!!formErrors.sort"
                    @update:model-value="(value) => (formData.sort = Number(value) || 0)"
                  />
                  <p v-if="formErrors.sort" role="alert" class="text-xs text-destructive">
                    {{ formErrors.sort }}
                  </p>
                </div>

                <div v-if="formData.type === 'menu'" class="space-y-1.5">
                  <Label for="permission-icon">菜单图标</Label>
                  <Input
                    id="permission-icon"
                    v-model="formData.icon"
                    class="font-mono text-xs"
                    placeholder="请输入图标类名"
                  />
                </div>
              </div>
            </div>

            <!-- 菜单路由配置 -->
            <template v-if="formData.type === 'menu'">
              <div class="space-y-4 border-t border-border-strong/60 pt-4">
                <div class="brutalist-kicker">路由与跳转配置</div>

                <div class="space-y-1.5">
                  <Label>链接类型</Label>
                  <RadioGroup v-model="isExternalModel" class="flex items-center gap-6">
                    <div class="flex items-center gap-2">
                      <RadioGroupItem id="permission-external-no" value="0" />
                      <Label for="permission-external-no" class="cursor-pointer font-normal">
                        内部路由
                      </Label>
                    </div>
                    <div class="flex items-center gap-2">
                      <RadioGroupItem id="permission-external-yes" value="1" />
                      <Label for="permission-external-yes" class="cursor-pointer font-normal">
                        外部链接
                      </Label>
                    </div>
                  </RadioGroup>
                </div>

                <div v-if="formData.is_external === 0" class="grid gap-4 sm:grid-cols-2">
                  <div class="space-y-1.5">
                    <Label for="permission-path">路由路径</Label>
                    <Input
                      id="permission-path"
                      v-model="formData.path"
                      class="font-mono text-xs"
                      placeholder="例如：/system/users"
                      :aria-invalid="!!formErrors.path"
                      @input="formErrors.path = ''"
                    />
                    <p v-if="formErrors.path" role="alert" class="text-xs text-destructive">
                      {{ formErrors.path }}
                    </p>
                  </div>

                  <div class="space-y-1.5">
                    <Label for="permission-component">组件路径</Label>
                    <Input
                      id="permission-component"
                      v-model="formData.component"
                      class="font-mono text-xs"
                      placeholder="例如：views/system/user/index"
                    />
                  </div>
                </div>

                <div v-if="formData.is_external === 1" class="space-y-4">
                  <div class="space-y-1.5">
                    <Label for="permission-external-url">
                      外部链接地址 <span class="text-destructive">*</span>
                    </Label>
                    <Input
                      id="permission-external-url"
                      v-model="formData.external_url"
                      class="font-mono text-xs"
                      placeholder="https://example.com"
                      :aria-invalid="!!formErrors.external_url"
                      @input="formErrors.external_url = ''"
                    />
                    <p v-if="formErrors.external_url" role="alert" class="text-xs text-destructive">
                      {{ formErrors.external_url }}
                    </p>
                  </div>

                  <div class="space-y-1.5">
                    <Label>打开方式</Label>
                    <RadioGroup v-model="openTypeModel" class="flex flex-wrap items-center gap-6">
                      <div class="flex items-center gap-2">
                        <RadioGroupItem id="permission-open-embed" value="0" />
                        <Label for="permission-open-embed" class="cursor-pointer font-normal">
                          内嵌（当前页 iframe 显示）
                        </Label>
                      </div>
                      <div class="flex items-center gap-2">
                        <RadioGroupItem id="permission-open-window" value="1" />
                        <Label for="permission-open-window" class="cursor-pointer font-normal">
                          新窗口（新标签页打开）
                        </Label>
                      </div>
                    </RadioGroup>
                  </div>
                </div>
              </div>

              <!-- 菜单显示选项 -->
              <div class="grid gap-4 border-t border-border-strong/60 pt-4 sm:grid-cols-2">
                <div class="space-y-1.5">
                  <Label>侧边栏显示</Label>
                  <RadioGroup v-model="hiddenModel" class="flex items-center gap-6">
                    <div class="flex items-center gap-2">
                      <RadioGroupItem id="permission-hidden-no" value="0" />
                      <Label for="permission-hidden-no" class="cursor-pointer font-normal">显示</Label>
                    </div>
                    <div class="flex items-center gap-2">
                      <RadioGroupItem id="permission-hidden-yes" value="1" />
                      <Label for="permission-hidden-yes" class="cursor-pointer font-normal">隐藏</Label>
                    </div>
                  </RadioGroup>
                </div>

                <div class="space-y-1.5">
                  <Label>页面缓存</Label>
                  <RadioGroup v-model="cacheModel" class="flex items-center gap-6">
                    <div class="flex items-center gap-2">
                      <RadioGroupItem id="permission-cache-yes" value="1" />
                      <Label for="permission-cache-yes" class="cursor-pointer font-normal">缓存</Label>
                    </div>
                    <div class="flex items-center gap-2">
                      <RadioGroupItem id="permission-cache-no" value="0" />
                      <Label for="permission-cache-no" class="cursor-pointer font-normal">不缓存</Label>
                    </div>
                  </RadioGroup>
                </div>
              </div>
            </template>
          </form>
        </div>

        <DialogFooter class="m-0 px-5 py-3.5">
          <Button variant="outline" :disabled="submitting" @click="handlePermissionFormCancel">
            取消
          </Button>
          <Button :disabled="submitting" @click="handlePermissionFormSubmit">
            <Loader2 v-if="submitting" class="size-4 animate-spin" />
            确定
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <ConfirmDialog
      v-model:open="showDeleteConfirm"
      title="删除权限"
      :description="deleteTarget ? `确定要删除权限「${deleteTarget.name}」吗？删除后不可恢复！` : '确定要删除该权限吗？删除后不可恢复！'"
      confirm-text="删除"
      destructive
      :loading="deleteLoading"
      @confirm="confirmDelete"
    />
  </div>
</template>

<script lang="ts" setup>
import { ref, reactive, computed, onMounted } from 'vue';
import { toast } from 'vue-sonner';
import {
  Plus,
  Pencil,
  Trash2,
  Search,
  Loader2,
  Folder,
  MousePointerClick,
  RefreshCw,
  X,
} from '@lucide/vue';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Switch } from '@/components/ui/switch';
import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardHeader } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import PageHeader from '@/components/common/PageHeader.vue';
import ConfirmDialog from '@/components/common/ConfirmDialog.vue';
import EmptyState from '@/components/common/EmptyState.vue';
import { PermissionInfo } from '@/types/permission';
import * as permissionApi from '@/api/permission';
import { useMenuStore } from '@/stores/menu';
import { usePermissionStore } from '@/stores/permission';

// 表格数据
const permissions = ref<PermissionInfo[]>([]);
const loading = ref(false);
const submitting = ref(false);

// 表单相关
const isEdit = ref(false);
const showPermissionForm = ref(false);
const formData = reactive({
  id: 0,
  name: '',
  code: '',
  type: 'menu' as 'menu' | 'button',
  parent_id: undefined as number | undefined,
  path: '',
  component: '',
  icon: '',
  sort: 0,
  hidden: 0,
  cache: 1,
  is_external: 0,
  external_url: '',
  open_type: 1,
});

const formErrors = reactive({
  name: '',
  code: '',
  path: '',
  sort: '',
  external_url: '',
});

// 删除确认
const showDeleteConfirm = ref(false);
const deleteTarget = ref<PermissionInfo | null>(null);
const deleteLoading = ref(false);

// 搜索与类型筛选
const searchKeyword = ref('');
const typeFilter = ref('all');

// 控制菜单字段显示
const showMenuFields = ref(true);

// 菜单store
const menuStore = useMenuStore();
const permissionStore = usePermissionStore();

// 递归扁平化权限树，附带缩进层级
const flattenPermissions = (
  items: PermissionInfo[],
  depth = 0
): Array<{ item: PermissionInfo; depth: number }> => {
  return items.flatMap((item) => [
    { item, depth },
    ...flattenPermissions(item.children || [], depth + 1),
  ]);
};

const flatPermissions = computed(() => flattenPermissions(permissions.value));

const displayedPermissions = computed(() => {
  const kw = searchKeyword.value.trim().toLowerCase();
  return flatPermissions.value.filter(({ item }) => {
    const typeOk = typeFilter.value === 'all' || item.type === typeFilter.value;
    if (!typeOk) return false;
    if (!kw) return true;
    return (
      item.name.toLowerCase().includes(kw) ||
      item.code.toLowerCase().includes(kw) ||
      (item.path || '').toLowerCase().includes(kw)
    );
  });
});

const columnCount = computed(() => (showMenuFields.value ? 9 : 7));

const findPermission = (items: PermissionInfo[], id: number): PermissionInfo | undefined => {
  for (const item of items) {
    if (item.id === id) return item;
    const found = findPermission(item.children || [], id);
    if (found) return found;
  }
  return undefined;
};

const collectPermissionIds = (item: PermissionInfo): number[] => {
  return [item.id, ...(item.children || []).flatMap((child) => collectPermissionIds(child))];
};

// 上级权限下拉选项，编辑时排除自身及其子节点
const parentOptions = computed(() => {
  const excluded = new Set<number>();
  if (isEdit.value) {
    const current = findPermission(permissions.value, formData.id);
    if (current) collectPermissionIds(current).forEach((id) => excluded.add(id));
  }
  return flatPermissions.value.filter(({ item }) => !excluded.has(item.id));
});

// 表单值转换
const typeModel = computed({
  get: () => formData.type,
  set: (value: string) => {
    formData.type = value === 'button' ? 'button' : 'menu';
  },
});

const parentIdModel = computed({
  get: () => (formData.parent_id ? `${formData.parent_id}` : 'root'),
  set: (value: string) => {
    formData.parent_id = value === 'root' ? undefined : Number(value);
  },
});

const isExternalModel = computed({
  get: () => `${formData.is_external ?? 0}`,
  set: (value: string) => {
    formData.is_external = Number(value);
  },
});

const openTypeModel = computed({
  get: () => `${formData.open_type ?? 1}`,
  set: (value: string) => {
    formData.open_type = Number(value);
  },
});

const hiddenModel = computed({
  get: () => `${formData.hidden}`,
  set: (value: string) => {
    formData.hidden = Number(value);
  },
});

const cacheModel = computed({
  get: () => `${formData.cache}`,
  set: (value: string) => {
    formData.cache = Number(value);
  },
});

// 重新加载菜单和权限的辅助函数
const refreshUserMenus = async () => {
  try {
    await menuStore.fetchUserMenus();
  } catch (error) {
    console.error('刷新用户菜单失败:', error);
  }
};

const refreshUserPermissions = async () => {
  try {
    await permissionStore.getUserPermissions();
  } catch (error) {
    console.error('刷新用户权限失败:', error);
  }
};

// 搜索/刷新处理函数
const handleSearch = () => {
  fetchPermissions();
};

// 获取权限列表
const fetchPermissions = async () => {
  try {
    loading.value = true;
    const response = await permissionApi.getPermissionTree();
    permissions.value = response.data.list;
  } catch {
    toast.error('获取权限列表失败');
  } finally {
    loading.value = false;
  }
};

const handleAdd = (parent?: PermissionInfo) => {
  isEdit.value = false;
  formData.id = 0;
  formData.name = '';
  formData.code = '';
  formData.type = 'menu';
  formData.parent_id = parent?.id;
  formData.path = '';
  formData.component = '';
  formData.icon = '';
  formData.sort = 0;
  formData.hidden = 0;
  formData.cache = 1;
  formData.is_external = 0;
  formData.external_url = '';
  formData.open_type = 1;
  formErrors.name = '';
  formErrors.code = '';
  formErrors.path = '';
  formErrors.sort = '';
  formErrors.external_url = '';
  showPermissionForm.value = true;
};

const handleStatusChange = async (record: PermissionInfo, value: boolean) => {
  try {
    await permissionApi.updatePermission(record.id, {
      name: record.name,
      type: record.type,
      status: value ? 1 : 0,
      parent_id: record.parent_id,
      path: record.path,
      component: record.component,
      icon: record.icon,
      sort: record.sort,
      hidden: record.hidden,
      cache: record.cache,
      is_external: record.is_external,
      external_url: record.external_url,
      open_type: record.open_type,
    });
    toast.success('状态更新成功');
    await fetchPermissions();
    if (record.type === 'menu') {
      await refreshUserMenus();
    } else if (record.type === 'button') {
      await refreshUserPermissions();
    }
  } catch {
    toast.error('状态更新失败');
  }
};

const handleHiddenChange = async (record: PermissionInfo, value: boolean) => {
  try {
    await permissionApi.updatePermission(record.id, {
      name: record.name,
      type: record.type,
      status: record.status,
      parent_id: record.parent_id,
      path: record.path,
      component: record.component,
      icon: record.icon,
      sort: record.sort,
      hidden: value ? 1 : 0,
      cache: record.cache,
      is_external: record.is_external,
      external_url: record.external_url,
      open_type: record.open_type,
    });
    toast.success('隐藏状态更新成功');
    await fetchPermissions();
    if (record.type === 'menu') {
      await refreshUserMenus();
    } else if (record.type === 'button') {
      await refreshUserPermissions();
    }
  } catch {
    toast.error('隐藏状态更新失败');
  }
};

const handleCacheChange = async (record: PermissionInfo, value: boolean) => {
  try {
    await permissionApi.updatePermission(record.id, {
      name: record.name,
      type: record.type,
      status: record.status,
      parent_id: record.parent_id,
      path: record.path,
      component: record.component,
      icon: record.icon,
      sort: record.sort,
      hidden: record.hidden,
      cache: value ? 1 : 0,
      is_external: record.is_external,
      external_url: record.external_url,
      open_type: record.open_type,
    });
    toast.success('缓存状态更新成功');
    await fetchPermissions();
    if (record.type === 'menu') {
      await refreshUserMenus();
    } else if (record.type === 'button') {
      await refreshUserPermissions();
    }
  } catch {
    toast.error('缓存状态更新失败');
  }
};

// 编辑权限
const handleEdit = (record: PermissionInfo) => {
  isEdit.value = true;
  formData.id = record.id;
  formData.name = record.name;
  formData.code = record.code;
  formData.type = record.type;
  formData.parent_id = record.parent_id;
  formData.path = record.path || '';
  formData.component = record.component || '';
  formData.icon = record.icon || '';
  formData.sort = record.sort;
  formData.hidden = record.hidden;
  formData.cache = record.cache;
  formData.is_external = record.is_external ?? 0;
  formData.external_url = record.external_url ?? '';
  formData.open_type = record.open_type ?? 1;
  formErrors.name = '';
  formErrors.code = '';
  formErrors.path = '';
  formErrors.sort = '';
  formErrors.external_url = '';
  showPermissionForm.value = true;
};

// 删除权限
const handleDelete = (record: PermissionInfo) => {
  deleteTarget.value = record;
  showDeleteConfirm.value = true;
};

const confirmDelete = async () => {
  if (!deleteTarget.value) return;
  const record = deleteTarget.value;
  try {
    deleteLoading.value = true;
    await permissionApi.deletePermission(record.id);
    toast.success('删除成功');
    showDeleteConfirm.value = false;
    deleteTarget.value = null;
    await fetchPermissions();
    if (record.type === 'menu') {
      await refreshUserMenus();
    } else if (record.type === 'button') {
      await refreshUserPermissions();
    }
  } catch (error: any) {
    toast.error(error.response?.data?.error || '删除失败');
  } finally {
    deleteLoading.value = false;
  }
};

// 表单校验
const validateForm = () => {
  formErrors.name = formData.name ? '' : '请输入权限名称';

  if (!formData.code) {
    formErrors.code = '请输入权限编码';
  } else if (!/^[a-z][a-z0-9_]*$/.test(formData.code)) {
    formErrors.code = '权限编码只能包含小写字母、数字和下划线，且必须以字母开头';
  } else {
    formErrors.code = '';
  }

  formErrors.path =
    formData.type === 'menu' &&
    formData.is_external === 0 &&
    formData.path &&
    !formData.path.startsWith('/')
      ? '路径必须以/开头'
      : '';

  formErrors.sort = Number.isNaN(formData.sort) || formData.sort < 0 ? '排序不能小于0' : '';

  if (formData.type === 'menu' && formData.is_external === 1) {
    if (!formData.external_url) {
      formErrors.external_url = '外部链接必须是有效的URL格式（如：https://example.com）';
    } else if (!/^https?:\/\/.+/.test(formData.external_url)) {
      formErrors.external_url = '外部链接必须是有效的URL格式（如：https://example.com）';
    } else {
      formErrors.external_url = '';
    }
  } else {
    formErrors.external_url = '';
  }

  return (
    !formErrors.name &&
    !formErrors.code &&
    !formErrors.path &&
    !formErrors.sort &&
    !formErrors.external_url
  );
};

// 提交权限表单
const handlePermissionFormSubmit = async () => {
  if (!validateForm()) {
    toast.error('表单验证失败，请检查输入');
    return;
  }

  submitting.value = true;
  try {
    if (isEdit.value) {
      await permissionApi.updatePermission(formData.id, {
        name: formData.name,
        code: formData.code,
        type: formData.type,
        parent_id: formData.parent_id,
        path: formData.path,
        component: formData.component,
        icon: formData.icon,
        sort: formData.sort,
        hidden: formData.hidden,
        cache: formData.cache,
        is_external: formData.is_external,
        external_url: formData.external_url,
        open_type: formData.open_type,
      });
    } else {
      await permissionApi.createPermission({
        name: formData.name,
        code: formData.code,
        type: formData.type,
        parent_id: formData.parent_id,
        path: formData.path,
        component: formData.component,
        icon: formData.icon,
        sort: formData.sort,
        hidden: formData.hidden,
        cache: formData.cache,
        is_external: formData.is_external,
        external_url: formData.external_url,
        open_type: formData.open_type,
      });
    }
    toast.success(isEdit.value ? '编辑成功' : '新增成功');
    showPermissionForm.value = false;
    await fetchPermissions();
    if (formData.type === 'menu') {
      await refreshUserMenus();
    } else if (formData.type === 'button') {
      await refreshUserPermissions();
    }
  } catch (error: any) {
    if (error.response?.data?.error) {
      toast.error(error.response.data.error);
    } else if (error.errors) {
      toast.error('表单验证失败，请检查输入');
    } else {
      toast.error(isEdit.value ? '编辑失败' : '新增失败');
    }
  } finally {
    submitting.value = false;
  }
};

// 取消权限表单
const handlePermissionFormCancel = () => {
  showPermissionForm.value = false;
  formErrors.name = '';
  formErrors.code = '';
  formErrors.path = '';
  formErrors.sort = '';
  formErrors.external_url = '';
};

const handlePermissionFormOpenChange = (open: boolean) => {
  if (!open) handlePermissionFormCancel();
};

onMounted(() => {
  fetchPermissions();
});
</script>
