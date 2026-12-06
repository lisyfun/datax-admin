import type { App, DirectiveBinding, WatchStopHandle } from 'vue';
import { watch } from 'vue';
import { usePermissionStore } from '@/stores/permission';

type PermissionValue = string | string[] | undefined;

interface PermissionElement extends HTMLElement {
  _permissionValue?: PermissionValue;
  _permissionWatcher?: WatchStopHandle;
}

function applyPermission(
  el: PermissionElement,
  permissionStore: ReturnType<typeof usePermissionStore>,
): void {
  const value = el._permissionValue;
  if (!value) {
    el.style.display = '';
    return;
  }

  const hasPermission = Array.isArray(value)
    ? value.some(code => permissionStore.hasPermission(code))
    : permissionStore.hasPermission(value);

  el.style.display = hasPermission ? '' : 'none';
}

/**
 * 权限指令
 * 用法：v-permission="'permission.code'"
 * 或者：v-permission="['permission.code1', 'permission.code2']"
 */
export default {
  install(app: App) {
    app.directive<PermissionElement, PermissionValue>('permission', {
      mounted(el, binding: DirectiveBinding<PermissionValue>) {
        const permissionStore = usePermissionStore();
        el._permissionValue = binding.value;

        applyPermission(el, permissionStore);

        // 浅监听 permissions 引用替换（无需 deep: true），动态绑定值变更也能读取最新 _permissionValue
        el._permissionWatcher = watch(
          () => permissionStore.permissions,
          () => applyPermission(el, permissionStore),
        );
      },

      updated(el, binding: DirectiveBinding<PermissionValue>) {
        el._permissionValue = binding.value;
        const permissionStore = usePermissionStore();
        applyPermission(el, permissionStore);
      },

      unmounted(el) {
        if (el._permissionWatcher) {
          el._permissionWatcher();
          delete el._permissionWatcher;
        }
        delete el._permissionValue;
      },
    });
  },
};
