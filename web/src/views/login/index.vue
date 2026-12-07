<template>
  <div class="app-shell-backdrop grid min-h-[100dvh] lg:grid-cols-2">
    <!-- 左侧工业蓝图与战术遥测展示区 -->
    <div
      class="relative hidden overflow-hidden border-r-2 border-border-strong bg-[#111214] text-[#F4F1EA] lg:flex lg:flex-col lg:justify-between lg:p-12"
    >
      <!-- 刚性工程网格与微弱 CRT 扫描线 -->
      <div
        class="pointer-events-none absolute inset-0"
        style="
          background-image:
            repeating-linear-gradient(
              0deg,
              rgb(255 255 255 / 0.025) 0px,
              rgb(255 255 255 / 0.025) 1px,
              transparent 1px,
              transparent 3px
            ),
            linear-gradient(to right, rgb(255 255 255 / 0.06) 1px, transparent 1px),
            linear-gradient(to bottom, rgb(255 255 255 / 0.06) 1px, transparent 1px);
          background-size: 100% 3px, 32px 32px, 32px 32px;
        "
      />

      <!-- 顶部品牌标识与系统代号 -->
      <div class="relative flex items-center justify-between border-b border-white/20 pb-5">
        <div class="flex items-center gap-3">
          <span
            class="flex size-9 shrink-0 items-center justify-center rounded-none border border-white/80 bg-[#F4F1EA] text-[#111214] shadow-[3px_3px_0_0_#D93025]"
          >
            <svg class="size-4.5" viewBox="0 0 24 24" fill="none" aria-hidden="true">
              <path
                d="M6.5 6.5L17.5 17.5M17.5 6.5L6.5 17.5"
                stroke="currentColor"
                stroke-width="2.4"
                stroke-linecap="square"
              />
              <rect x="4.5" y="4.5" width="3.5" height="3.5" fill="currentColor" />
              <rect x="16" y="16" width="3.5" height="3.5" fill="currentColor" />
              <rect x="16" y="4.5" width="3.5" height="3.5" fill="currentColor" opacity="0.65" />
              <rect x="4.5" y="16" width="3.5" height="3.5" fill="currentColor" opacity="0.65" />
            </svg>
          </span>
          <div>
            <div class="text-sm font-bold tracking-[0.08em] uppercase text-[#F4F1EA]">DATAX ADMIN</div>
            <div class="font-mono text-[10.5px] tracking-[0.12em] uppercase text-neutral-400">
              DATA INTEGRATION OPS CONSOLE
            </div>
          </div>
        </div>
        <span class="border border-white/25 bg-white/5 px-2 py-1 font-mono text-[10px] font-bold tracking-[0.14em] uppercase text-neutral-300">
          REV // 1.0
        </span>
      </div>

      <!-- 中部宏观排版与能力规格表 -->
      <div class="relative max-w-lg py-8">
        <div
          class="inline-flex items-center gap-2 border border-[#D93025] bg-[#D93025]/15 px-2.5 py-1 font-mono text-[10.5px] font-bold tracking-[0.14em] uppercase text-[#FF6B57]"
        >
          <span class="size-1.5 rounded-none bg-[#FF4D2E]" />
          SYS-AUTH // 企业级数据同步控制台
        </div>

        <h1 class="mt-6 text-4xl leading-[1.08] font-bold tracking-[-0.03em] uppercase text-[#F4F1EA]">
          让数据同步<br />精密且可控
        </h1>
        <p class="mt-4 max-w-md font-mono text-[12.5px] leading-relaxed text-neutral-400">
          可视化编排 DataX 任务，统一调度定时作业、SSH 终端、Kafka 集群与 Redis 实例，全链路遥测尽在掌握。
        </p>

        <div class="mt-9 divide-y divide-white/15 border-y border-white/25 text-sm">
          <div
            v-for="(feature, idx) in features"
            :key="feature.title"
            class="flex items-start gap-3.5 py-3.5"
          >
            <div
              class="mt-0.5 flex size-7 shrink-0 items-center justify-center rounded-none border border-white/25 bg-white/5 font-mono text-[11px] font-bold text-[#F4F1EA]"
            >
              0{{ idx + 1 }}
            </div>
            <div class="min-w-0">
              <div class="flex items-center gap-2">
                <component :is="feature.icon" class="size-3.5 text-[#FF4D2E]" />
                <span class="text-[13px] font-bold tracking-[0.02em] text-[#F4F1EA]">{{ feature.title }}</span>
              </div>
              <div class="mt-1 font-mono text-[11.5px] leading-relaxed text-neutral-400">{{ feature.desc }}</div>
            </div>
          </div>
        </div>
      </div>

      <!-- 底部遥测版权 -->
      <div class="relative flex items-center justify-between border-t border-white/20 pt-4 font-mono text-[11px] tracking-[0.06em] uppercase text-neutral-500">
        <span>© {{ year }} DATAX ADMIN</span>
        <span>VUE3 // GO // DATAX</span>
      </div>
    </div>

    <!-- 右侧刚性登录终端区 -->
    <div class="relative flex min-h-[100dvh] flex-col">
      <div class="flex items-center justify-between border-b border-border-strong bg-card px-5 py-3 lg:justify-between">
        <div class="flex items-center gap-2.5 lg:hidden">
          <span
            class="flex size-8 shrink-0 items-center justify-center rounded-none border border-border-strong bg-primary text-primary-foreground shadow-[2px_2px_0_0_var(--industrial-signal)]"
          >
            <svg class="size-4" viewBox="0 0 24 24" fill="none" aria-hidden="true">
              <path
                d="M6.5 6.5L17.5 17.5M17.5 6.5L6.5 17.5"
                stroke="currentColor"
                stroke-width="2.4"
                stroke-linecap="square"
              />
              <rect x="4.5" y="4.5" width="3.5" height="3.5" fill="currentColor" />
              <rect x="16" y="16" width="3.5" height="3.5" fill="currentColor" />
            </svg>
          </span>
          <div>
            <div class="text-sm font-bold tracking-[0.06em] uppercase leading-tight">DATAX ADMIN</div>
            <div class="font-mono text-[10px] uppercase text-muted-foreground">OPS CONSOLE</div>
          </div>
        </div>

        <span class="hidden font-mono text-[11px] font-semibold tracking-[0.12em] uppercase text-muted-foreground lg:inline">
          TERMINAL ACCESS // AUTHENTICATION
        </span>

        <Button
          variant="outline"
          size="icon"
          class="text-foreground"
          :aria-label="isDark ? '切换到亮色主题' : '切换到暗色主题'"
          @click="toggleTheme"
        >
          <Sun v-if="isDark" class="size-4" />
          <Moon v-else class="size-4" />
        </Button>
      </div>

      <div class="flex flex-1 items-center justify-center px-6 py-12">
        <div class="w-full max-w-[400px] border-2 border-border-strong bg-card p-7 shadow-lg">
          <div class="border-b border-border-strong/70 pb-4">
            <div class="flex items-center gap-2 font-mono text-[10.5px] font-bold tracking-[0.14em] uppercase text-industrial-signal">
              <span class="size-2 rounded-none bg-industrial-signal" />
              OPERATOR SIGN-IN
            </div>
            <h2 class="mt-2 text-2xl font-bold tracking-[-0.02em] uppercase text-foreground">欢迎回来</h2>
            <p class="mt-1 font-mono text-[12px] text-muted-foreground">请输入凭据以接入数据集成控制台</p>
          </div>

          <form class="mt-6 space-y-4" novalidate @submit.prevent="handleSubmit">
            <div class="space-y-1.5">
              <Label for="username" class="font-mono text-[11px] font-bold tracking-[0.08em] uppercase">用户名 / USER_ID</Label>
              <div class="relative">
                <User
                  class="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground"
                />
                <Input
                  id="username"
                  v-model="form.username"
                  type="text"
                  autocomplete="username"
                  placeholder="请输入用户名"
                  class="h-10 pl-9 font-mono"
                  :aria-invalid="!!errors.username"
                  @input="errors.username = ''"
                />
              </div>
              <p v-if="errors.username" role="alert" class="font-mono text-xs text-destructive">
                [ERR] {{ errors.username }}
              </p>
            </div>

            <div class="space-y-1.5">
              <div class="flex items-center justify-between gap-2">
                <Label for="password" class="font-mono text-[11px] font-bold tracking-[0.08em] uppercase">密码 / PASSKEY</Label>
                <span class="font-mono text-[11px] text-muted-foreground">忘记密码请联系管理员</span>
              </div>
              <div class="relative">
                <Lock
                  class="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground"
                />
                <Input
                  id="password"
                  v-model="form.password"
                  :type="showPassword ? 'text' : 'password'"
                  autocomplete="current-password"
                  placeholder="请输入密码"
                  class="h-10 pl-9 pr-10 font-mono"
                  :aria-invalid="!!errors.password"
                  @input="errors.password = ''"
                />
                <button
                  type="button"
                  class="absolute right-1.5 top-1/2 flex size-7 -translate-y-1/2 items-center justify-center rounded-none text-muted-foreground transition-colors hover:bg-accent hover:text-foreground"
                  :aria-label="showPassword ? '隐藏密码' : '显示密码'"
                  @click="showPassword = !showPassword"
                >
                  <EyeOff v-if="showPassword" class="size-4" />
                  <Eye v-else class="size-4" />
                </button>
              </div>
              <p v-if="errors.password" role="alert" class="font-mono text-xs text-destructive">
                [ERR] {{ errors.password }}
              </p>
            </div>

            <div class="flex items-center justify-between pt-0.5">
              <div class="flex items-center gap-2">
                <Checkbox id="remember" v-model="rememberMe" />
                <Label for="remember" class="cursor-pointer font-mono text-[12px] font-normal text-muted-foreground">
                  记住用户名
                </Label>
              </div>
            </div>

            <Button type="submit" size="lg" class="mt-2 h-10 w-full font-mono text-[12.5px] font-bold tracking-[0.1em] uppercase" :disabled="loading">
              <Loader2 v-if="loading" class="size-4 animate-spin" />
              {{ loading ? 'AUTHENTICATING...' : '登录控制台 / LOGIN' }}
            </Button>
          </form>

          <p class="mt-6 border-t border-border-strong/50 pt-4 text-center font-mono text-[11px] text-muted-foreground">
            登录即表示同意遵守平台安全与运维规范
          </p>
        </div>
      </div>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { reactive, ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { toast } from 'vue-sonner'
import { Database, Eye, EyeOff, Loader2, Lock, Moon, RefreshCw, ShieldCheck, Sun, User } from '@lucide/vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Checkbox } from '@/components/ui/checkbox'
import { login } from '@/api/user'
import { getStoredTheme, setTheme } from '@/lib/theme'

const router = useRouter()
const route = useRoute()

const loading = ref(false)
const showPassword = ref(false)
const rememberMe = ref(false)
const isDark = ref(getStoredTheme() === 'dark')
const year = new Date().getFullYear()

const form = reactive({
  username: '',
  password: '',
})

const errors = reactive({
  username: '',
  password: '',
})

const features = [
  { icon: Database, title: '多数据源同步', desc: 'MySQL、PostgreSQL、Oracle 等主流数据源一站式接入' },
  { icon: RefreshCw, title: '定时调度与重试', desc: 'Cron 表达式灵活编排，支持任务失败自动重试与日志追踪' },
  { icon: ShieldCheck, title: '细粒度权限控制', desc: '基于角色的菜单、按钮与接口三级安全校验' },
]

function toggleTheme() {
  isDark.value = !isDark.value
  setTheme(isDark.value ? 'dark' : 'light')
}

function validate() {
  errors.username = form.username.trim() ? '' : '请输入用户名'
  errors.password = form.password ? '' : '请输入密码'
  return !errors.username && !errors.password
}

async function handleSubmit() {
  if (loading.value || !validate()) return

  loading.value = true
  try {
    await login({
      username: form.username.trim(),
      password: form.password,
    })

    if (rememberMe.value) {
      localStorage.setItem('username', form.username.trim())
    } else {
      localStorage.removeItem('username')
    }

    toast.success('登录成功')
    const redirect = typeof route.query.redirect === 'string' ? route.query.redirect : '/'
    await router.push(redirect)
  } catch (err: any) {
    const message =
      err?.response?.data?.error ||
      err?.response?.data?.message ||
      err?.message ||
      '登录失败，请稍后重试'
    toast.error(message)
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  const savedUsername = localStorage.getItem('username')
  if (savedUsername) {
    form.username = savedUsername
    rememberMe.value = true
  }
})
</script>
