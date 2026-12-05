<template>
  <div class="grid min-h-[100dvh] bg-background lg:grid-cols-2">
    <!-- 左侧品牌展示区 -->
    <div
      class="relative hidden overflow-hidden border-r border-border/60 bg-zinc-950 text-zinc-50 lg:flex lg:flex-col lg:justify-between lg:p-12"
    >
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

      <div class="relative max-w-md">
        <div
          class="inline-flex items-center gap-2 rounded-full border border-white/10 bg-white/[0.04] px-2.5 py-1 text-[11px] font-medium text-slate-300"
        >
          <span class="size-1.5 rounded-full bg-emerald-400" />
          企业级数据同步控制台
        </div>

        <h1 class="mt-5 text-3xl leading-[1.22] font-semibold tracking-tight text-white">
          统一接入<br />高效数据运维工作台
        </h1>
        <p class="mt-3.5 text-sm leading-relaxed text-slate-400">
          注册账号后即可协同管理数据同步任务、定时调度、在线终端与中间件工具箱。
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

      <div class="relative flex items-center justify-between text-xs text-slate-500">
        <span>© {{ year }} DataX Admin</span>
        <span class="font-mono text-[11px] text-slate-500">Vue 3 · DataX</span>
      </div>
    </div>

    <!-- 右侧注册表单区 -->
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
          :aria-label="isDarkMode ? '切换到亮色主题' : '切换到暗色主题'"
          @click="toggleTheme"
        >
          <Sun v-if="isDarkMode" class="size-4" />
          <Moon v-else class="size-4" />
        </Button>
      </div>

      <div class="flex flex-1 items-center justify-center px-6 pb-16 pt-4">
        <div class="w-full max-w-[380px]">
          <div class="space-y-1.5">
            <h2 class="text-2xl font-semibold tracking-tight text-foreground">创建账号</h2>
            <p class="text-[13px] text-muted-foreground">填写以下信息完成平台账号注册</p>
          </div>

          <form class="mt-7 space-y-4" novalidate @submit.prevent="handleSubmit">
            <div class="space-y-1.5">
              <Label for="username">
                用户名 <span class="text-destructive">*</span>
              </Label>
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
              <Label for="password">
                密码 <span class="text-destructive">*</span>
              </Label>
              <div class="relative">
                <Lock
                  class="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground"
                />
                <Input
                  id="password"
                  v-model="form.password"
                  :type="showPassword ? 'text' : 'password'"
                  autocomplete="new-password"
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

            <div class="grid gap-4 sm:grid-cols-2">
              <div class="space-y-1.5">
                <Label for="nickname">昵称</Label>
                <div class="relative">
                  <Users
                    class="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground"
                  />
                  <Input
                    id="nickname"
                    v-model="form.nickname"
                    type="text"
                    placeholder="显示昵称（选填）"
                    class="h-10 pl-9"
                  />
                </div>
              </div>

              <div class="space-y-1.5">
                <Label for="email">邮箱</Label>
                <div class="relative">
                  <Mail
                    class="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground"
                  />
                  <Input
                    id="email"
                    v-model="form.email"
                    type="email"
                    autocomplete="email"
                    placeholder="联系邮箱（选填）"
                    class="h-10 pl-9"
                    :aria-invalid="!!errors.email"
                    @input="errors.email = ''"
                  />
                </div>
                <p v-if="errors.email" role="alert" class="text-xs text-destructive">
                  {{ errors.email }}
                </p>
              </div>
            </div>

            <Button type="submit" size="lg" class="mt-2 h-10 w-full" :disabled="loading">
              <Loader2 v-if="loading" class="size-4 animate-spin" />
              {{ loading ? '注册中…' : '创建账号' }}
            </Button>
          </form>

          <div
            class="mt-7 flex items-center justify-center gap-1.5 border-t border-border/70 pt-5 text-[13px] text-muted-foreground"
          >
            <span>已有账号？</span>
            <Button
              variant="link"
              class="h-auto p-0 text-[13px] font-medium"
              @click="router.push('/login')"
            >
              立即登录
            </Button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { ref, reactive } from 'vue';
import { useRouter } from 'vue-router';
import { toast } from 'vue-sonner';
import {
  Database,
  Eye,
  EyeOff,
  Loader2,
  Lock,
  Mail,
  Moon,
  RefreshCw,
  ShieldCheck,
  Sun,
  User,
  Users,
} from '@lucide/vue';
import { useUserStore } from '@/stores/user';
import { getStoredTheme, setTheme } from '@/lib/theme';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

const router = useRouter();
const userStore = useUserStore();
const loading = ref(false);
const isDarkMode = ref(getStoredTheme() === 'dark');
const showPassword = ref(false);
const year = new Date().getFullYear();

const features = [
  { icon: Database, title: '多数据源同步', desc: 'MySQL、PostgreSQL、Oracle 等主流数据源一站式接入' },
  { icon: RefreshCw, title: '定时调度与重试', desc: 'Cron 表达式灵活编排，支持任务失败自动重试与日志追踪' },
  { icon: ShieldCheck, title: '细粒度权限控制', desc: '基于角色的菜单、按钮与接口三级安全校验' },
];

const form = reactive({
  username: '',
  password: '',
  nickname: '',
  email: '',
});

const errors = reactive({
  username: '',
  password: '',
  email: '',
});

const EMAIL_PATTERN = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

// 切换主题
const toggleTheme = () => {
  isDarkMode.value = !isDarkMode.value;
  setTheme(isDarkMode.value ? 'dark' : 'light');
};

const validate = () => {
  errors.username = form.username.trim() ? '' : '请输入用户名';
  errors.password = form.password ? '' : '请输入密码';
  errors.email = !form.email || EMAIL_PATTERN.test(form.email) ? '' : '请输入正确的邮箱地址';
  return !errors.username && !errors.password && !errors.email;
};

const handleSubmit = async () => {
  if (!validate()) return;

  try {
    loading.value = true;
    await userStore.register(form.username, form.password, form.nickname, form.email);
    toast.success('注册成功，请登录');
    router.push('/login');
  } catch (error: any) {
    if (error.response?.data?.error) {
      toast.error(error.response.data.error);
    } else if (error.errors) {
      toast.error('请完善注册信息');
    } else {
      toast.error('注册失败');
    }
  } finally {
    loading.value = false;
  }
};
</script>
