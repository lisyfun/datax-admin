import { defineStore } from 'pinia';
import * as permissionApi from '@/api/permission';
import type { PermissionInfo } from '@/types/permission';

interface MenuState {
  menuList: PermissionInfo[];
  loading: boolean;
  loaded: boolean;
}

let pendingMenuFetch: Promise<void> | null = null;

export const useMenuStore = defineStore('menu', {
  state: (): MenuState => ({
    menuList: [],
    loading: false,
    loaded: false,
  }),

  getters: {
    // 获取树形菜单
    menuTree(): PermissionInfo[] {
      // 如果menuList已经是树形结构，直接返回
      return this.menuList;
    },

    // 获取扁平化的菜单列表（用于路径构建）
    flatMenuList(): PermissionInfo[] {
      const flatten = (menus: PermissionInfo[]): PermissionInfo[] => {
        let result: PermissionInfo[] = [];
        for (const menu of menus) {
          result.push(menu);
          if (menu.children && menu.children.length > 0) {
            result = result.concat(flatten(menu.children));
          }
        }
        return result;
      };
      return flatten(this.menuList);
    },
  },

  actions: {
    // 获取用户菜单列表（并发去重）
    async fetchUserMenus() {
      if (pendingMenuFetch) {
        return pendingMenuFetch;
      }
      this.loading = true;
      pendingMenuFetch = (async () => {
        try {
          const { data } = await permissionApi.getUserMenus();
          this.menuList = data.list || [];
          this.loaded = true;
        } catch (error) {
          console.error('获取用户菜单列表失败:', error);
          throw error;
        } finally {
          this.loading = false;
          pendingMenuFetch = null;
        }
      })();
      return pendingMenuFetch;
    },

    // 确保菜单已加载（已加载直接复用，并发自动去重）
    async ensureUserMenus() {
      if (this.loaded && this.menuList.length > 0) {
        return;
      }
      await this.fetchUserMenus();
    },

    // 重置状态
    resetMenuState() {
      this.menuList = [];
      this.loading = false;
      this.loaded = false;
      pendingMenuFetch = null;
    },
  },
});
