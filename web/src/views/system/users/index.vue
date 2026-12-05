<template>
  <div class="flex min-h-0 flex-1 flex-col gap-4">
    <PageHeader title="用户管理" description="管理平台用户账号、角色分配与启用状态">
      <template #badge>
        <Badge variant="neutral" class="tabular-nums">{{ total }} 个用户</Badge>
      </template>
      <template #actions>
        <Button v-permission="'system.users.create'" @click="handleAdd">
          <Plus class="size-4" />
          新增用户
        </Button>
      </template>
    </PageHeader>

    <Card class="flex min-h-0 flex-1 flex-col gap-0 py-0">
      <CardHeader
        class="flex shrink-0 flex-row flex-wrap items-center justify-between gap-3 border-b border-border/70 py-3"
      >
        <div class="flex w-full flex-wrap items-center gap-2 sm:w-auto">
          <div class="relative w-full sm:w-64 lg:w-72">
            <Search
              class="pointer-events-none absolute left-2.5 top-1/2 size-4 -translate-y-1/2 text-muted-foreground"
            />
            <Input
              v-model="searchKeyword"
              class="pl-8 pr-8"
              placeholder="搜索用户名或昵称…"
              @keyup.enter="handleSearch"
            />
            <button
              v-if="searchKeyword"
              type="button"
              class="absolute right-1.5 top-1/2 flex size-6 -translate-y-1/2 items-center justify-center rounded text-muted-foreground transition-colors hover:bg-muted hover:text-foreground"
              aria-label="清空搜索"
              @click="clearSearch"
            >
              <X class="size-3.5" />
            </button>
          </div>
          <Button variant="outline" @click="handleSearch">查询</Button>
        </div>

        <span class="text-xs text-muted-foreground tabular-nums">共 {{ total }} 个用户</span>
      </CardHeader>

      <CardContent class="flex min-h-0 flex-1 flex-col overflow-hidden p-0">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead class="w-14 pl-4">ID</TableHead>
              <TableHead>用户名</TableHead>
              <TableHead>昵称</TableHead>
              <TableHead>邮箱</TableHead>
              <TableHead>角色</TableHead>
              <TableHead class="w-24 text-center">状态</TableHead>
              <TableHead class="w-[176px] pr-4 text-right">操作</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-if="loading">
              <TableCell :colspan="7" class="h-32 text-center">
                <div class="flex items-center justify-center gap-2 text-xs text-muted-foreground">
                  <Loader2 class="size-4 animate-spin text-primary" />
                  正在加载用户列表…
                </div>
              </TableCell>
            </TableRow>
            <template v-else>
              <TableRow v-for="record in users" :key="record.id">
                <TableCell class="pl-4 font-mono text-xs text-muted-foreground tabular-nums">
                  {{ record.id }}
                </TableCell>
                <TableCell>
                  <div class="flex items-center gap-2.5">
                    <span
                      class="flex size-6.5 shrink-0 items-center justify-center rounded-full border border-border/80 bg-muted text-[11px] font-semibold text-foreground/80 uppercase"
                    >
                      {{ record.username.charAt(0) }}
                    </span>
                    <span class="max-w-[140px] truncate font-medium text-foreground" :title="record.username">
                      {{ record.username }}
                    </span>
                  </div>
                </TableCell>
                <TableCell class="max-w-[120px] truncate text-foreground/90" :title="record.nickname">
                  {{ record.nickname || '-' }}
                </TableCell>
                <TableCell class="max-w-[180px] truncate font-mono text-xs text-muted-foreground" :title="record.email">
                  {{ record.email || '-' }}
                </TableCell>
                <TableCell>
                  <div class="flex flex-wrap items-center gap-1">
                    <Badge v-for="role in record.roles" :key="role.id" variant="secondary">
                      {{ role.name }}
                    </Badge>
                    <Badge v-if="!record.roles?.length" variant="neutral">暂无角色</Badge>
                  </div>
                </TableCell>
                <TableCell class="text-center">
                  <div class="inline-flex items-center gap-1.5">
                    <Switch
                      :model-value="record.status === 1"
                      @update:model-value="(value) => handleStatusChange(record, value ? 1 : 0)"
                    />
                    <span
                      class="w-7 text-left text-xs"
                      :class="record.status === 1 ? 'text-success' : 'text-muted-foreground'"
                    >
                      {{ record.status === 1 ? '启用' : '禁用' }}
                    </span>
                  </div>
                </TableCell>
                <TableCell class="pr-4">
                  <div class="flex items-center justify-end gap-1">
                    <Button
                      v-permission="'system.users.update'"
                      variant="ghost"
                      size="xs"
                      @click="handleEdit(record)"
                    >
                      <Pencil class="size-3" />
                      编辑
                    </Button>
                    <Button
                      v-permission="'system.users.update'"
                      variant="ghost"
                      size="xs"
                      @click="handleAssignRoles(record)"
                    >
                      <UserCog class="size-3" />
                      角色
                    </Button>

                    <DropdownMenu>
                      <DropdownMenuTrigger as-child>
                        <Button
                          v-permission="['system.users.update', 'system.users.delete']"
                          variant="ghost"
                          size="icon-xs"
                          class="text-muted-foreground hover:text-foreground"
                          aria-label="更多操作"
                        >
                          <MoreHorizontal class="size-3.5" />
                        </Button>
                      </DropdownMenuTrigger>
                      <DropdownMenuContent align="end" class="w-36">
                        <DropdownMenuItem
                          v-permission="'system.users.update'"
                          @select="handleChangePassword(record)"
                        >
                          <KeyRound class="size-3.5" />
                          修改密码
                        </DropdownMenuItem>
                        <DropdownMenuItem
                          v-permission="'system.users.update'"
                          @select="handleResetPassword(record)"
                        >
                          <RefreshCw class="size-3.5" />
                          重置密码
                        </DropdownMenuItem>
                        <DropdownMenuSeparator />
                        <DropdownMenuItem
                          v-permission="'system.users.delete'"
                          class="text-destructive focus:text-destructive"
                          @select="handleDelete(record)"
                        >
                          <Trash2 class="size-3.5" />
                          删除用户
                        </DropdownMenuItem>
                      </DropdownMenuContent>
                    </DropdownMenu>
                  </div>
                </TableCell>
              </TableRow>

              <TableRow v-if="!users.length">
                <TableCell :colspan="7" class="p-0">
                  <EmptyState
                    compact
                    title="暂无用户数据"
                    description="当前筛选条件下没有匹配的用户账号。"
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
          v-model:page-size="pageSize"
          :total="total"
          @update:page="handlePageChange"
          @update:page-size="handlePageSizeChange"
        />
      </CardContent>
    </Card>

    <!-- 用户表单对话框 -->
    <Dialog :open="showUserForm" @update:open="handleUserFormOpenChange">
      <DialogContent class="flex max-h-[85dvh] flex-col gap-0 overflow-hidden p-0 sm:max-w-lg">
        <DialogHeader class="shrink-0 border-b border-border/70 px-5 py-4">
          <DialogTitle>{{ isEdit ? '编辑用户' : '新增用户' }}</DialogTitle>
          <DialogDescription>
            {{ isEdit ? '修改用户的昵称与联系邮箱信息' : '创建新的平台用户并分配初始角色' }}
          </DialogDescription>
        </DialogHeader>

        <div class="min-h-0 flex-1 overflow-y-auto px-5 py-4">
          <form id="user-form" class="space-y-4" novalidate @submit.prevent="handleUserFormSubmit">
            <div class="space-y-1.5">
              <Label for="user-username">用户名 <span class="text-destructive">*</span></Label>
              <div class="relative">
                <User
                  class="pointer-events-none absolute left-2.5 top-1/2 size-4 -translate-y-1/2 text-muted-foreground"
                />
                <Input
                  id="user-username"
                  v-model="userForm.username"
                  class="pl-8"
                  placeholder="请输入用户名"
                  :disabled="isEdit"
                  :aria-invalid="!!userFormErrors.username"
                  @input="userFormErrors.username = ''"
                />
              </div>
              <p v-if="userFormErrors.username" role="alert" class="text-xs text-destructive">
                {{ userFormErrors.username }}
              </p>
            </div>

            <div v-if="!isEdit" class="space-y-1.5">
              <Label for="user-password">密码 <span class="text-destructive">*</span></Label>
              <div class="relative">
                <Lock
                  class="pointer-events-none absolute left-2.5 top-1/2 size-4 -translate-y-1/2 text-muted-foreground"
                />
                <Input
                  id="user-password"
                  v-model="userForm.password"
                  :type="passwordVisible.new ? 'text' : 'password'"
                  class="pl-8 pr-10"
                  placeholder="请输入登录密码"
                  :aria-invalid="!!userFormErrors.password"
                  @input="userFormErrors.password = ''"
                />
                <button
                  type="button"
                  class="absolute right-1.5 top-1/2 flex size-7 -translate-y-1/2 items-center justify-center rounded-md text-muted-foreground transition-colors hover:bg-muted hover:text-foreground"
                  :aria-label="passwordVisible.new ? '隐藏密码' : '显示密码'"
                  @click="passwordVisible.new = !passwordVisible.new"
                >
                  <EyeOff v-if="passwordVisible.new" class="size-4" />
                  <Eye v-else class="size-4" />
                </button>
              </div>
              <p v-if="userFormErrors.password" role="alert" class="text-xs text-destructive">
                {{ userFormErrors.password }}
              </p>
            </div>

            <div class="grid gap-4 sm:grid-cols-2">
              <div class="space-y-1.5">
                <Label for="user-nickname">昵称</Label>
                <Input id="user-nickname" v-model="userForm.nickname" placeholder="请输入昵称" />
              </div>

              <div class="space-y-1.5">
                <Label for="user-email">邮箱</Label>
                <Input
                  id="user-email"
                  v-model="userForm.email"
                  placeholder="请输入邮箱"
                  :aria-invalid="!!userFormErrors.email"
                  @input="userFormErrors.email = ''"
                />
                <p v-if="userFormErrors.email" role="alert" class="text-xs text-destructive">
                  {{ userFormErrors.email }}
                </p>
              </div>
            </div>

            <div v-if="!isEdit" class="space-y-1.5 border-t border-border/70 pt-4">
              <div class="flex items-center justify-between">
                <Label>初始角色</Label>
                <span class="text-xs text-muted-foreground tabular-nums">
                  已选 {{ userForm.roleIds.length }} 项
                </span>
              </div>
              <div class="max-h-40 space-y-1 overflow-y-auto rounded-lg border border-border/80 bg-surface-subtle p-1.5">
                <div
                  v-for="role in roles"
                  :key="role.id"
                  class="flex cursor-pointer items-center justify-between gap-2 rounded-md px-2.5 py-1.5 text-[13px] transition-colors hover:bg-muted/70"
                  @click="toggleRoleId(userForm.roleIds, role.id, !userForm.roleIds.includes(role.id))"
                >
                  <div class="flex items-center gap-2">
                    <Checkbox
                      :model-value="userForm.roleIds.includes(role.id)"
                      @click.stop
                      @update:model-value="(checked) => toggleRoleId(userForm.roleIds, role.id, Boolean(checked))"
                    />
                    <span class="select-none font-medium text-foreground">{{ role.name }}</span>
                  </div>
                  <span class="code-inline text-[11px]">{{ role.code }}</span>
                </div>
                <p v-if="!roles.length" class="py-4 text-center text-xs text-muted-foreground">
                  暂无可分配角色
                </p>
              </div>
              <p class="text-xs text-muted-foreground">不选择角色时将自动分配系统默认角色</p>
            </div>
          </form>
        </div>

        <DialogFooter class="m-0 px-5 py-3.5">
          <Button variant="outline" :disabled="userSubmitting" @click="handleUserFormCancel">
            取消
          </Button>
          <Button :disabled="userSubmitting" @click="handleUserFormSubmit">
            <Loader2 v-if="userSubmitting" class="size-4 animate-spin" />
            确定
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <!-- 分配角色对话框 -->
    <Dialog :open="showRoleForm" @update:open="handleRoleFormOpenChange">
      <DialogContent class="flex max-h-[85dvh] flex-col gap-0 overflow-hidden p-0 sm:max-w-md">
        <DialogHeader class="shrink-0 border-b border-border/70 px-5 py-4">
          <DialogTitle>分配角色</DialogTitle>
          <DialogDescription>
            为用户「{{ roleTargetUsername }}」选择所属角色
          </DialogDescription>
        </DialogHeader>

        <div class="flex min-h-0 flex-1 flex-col gap-2 overflow-hidden px-5 py-4">
          <div class="flex shrink-0 items-center justify-between text-xs text-muted-foreground">
            <span>可选角色列表</span>
            <span class="tabular-nums">已选 {{ roleForm.roleIds.length }} 项</span>
          </div>
          <div class="min-h-0 flex-1 space-y-1 overflow-y-auto rounded-lg border border-border/80 bg-surface-subtle p-1.5">
            <div
              v-for="role in roles"
              :key="role.id"
              class="flex cursor-pointer items-center justify-between gap-2 rounded-md px-2.5 py-2 text-[13px] transition-colors hover:bg-muted/70"
              @click="toggleRoleId(roleForm.roleIds, role.id, !roleForm.roleIds.includes(role.id))"
            >
              <div class="flex items-center gap-2.5">
                <Checkbox
                  :model-value="roleForm.roleIds.includes(role.id)"
                  @click.stop
                  @update:model-value="(checked) => toggleRoleId(roleForm.roleIds, role.id, Boolean(checked))"
                />
                <span class="select-none font-medium text-foreground">{{ role.name }}</span>
              </div>
              <span class="code-inline text-[11px]">{{ role.code }}</span>
            </div>
            <p v-if="!roles.length" class="py-6 text-center text-xs text-muted-foreground">
              暂无角色数据
            </p>
          </div>
        </div>

        <DialogFooter class="m-0 px-5 py-3.5">
          <Button variant="outline" :disabled="roleSubmitting" @click="handleRoleFormCancel">
            取消
          </Button>
          <Button :disabled="roleSubmitting" @click="handleRoleFormSubmit">
            <Loader2 v-if="roleSubmitting" class="size-4 animate-spin" />
            保存分配
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <!-- 修改密码对话框 -->
    <Dialog :open="showPasswordForm" @update:open="handlePasswordFormOpenChange">
      <DialogContent class="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>修改密码</DialogTitle>
          <DialogDescription>请验证旧密码并输入新密码</DialogDescription>
        </DialogHeader>

        <form class="space-y-4" novalidate @submit.prevent="handlePasswordFormSubmit">
          <div class="space-y-1.5">
            <Label for="old-password">旧密码 <span class="text-destructive">*</span></Label>
            <div class="relative">
              <Input
                id="old-password"
                v-model="passwordForm.oldPassword"
                :type="passwordVisible.old ? 'text' : 'password'"
                class="pr-10"
                placeholder="请输入旧密码"
                :aria-invalid="!!passwordFormErrors.oldPassword"
                @input="passwordFormErrors.oldPassword = ''"
              />
              <button
                type="button"
                class="absolute right-1.5 top-1/2 flex size-7 -translate-y-1/2 items-center justify-center rounded-md text-muted-foreground transition-colors hover:bg-muted hover:text-foreground"
                :aria-label="passwordVisible.old ? '隐藏密码' : '显示密码'"
                @click="passwordVisible.old = !passwordVisible.old"
              >
                <EyeOff v-if="passwordVisible.old" class="size-4" />
                <Eye v-else class="size-4" />
              </button>
            </div>
            <p v-if="passwordFormErrors.oldPassword" role="alert" class="text-xs text-destructive">
              {{ passwordFormErrors.oldPassword }}
            </p>
          </div>

          <div class="space-y-1.5">
            <Label for="new-password">新密码 <span class="text-destructive">*</span></Label>
            <div class="relative">
              <Input
                id="new-password"
                v-model="passwordForm.newPassword"
                :type="passwordVisible.new ? 'text' : 'password'"
                class="pr-10"
                placeholder="请输入新密码"
                :aria-invalid="!!passwordFormErrors.newPassword"
                @input="passwordFormErrors.newPassword = ''"
              />
              <button
                type="button"
                class="absolute right-1.5 top-1/2 flex size-7 -translate-y-1/2 items-center justify-center rounded-md text-muted-foreground transition-colors hover:bg-muted hover:text-foreground"
                :aria-label="passwordVisible.new ? '隐藏密码' : '显示密码'"
                @click="passwordVisible.new = !passwordVisible.new"
              >
                <EyeOff v-if="passwordVisible.new" class="size-4" />
                <Eye v-else class="size-4" />
              </button>
            </div>
            <p v-if="passwordFormErrors.newPassword" role="alert" class="text-xs text-destructive">
              {{ passwordFormErrors.newPassword }}
            </p>
          </div>
        </form>

        <DialogFooter>
          <Button variant="outline" :disabled="passwordSubmitting" @click="handlePasswordFormCancel">
            取消
          </Button>
          <Button :disabled="passwordSubmitting" @click="handlePasswordFormSubmit">
            <Loader2 v-if="passwordSubmitting" class="size-4 animate-spin" />
            确定
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <!-- 重置密码对话框 -->
    <Dialog :open="showResetPasswordForm" @update:open="handleResetPasswordFormOpenChange">
      <DialogContent class="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>重置密码</DialogTitle>
          <DialogDescription>
            为用户「{{ resetTargetUsername }}」直接设置新的登录密码
          </DialogDescription>
        </DialogHeader>

        <form class="space-y-4" novalidate @submit.prevent="handleResetPasswordFormSubmit">
          <div class="space-y-1.5">
            <Label for="reset-password">新密码 <span class="text-destructive">*</span></Label>
            <div class="relative">
              <Input
                id="reset-password"
                v-model="resetPasswordForm.password"
                :type="passwordVisible.reset ? 'text' : 'password'"
                class="pr-10"
                placeholder="请输入新密码"
                :aria-invalid="!!resetPasswordFormErrors.password"
                @input="resetPasswordFormErrors.password = ''"
              />
              <button
                type="button"
                class="absolute right-1.5 top-1/2 flex size-7 -translate-y-1/2 items-center justify-center rounded-md text-muted-foreground transition-colors hover:bg-muted hover:text-foreground"
                :aria-label="passwordVisible.reset ? '隐藏密码' : '显示密码'"
                @click="passwordVisible.reset = !passwordVisible.reset"
              >
                <EyeOff v-if="passwordVisible.reset" class="size-4" />
                <Eye v-else class="size-4" />
              </button>
            </div>
            <p v-if="resetPasswordFormErrors.password" role="alert" class="text-xs text-destructive">
              {{ resetPasswordFormErrors.password }}
            </p>
          </div>
        </form>

        <DialogFooter>
          <Button variant="outline" :disabled="resetSubmitting" @click="handleResetPasswordFormCancel">
            取消
          </Button>
          <Button :disabled="resetSubmitting" @click="handleResetPasswordFormSubmit">
            <Loader2 v-if="resetSubmitting" class="size-4 animate-spin" />
            确认重置
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <ConfirmDialog
      v-model:open="showDeleteConfirm"
      title="删除用户"
      :description="deleteTarget ? `确定要删除用户「${deleteTarget.username}」吗？该操作不可恢复。` : '确定要删除该用户吗？'"
      confirm-text="删除"
      destructive
      :loading="deleteLoading"
      @confirm="confirmDelete"
    />
  </div>
</template>

<script lang="ts" setup>
import { ref, reactive, onMounted } from 'vue';
import { toast } from 'vue-sonner';
import {
  Plus,
  Pencil,
  Trash2,
  UserCog,
  KeyRound,
  RefreshCw,
  User,
  Lock,
  Search,
  Eye,
  EyeOff,
  Loader2,
  MoreHorizontal,
  X,
} from '@lucide/vue';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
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
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import PageHeader from '@/components/common/PageHeader.vue';
import DataPagination from '@/components/common/DataPagination.vue';
import ConfirmDialog from '@/components/common/ConfirmDialog.vue';
import EmptyState from '@/components/common/EmptyState.vue';
import type { UserInfo } from '@/types/user';
import type { RoleInfo } from '@/types/role';
import * as userApi from '@/api/user';
import * as roleApi from '@/api/role';
import { usePageRefresh } from '@/composables/usePageRefresh';

// 表格数据
const users = ref<UserInfo[]>([]);
const total = ref(0);
const page = ref(1);
const pageSize = ref(10);
const loading = ref(false);
const searchKeyword = ref('');

// 用户表单
const showUserForm = ref(false);
const isEdit = ref(false);
const userSubmitting = ref(false);
const userForm = reactive({
  id: 0,
  username: '',
  password: '',
  nickname: '',
  email: '',
  roleIds: [] as number[],
});
const userFormErrors = reactive({
  username: '',
  password: '',
  email: '',
});

// 密码表单
const showPasswordForm = ref(false);
const passwordSubmitting = ref(false);
const passwordForm = reactive({
  id: 0,
  oldPassword: '',
  newPassword: '',
});
const passwordFormErrors = reactive({
  oldPassword: '',
  newPassword: '',
});

// 重置密码表单
const showResetPasswordForm = ref(false);
const resetSubmitting = ref(false);
const resetTargetUsername = ref('');
const resetPasswordForm = reactive({
  id: 0,
  password: '',
});
const resetPasswordFormErrors = reactive({
  password: '',
});

// 密码可见性
const passwordVisible = reactive({
  old: false,
  new: false,
  reset: false,
});

// 角色表单
const showRoleForm = ref(false);
const roleSubmitting = ref(false);
const roleTargetUsername = ref('');
const roles = ref<RoleInfo[]>([]);
const roleForm = reactive({
  userId: 0,
  roleIds: [] as number[],
});

// 删除确认
const showDeleteConfirm = ref(false);
const deleteTarget = ref<UserInfo | null>(null);
const deleteLoading = ref(false);

// 切换角色选中状态
const toggleRoleId = (list: number[], roleId: number, checked: boolean) => {
  if (checked) {
    if (!list.includes(roleId)) list.push(roleId);
  } else {
    const index = list.indexOf(roleId);
    if (index > -1) list.splice(index, 1);
  }
};

// 获取用户列表
const fetchUsers = async () => {
  loading.value = true;
  try {
    const res = await userApi.getUserList({
      page: page.value,
      pageSize: pageSize.value,
      username: searchKeyword.value || undefined,
    });
    users.value = res.data.list;
    total.value = res.data.total;
  } catch (error) {
    console.error('获取用户列表失败:', error);
  } finally {
    loading.value = false;
  }
};

// 使用页面刷新功能
usePageRefresh(() => {
  fetchUsers();
});

// 获取角色列表
const fetchRoles = async () => {
  try {
    const res = await roleApi.getRoleList({
      page: 1,
      page_size: 100,
    });
    roles.value = res.data.items;
  } catch (error: any) {
    toast.error(error.response?.data?.error || '获取角色列表失败');
  }
};

// 获取用户角色
const fetchUserRoles = async (userId: number) => {
  try {
    const res = await roleApi.getUserRoles(userId);
    roleForm.roleIds = res.data.roles || [];
  } catch (error: any) {
    toast.error(error.response?.data?.error || '获取用户角色失败');
  }
};

// 搜索
const handleSearch = () => {
  page.value = 1;
  fetchUsers();
};

const clearSearch = () => {
  searchKeyword.value = '';
  handleSearch();
};

// 分页
const handlePageChange = (current: number) => {
  page.value = current;
  fetchUsers();
};

// 处理每页条数变化
const handlePageSizeChange = (size: number) => {
  pageSize.value = size;
  fetchUsers();
};

// 新增用户
const handleAdd = () => {
  isEdit.value = false;
  userForm.id = 0;
  userForm.username = '';
  userForm.password = '';
  userForm.nickname = '';
  userForm.email = '';
  userForm.roleIds = [];
  userFormErrors.username = '';
  userFormErrors.password = '';
  userFormErrors.email = '';
  passwordVisible.new = false;
  showUserForm.value = true;
};

// 编辑用户
const handleEdit = (record: UserInfo) => {
  isEdit.value = true;
  userForm.id = record.id;
  userForm.username = record.username;
  userForm.nickname = record.nickname;
  userForm.email = record.email;
  userForm.password = '';
  userFormErrors.username = '';
  userFormErrors.password = '';
  userFormErrors.email = '';
  showUserForm.value = true;
};

// 分配角色
const handleAssignRoles = async (record: UserInfo) => {
  roleForm.userId = record.id;
  roleTargetUsername.value = record.username;
  await fetchUserRoles(record.id);
  showRoleForm.value = true;
};

// 更新状态
const handleStatusChange = async (record: UserInfo, value: number): Promise<void> => {
  const prevStatus = record.status;
  try {
    const targetUser = users.value.find((u) => u.id === record.id);
    if (targetUser) {
      targetUser.status = value;
    }

    await userApi.updateUserStatus(record.id, value);
    toast.success(value === 1 ? '已启用' : '已禁用');
  } catch (error: any) {
    const targetUser = users.value.find((u) => u.id === record.id);
    if (targetUser) {
      targetUser.status = prevStatus;
    }
    toast.error(error.response?.data?.error || '状态更新失败');
  }
};

// 删除用户
const handleDelete = (record: UserInfo) => {
  deleteTarget.value = record;
  showDeleteConfirm.value = true;
};

const confirmDelete = async () => {
  if (!deleteTarget.value) return;
  deleteLoading.value = true;
  try {
    await userApi.deleteUser(deleteTarget.value.id);
    toast.success('删除成功');
    showDeleteConfirm.value = false;
    deleteTarget.value = null;
    fetchUsers();
  } catch (error: any) {
    toast.error(error.response?.data?.error || '删除用户失败');
  } finally {
    deleteLoading.value = false;
  }
};

// 表单校验
const validateUserForm = () => {
  userFormErrors.username = userForm.username ? '' : '请输入用户名';
  userFormErrors.password = !isEdit.value && !userForm.password ? '请输入密码' : '';
  userFormErrors.email =
    userForm.email && !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(userForm.email)
      ? '请输入正确的邮箱地址'
      : '';
  return !userFormErrors.username && !userFormErrors.password && !userFormErrors.email;
};

// 提交用户表单
const handleUserFormSubmit = async () => {
  if (!validateUserForm()) {
    toast.error('表单验证失败，请检查输入');
    return;
  }

  userSubmitting.value = true;
  try {
    if (isEdit.value) {
      await userApi.updateUser(userForm.id, {
        nickname: userForm.nickname,
        email: userForm.email,
      });
      toast.success('编辑成功');
    } else {
      await userApi.createUser({
        username: userForm.username,
        password: userForm.password,
        nickname: userForm.nickname,
        email: userForm.email,
        roleIds: userForm.roleIds,
      });
      toast.success('新增成功');
    }
    showUserForm.value = false;
    fetchUsers();
  } catch (error: any) {
    if (error.response?.data?.error) {
      toast.error(error.response.data.error);
    } else if (error.errors) {
      toast.error('表单验证失败，请检查输入');
    } else {
      toast.error(isEdit.value ? '编辑失败' : '新增失败');
    }
  } finally {
    userSubmitting.value = false;
  }
};

// 取消用户表单
const handleUserFormCancel = () => {
  showUserForm.value = false;
  userFormErrors.username = '';
  userFormErrors.password = '';
  userFormErrors.email = '';
};

const handleUserFormOpenChange = (open: boolean) => {
  if (!open) handleUserFormCancel();
};

// 提交角色表单
const handleRoleFormSubmit = async () => {
  roleSubmitting.value = true;
  try {
    await roleApi.updateUserRoles(roleForm.userId, roleForm.roleIds);
    toast.success('角色分配成功');
    showRoleForm.value = false;
    await fetchUsers();
  } catch (error: any) {
    toast.error(error.response?.data?.error || '角色分配失败');
  } finally {
    roleSubmitting.value = false;
  }
};

// 取消角色表单
const handleRoleFormCancel = () => {
  showRoleForm.value = false;
  roleForm.roleIds = [];
};

const handleRoleFormOpenChange = (open: boolean) => {
  if (!open) handleRoleFormCancel();
};

// 修改密码
const handleChangePassword = (record: UserInfo) => {
  passwordForm.id = record.id;
  passwordForm.oldPassword = '';
  passwordForm.newPassword = '';
  passwordFormErrors.oldPassword = '';
  passwordFormErrors.newPassword = '';
  passwordVisible.old = false;
  passwordVisible.new = false;
  showPasswordForm.value = true;
};

// 重置密码
const handleResetPassword = (record: UserInfo) => {
  resetPasswordForm.id = record.id;
  resetTargetUsername.value = record.username;
  resetPasswordForm.password = '';
  resetPasswordFormErrors.password = '';
  passwordVisible.reset = false;
  showResetPasswordForm.value = true;
};

// 提交密码表单
const handlePasswordFormSubmit = async () => {
  passwordFormErrors.oldPassword = passwordForm.oldPassword ? '' : '请输入旧密码';
  passwordFormErrors.newPassword = passwordForm.newPassword ? '' : '请输入新密码';
  if (passwordFormErrors.oldPassword || passwordFormErrors.newPassword) {
    toast.error('表单验证失败，请检查输入');
    return;
  }

  passwordSubmitting.value = true;
  try {
    await userApi.updatePassword({
      oldPassword: passwordForm.oldPassword,
      newPassword: passwordForm.newPassword,
    });
    toast.success('密码修改成功');
    showPasswordForm.value = false;
  } catch (error: any) {
    if (error.response?.data?.error) {
      toast.error(error.response.data.error);
    } else if (error.errors) {
      toast.error('表单验证失败，请检查输入');
    } else {
      toast.error('密码修改失败');
    }
  } finally {
    passwordSubmitting.value = false;
  }
};

// 取消密码表单
const handlePasswordFormCancel = () => {
  showPasswordForm.value = false;
  passwordFormErrors.oldPassword = '';
  passwordFormErrors.newPassword = '';
};

const handlePasswordFormOpenChange = (open: boolean) => {
  if (!open) handlePasswordFormCancel();
};

// 提交重置密码表单
const handleResetPasswordFormSubmit = async () => {
  resetPasswordFormErrors.password = resetPasswordForm.password ? '' : '请输入新密码';
  if (resetPasswordFormErrors.password) {
    toast.error('表单验证失败，请检查输入');
    return;
  }

  resetSubmitting.value = true;
  try {
    await userApi.resetPassword(resetPasswordForm.id, {
      password: resetPasswordForm.password,
    });
    toast.success('密码重置成功');
    showResetPasswordForm.value = false;
  } catch (error: any) {
    if (error.response?.data?.error) {
      toast.error(error.response.data.error);
    } else if (error.errors) {
      toast.error('表单验证失败，请检查输入');
    } else {
      toast.error('密码重置失败');
    }
  } finally {
    resetSubmitting.value = false;
  }
};

// 取消重置密码表单
const handleResetPasswordFormCancel = () => {
  showResetPasswordForm.value = false;
  resetPasswordFormErrors.password = '';
};

const handleResetPasswordFormOpenChange = (open: boolean) => {
  if (!open) handleResetPasswordFormCancel();
};

onMounted(() => {
  fetchUsers();
  fetchRoles();
});
</script>
