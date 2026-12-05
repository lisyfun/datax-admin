<template>
  <div class="grid min-h-[100dvh] bg-background lg:grid-cols-2">
    <!-- 左侧品牌展示区 -->
    <div
      class="relative hidden overflow-hidden border-r border-border/60 bg-zinc-950 text-zinc-50 lg:flex lg:flex-col lg:justify-between lg:p-12"
    >
      <!-- 建筑感极细网格与克制单色光晕 -->
      <div
        class="pointer-events-none absolute inset-0 opacity-[0.14]"
        style="
          background-image:
            linear-gradient(to right, rgb(255 255 255 / 0.14) 1px, transparent 1px),
            linear-gradient(to bottom, rgb(255 255 255 / 0.14) 1px, transparent 1px);
          background-size: 40px 40px;
          mask-image: radial-gradient(ellipse 75% 65% at 25% 18%, black 15%, transparent 78%);
        "
      />
      <div
        class="pointer-events-none absolute inset-0"
        style="
          background: radial-gradient(
            640px circle at 18% 12%,
            rgb(255 255 255 / 0.08),
            transparent 62%
          );
        "
      />

      <!-- 顶部品牌标识 -->
      <div class="relative flex items-center gap-3">
        <span
          class="flex size-9 shrink-0 items-center justify-center rounded-lg bg-white text-zinc-950 shadow-xs"
        >
          <svg class="size-4.5" viewBox="0 0 24 24" fill="none" aria-hidden="true">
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
        <div>
          <div class="text-sm font-semibold tracking-tight text-white">DataX Admin</div>
          <div class="text-xs text-zinc-400">数据集成与运维管理平台</div>
        </div>
      </div>

      <!-- 中部主视觉文案与核心能力 -->
      <div class="relative max-w-md">
        <div
          class="inline-flex items-center gap-2 rounded-full border border-white/10 bg-white/[0.04] px-2.5 py-1 text-[11px] font-medium text-slate-300"
        >
          <span class="size-1.5 rounded-full bg-emerald-400" />
          企业级数据同步控制台
        </div>

        <h1 class="mt-5 text-3xl leading-[1.22] font-semibold tracking-tight text-white">
          让数据同步<br />变得简单可靠
        </h1>
        <p class="mt-3.5 text-sm leading-relaxed text-slate-400">
          可视化编排 DataX 任务，统一管理定时调度、SSH 终端、Kafka 与 Redis，让数据流转尽在掌握。
        </p>

        <div class="mt-9 divide-y divide-white/[0.08] border-y border-white/[0.08] text-sm">
          <div
            v-for="feature in features"
            :key="feature.title"
            class="flex items-start gap-3.5 py-3.5"
          >
            <div
              class="mt-0.5 flex size-7 shrink-0 items-center justify-center rounded-lg border border-white/10 bg-white/[0.05] text-slate-300"
            >
              <component :is="feature.icon" class="size-3.5" />
            </div>
            <div class="min-w-0">
              <div class="text-[13px] font-medium text-slate-100">{{ feature.title }}</div>
              <div class="mt-0.5 text-xs leading-relaxed text-slate-400">{{ feature.desc }}</div>
            </div>
          </div>
        </div>
      </div>

      <!-- 底部版权 -->
      <div class="relative flex items-center justify-between text-xs text-slate-500">
        <span>© {{ year }} DataX Admin</span>
        <span class="font-mono text-[11px] text-slate-500">Vue 3 · DataX</span>
      </div>
    </div>

    <!-- 右侧登录表单区 -->
    <div class="relative flex min-h-[100dvh] flex-col bg-background">
      <div class="flex items-center justify-between px-5 py-4 lg:justify-end">
        <div class="flex items-center gap-2.5 lg:hidden">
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
          <div>
            <div class="text-sm font-semibold leading-tight">DataX Admin</div>
            <div class="text-[11px] text-muted-foreground">数据集成管理平台</div>
          </div>
        </div>

        <Button
          variant="outline"
          size="icon"
          class="text-muted-foreground hover:text-foreground"
          :aria-label="isDark ? '切换到亮色主题' : '切换到暗色主题'"
          @click="toggleTheme"
        >
          <Sun v-if="isDark" class="size-4" />
          <Moon v-else class="size-4" />
        </Button>
      </div>

      <div class="flex flex-1 items-center justify-center px-6 pb-16 pt-4">
        <div class="w-full max-w-[360px]">
          <div class="space-y-1.5">
            <h2 class="text-2xl font-semibold tracking-tight text-foreground">欢迎回来</h2>
            <p class="text-[13px] text-muted-foreground">请输入账号密码登录管理平台</p>
          </div>

          <form class="mt-7 space-y-4" novalidate @submit.prevent="handleSubmit">
            <div class="space-y-1.5">
              <Label for="username">用户名</Label>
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
                  class="h-10 pl-9"
                  :aria-invalid="!!errors.username"
                  @input="errors.username = ''"
                />
              </div>
              <p v-if="errors.username" role="alert" class="text-xs text-destructive">
                {{ errors.username }}
              </p>
            </div>

            <div class="space-y-1.5">
              <div class="flex items-center justify-between gap-2">
                <Label for="password">密码</Label>
                <span class="text-xs text-muted-foreground">忘记密码请联系管理员</span>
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
                  class="h-10 pl-9 pr-10"
                  :aria-invalid="!!errors.password"
                  @input="errors.password = ''"
                />
                <button
                  type="button"
                  class="absolute right-2 top-1/2 flex size-7 -translate-y-1/2 items-center justify-center rounded-md text-muted-foreground transition-colors hover:bg-muted hover:text-foreground"
                  :aria-label="showPassword ? '隐藏密码' : '显示密码'"
                  @click="showPassword = !showPassword"
                >
                  <EyeOff v-if="showPassword" class="size-4" />
                  <Eye v-else class="size-4" />
                </button>
              </div>
              <p v-if="errors.password" role="alert" class="text-xs text-destructive">
                {{ errors.password }}
              </p>
            </div>

            <div class="flex items-center justify-between pt-0.5">
              <div class="flex items-center gap-2">
                <Checkbox id="remember" v-model="rememberMe" />
                <Label for="remember" class="cursor-pointer text-[13px] font-normal text-muted-foreground">
                  记住用户名
                </Label>
              </div>
            </div>

            <Button type="submit" size="lg" class="mt-2 h-10 w-full" :disabled="loading">
              <Loader2 v-if="loading" class="size-4 animate-spin" />
              {{ loading ? '登录中…' : '登录' }}
            </Button>
          </form>

          <p class="mt-8 border-t border-border/70 pt-5 text-center text-xs text-muted-foreground">
            登录即表示你同意遵守平台使用规范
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
