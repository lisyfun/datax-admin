<template>
  <div class="flex min-h-0 flex-1 flex-col gap-4">
    <PageHeader title="角色管理" description="维护角色信息、启用状态与权限分配">
      <template #badge>
        <Badge variant="neutral" class="tabular-nums">{{ total }} 个角色</Badge>
      </template>
      <template #actions>
        <Button v-permission="'system.roles.create'" :disabled="!initialized" @click="handleAdd">
          <Plus class="size-4" />
          新增角色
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
              placeholder="搜索角色名称或编码…"
              @keyup.enter="handleSearch"
            />
            <button
              v-if="searchKeyword"
              type="button"
              class="absolute right-1.5 top-1/2 flex size-6 -translate-y-1/2 items-center justify-center rounded-none text-muted-foreground transition-colors hover:bg-muted hover:text-foreground"
              aria-label="清空搜索"
              @click="clearSearch"
            >
              <X class="size-3.5" />
            </button>
          </div>
          <Button variant="outline" @click="handleSearch">查询</Button>
        </div>

        <span class="brutalist-telemetry text-muted-foreground">共 {{ total }} 个角色</span>
      </CardHeader>

      <CardContent class="flex min-h-0 flex-1 flex-col overflow-hidden p-0">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead class="pl-4">角色名称</TableHead>
              <TableHead>角色编码</TableHead>
              <TableHead>描述</TableHead>
              <TableHead class="w-24 text-center">状态</TableHead>
              <TableHead class="w-[210px] pr-4 text-right">操作</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-if="loading || !initialized">
              <TableCell :colspan="5" class="h-32 text-center">
                <div class="flex items-center justify-center gap-2 text-xs text-muted-foreground">
                  <Loader2 class="size-4 animate-spin text-primary" />
                  正在加载角色列表…
                </div>
              </TableCell>
            </TableRow>
            <template v-else>
              <TableRow v-for="record in roles" :key="record.id">
                <TableCell class="pl-4 font-medium text-foreground">{{ record.name }}</TableCell>
                <TableCell>
                  <span class="code-inline">{{ record.code }}</span>
                </TableCell>
                <TableCell class="max-w-[300px] text-muted-foreground">
                  <span class="line-clamp-2 whitespace-normal">{{ record.description || '-' }}</span>
                </TableCell>
                <TableCell class="text-center">
                  <div class="inline-flex items-center gap-1.5">
                    <Switch
                      :model-value="record.status === 1"
                      @update:model-value="(value) => handleStatusChange(record, Boolean(value))"
                    />
                    <span
                      class="w-7 text-left font-mono text-[11px] font-semibold"
                      :class="record.status === 1 ? 'text-success' : 'text-muted-foreground'"
                    >
                      {{ record.status === 1 ? '启用' : '禁用' }}
                    </span>
                  </div>
                </TableCell>
                <TableCell class="pr-4">
                  <div class="flex items-center justify-end gap-1">
                    <Button
                      v-permission="'system.roles.update'"
                      variant="ghost"
                      size="xs"
                      @click="handleEdit(record)"
                    >
                      <Pencil class="size-3" />
                      编辑
                    </Button>
                    <Button
                      v-permission="'system.roles.permission'"
                      variant="ghost"
                      size="xs"
                      @click="handleAssignPermissions(record)"
                    >
                      <ShieldCheck class="size-3" />
                      分配权限
                    </Button>
                    <Button
                      v-permission="'system.roles.delete'"
                      variant="ghost"
                      size="xs"
                      class="text-destructive hover:bg-destructive/10 hover:text-destructive"
                      @click="handleDelete(record)"
                    >
                      <Trash2 class="size-3" />
                      删除
                    </Button>
                  </div>
                </TableCell>
              </TableRow>

              <TableRow v-if="!roles.length">
                <TableCell :colspan="5" class="p-0">
                  <EmptyState
                    compact
                    title="暂无角色数据"
                    description="当前筛选条件下没有匹配的角色记录。"
                  />
                </TableCell>
              </TableRow>
            </template>
          </TableBody>
        </Table>
        <Separator class="shrink-0" />
        <DataPagination
          class="shrink-0"
          v-model:page="page"
          :page-size="pageSize"
          :total="total"
          :show-page-size="false"
          @update:page="handlePageChange"
        />
      </CardContent>
    </Card>

    <!-- 角色表单对话框 -->
    <Dialog :open="showRoleForm" @update:open="handleRoleFormOpenChange">
      <DialogContent class="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>{{ isEdit ? '编辑角色' : '新增角色' }}</DialogTitle>
          <DialogDescription>填写角色名称、唯一编码与职责说明</DialogDescription>
        </DialogHeader>

        <form class="space-y-4" novalidate @submit.prevent="handleRoleFormSubmit">
          <div class="grid gap-4 sm:grid-cols-2">
            <div class="space-y-1.5">
              <Label for="role-name">角色名称 <span class="text-destructive">*</span></Label>
              <Input
                id="role-name"
                v-model="roleForm.name"
                placeholder="请输入角色名称"
                :aria-invalid="!!roleFormErrors.name"
                @input="roleFormErrors.name = ''"
              />
              <p v-if="roleFormErrors.name" role="alert" class="text-xs text-destructive">
                {{ roleFormErrors.name }}
              </p>
            </div>

            <div class="space-y-1.5">
              <Label for="role-code">角色编码 <span class="text-destructive">*</span></Label>
              <Input
                id="role-code"
                v-model="roleForm.code"
                class="font-mono text-xs"
                placeholder="例如：ops_admin"
                :disabled="isEdit"
                :aria-invalid="!!roleFormErrors.code"
                @input="roleFormErrors.code = ''"
              />
              <p v-if="roleFormErrors.code" role="alert" class="text-xs text-destructive">
                {{ roleFormErrors.code }}
              </p>
            </div>
          </div>

          <div class="space-y-1.5">
            <Label for="role-description">描述</Label>
            <Textarea
              id="role-description"
              v-model="roleForm.description"
              rows="3"
              placeholder="简要说明该角色的职责范围与适用人员"
            />
          </div>
        </form>

        <DialogFooter>
          <Button variant="outline" :disabled="loading" @click="handleRoleFormCancel">取消</Button>
          <Button :disabled="loading" @click="handleRoleFormSubmit">
            <Loader2 v-if="loading" class="size-4 animate-spin" />
            确定
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <!-- 分配权限对话框 -->
    <Dialog :open="showPermissionForm" @update:open="handlePermissionFormOpenChange">
      <DialogContent
        class="flex max-h-[85dvh] flex-col gap-0 overflow-hidden p-0 sm:max-w-lg"
        @interact-outside.prevent
      >
        <DialogHeader class="shrink-0 border-b border-border-strong/75 bg-table-header px-5 py-4">
          <DialogTitle>分配权限</DialogTitle>
          <DialogDescription>
            为角色「{{ activeRoleName }}」勾选可访问的菜单与按钮权限
          </DialogDescription>
        </DialogHeader>

        <div class="flex min-h-0 flex-1 flex-col gap-2.5 overflow-hidden px-5 py-4">
          <div class="flex shrink-0 items-center justify-between text-xs text-muted-foreground">
            <span>权限树（勾选父节点将自动级联子节点）</span>
            <Badge variant="neutral" class="tabular-nums">
              已选 {{ permissionForm.permissionIds.length }} 项
            </Badge>
          </div>

          <div class="min-h-0 flex-1 overflow-y-auto rounded-none border border-border-strong/80 bg-surface-subtle p-2">
            <div v-if="permissionLoading" class="flex items-center justify-center gap-2 py-12 text-xs text-muted-foreground">
              <Loader2 class="size-4 animate-spin text-primary" />
              正在加载权限树…
            </div>
            <template v-else-if="flatPermissionTree.length">
              <div
                v-for="item in flatPermissionTree"
                :key="item.node.id"
                class="flex cursor-pointer items-center gap-2 rounded-none py-1.5 pr-2.5 text-[13px] transition-colors hover:bg-muted/70"
                :style="{ paddingLeft: `${0.5 + item.depth * 1.25}rem` }"
                @click="togglePermission(item.node, !isPermissionChecked(item.node.id))"
              >
                <span
                  v-if="item.depth > 0"
                  class="mr-0.5 inline-block h-3.5 w-2.5 shrink-0 rounded-none border-b border-l border-border-strong/70"
                />
                <Checkbox
                  :model-value="isPermissionChecked(item.node.id)"
                  @click.stop
                  @update:model-value="(checked) => togglePermission(item.node, Boolean(checked))"
                />
                <span
                  class="select-none"
                  :class="
                    item.depth === 0
                      ? 'font-medium text-foreground'
                      : 'text-foreground/90'
                  "
                >
                  {{ item.node.name }}
                </span>
                <span
                  v-if="item.node.children.length"
                  class="ml-auto font-mono text-[11px] text-muted-foreground tabular-nums"
                >
                  {{ item.node.children.length }} 项
                </span>
              </div>
            </template>
            <EmptyState
              v-else
              compact
              title="暂无权限数据"
              description="请先在权限管理中配置菜单与按钮节点。"
            />
          </div>
        </div>

        <DialogFooter class="m-0 px-5 py-3.5">
          <Button variant="outline" :disabled="permissionLoading" @click="handlePermissionFormCancel">
            取消
          </Button>
          <Button :disabled="permissionLoading" @click="handlePermissionFormSubmit">
            <Loader2 v-if="permissionLoading" class="size-4 animate-spin" />
            保存权限
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <ConfirmDialog
      v-model:open="showDeleteConfirm"
      title="删除角色"
      :description="deleteTarget ? `确定要删除角色「${deleteTarget.name}」吗？该操作不可恢复。` : '确定要删除该角色吗？'"
      confirm-text="删除"
      destructive
      :loading="deleteLoading"
      @confirm="confirmDelete"
    />
  </div>
</template>

<script lang="ts" setup>
import { ref, reactive, computed, onMounted, onBeforeUnmount, nextTick } from 'vue';
import { toast } from 'vue-sonner';
import { Plus, Pencil, Trash2, ShieldCheck, Search, Loader2, X } from '@lucide/vue';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Textarea } from '@/components/ui/textarea';
import { Checkbox } from '@/components/ui/checkbox';
import { Switch } from '@/components/ui/switch';
import { Badge } from '@/components/ui/badge';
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
import PageHeader from '@/components/common/PageHeader.vue';
import DataPagination from '@/components/common/DataPagination.vue';
import ConfirmDialog from '@/components/common/ConfirmDialog.vue';
import EmptyState from '@/components/common/EmptyState.vue';
import type { RoleInfo, UpdateRoleParams } from '@/types/role';
import * as roleApi from '@/api/role';
import * as permissionApi from '@/api/permission';
import { usePageRefresh } from '@/composables/usePageRefresh';
import { useMenuStore } from '@/stores/menu';
import { usePermissionStore } from '@/stores/permission';

interface PermissionNode {
  id: number;
  name: string;
  children: PermissionNode[];
}

// 组件状态控制
const isUnmounted = ref(false);

// 菜单store
const menuStore = useMenuStore();
const permissionStore = usePermissionStore();

// 表格数据
const roles = ref<RoleInfo[]>([]);
const total = ref(0);
const page = ref(1);
const pageSize = ref(10);
const loading = ref(false);
const searchKeyword = ref('');

// 角色表单
const showRoleForm = ref(false);
const isEdit = ref(false);
const roleForm = reactive({
  id: 0,
  name: '',
  code: '',
  description: '',
});
const roleFormErrors = reactive({
  name: '',
  code: '',
});

// 权限表单
const showPermissionForm = ref(false);
const activeRoleName = ref('');
const permissionTree = ref<PermissionNode[]>([]);
const permissionForm = reactive({
  roleId: 0,
  permissionIds: [] as number[],
});

// 添加权限加载状态
const permissionLoading = ref(false);

// 删除确认
const showDeleteConfirm = ref(false);
const deleteTarget = ref<RoleInfo | null>(null);
const deleteLoading = ref(false);

// 初始化标志
const initialized = ref(false);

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

// 权限节点索引，用于父子级联勾选
const permissionNodeMap = computed(() => {
  const map = new Map<number, PermissionNode>();
  const walk = (nodes: PermissionNode[]) => {
    nodes.forEach((node) => {
      map.set(node.id, node);
      walk(node.children);
    });
  };
  walk(permissionTree.value);
  return map;
});

const permissionParentMap = computed(() => {
  const map = new Map<number, number>();
  const walk = (nodes: PermissionNode[], parentId?: number) => {
    nodes.forEach((node) => {
      if (parentId !== undefined) map.set(node.id, parentId);
      walk(node.children, node.id);
    });
  };
  walk(permissionTree.value);
  return map;
});

// 权限树扁平化，用于缩进展示
const flatPermissionTree = computed(() => {
  const result: Array<{ node: PermissionNode; depth: number }> = [];
  const walk = (nodes: PermissionNode[], depth: number) => {
    nodes.forEach((node) => {
      result.push({ node, depth });
      walk(node.children, depth + 1);
    });
  };
  walk(permissionTree.value, 0);
  return result;
});

const collectPermissionIds = (node: PermissionNode): number[] => {
  return [node.id, ...node.children.flatMap((child) => collectPermissionIds(child))];
};

const isPermissionChecked = (id: number) => permissionForm.permissionIds.includes(id);

const togglePermission = (node: PermissionNode, checked: boolean) => {
  const selected = new Set(permissionForm.permissionIds);

  collectPermissionIds(node).forEach((id) => {
    if (checked) selected.add(id);
    else selected.delete(id);
  });

  // 同步祖先节点：所有子节点都被选中时选中父节点
  let parentId = permissionParentMap.value.get(node.id);
  while (parentId !== undefined) {
    const parent = permissionNodeMap.value.get(parentId);
    if (!parent) break;
    const allChecked =
      parent.children.length > 0 && parent.children.every((child) => selected.has(child.id));
    if (allChecked) selected.add(parentId);
    else selected.delete(parentId);
    parentId = permissionParentMap.value.get(parentId);
  }

  permissionForm.permissionIds = [...selected];
};

// 获取角色列表
const fetchRoles = async () => {
  if (isUnmounted.value) return;
  try {
    loading.value = true;
    const res = await roleApi.getRoleList({
      page: page.value,
      page_size: pageSize.value,
      keyword: searchKeyword.value,
    });
    if (!isUnmounted.value) {
      roles.value = res.data.items || [];
      total.value = res.data.total || 0;
    }
  } catch (error: any) {
    if (!isUnmounted.value) {
      toast.error(error.response?.data?.error || '获取角色列表失败');
      roles.value = [];
      total.value = 0;
    }
  } finally {
    if (!isUnmounted.value) {
      loading.value = false;
    }
  }
};

// 获取权限树
const fetchPermissionTree = async () => {
  if (isUnmounted.value) return;
  try {
    permissionLoading.value = true;
    const res = await permissionApi.getPermissionTree();
    if (!isUnmounted.value) {
      const treeData = res.data.list || [];
      const processTreeData = (items: any[]): PermissionNode[] => {
        return items.map((item) => ({
          id: item.id,
          name: item.name,
          children: item.children ? processTreeData(item.children) : [],
        }));
      };
      permissionTree.value = processTreeData(treeData);
    }
  } catch (error: any) {
    if (!isUnmounted.value) {
      toast.error(error.response?.data?.error || '获取权限树失败');
      permissionTree.value = [];
    }
  } finally {
    if (!isUnmounted.value) {
      permissionLoading.value = false;
    }
  }
};

// 获取角色权限
const fetchRolePermissions = async (roleId: number) => {
  if (!initialized.value || isUnmounted.value) return;
  try {
    permissionLoading.value = true;
    const res = await roleApi.getRolePermissions(roleId);
    if (!isUnmounted.value && res.data) {
      permissionForm.permissionIds = res.data.permissions || [];
    }
  } catch (error: any) {
    if (!isUnmounted.value) {
      toast.error(error.response?.data?.error || '获取角色权限失败');
      permissionForm.permissionIds = [];
    }
  } finally {
    if (!isUnmounted.value) {
      permissionLoading.value = false;
    }
  }
};

// 搜索
const handleSearch = () => {
  if (!initialized.value || isUnmounted.value) return;
  page.value = 1;
  fetchRoles();
};

const clearSearch = () => {
  searchKeyword.value = '';
  handleSearch();
};

// 分页
const handlePageChange = (current: number) => {
  if (!initialized.value || isUnmounted.value) return;
  page.value = current;
  fetchRoles();
};

// 新增角色
const handleAdd = () => {
  if (!initialized.value || isUnmounted.value) return;
  isEdit.value = false;
  roleForm.id = 0;
  roleForm.name = '';
  roleForm.code = '';
  roleForm.description = '';
  roleFormErrors.name = '';
  roleFormErrors.code = '';
  showRoleForm.value = true;
};

// 编辑角色
const handleEdit = (record: RoleInfo) => {
  if (!initialized.value || isUnmounted.value) return;
  isEdit.value = true;
  roleForm.id = record.id;
  roleForm.name = record.name || '';
  roleForm.code = record.code || '';
  roleForm.description = record.description || '';
  roleFormErrors.name = '';
  roleFormErrors.code = '';
  showRoleForm.value = true;
};

// 分配权限
const handleAssignPermissions = async (record: RoleInfo) => {
  if (!initialized.value || isUnmounted.value) return;
  try {
    loading.value = true;
    activeRoleName.value = record.name;
    permissionForm.roleId = record.id;
    permissionForm.permissionIds = [];

    if (permissionTree.value.length === 0) {
      await fetchPermissionTree();
    }

    await fetchRolePermissions(record.id);

    if (!isUnmounted.value) {
      showPermissionForm.value = true;
      await nextTick();
    }
  } catch (error: any) {
    if (!isUnmounted.value) {
      toast.error(error.response?.data?.error || '加载权限数据失败');
    }
  } finally {
    if (!isUnmounted.value) {
      loading.value = false;
    }
  }
};

// 更新状态
const handleStatusChange = async (record: RoleInfo, value: boolean) => {
  if (!initialized.value || isUnmounted.value) return;
  try {
    loading.value = true;
    const updateData: UpdateRoleParams = {
      name: record.name,
      description: record.description,
      status: value ? 1 : 0,
    };
    await roleApi.updateRole(record.id, updateData);
    if (!isUnmounted.value) {
      toast.success('状态更新成功');
      await fetchRoles();
    }
  } catch (error: any) {
    if (!isUnmounted.value) {
      toast.error(error.response?.data?.error || '状态更新失败');
    }
  } finally {
    if (!isUnmounted.value) {
      loading.value = false;
    }
  }
};

// 删除角色
const handleDelete = (record: RoleInfo) => {
  if (!initialized.value || isUnmounted.value) return;
  deleteTarget.value = record;
  showDeleteConfirm.value = true;
};

const confirmDelete = async () => {
  if (!initialized.value || isUnmounted.value || !deleteTarget.value) return;
  try {
    deleteLoading.value = true;
    await roleApi.deleteRole(deleteTarget.value.id);
    if (!isUnmounted.value) {
      toast.success('删除成功');
      showDeleteConfirm.value = false;
      deleteTarget.value = null;
      await fetchRoles();
    }
  } catch (error: any) {
    if (!isUnmounted.value) {
      toast.error(error.response?.data?.error || '删除失败');
    }
  } finally {
    if (!isUnmounted.value) {
      deleteLoading.value = false;
    }
  }
};

// 角色表单校验
const validateRoleForm = () => {
  roleFormErrors.name = roleForm.name ? '' : '请输入角色名称';
  roleFormErrors.code = roleForm.code ? '' : '请输入角色编码';
  return !roleFormErrors.name && !roleFormErrors.code;
};

// 提交角色表单
const handleRoleFormSubmit = async () => {
  if (!initialized.value || isUnmounted.value) return;
  if (!validateRoleForm()) {
    toast.error('表单验证失败，请检查输入');
    return;
  }

  try {
    loading.value = true;

    if (isEdit.value) {
      await roleApi.updateRole(roleForm.id, {
        name: roleForm.name,
        description: roleForm.description,
        status: roles.value.find((r) => r.id === roleForm.id)?.status || 1,
      });
      if (!isUnmounted.value) {
        toast.success('编辑成功');
      }
    } else {
      await roleApi.createRole({
        name: roleForm.name,
        code: roleForm.code,
        description: roleForm.description,
      });
      if (!isUnmounted.value) {
        toast.success('新增成功');
      }
    }
    if (!isUnmounted.value) {
      showRoleForm.value = false;
      await fetchRoles();
    }
  } catch (error: any) {
    if (!isUnmounted.value) {
      if (error.response?.data?.error) {
        toast.error(error.response.data.error);
      } else if (error.errors) {
        toast.error('表单验证失败，请检查输入');
      } else {
        toast.error(isEdit.value ? '编辑失败' : '新增失败');
      }
    }
  } finally {
    if (!isUnmounted.value) {
      loading.value = false;
    }
  }
};

// 取消角色表单
const handleRoleFormCancel = () => {
  if (!initialized.value || isUnmounted.value) return;
  showRoleForm.value = false;
  roleFormErrors.name = '';
  roleFormErrors.code = '';
};

const handleRoleFormOpenChange = (open: boolean) => {
  if (!open) handleRoleFormCancel();
};

// 取消权限表单
const handlePermissionFormCancel = () => {
  if (!initialized.value || isUnmounted.value) return;
  showPermissionForm.value = false;
  permissionForm.roleId = 0;
  permissionForm.permissionIds = [];
};

const handlePermissionFormOpenChange = (open: boolean) => {
  if (!open) handlePermissionFormCancel();
};

// 提交权限表单
const handlePermissionFormSubmit = async () => {
  if (!initialized.value || isUnmounted.value) return;
  try {
    permissionLoading.value = true;
    await roleApi.updateRolePermissions(permissionForm.roleId, permissionForm.permissionIds);
    if (!isUnmounted.value) {
      toast.success('权限更新成功');
      showPermissionForm.value = false;
      permissionForm.roleId = 0;
      permissionForm.permissionIds = [];
      await refreshUserMenus();
      await refreshUserPermissions();
    }
  } catch (error: any) {
    if (!isUnmounted.value) {
      toast.error(error.response?.data?.error || '权限更新失败');
    }
  } finally {
    if (!isUnmounted.value) {
      permissionLoading.value = false;
    }
  }
};

// 使用页面刷新功能
usePageRefresh(() => {
  if (initialized.value && !isUnmounted.value) {
    fetchRoles();
  }
});

// 页面加载时获取数据
onMounted(async () => {
  if (isUnmounted.value) return;

  const initializeData = async () => {
    try {
      loading.value = true;
      await fetchRoles();
      if (!isUnmounted.value) {
        await fetchPermissionTree();
        await nextTick();
        initialized.value = true;
      }
    } catch (error) {
      if (!isUnmounted.value) {
        toast.error('页面初始化失败');
        console.error('Initialization error:', error);
      }
    } finally {
      if (!isUnmounted.value) {
        loading.value = false;
      }
    }
  };

  await initializeData();
});

// 组件卸载前清理
onBeforeUnmount(() => {
  isUnmounted.value = true;
  showRoleForm.value = false;
  showPermissionForm.value = false;
  roles.value = [];
  permissionTree.value = [];
  permissionForm.permissionIds = [];
  loading.value = false;
  initialized.value = false;
});
</script>
