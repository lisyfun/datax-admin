import { defineStore } from 'pinia';
import { computed, ref } from 'vue';
import type { PermissionInfo } from '@/types/permission';
import * as permissionApi from '@/api/permission';
import { useUserStore } from '@/stores/user';

export const usePermissionStore = defineStore('permission', () => {
  const permissions = ref<PermissionInfo[]>([]);
  const menuTree = ref<PermissionInfo[]>([]);
  // 当前权限数据所属的用户，用于避免切换账号后复用上一个用户的权限
  const loadedUserId = ref<number | null>(null);
  let pendingPermissionsPromise: Promise<void> | null = null;

  // O(1) 权限码索引，避免列表按钮高频渲染时重复线性遍历
  const visiblePermissionCodes = computed(() => {
    const codes = new Set<string>();
    for (const p of permissions.value) {
      if (p.hidden === 0) {
        codes.add(p.code);
      }
    }
    return codes;
  });

  const allPermissionCodes = computed(() => {
    const codes = new Set<string>();
    for (const p of permissions.value) {
      codes.add(p.code);
    }
    return codes;
  });

  async function getUserPermissions() {
    if (pendingPermissionsPromise) {
      return pendingPermissionsPromise;
    }
    pendingPermissionsPromise = (async () => {
      try {
        const res = await permissionApi.getUserPermissions();
        permissions.value = res.data.permissions || [];
        // 过滤出菜单权限并构建树形结构
        const menus = permissions.value.filter(p => p.type === 'menu');
        menuTree.value = buildMenuTree(menus);
        const userStore = useUserStore();
        loadedUserId.value = userStore.userInfo?.id ?? null;
      } finally {
        pendingPermissionsPromise = null;
      }
    })();
    return pendingPermissionsPromise;
  }

  // 确保当前用户的权限已加载（路由守卫与布局复用，并发自动去重）
  async function ensurePermissions(userId?: number) {
    if (loadedUserId.value !== null && (userId === undefined || loadedUserId.value === userId)) {
      return;
    }
    await getUserPermissions();
  }

  // 重置权限状态（退出登录或 401 时调用）
  function resetPermissions() {
    permissions.value = [];
    menuTree.value = [];
    loadedUserId.value = null;
    pendingPermissionsPromise = null;
  }

  async function getPermissionTree() {
    const res = await permissionApi.getPermissionTree();
    return res.data.list;
  }

  function buildMenuTree(menus: PermissionInfo[]): PermissionInfo[] {
    const menuMap = new Map<number, PermissionInfo>();
    const result: PermissionInfo[] = [];

    // 创建菜单映射
    menus.forEach(menu => {
      menuMap.set(menu.id, { ...menu, children: [] });
    });

    // 构建树形结构
    menus.forEach(menu => {
      const node = menuMap.get(menu.id)!;
      if (menu.parent_id) {
        const parent = menuMap.get(menu.parent_id);
        if (parent) {
          parent.children?.push(node);
        }
      } else {
        result.push(node);
      }
    });

    return result;
  }

  function hasPermission(code: string): boolean {
    return visiblePermissionCodes.value.has(code);
  }

  // 仅判断权限码是否存在（用于路由守卫，隐藏菜单型权限同样有效）
  function hasPermissionCode(code: string): boolean {
    return allPermissionCodes.value.has(code);
  }

  return {
    permissions,
    menuTree,
    loadedUserId,
    getUserPermissions,
    ensurePermissions,
    resetPermissions,
    getPermissionTree,
    hasPermission,
    hasPermissionCode,
  };
});
