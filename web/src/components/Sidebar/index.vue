<template>
  <div
    :class="
      cn(
        'sidebar-island-surface flex h-full w-full flex-col overflow-hidden text-sidebar-foreground select-none',
        !inDrawer && 'rounded-2xl border'
      )
    "
  >
    <!-- 品牌区 -->
    <div class="shrink-0 pt-3 pb-2" :class="collapsed ? 'px-2' : 'px-3'">
      <Tooltip :disabled="!collapsed">
        <TooltipTrigger as-child>
          <button
            type="button"
            aria-label="DataX Admin 首页"
            :class="
              cn(
                'group/brand flex items-center rounded-xl outline-none transition-colors duration-150 hover:bg-sidebar-accent/80 focus-visible:ring-2 focus-visible:ring-sidebar-ring',
                collapsed ? 'mx-auto size-10 justify-center' : 'w-full gap-2.5 px-1.5 py-1.5 text-left'
              )
            "
            @click="handleBrandClick"
          >
            <span
              class="relative flex size-8 shrink-0 items-center justify-center overflow-hidden rounded-[10px] bg-sidebar-primary text-sidebar-primary-foreground shadow-sm transition-transform duration-200 ease-out group-hover/brand:scale-[1.05] motion-reduce:transition-none"
            >
              <span
                class="pointer-events-none absolute inset-0 bg-gradient-to-b from-sidebar-primary-foreground/20 to-transparent"
                aria-hidden="true"
              />
              <svg class="relative size-4" viewBox="0 0 24 24" fill="none" aria-hidden="true">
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
            <div v-if="!collapsed" class="min-w-0 flex-1">
              <div class="flex items-center gap-1.5">
                <span
                  class="truncate text-[13.5px] leading-tight font-semibold tracking-tight text-sidebar-accent-foreground"
                >
                  DataX Admin
                </span>
                <span
                  class="sidebar-kbd shrink-0 rounded-md px-1.5 py-0.5 font-mono text-[10px] leading-none font-medium tabular-nums"
                >
                  v1.0
                </span>
              </div>
              <div class="mt-0.5 truncate text-[11px] leading-tight text-sidebar-muted-foreground">
                数据集成平台
              </div>
            </div>
          </button>
        </TooltipTrigger>
        <TooltipContent side="right" :side-offset="10">DataX Admin · 数据集成平台</TooltipContent>
      </Tooltip>
    </div>

    <!-- 快捷菜单搜索框（⌘K 风格） -->
    <div class="shrink-0 pb-2.5" :class="collapsed ? 'px-2' : 'px-3'">
      <Tooltip v-if="collapsed">
        <TooltipTrigger as-child>
          <button
            type="button"
            aria-label="搜索菜单"
            class="sidebar-search-box mx-auto flex size-9 items-center justify-center rounded-xl text-sidebar-muted-foreground outline-none transition-all duration-150 hover:text-sidebar-accent-foreground focus-visible:ring-2 focus-visible:ring-sidebar-ring"
            @click="handleCollapsedSearchClick"
          >
            <Search class="size-4 stroke-[1.85]" />
          </button>
        </TooltipTrigger>
        <TooltipContent side="right" :side-offset="10">
          搜索菜单 ({{ shortcutHint }})
        </TooltipContent>
      </Tooltip>

      <div
        v-else
        class="sidebar-search-box flex h-9 w-full items-center gap-2 rounded-xl px-2.5 transition-all duration-150"
      >
        <Search class="size-3.5 shrink-0 text-sidebar-muted-foreground" />
        <input
          ref="searchInputRef"
          v-model="searchQuery"
          type="text"
          placeholder="搜索菜单..."
          aria-label="搜索菜单"
          class="min-w-0 flex-1 bg-transparent text-[12.5px] text-sidebar-accent-foreground placeholder:text-sidebar-muted-foreground/85 outline-none"
          @keydown.esc.stop.prevent="handleSearchEscape"
        />
        <button
          v-if="searchQuery"
          type="button"
          aria-label="清空搜索"
          class="flex size-5 shrink-0 items-center justify-center rounded-md text-sidebar-muted-foreground transition-colors hover:bg-sidebar-accent hover:text-sidebar-accent-foreground"
          @click="clearSearch(true)"
        >
          <X class="size-3" />
        </button>
        <kbd
          v-else
          class="sidebar-kbd pointer-events-none inline-flex h-5 shrink-0 items-center rounded-md px-1.5 font-mono text-[10px] leading-none font-medium"
        >
          {{ shortcutHint }}
        </kbd>
      </div>
    </div>

    <div class="mx-3 h-px shrink-0 bg-sidebar-border/75" :class="collapsed && 'mx-2.5'" />

    <!-- 分组导航菜单 -->
    <nav
      class="flex-1 overflow-x-hidden overflow-y-auto pt-3 pb-3"
      :class="collapsed ? 'px-2' : 'px-3'"
      aria-label="主导航"
    >
      <!-- 搜索无结果态 -->
      <div
        v-if="normalizedQuery && !filteredGroupedMenus.length && !collapsed"
        class="flex flex-col items-center justify-center px-3 py-10 text-center"
      >
        <div
          class="sidebar-search-box mb-2.5 flex size-9 items-center justify-center rounded-xl text-sidebar-muted-foreground"
        >
          <Search class="size-4" />
        </div>
        <p class="max-w-full truncate text-xs font-medium text-sidebar-accent-foreground">
          未找到“{{ searchQuery.trim() }}”
        </p>
        <p class="mt-0.5 text-[11px] text-sidebar-muted-foreground">请尝试其他菜单关键词</p>
        <button
          type="button"
          class="mt-3 rounded-lg border border-sidebar-border bg-sidebar-active px-2.5 py-1 text-[11.5px] font-medium text-sidebar-active-foreground shadow-sidebar-item transition-colors hover:bg-sidebar-accent"
          @click="clearSearch(true)"
        >
          清空筛选
        </button>
      </div>

      <div v-else class="space-y-4">
        <div
          v-for="(group, groupIdx) in filteredGroupedMenus"
          :key="group.key"
          role="group"
          :aria-label="group.label"
        >
          <!-- 分组标题 / 折叠态分割线 -->
          <div
            v-if="!collapsed"
            class="flex h-6 items-center px-2 text-[11px] font-medium tracking-[0.04em] text-sidebar-muted-foreground"
          >
            {{ group.label }}
          </div>
          <div v-else-if="groupIdx > 0" class="mx-auto my-2.5 h-px w-5 bg-sidebar-border" />

          <ul class="space-y-1">
            <li v-for="menu in group.items" :key="menu.id">
              <!-- 叶子菜单 -->
              <Tooltip v-if="!hasChildren(menu)" :disabled="!collapsed">
                <TooltipTrigger as-child>
                  <button
                    type="button"
                    :aria-label="collapsed ? menu.name : undefined"
                    :aria-current="isActive(menu) ? 'page' : undefined"
                    :class="navItemClass(isActive(menu))"
                    @click="handleMenuClick(menu)"
                  >
                    <span :class="moduleBadgeWrapClass(menu, isActive(menu))">
                      <component :is="iconFor(menu)" class="size-3.5 shrink-0 stroke-[1.9]" />
                    </span>
                    <span v-if="!collapsed" class="truncate">{{ menu.name }}</span>
                  </button>
                </TooltipTrigger>
                <TooltipContent side="right" :side-offset="10">{{ menu.name }}</TooltipContent>
              </Tooltip>

              <!-- 分组菜单 -->
              <template v-else>
                <Tooltip :disabled="!collapsed">
                  <TooltipTrigger as-child>
                    <button
                      type="button"
                      :aria-label="collapsed ? menu.name : undefined"
                      :aria-expanded="isMenuExpanded(menu)"
                      :class="
                        collapsed
                          ? navItemClass(isActive(menu))
                          : navItemClass(
                              false,
                              isActive(menu)
                                ? 'font-medium text-sidebar-accent-foreground'
                                : undefined
                            )
                      "
                      @click="handleParentClick(menu)"
                    >
                      <span :class="moduleBadgeWrapClass(menu, isActive(menu))">
                        <component :is="iconFor(menu)" class="size-3.5 shrink-0 stroke-[1.9]" />
                      </span>
                      <template v-if="!collapsed">
                        <span class="flex-1 truncate text-left">{{ menu.name }}</span>
                        <ChevronRight
                          class="size-3.5 shrink-0 text-sidebar-muted-foreground transition-transform duration-200 ease-out group-hover:text-sidebar-accent-foreground motion-reduce:transition-none"
                          :class="isMenuExpanded(menu) && 'rotate-90'"
                        />
                      </template>
                    </button>
                  </TooltipTrigger>
                  <TooltipContent side="right" :side-offset="10">{{ menu.name }}</TooltipContent>
                </Tooltip>

                <!-- 二级子菜单：grid-rows 双向平滑过渡 + 竖向引导线与发光指示条 -->
                <div
                  v-if="!collapsed"
                  class="grid transition-[grid-template-rows,opacity] duration-200 ease-out motion-reduce:transition-none"
                  :class="
                    isMenuExpanded(menu)
                      ? 'grid-rows-[1fr] opacity-100'
                      : 'grid-rows-[0fr] opacity-0'
                  "
                  :inert="!isMenuExpanded(menu) || undefined"
                >
                  <div class="min-h-0 overflow-hidden">
                    <ul
                      class="mt-1 mb-1.5 ml-[21px] space-y-0.5 border-l border-sidebar-border pl-2.5"
                    >
                      <li v-for="child in visibleChildren(menu)" :key="child.id" class="relative">
                        <button
                          type="button"
                          :title="child.name"
                          :aria-current="isActive(child) ? 'page' : undefined"
                          :class="
                            cn(
                              'group/child relative flex h-8.5 w-full items-center gap-2 rounded-lg border px-2.5 text-[13px] outline-none transition-all duration-150 motion-reduce:transition-none focus-visible:ring-2 focus-visible:ring-sidebar-ring',
                              'before:absolute before:top-1/2 before:-left-[11.5px] before:h-4 before:w-[2.5px] before:-translate-y-1/2 before:rounded-full before:transition-all before:duration-150',
                              isActive(child)
                                ? 'sidebar-active-pill font-medium before:bg-sidebar-indicator before:shadow-sidebar-indicator'
                                : 'border-transparent text-sidebar-foreground/85 before:bg-transparent hover:bg-sidebar-accent/85 hover:text-sidebar-accent-foreground'
                            )
                          "
                          @click="handleMenuClick(child)"
                        >
                          <component
                            v-if="childIcon(child)"
                            :is="childIcon(child)!"
                            class="size-3.5 shrink-0 stroke-[1.75] transition-colors duration-150"
                            :class="
                              isActive(child)
                                ? 'text-sidebar-indicator'
                                : 'text-sidebar-muted-foreground group-hover/child:text-sidebar-accent-foreground'
                            "
                          />
                          <span class="truncate">{{ child.name }}</span>
                        </button>
                      </li>
                    </ul>
                  </div>
                </div>
              </template>
            </li>
          </ul>
        </div>
      </div>
    </nav>

    <!-- 底部用户区（shadcn sidebar-07 / Linear 风格） -->
    <div class="shrink-0 border-t border-sidebar-border/80 p-2.5" :class="collapsed && 'px-2'">
      <DropdownMenu>
        <Tooltip :disabled="!collapsed">
          <TooltipTrigger as-child>
            <DropdownMenuTrigger as-child>
              <button
                type="button"
                :aria-label="collapsed ? userDisplayName : undefined"
                :class="
                  cn(
                    'group/user flex items-center rounded-xl outline-none transition-colors duration-150 hover:bg-sidebar-accent/85 focus-visible:ring-2 focus-visible:ring-sidebar-ring data-[state=open]:bg-sidebar-accent',
                    collapsed
                      ? 'mx-auto size-10 justify-center'
                      : 'w-full gap-2.5 px-2 py-1.5 text-left'
                  )
                "
              >
                <span class="relative shrink-0">
                  <Avatar class="size-7.5 rounded-lg ring-1 ring-sidebar-border">
                    <AvatarImage v-if="userInfo.avatar" :src="userInfo.avatar" alt="" />
                    <AvatarFallback
                      class="rounded-lg bg-sidebar-primary/14 text-[11px] font-semibold text-sidebar-primary"
                    >
                      {{ initials }}
                    </AvatarFallback>
                  </Avatar>
                  <span
                    class="absolute -right-0.5 -bottom-0.5 size-2 rounded-full bg-success ring-2 ring-sidebar"
                    title="系统运行正常"
                  />
                </span>

                <template v-if="!collapsed">
                  <div class="min-w-0 flex-1">
                    <div
                      class="truncate text-[13px] leading-tight font-medium text-sidebar-accent-foreground"
                    >
                      {{ userDisplayName }}
                    </div>
                    <div
                      class="mt-0.5 truncate text-[11px] leading-tight text-sidebar-muted-foreground"
                    >
                      {{ userInfo.email || '系统管理员' }}
                    </div>
                  </div>
                  <ChevronsUpDown
                    class="size-3.5 shrink-0 text-sidebar-muted-foreground transition-colors group-hover/user:text-sidebar-accent-foreground"
                  />
                </template>
              </button>
            </DropdownMenuTrigger>
          </TooltipTrigger>
          <TooltipContent side="right" :side-offset="10">
            {{ userDisplayName }} · 系统运行正常
          </TooltipContent>
        </Tooltip>

        <DropdownMenuContent
          :side="collapsed ? 'right' : 'top'"
          :align="collapsed ? 'end' : 'start'"
          :side-offset="8"
          class="w-56"
        >
          <DropdownMenuLabel class="px-2.5 py-2 font-normal">
            <div class="flex items-center gap-2.5">
              <Avatar class="size-8 rounded-lg ring-1 ring-border">
                <AvatarImage v-if="userInfo.avatar" :src="userInfo.avatar" alt="" />
                <AvatarFallback
                  class="rounded-lg bg-primary/12 text-xs font-semibold text-primary"
                >
                  {{ initials }}
                </AvatarFallback>
              </Avatar>
              <div class="min-w-0 flex-1">
                <div class="truncate text-[13px] font-medium text-foreground">
                  {{ userDisplayName }}
                </div>
                <div class="mt-0.5 truncate text-xs text-muted-foreground">
                  {{ userInfo.email || '系统管理员' }}
                </div>
              </div>
            </div>
          </DropdownMenuLabel>
          <DropdownMenuSeparator />
          <DropdownMenuItem @select="handleProfileClick">
            <User class="size-4 text-muted-foreground" />
            个人中心
          </DropdownMenuItem>
          <DropdownMenuSeparator />
          <DropdownMenuItem
            class="text-destructive focus:bg-destructive/10 focus:text-destructive"
            @select="emit('logout')"
          >
            <LogOut class="size-4" />
            退出登录
          </DropdownMenuItem>
          <DropdownMenuSeparator />
          <div
            class="flex items-center justify-between px-2.5 py-1.5 text-[11px] text-muted-foreground"
          >
            <span class="flex items-center gap-1.5">
              <span class="size-1.5 rounded-full bg-success" />
              系统运行正常
            </span>
            <span class="font-mono tabular-nums">v1.0.0</span>
          </div>
        </DropdownMenuContent>
      </DropdownMenu>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import type { Component } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  Bot,
  Calendar,
  ChevronRight,
  ChevronsUpDown,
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
  LogOut,
  Monitor,
  Search,
  Settings,
  ShieldCheck,
  Terminal,
  User,
  Users,
  Wrench,
  X,
} from '@lucide/vue'
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'
import { useMenuStore } from '@/stores/menu'
import { useUserStore } from '@/stores/user'
import { cn } from '@/lib/utils'
import type { PermissionInfo } from '@/types/permission'

interface MenuGroup {
  key: string
  label: string
  items: PermissionInfo[]
}

const props = defineProps<{ collapsed?: boolean; inDrawer?: boolean }>()
const emit = defineEmits<{
  (e: 'navigate'): void
  (e: 'toggle'): void
  (e: 'logout'): void
}>()

const route = useRoute()
const router = useRouter()
const menuStore = useMenuStore()
const userStore = useUserStore()

const searchQuery = ref('')
const searchInputRef = ref<HTMLInputElement | null>(null)
const pendingSearchFocus = ref(false)

const isMac =
  typeof navigator !== 'undefined' &&
  /Mac|iPod|iPhone|iPad/i.test(navigator.platform || navigator.userAgent)
const shortcutHint = isMac ? '⌘K' : 'Ctrl K'

const normalizedQuery = computed(() => searchQuery.value.trim().toLowerCase())

const userInfo = computed(() => ({
  username: userStore.userInfo?.username || '',
  nickname: userStore.userInfo?.nickname || '',
  email: userStore.userInfo?.email || '',
  avatar: userStore.userInfo?.avatar || '',
}))

const userDisplayName = computed(
  () => userInfo.value.nickname || userInfo.value.username || '管理员'
)

const initials = computed(() => {
  const name = userInfo.value.nickname || userInfo.value.username
  return name ? name.trim().charAt(0).toUpperCase() : 'A'
})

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

const MODULE_BADGE_PALETTE = [
  'sidebar-badge-indigo',
  'sidebar-badge-blue',
  'sidebar-badge-emerald',
  'sidebar-badge-amber',
  'sidebar-badge-violet',
  'sidebar-badge-rose',
] as const

function moduleBadgeClass(menu: PermissionInfo): string {
  const seg = (menu.path || '').replace(/^\/+/, '').split('/')[0].toLowerCase()
  const code = (menu.code || '').toLowerCase()
  if (seg === 'dashboard' || code === 'dashboard') return 'sidebar-badge-indigo'
  if (seg === 'job' || code.startsWith('job')) return 'sidebar-badge-blue'
  if (seg === 'kafka' || code.startsWith('kafka') || seg === 'data' || code.startsWith('data')) {
    return 'sidebar-badge-emerald'
  }
  if (seg === 'terminal' || code.startsWith('terminal')) return 'sidebar-badge-amber'
  if (seg === 'tools' || code.startsWith('tools')) return 'sidebar-badge-violet'
  if (seg === 'system' || code.startsWith('system')) return 'sidebar-badge-rose'

  const seed = menu.code || menu.path || String(menu.id)
  let hash = 0
  for (let i = 0; i < seed.length; i++) {
    hash = (hash * 31 + seed.charCodeAt(i)) >>> 0
  }
  return MODULE_BADGE_PALETTE[hash % MODULE_BADGE_PALETTE.length]
}

function moduleBadgeWrapClass(menu: PermissionInfo, active: boolean) {
  return cn(
    'sidebar-icon-badge flex size-7 shrink-0 items-center justify-center rounded-lg transition-transform duration-200 ease-out motion-reduce:transition-none group-hover:scale-[1.06]',
    active && 'scale-[1.04]',
    moduleBadgeClass(menu)
  )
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
  if (
    seg === 'terminal' ||
    seg === 'tools' ||
    code.startsWith('terminal') ||
    code.startsWith('tools')
  ) {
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

function matchesQuery(menu: PermissionInfo, q: string): boolean {
  return (
    (menu.name || '').toLowerCase().includes(q) || (menu.path || '').toLowerCase().includes(q)
  )
}

const filteredGroupedMenus = computed<MenuGroup[]>(() => {
  const q = normalizedQuery.value
  if (!q) return groupedMenus.value

  const result: MenuGroup[] = []
  for (const group of groupedMenus.value) {
    const items: PermissionInfo[] = []
    for (const menu of group.items) {
      if (!hasChildren(menu)) {
        if (matchesQuery(menu, q)) items.push(menu)
        continue
      }
      if (matchesQuery(menu, q)) {
        items.push(menu)
        continue
      }
      const matchedChildren = visibleChildren(menu).filter(child => matchesQuery(child, q))
      if (matchedChildren.length) {
        items.push({ ...menu, children: matchedChildren })
      }
    }
    if (items.length) {
      result.push({ ...group, items })
    }
  }
  return result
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
    'group relative flex h-10 w-full items-center gap-2.5 rounded-xl border px-2 text-[13.5px] leading-none outline-none transition-all duration-150 motion-reduce:transition-none focus-visible:ring-2 focus-visible:ring-sidebar-ring',
    props.collapsed && 'mx-auto size-10 justify-center px-0',
    active
      ? cn(
          'sidebar-active-pill font-medium',
          !props.collapsed &&
            'before:absolute before:top-1/2 before:-left-[1px] before:h-5 before:w-[3px] before:-translate-y-1/2 before:rounded-r-full before:bg-sidebar-indicator before:shadow-sidebar-indicator'
        )
      : 'border-transparent text-sidebar-foreground hover:bg-sidebar-accent/85 hover:text-sidebar-accent-foreground',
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

function isMenuExpanded(menu: PermissionInfo) {
  return Boolean(normalizedQuery.value) || isExpanded(menu)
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

function focusSearchInput() {
  nextTick(() => {
    searchInputRef.value?.focus()
    searchInputRef.value?.select()
  })
}

function clearSearch(refocus = false) {
  searchQuery.value = ''
  if (refocus) {
    nextTick(() => searchInputRef.value?.focus())
  }
}

function handleSearchEscape() {
  if (searchQuery.value) {
    searchQuery.value = ''
  }
  searchInputRef.value?.blur()
}

function handleCollapsedSearchClick() {
  pendingSearchFocus.value = true
  emit('toggle')
}

function handleGlobalKeydown(e: KeyboardEvent) {
  if (props.inDrawer) return
  if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
    e.preventDefault()
    if (props.collapsed) {
      pendingSearchFocus.value = true
      emit('toggle')
    } else {
      focusSearchInput()
    }
  }
}

function handleBrandClick() {
  emit('navigate')
  router.push('/')
}

function handleProfileClick() {
  emit('navigate')
  router.push('/profile')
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
  window.addEventListener('keydown', handleGlobalKeydown)
  try {
    await menuStore.ensureUserMenus()
  } catch {
    // 菜单加载失败由 store/拦截器记录
  }
  expandForRoute()
})

onUnmounted(() => {
  window.removeEventListener('keydown', handleGlobalKeydown)
})

watch(
  () => props.collapsed,
  isCollapsed => {
    if (!isCollapsed && pendingSearchFocus.value) {
      pendingSearchFocus.value = false
      focusSearchInput()
    }
  }
)

watch(
  [() => route.path, () => menuStore.menuList],
  () => expandForRoute()
)
</script>
