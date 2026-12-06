<template>
  <div class="flex h-full flex-col bg-sidebar text-sidebar-foreground select-none">
    <!-- 品牌区（开放式侧边栏顶栏，无缝融入 SidebarInset 外框） -->
    <div class="shrink-0 px-2.5 pt-3 pb-2" :class="collapsed && 'px-2'">
      <Tooltip v-if="collapsed">
        <TooltipTrigger as-child>
          <button
            type="button"
            aria-label="DataX Admin 首页"
            class="mx-auto flex size-9 items-center justify-center rounded-lg transition-colors hover:bg-foreground/[0.05]"
            @click="handleBrandClick"
          >
            <span
              class="flex size-8 items-center justify-center rounded-lg bg-foreground text-background shadow-xs"
            >
              <svg class="size-4" viewBox="0 0 24 24" fill="none" aria-hidden="true">
                <path
                  d="M6.5 6.5L17.5 17.5M17.5 6.5L6.5 17.5"
                  stroke="currentColor"
                  stroke-width="2.2"
                  stroke-linecap="round"
                />
                <circle cx="6.5" cy="6.5" r="2" fill="currentColor" />
                <circle cx="17.5" cy="17.5" r="2" fill="currentColor" />
                <circle cx="17.5" cy="6.5" r="1.75" fill="currentColor" opacity="0.6" />
                <circle cx="6.5" cy="17.5" r="1.75" fill="currentColor" opacity="0.6" />
              </svg>
            </span>
          </button>
        </TooltipTrigger>
        <TooltipContent side="right" :side-offset="10">
          DataX Admin · 数据集成平台
        </TooltipContent>
      </Tooltip>

      <button
        v-else
        type="button"
        class="flex w-full items-center gap-2.5 rounded-lg px-2 py-1.5 text-left transition-colors hover:bg-foreground/[0.045]"
        @click="handleBrandClick"
      >
        <span
          class="flex size-8 shrink-0 items-center justify-center rounded-lg bg-foreground text-background shadow-xs"
        >
          <svg class="size-4" viewBox="0 0 24 24" fill="none" aria-hidden="true">
            <path
              d="M6.5 6.5L17.5 17.5M17.5 6.5L6.5 17.5"
              stroke="currentColor"
              stroke-width="2.2"
              stroke-linecap="round"
            />
            <circle cx="6.5" cy="6.5" r="2" fill="currentColor" />
            <circle cx="17.5" cy="17.5" r="2" fill="currentColor" />
            <circle cx="17.5" cy="6.5" r="1.75" fill="currentColor" opacity="0.6" />
            <circle cx="6.5" cy="17.5" r="1.75" fill="currentColor" opacity="0.6" />
          </svg>
        </span>
        <div class="min-w-0 flex-1">
          <div class="truncate text-[13.5px] leading-tight font-semibold tracking-tight text-foreground">
            DataX Admin
          </div>
          <div class="mt-0.5 truncate text-[11px] leading-tight text-muted-foreground">
            数据集成平台
          </div>
        </div>
      </button>
    </div>

    <!-- 分组导航菜单 -->
    <nav
      class="flex-1 overflow-y-auto py-1"
      :class="collapsed ? 'px-2' : 'px-2.5'"
      aria-label="主导航"
    >
      <div class="space-y-3">
        <div v-for="(group, groupIdx) in groupedMenus" :key="group.key">
          <!-- 分组标题 / 折叠态分割线 -->
          <div
            v-if="!collapsed"
            class="px-2.5 pb-1 text-[11px] font-medium tracking-wider text-muted-foreground/75"
            :class="groupIdx > 0 && 'pt-1'"
          >
            {{ group.label }}
          </div>
          <div
            v-else-if="groupIdx > 0"
            class="mx-auto my-2 h-px w-5 bg-border/80"
          />

          <div class="space-y-0.5">
            <template v-for="menu in group.items" :key="menu.id">
              <!-- 叶子菜单（折叠） -->
              <Tooltip v-if="!hasChildren(menu) && collapsed">
                <TooltipTrigger as-child>
                  <button
                    type="button"
                    :aria-label="menu.name"
                    :class="navItemClass(isActive(menu))"
                    @click="handleMenuClick(menu)"
                  >
                    <component
                      :is="iconFor(menu)"
                      class="size-4 shrink-0 stroke-[1.75]"
                      :class="isActive(menu) ? 'text-foreground' : 'text-muted-foreground group-hover:text-foreground'"
                    />
                  </button>
                </TooltipTrigger>
                <TooltipContent side="right" :side-offset="10">
                  {{ menu.name }}
                </TooltipContent>
              </Tooltip>

              <!-- 叶子菜单（展开） -->
              <button
                v-else-if="!hasChildren(menu)"
                type="button"
                :class="navItemClass(isActive(menu))"
                @click="handleMenuClick(menu)"
              >
                <component
                  :is="iconFor(menu)"
                  class="size-4 shrink-0 stroke-[1.75] transition-colors"
                  :class="isActive(menu) ? 'text-foreground' : 'text-muted-foreground/85 group-hover:text-foreground'"
                />
                <span class="truncate">{{ menu.name }}</span>
              </button>

              <!-- 分组菜单 -->
              <div v-else>
                <Tooltip v-if="collapsed">
                  <TooltipTrigger as-child>
                    <button
                      type="button"
                      :aria-label="menu.name"
                      :aria-expanded="isExpanded(menu)"
                      :class="navItemClass(isActive(menu))"
                      @click="handleParentClick(menu)"
                    >
                      <component
                        :is="iconFor(menu)"
                        class="size-4 shrink-0 stroke-[1.75]"
                        :class="isActive(menu) ? 'text-foreground' : 'text-muted-foreground group-hover:text-foreground'"
                      />
                    </button>
                  </TooltipTrigger>
                  <TooltipContent side="right" :side-offset="10">
                    {{ menu.name }}
                  </TooltipContent>
                </Tooltip>

                <button
                  v-else
                  type="button"
                  :aria-expanded="isExpanded(menu)"
                  :class="
                    navItemClass(
                      false,
                      isActive(menu) ? 'font-medium text-foreground' : undefined
                    )
                  "
                  @click="handleParentClick(menu)"
                >
                  <component
                    :is="iconFor(menu)"
                    class="size-4 shrink-0 stroke-[1.75] transition-colors"
                    :class="isActive(menu) ? 'text-foreground' : 'text-muted-foreground/85 group-hover:text-foreground'"
                  />
                  <span class="flex-1 truncate text-left">{{ menu.name }}</span>
                  <ChevronRight
                    class="size-3.5 shrink-0 text-muted-foreground/65 transition-transform duration-150"
                    :class="isExpanded(menu) && 'rotate-90 text-muted-foreground'"
                  />
                </button>

                <!-- 二级子菜单（shadcn SidebarMenuSub 风格竖向缩进线） -->
                <div
                  v-if="!collapsed && isExpanded(menu)"
                  class="submenu-panel mt-0.5 mb-1 ml-[17px] space-y-0.5 border-l border-border/90 pl-2.5"
                >
                  <button
                    v-for="child in visibleChildren(menu)"
                    :key="child.id"
                    type="button"
                    :title="child.name"
                    :class="
                      cn(
                        'group/child flex h-8 w-full items-center gap-2 rounded-md px-2.5 text-[13px] transition-all duration-150',
                        isActive(child)
                          ? 'bg-background font-medium text-foreground shadow-[0_1px_2px_rgba(9,9,11,0.06)] ring-1 ring-border/75 dark:bg-white/[0.08] dark:shadow-none dark:ring-white/[0.1]'
                          : 'text-sidebar-foreground/70 hover:bg-foreground/[0.045] hover:text-foreground'
                      )
                    "
                    @click="handleMenuClick(child)"
                  >
                    <component
                      v-if="childIcon(child)"
                      :is="childIcon(child)!"
                      class="size-3.5 shrink-0 stroke-[1.75] transition-colors"
                      :class="
                        isActive(child)
                          ? 'text-foreground'
                          : 'text-muted-foreground/75 group-hover/child:text-foreground'
                      "
                    />
                    <span
                      v-else
                      class="size-1.5 shrink-0 rounded-full transition-colors"
                      :class="
                        isActive(child)
                          ? 'bg-foreground'
                          : 'bg-muted-foreground/45 group-hover/child:bg-foreground/75'
                      "
                    />
                    <span class="truncate">{{ child.name }}</span>
                  </button>
                </div>
              </div>
            </template>
          </div>
        </div>
      </div>
    </nav>

    <!-- 底部紧凑状态卡片 -->
    <div class="shrink-0 p-2.5 pt-2" :class="collapsed && 'px-2'">
      <Tooltip v-if="collapsed">
        <TooltipTrigger as-child>
          <div
            class="mx-auto flex size-9 items-center justify-center rounded-lg border border-border/70 bg-background/80 shadow-[0_1px_1px_rgba(9,9,11,0.02)] dark:bg-white/[0.04] dark:shadow-none"
          >
            <span class="size-2 rounded-full bg-success ring-3 ring-success/20" />
          </div>
        </TooltipTrigger>
        <TooltipContent side="right" :side-offset="10">
          系统运行正常 · v1.0.0
        </TooltipContent>
      </Tooltip>

      <div
        v-else
        class="flex items-center justify-between gap-2 rounded-lg border border-border/75 bg-background/85 px-3 py-2 shadow-[0_1px_2px_rgba(9,9,11,0.03)] dark:bg-white/[0.04] dark:shadow-none"
      >
        <div class="flex min-w-0 items-center gap-2">
          <span class="size-2 shrink-0 rounded-full bg-success ring-3 ring-success/15" />
          <span class="truncate text-xs font-medium text-foreground/85">系统运行正常</span>
        </div>
        <span
          class="shrink-0 rounded bg-muted px-1.5 py-0.5 font-mono text-[10.5px] leading-none text-muted-foreground tabular-nums"
        >
          v1.0.0
        </span>
      </div>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { computed, onMounted, ref, watch } from 'vue'
import type { Component } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  Bot,
  Calendar,
  ChevronRight,
  Clock,
  Cloud,
  Code2,
  Database,
  FileText,
  LayoutDashboard,
  LayoutGrid,
  Lightbulb,
  Link as LinkIcon,
  List,
  Lock,
  Monitor,
  Settings,
  ShieldCheck,
  Terminal,
  User,
  Users,
  Wrench,
} from '@lucide/vue'
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'
import { useMenuStore } from '@/stores/menu'
import { cn } from '@/lib/utils'
import type { PermissionInfo } from '@/types/permission'

interface MenuGroup {
  key: string
  label: string
  items: PermissionInfo[]
}

const props = defineProps<{ collapsed?: boolean }>()
const emit = defineEmits<{ (e: 'navigate'): void; (e: 'toggle'): void }>()

const route = useRoute()
const router = useRouter()
const menuStore = useMenuStore()

// 后端返回的 Arco 图标编码 -> lucide 图标
const iconMap: Record<string, Component> = {
  'icon-dashboard': LayoutDashboard,
  'icon-apps': LayoutGrid,
  'icon-user': User,
  'icon-user-group': Users,
  'icon-safe': ShieldCheck,
  'icon-calendar': Calendar,
  'icon-unordered-list': List,
  'icon-clock-circle': Clock,
  'icon-desktop': Monitor,
  'icon-cloud': Cloud,
  'icon-file': FileText,
  'icon-bulb': Lightbulb,
  'icon-code': Code2,
  'icon-robot': Bot,
  'icon-common': Wrench,
  'icon-command': Terminal,
  'icon-lock': Lock,
  'icon-menu': List,
  'icon-link': LinkIcon,
  'icon-settings': Settings,
  'icon-database': Database,
}

const expandedMenus = ref<number[]>([])

const menuTree = computed(() => {
  const tree = menuStore.menuTree
  if (tree.length === 1 && tree[0].code === 'root' && tree[0].children) {
    return tree[0].children
  }
  return tree
})

function resolveGroupKey(menu: PermissionInfo): string {
  const seg = (menu.path || '').replace(/^\/+/, '').split('/')[0].toLowerCase()
  const code = (menu.code || '').toLowerCase()
  if (seg === 'dashboard' || code === 'dashboard') return 'overview'
  if (seg === 'job' || seg === 'kafka' || code.startsWith('job') || code.startsWith('kafka')) {
    return 'data'
  }
  if (seg === 'terminal' || seg === 'tools' || code.startsWith('terminal') || code.startsWith('tools')) {
    return 'ops'
  }
  if (seg === 'system' || code.startsWith('system')) return 'system'
  return 'other'
}

const GROUP_META: Array<{ key: string; label: string }> = [
  { key: 'overview', label: '概览' },
  { key: 'data', label: '数据与调度' },
  { key: 'ops', label: '运维与工具' },
  { key: 'system', label: '系统管理' },
  { key: 'other', label: '更多功能' },
]

const groupedMenus = computed<MenuGroup[]>(() => {
  const buckets = new Map<string, PermissionInfo[]>()
  for (const menu of menuTree.value) {
    if (menu.hidden) continue
    const key = resolveGroupKey(menu)
    const list = buckets.get(key)
    if (list) list.push(menu)
    else buckets.set(key, [menu])
  }
  return GROUP_META.filter(g => (buckets.get(g.key)?.length ?? 0) > 0).map(g => ({
    key: g.key,
    label: g.label,
    items: buckets.get(g.key)!,
  }))
})

function childIcon(menu: PermissionInfo): Component | null {
  return (menu.icon && iconMap[menu.icon]) || null
}

function iconFor(menu: PermissionInfo): Component {
  return (menu.icon && iconMap[menu.icon]) || LayoutGrid
}

function hasChildren(menu: PermissionInfo) {
  return !!menu.children?.length
}

function visibleChildren(menu: PermissionInfo) {
  return (menu.children || []).filter(child => !child.hidden)
}

function findMenuById(menus: PermissionInfo[], id: number): PermissionInfo | undefined {
  return menus.find(menu => menu.id === id)
}

function buildFullPath(menu: PermissionInfo): string {
  if (!menu.path) return '/'

  // 顶层菜单的直接子菜单
  if (menu.parent_id === 1) {
    return '/' + menu.path
  }

  const parent = findMenuById(menuStore.flatMenuList, menu.parent_id)
  if (parent && parent.parent_id === 1) {
    return '/' + parent.path + '/' + menu.path
  }

  return '/' + menu.path
}

function navItemClass(active: boolean, extra?: string) {
  return cn(
    'group relative flex h-8.5 w-full items-center gap-2.5 rounded-lg px-2.5 text-[13.5px] transition-all duration-150',
    props.collapsed && 'mx-auto size-9 justify-center px-0',
    active
      ? 'bg-background font-medium text-foreground shadow-[0_1px_2px_rgba(9,9,11,0.06)] ring-1 ring-border/75 dark:bg-white/[0.08] dark:shadow-none dark:ring-white/[0.1]'
      : 'text-sidebar-foreground/72 hover:bg-foreground/[0.045] hover:text-foreground',
    extra
  )
}

function isActive(menu: PermissionInfo) {
  const path = buildFullPath(menu)
  return route.path === path || route.path.startsWith(path + '/')
}

function isExpanded(menu: PermissionInfo) {
  return expandedMenus.value.includes(menu.id)
}

function expandForRoute() {
  const activeParents = menuTree.value
    .filter(menu => hasChildren(menu) && isActive(menu))
    .map(menu => menu.id)
  if (activeParents.length) {
    expandedMenus.value = activeParents
  }
}

function toggleSubmenu(menu: PermissionInfo) {
  expandedMenus.value = isExpanded(menu) ? [] : [menu.id]
}

function handleBrandClick() {
  emit('navigate')
  router.push('/')
}

function handleParentClick(menu: PermissionInfo) {
  // 收起状态下先展开侧边栏，再展开子菜单
  if (props.collapsed) {
    emit('toggle')
  }
  toggleSubmenu(menu)
}

async function handleMenuClick(menu: PermissionInfo) {
  emit('navigate')

  if (menu.is_external && menu.external_url) {
    if (menu.open_type === 0) {
      await router.push({ path: '/external-iframe', query: { url: menu.external_url } })
    } else {
      window.open(menu.external_url, '_blank', 'noopener,noreferrer')
    }
    return
  }

  if (menu.path) {
    await router.push(buildFullPath(menu))
  }
}

onMounted(async () => {
  try {
    await menuStore.ensureUserMenus()
  } catch {
    // 菜单加载失败由 store/拦截器记录
  }
  expandForRoute()
})

watch(
  [() => route.path, () => menuStore.menuList],
  () => expandForRoute()
)
</script>

<style scoped>
.submenu-panel {
  animation: submenu-in 150ms ease-out;
}

@keyframes submenu-in {
  from {
    opacity: 0;
    transform: translateY(-3px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

@media (prefers-reduced-motion: reduce) {
  .submenu-panel {
    animation: none;
  }
}
</style>
