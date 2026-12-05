<template>
  <div class="mx-auto w-full max-w-5xl space-y-5 pb-6">
    <PageHeader title="个人中心" description="管理你的个人资料、头像与账号登录安全" />

    <div class="grid grid-cols-1 gap-5 lg:grid-cols-12">
      <!-- 左侧账号概览 -->
      <Card class="gap-0 self-start py-0 lg:col-span-4">
        <div class="flex flex-col items-center border-b border-border/70 px-6 py-7 text-center">
          <div class="group relative cursor-pointer" @click="triggerAvatarUpload">
            <Avatar class="size-24 ring-2 ring-border/80 transition-all group-hover:ring-foreground/30">
              <AvatarImage v-if="userInfo?.avatar" :src="userInfo.avatar" alt="用户头像" />
              <AvatarFallback class="bg-foreground text-xl font-semibold text-background">
                {{ avatarInitials }}
              </AvatarFallback>
            </Avatar>

            <div
              class="absolute inset-0 flex flex-col items-center justify-center gap-1 rounded-full bg-black/55 text-xs text-white opacity-0 transition-opacity duration-150 group-hover:opacity-100"
            >
              <Camera class="size-4" />
              <span>更换头像</span>
            </div>

            <div
              class="absolute -right-0.5 -bottom-0.5 flex size-7 items-center justify-center rounded-full border-2 border-card bg-primary text-primary-foreground shadow-xs"
            >
              <Camera class="size-3.5" />
            </div>

            <div
              v-if="uploadingAvatar"
              class="absolute inset-0 flex items-center justify-center rounded-full bg-black/55"
            >
              <Loader2 class="size-5 animate-spin text-white" />
            </div>

            <input
              ref="avatarInputRef"
              type="file"
              accept="image/*"
              class="hidden"
              @change="handleAvatarChange"
            />
          </div>

          <h2 class="mt-4 text-base font-semibold tracking-tight text-foreground">
            {{ userInfo?.nickname || userInfo?.username || '管理员' }}
          </h2>
          <p class="mt-0.5 font-mono text-xs text-muted-foreground">
            @{{ userInfo?.username || '-' }}
          </p>
          <p class="mt-2.5 text-[11px] text-muted-foreground">
            点击头像上传新图片（支持 JPG / PNG）
          </p>
        </div>

        <dl class="divide-y divide-border/70 px-6 py-2 text-[13px]">
          <div
            v-for="item in userDescriptions"
            :key="item.label"
            class="flex items-center justify-between gap-4 py-3"
          >
            <dt class="flex shrink-0 items-center gap-2 text-muted-foreground">
              <component :is="item.icon" class="size-3.5" />
              <span>{{ item.label }}</span>
            </dt>
            <dd
              class="truncate text-right font-medium text-foreground"
              :class="item.mono && 'font-mono text-xs'"
              :title="item.value"
            >
              {{ item.value }}
            </dd>
          </div>
        </dl>
      </Card>

      <!-- 右侧资料与安全设置 -->
      <div class="space-y-5 lg:col-span-8">
        <!-- 修改基本资料 -->
        <Card class="gap-0 py-0">
          <CardHeader class="border-b border-border/70 py-4">
            <div class="flex items-center gap-2.5">
              <div
                class="flex size-7 items-center justify-center rounded-lg border border-border/70 bg-muted/70 text-foreground/80"
              >
                <UserRound class="size-3.5" />
              </div>
              <div>
                <CardTitle class="text-sm font-semibold">基本资料</CardTitle>
                <CardDescription class="text-xs">更新你的显示昵称与常用联系邮箱</CardDescription>
              </div>
            </div>
          </CardHeader>

          <CardContent class="p-5 sm:p-6">
            <form class="space-y-5" novalidate @submit.prevent="submitProfile">
              <div class="grid gap-4 sm:grid-cols-2">
                <div class="space-y-1.5">
                  <Label for="nickname">昵称</Label>
                  <Input id="nickname" v-model="form.nickname" placeholder="请输入昵称" />
                </div>

                <div class="space-y-1.5">
                  <Label for="email">邮箱</Label>
                  <Input
                    id="email"
                    v-model="form.email"
                    type="email"
                    placeholder="请输入邮箱"
                    :aria-invalid="!!profileErrors.email"
                    @input="profileErrors.email = ''"
                  />
                  <p v-if="profileErrors.email" role="alert" class="text-xs text-destructive">
                    {{ profileErrors.email }}
                  </p>
                </div>
              </div>

              <div class="flex justify-end border-t border-border/70 pt-4">
                <Button type="submit" :disabled="updating">
                  <Loader2 v-if="updating" class="size-4 animate-spin" />
                  {{ updating ? '保存中…' : '保存修改' }}
                </Button>
              </div>
            </form>
          </CardContent>
        </Card>

        <!-- 修改密码 -->
        <Card class="gap-0 py-0">
          <CardHeader class="border-b border-border/70 py-4">
            <div class="flex items-center gap-2.5">
              <div
                class="flex size-7 items-center justify-center rounded-lg border border-border/70 bg-muted/70 text-foreground/80"
              >
                <ShieldCheck class="size-3.5" />
              </div>
              <div>
                <CardTitle class="text-sm font-semibold">修改密码</CardTitle>
                <CardDescription class="text-xs">定期更新密码有助于保护你的控制台账号安全</CardDescription>
              </div>
            </div>
          </CardHeader>

          <CardContent class="p-5 sm:p-6">
            <form class="space-y-5" novalidate @submit.prevent="submitPassword">
              <div class="space-y-4">
                <div class="space-y-1.5">
                  <Label for="old-password">
                    原密码 <span class="text-destructive">*</span>
                  </Label>
                  <div class="relative">
                    <Input
                      id="old-password"
                      v-model="passwordForm.oldPassword"
                      :type="showPassword.old ? 'text' : 'password'"
                      autocomplete="current-password"
                      placeholder="请输入原密码"
                      class="pr-10"
                      :aria-invalid="!!passwordErrors.oldPassword"
                      @input="passwordErrors.oldPassword = ''"
                    />
                    <button
                      type="button"
                      class="absolute right-1.5 top-1/2 flex size-7 -translate-y-1/2 items-center justify-center rounded-md text-muted-foreground transition-colors hover:bg-muted hover:text-foreground"
                      :aria-label="showPassword.old ? '隐藏密码' : '显示密码'"
                      @click="showPassword.old = !showPassword.old"
                    >
                      <EyeOff v-if="showPassword.old" class="size-4" />
                      <Eye v-else class="size-4" />
                    </button>
                  </div>
                  <p v-if="passwordErrors.oldPassword" role="alert" class="text-xs text-destructive">
                    {{ passwordErrors.oldPassword }}
                  </p>
                </div>

                <div class="grid gap-4 sm:grid-cols-2">
                  <div class="space-y-1.5">
                    <Label for="new-password">
                      新密码 <span class="text-destructive">*</span>
                    </Label>
                    <div class="relative">
                      <Input
                        id="new-password"
                        v-model="passwordForm.newPassword"
                        :type="showPassword.new ? 'text' : 'password'"
                        autocomplete="new-password"
                        placeholder="请输入新密码"
                        class="pr-10"
                        :aria-invalid="!!passwordErrors.newPassword"
                        @input="passwordErrors.newPassword = ''"
                      />
                      <button
                        type="button"
                        class="absolute right-1.5 top-1/2 flex size-7 -translate-y-1/2 items-center justify-center rounded-md text-muted-foreground transition-colors hover:bg-muted hover:text-foreground"
                        :aria-label="showPassword.new ? '隐藏密码' : '显示密码'"
                        @click="showPassword.new = !showPassword.new"
                      >
                        <EyeOff v-if="showPassword.new" class="size-4" />
                        <Eye v-else class="size-4" />
                      </button>
                    </div>
                    <p v-if="passwordErrors.newPassword" role="alert" class="text-xs text-destructive">
                      {{ passwordErrors.newPassword }}
                    </p>
                  </div>

                  <div class="space-y-1.5">
                    <Label for="confirm-password">
                      确认密码 <span class="text-destructive">*</span>
                    </Label>
                    <div class="relative">
                      <Input
                        id="confirm-password"
                        v-model="passwordForm.confirmPassword"
                        :type="showPassword.confirm ? 'text' : 'password'"
                        autocomplete="new-password"
                        placeholder="请再次输入新密码"
                        class="pr-10"
                        :aria-invalid="!!passwordErrors.confirmPassword"
                        @input="passwordErrors.confirmPassword = ''"
                      />
                      <button
                        type="button"
                        class="absolute right-1.5 top-1/2 flex size-7 -translate-y-1/2 items-center justify-center rounded-md text-muted-foreground transition-colors hover:bg-muted hover:text-foreground"
                        :aria-label="showPassword.confirm ? '隐藏密码' : '显示密码'"
                        @click="showPassword.confirm = !showPassword.confirm"
                      >
                        <EyeOff v-if="showPassword.confirm" class="size-4" />
                        <Eye v-else class="size-4" />
                      </button>
                    </div>
                    <p v-if="passwordErrors.confirmPassword" role="alert" class="text-xs text-destructive">
                      {{ passwordErrors.confirmPassword }}
                    </p>
                  </div>
                </div>
              </div>

              <div class="flex justify-end border-t border-border/70 pt-4">
                <Button type="submit" :disabled="updatingPassword">
                  <Loader2 v-if="updatingPassword" class="size-4 animate-spin" />
                  {{ updatingPassword ? '修改中…' : '更新密码' }}
                </Button>
              </div>
            </form>
          </CardContent>
        </Card>
      </div>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { ref, reactive, computed, watch } from 'vue';
import { toast } from 'vue-sonner';
import {
  AtSign,
  Camera,
  Eye,
  EyeOff,
  Loader2,
  Mail,
  ShieldCheck,
  UserRound,
} from '@lucide/vue';
import { useUserStore } from '../../stores/user';
import PageHeader from '@/components/common/PageHeader.vue';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Button } from '@/components/ui/button';
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar';

const userStore = useUserStore();
const userInfo = computed(() => userStore.userInfo);

const avatarInitials = computed(() => {
  const name = userInfo.value?.nickname || userInfo.value?.username || 'A';
  return name.trim().charAt(0).toUpperCase();
});

const userDescriptions = computed(() => [
  {
    label: '用户名',
    value: userInfo.value?.username || '-',
    icon: AtSign,
    mono: true,
  },
  {
    label: '昵称',
    value: userInfo.value?.nickname || '-',
    icon: UserRound,
    mono: false,
  },
  {
    label: '邮箱',
    value: userInfo.value?.email || '-',
    icon: Mail,
    mono: true,
  },
]);

const form = reactive({
  nickname: userInfo.value?.nickname || '',
  email: userInfo.value?.email || '',
});

watch(
  userInfo,
  (val) => {
    if (!val) return;
    if (!form.nickname && val.nickname) form.nickname = val.nickname;
    if (!form.email && val.email) form.email = val.email;
  },
  { immediate: true }
);

const passwordForm = reactive({
  oldPassword: '',
  newPassword: '',
  confirmPassword: '',
});

const profileErrors = reactive({
  email: '',
});

const passwordErrors = reactive({
  oldPassword: '',
  newPassword: '',
  confirmPassword: '',
});

const showPassword = reactive({
  old: false,
  new: false,
  confirm: false,
});

const updating = ref(false);
const updatingPassword = ref(false);
const uploadingAvatar = ref(false);
const avatarInputRef = ref<HTMLInputElement>();

const EMAIL_PATTERN = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

const submitProfile = () => {
  profileErrors.email =
    !form.email || EMAIL_PATTERN.test(form.email) ? '' : '请输入正确的邮箱地址';
  if (profileErrors.email) return;
  handleUpdateProfile();
};

const submitPassword = () => {
  passwordErrors.oldPassword = passwordForm.oldPassword ? '' : '请输入原密码';
  passwordErrors.newPassword = passwordForm.newPassword ? '' : '请输入新密码';
  passwordErrors.confirmPassword = !passwordForm.confirmPassword
    ? '请确认新密码'
    : passwordForm.confirmPassword !== passwordForm.newPassword
      ? '两次输入的密码不一致'
      : '';
  if (Object.values(passwordErrors).some(Boolean)) return;
  handleUpdatePassword();
};

const handleUpdateProfile = async () => {
  try {
    updating.value = true;
    await userStore.updateProfile(form.nickname, form.email);
    toast.success('个人信息更新成功');
  } catch (error: any) {
    toast.error(error.response?.data?.error || '更新失败');
  } finally {
    updating.value = false;
  }
};

const handleUpdatePassword = async () => {
  try {
    updatingPassword.value = true;
    await userStore.updatePassword(passwordForm.oldPassword, passwordForm.newPassword);
    toast.success('密码修改成功');
    passwordForm.oldPassword = '';
    passwordForm.newPassword = '';
    passwordForm.confirmPassword = '';
  } catch (error: any) {
    toast.error(error.response?.data?.error || '修改失败');
  } finally {
    updatingPassword.value = false;
  }
};

const triggerAvatarUpload = () => {
  avatarInputRef.value?.click();
};

const handleAvatarChange = async (event: Event) => {
  const input = event.target as HTMLInputElement;
  const file = input.files?.[0];
  if (!file) return;

  uploadingAvatar.value = true;
  try {
    const formData = new FormData();
    formData.append('file', file);
    const response = await fetch('/api/v1/upload', {
      method: 'POST',
      body: formData,
      credentials: 'include',
    });
    const data = await response.json();
    if (!response.ok) {
      throw new Error(data?.error || '上传失败');
    }
    await handleAvatarSuccess(data);
  } catch (error: unknown) {
    toast.error(error instanceof Error ? error.message : '上传失败');
  } finally {
    uploadingAvatar.value = false;
    input.value = '';
  }
};

const handleAvatarSuccess = async (response: any) => {
  try {
    await userStore.updateProfile(undefined, undefined, response.data.url);
    toast.success('头像更新成功');
  } catch (error: any) {
    toast.error(error.response?.data?.error || '更新失败');
  }
};
</script>
