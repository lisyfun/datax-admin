<template>
  <div class="app-shell-backdrop flex h-dvh overflow-hidden text-foreground">
    <!-- 桌面端刚性工业侧边栏 (>= lg) -->
    <aside
      class="hidden shrink-0 transition-[width] duration-150 ease-out lg:flex"
      :class="collapsed ? 'w-[68px]' : 'w-[256px]'"
    >
      <Sidebar :collapsed="collapsed" @toggle="toggleSidebar" @logout="logoutOpen = true" />
    </aside>

    <!-- 右侧主工作区刚性容器 -->
    <div
      class="workspace-island-surface flex min-h-0 min-w-0 flex-1 flex-col overflow-hidden"
    >
      <!-- 工业指令顶栏 -->
      <header
        class="workspace-header-surface sticky top-0 z-30 flex h-12 shrink-0 items-center gap-2 px-3 md:px-4"
      >
        <!-- 移动端 / 平板侧边抽屉 (< lg) -->
        <Sheet v-model:open="mobileOpen">
          <SheetTrigger as-child>
            <Button
              variant="outline"
              size="icon"
              class="size-8 rounded-none text-foreground lg:hidden"
              aria-label="打开菜单"
            >
              <Menu class="size-[17px]" />
            </Button>
          </SheetTrigger>
          <SheetContent
            side="left"
            class="w-[256px] rounded-none border-r border-border-strong bg-sidebar p-0 data-[side=left]:w-[256px]"
          >
            <SheetTitle class="sr-only">导航菜单</SheetTitle>
            <Sidebar in-drawer @navigate="mobileOpen = false" @logout="logoutOpen = true" />
          </SheetContent>
        </Sheet>

        <!-- 桌面端收起/展开 (>= lg) -->
        <Tooltip>
          <TooltipTrigger as-child>
            <Button
              variant="outline"
              size="icon"
              class="hidden size-8 rounded-none text-foreground lg:inline-flex"
              :aria-label="collapsed ? '展开侧边栏' : '收起侧边栏'"
              @click="toggleSidebar"
            >
              <PanelLeftOpen v-if="collapsed" class="size-[16px]" />
              <PanelLeftClose v-else class="size-[16px]" />
            </Button>
          </TooltipTrigger>
          <TooltipContent side="bottom">
            {{ collapsed ? '展开侧边栏' : '收起侧边栏' }}
          </TooltipContent>
        </Tooltip>

        <!-- 遥测风格面包屑 -->
        <nav class="flex min-w-0 items-center gap-1.5 pl-1 font-mono text-[12px]" aria-label="面包屑">
          <span class="hidden text-[10px] font-bold tracking-[0.12em] uppercase text-industrial-signal sm:inline">
            SYS://
          </span>
          <template v-for="(item, index) in breadcrumbs" :key="item + index">
            <span v-if="index > 0" class="shrink-0 text-muted-foreground/60">/</span>
            <span
              class="truncate uppercase tracking-[0.04em]"
              :class="
                index === breadcrumbs.length - 1
                  ? 'font-bold text-foreground'
                  : 'text-muted-foreground'
              "
            >
              {{ item }}
            </span>
          </template>
        </nav>

        <div class="flex-1" />

        <!-- 右侧机械工具条 -->
        <div class="flex items-center gap-2">
          <div class="workspace-toolbar-pill flex items-center divide-x divide-border-strong/70">
            <Tooltip>
              <TooltipTrigger as-child>
                <Button
                  variant="ghost"
                  size="icon"
                  class="size-8 rounded-none border-0 text-foreground/80 hover:bg-primary hover:text-primary-foreground"
                  aria-label="刷新当前页面"
                  @click="handleRefresh"
                >
                  <RefreshCw class="size-[14px]" :class="isRefreshing && 'animate-spin'" />
                </Button>
              </TooltipTrigger>
              <TooltipContent side="bottom">刷新页面</TooltipContent>
            </Tooltip>

            <Tooltip>
              <TooltipTrigger as-child>
                <Button
                  variant="ghost"
                  size="icon"
                  class="size-8 rounded-none border-0 text-foreground/80 hover:bg-primary hover:text-primary-foreground"
                  :aria-label="isDark ? '切换到亮色主题' : '切换到暗色主题'"
                  @click="toggleTheme"
                >
                  <Sun v-if="isDark" class="size-[14px]" />
                  <Moon v-else class="size-[14px]" />
                </Button>
              </TooltipTrigger>
              <TooltipContent side="bottom">
                {{ isDark ? '切换至 SWISS PRINT 亮色' : '切换至 CRT TELEMETRY 暗色' }}
              </TooltipContent>
            </Tooltip>

            <Tooltip>
              <TooltipTrigger as-child>
                <Button
                  variant="ghost"
                  size="icon"
                  class="hidden size-8 rounded-none border-0 text-foreground/80 hover:bg-primary hover:text-primary-foreground sm:inline-flex"
                  :aria-label="isFullscreen ? '退出全屏' : '全屏'"
                  @click="toggleFullscreen"
                >
                  <Minimize v-if="isFullscreen" class="size-[14px]" />
                  <Maximize v-else class="size-[14px]" />
                </Button>
              </TooltipTrigger>
              <TooltipContent side="bottom">
                {{ isFullscreen ? '退出全屏' : '全屏模式' }}
              </TooltipContent>
            </Tooltip>
          </div>

          <DropdownMenu>
            <DropdownMenuTrigger as-child>
              <Button
                variant="outline"
                class="h-8 gap-2 rounded-none px-1.5 pr-2"
              >
                <Avatar class="size-5.5 rounded-none">
                  <AvatarImage v-if="userInfo.avatar" :src="userInfo.avatar" alt="" />
                  <AvatarFallback class="rounded-none bg-primary font-mono text-[10px] font-bold text-primary-foreground">
                    {{ initials }}
                  </AvatarFallback>
                </Avatar>
                <span class="hidden max-w-32 truncate font-mono text-[12px] font-semibold sm:inline">
                  {{ userInfo.nickname || userInfo.username || '未登录' }}
                </span>
                <ChevronDown class="hidden size-3.5 text-muted-foreground sm:block" />
              </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end" class="w-52">
              <DropdownMenuLabel class="px-2.5 py-2 font-normal">
                <div class="truncate text-[13px] font-medium text-foreground">
                  {{ userInfo.nickname || userInfo.username || '管理员' }}
                </div>
                <div class="mt-0.5 truncate text-xs text-muted-foreground">
                  {{ userInfo.email || '系统管理员' }}
                </div>
              </DropdownMenuLabel>
              <DropdownMenuSeparator />
              <DropdownMenuItem @select="router.push('/profile')">
                <User class="size-4 text-muted-foreground" />
                个人中心
              </DropdownMenuItem>
              <DropdownMenuSeparator />
              <DropdownMenuItem
                class="text-destructive focus:bg-destructive/10 focus:text-destructive"
                @select="logoutOpen = true"
              >
                <LogOut class="size-4" />
                退出登录
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
        </div>
      </header>

      <!-- 主内容画布：区分全屏工作台 / 视口贴合列表工作区 / 自然滚动页面 -->
      <main :class="mainClass" :data-layout-mode="layoutMode">
        <div :class="contentContainerClass">
          <router-view v-slot="{ Component }">
            <transition name="page" mode="out-in">
              <component :is="Component" />
            </transition>
          </router-view>
        </div>
      </main>
    </div>

    <!-- 退出确认 -->
    <ConfirmDialog
      v-model:open="logoutOpen"
      title="退出登录"
      description="确定要退出当前账号并返回登录页吗？"
      confirm-text="确认退出"
      destructive
      :loading="loggingOut"
      @confirm="handleLogout"
    />

    <!-- 全局文件传输悬浮进度环与管理面板（跨菜单持久显示） -->
    <TransferFloatingPanel />
  </div>
</template>

<script lang="ts" setup>
import { computed, onMounted, onUnmounted, provide, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  ChevronDown,
  LogOut,
  Maximize,
  Menu,
  Minimize,
  Moon,
  PanelLeftClose,
  PanelLeftOpen,
  RefreshCw,
  Sun,
  User,
} from '@lucide/vue'
import { toast } from 'vue-sonner'
import { Button } from '@/components/ui/button'
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import {
  Sheet,
  SheetContent,
  SheetTitle,
  SheetTrigger,
} from '@/components/ui/sheet'
import { Separator } from '@/components/ui/separator'
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import Sidebar from '@/components/Sidebar/index.vue'
import TransferFloatingPanel from '@/views/terminal/list/TransferFloatingPanel.vue'
import * as userApi from '@/api/user'
import { useMenuStore } from '@/stores/menu'
import { usePermissionStore } from '@/stores/permission'
import { useUserStore } from '@/stores/user'
import { getStoredTheme, setTheme } from '@/lib/theme'

type LayoutMode = 'scroll' | 'workspace' | 'flush'

const SIDEBAR_STORAGE_KEY = 'datax_sidebar_collapsed'

const FLUSH_ROUTES = new Set<string>(['TerminalConnect'])
const WORKSPACE_ROUTES = new Set<string>([
  'Dashboard',
  'JobList',
  'JobHistory',
  'TerminalList',
  'KafkaCluster',
  'KafkaTopic',
  'Users',
  'Roles',
  'Permissions',
  'OperationLogs',
  'JsonFormatter',
  'Crypto',
  'Redis',
  'ExternalIframe',
])

const route = useRoute()
const router = useRouter()
const menuStore = useMenuStore()
const permissionStore = usePermissionStore()
const userStore = useUserStore()

const collapsed = ref(localStorage.getItem(SIDEBAR_STORAGE_KEY) === 'true')
const mobileOpen = ref(false)
const logoutOpen = ref(false)
const loggingOut = ref(false)
const isDark = ref(getStoredTheme() === 'dark')
const isFullscreen = ref(false)
const isRefreshing = ref(false)

// 兼容尚未迁移的页面
provide('collapsed', collapsed)
provide('isDarkMode', isDark)
provide('triggerRefresh', () => handleRefresh())

const userInfo = computed(() => ({
  username: userStore.userInfo?.username || '',
  nickname: userStore.userInfo?.nickname || '',
  email: userStore.userInfo?.email || '',
  avatar: userStore.userInfo?.avatar || '',
}))

const initials = computed(() => {
  const name = userInfo.value.nickname || userInfo.value.username
  return name ? name.trim().charAt(0).toUpperCase() : 'A'
})

const breadcrumbs = computed(() => {
  const items = route.matched
    .map(record => (record.meta?.title as string) || (record.name as string))
    .filter(Boolean)
  if (items.length > 1 && items[0] === '首页') {
    items.shift()
  }
  return items.length ? items : ['首页']
})

const layoutMode = computed<LayoutMode>(() => {
  const explicit = route.meta?.layout as LayoutMode | undefined
  if (explicit === 'flush' || explicit === 'workspace' || explicit === 'scroll') {
    return explicit
  }
  const routeName = typeof route.name === 'string' ? route.name : ''
  if (FLUSH_ROUTES.has(routeName)) return 'flush'
  if (WORKSPACE_ROUTES.has(routeName)) return 'workspace'
  return 'scroll'
})

const mainClass = computed(() => {
  if (layoutMode.value === 'flush') {
    return 'flex min-h-0 flex-1 flex-col overflow-hidden bg-transparent'
  }
  if (layoutMode.value === 'workspace') {
    return 'flex min-h-0 flex-1 flex-col overflow-y-auto bg-transparent lg:overflow-hidden'
  }
  return 'flex min-h-0 flex-1 flex-col overflow-y-auto bg-transparent'
})

const contentContainerClass = computed(() => {
  if (layoutMode.value === 'flush') {
    return 'flex h-full min-h-0 w-full flex-1 flex-col overflow-hidden'
  }
  if (layoutMode.value === 'workspace') {
    return 'mx-auto flex min-h-full w-full max-w-[1600px] flex-1 flex-col px-4 py-4 md:px-6 md:py-5 lg:h-full lg:min-h-0 lg:overflow-hidden lg:px-7'
  }
  return 'mx-auto flex min-h-full w-full max-w-[1600px] flex-col px-4 py-5 md:px-6 md:py-6 lg:px-7'
})

function toggleSidebar() {
  collapsed.value = !collapsed.value
  localStorage.setItem(SIDEBAR_STORAGE_KEY, String(collapsed.value))
}

function toggleTheme() {
  isDark.value = !isDark.value
  setTheme(isDark.value ? 'dark' : 'light')
  toast.success(isDark.value ? '已切换到暗色主题' : '已切换到亮色主题')
}

function toggleFullscreen() {
  if (!document.fullscreenElement) {
    document.documentElement.requestFullscreen()
  } else {
    document.exitFullscreen?.()
  }
}

function handleFullscreenChange() {
  isFullscreen.value = !!document.fullscreenElement
}

function handleRefresh() {
  if (isRefreshing.value) return
  isRefreshing.value = true
  window.dispatchEvent(new CustomEvent('page-refresh'))
  toast.success('已刷新')
  window.setTimeout(() => {
    isRefreshing.value = false
  }, 400)
}

async function handleLogout() {
  loggingOut.value = true
  try {
    await userApi.logout()
    userStore.logout()
    permissionStore.resetPermissions()
    menuStore.resetMenuState()
    toast.success('已退出登录')
    router.push('/login')
  } catch {
    toast.error('退出登录失败')
  } finally {
    loggingOut.value = false
    logoutOpen.value = false
  }
}

watch(
  () => route.fullPath,
  () => {
    mobileOpen.value = false
  }
)

onMounted(async () => {
  document.addEventListener('fullscreenchange', handleFullscreenChange)
  try {
    await userStore.ensureUserInfo()
    await Promise.all([
      menuStore.ensureUserMenus(),
      permissionStore.ensurePermissions(userStore.userInfo?.id),
    ])
  } catch {
    // 认证或权限加载失败由路由守卫与拦截器处理
  }
})

onUnmounted(() => {
  document.removeEventListener('fullscreenchange', handleFullscreenChange)
})
</script>

<style scoped>
.page-enter-active,
.page-leave-active {
  transition:
    opacity 0.14s ease,
    transform 0.14s ease;
}

.page-enter-from {
  opacity: 0;
  transform: translateY(3px);
}

.page-leave-to {
  opacity: 0;
}

@media (prefers-reduced-motion: reduce) {
  .page-enter-active,
  .page-leave-active {
    transition: none;
  }
}
</style>
