<template>
  <Dialog :open="visible" @update:open="(open) => emit('update:visible', open)">
    <DialogContent class="sm:max-w-lg">
      <DialogHeader>
        <DialogTitle>{{ formType === 'add' ? '新增用户' : '编辑用户' }}</DialogTitle>
        <DialogDescription>填写用户基本信息</DialogDescription>
      </DialogHeader>

      <form class="space-y-4" novalidate @submit.prevent="handleSubmit">
        <div class="space-y-1.5">
          <Label for="form-username">用户名 <span class="text-destructive">*</span></Label>
          <Input
            id="form-username"
            v-model="form.username"
            placeholder="请输入用户名"
            :disabled="formType === 'edit'"
            :aria-invalid="!!errors.username"
            @input="errors.username = ''"
          />
          <p v-if="errors.username" role="alert" class="text-xs text-destructive">
            {{ errors.username }}
          </p>
        </div>

        <div class="space-y-1.5">
          <Label for="form-password">
            密码 <span v-if="formType === 'add'" class="text-destructive">*</span>
          </Label>
          <div class="relative">
            <Input
              id="form-password"
              v-model="form.password"
              :type="showPassword ? 'text' : 'password'"
              class="pr-10"
              :placeholder="formType === 'add' ? '请输入密码' : '留空则保持原密码不变'"
              :aria-invalid="!!errors.password"
              @input="errors.password = ''"
            />
            <button
              type="button"
              class="absolute right-1.5 top-1/2 flex size-7 -translate-y-1/2 items-center justify-center rounded-md text-muted-foreground transition-colors hover:bg-muted hover:text-foreground"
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
            <Label for="form-nickname">昵称</Label>
            <Input id="form-nickname" v-model="form.nickname" placeholder="请输入昵称" />
          </div>

          <div class="space-y-1.5">
            <Label for="form-email">邮箱</Label>
            <Input id="form-email" v-model="form.email" placeholder="请输入邮箱" />
          </div>
        </div>
      </form>

      <DialogFooter>
        <Button variant="outline" :disabled="loading" @click="handleCancel">取消</Button>
        <Button :disabled="loading" @click="handleSubmit">
          <Loader2 v-if="loading" class="size-4 animate-spin" />
          确定
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>

<script lang="ts" setup>
import { ref, reactive, watch } from 'vue';
import { toast } from 'vue-sonner';
import { Eye, EyeOff, Loader2 } from '@lucide/vue';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import * as userApi from '@/api/user';
import type { UserInfo } from '@/types/api';

const props = defineProps<{
  visible: boolean;
  formType: 'add' | 'edit';
  formData: UserInfo | null;
}>();

const emit = defineEmits<{
  (e: 'update:visible', visible: boolean): void;
  (e: 'success'): void;
}>();

const loading = ref(false);
const showPassword = ref(false);

const form = reactive({
  username: '',
  password: '',
  nickname: '',
  email: '',
});

const errors = reactive({
  username: '',
  password: '',
});

watch(
  () => props.formData,
  (val) => {
    if (val) {
      form.username = val.username;
      form.nickname = val.nickname;
      form.email = val.email;
    } else {
      form.username = '';
      form.password = '';
      form.nickname = '';
      form.email = '';
    }
  },
  { immediate: true }
);

const validate = () => {
  errors.username = '';
  errors.password = '';

  if (!form.username) {
    errors.username = '请输入用户名';
  } else if (form.username.length < 4) {
    errors.username = '用户名长度不能小于4个字符';
  }

  if (props.formType === 'add' && !form.password) {
    errors.password = '请输入密码';
  }

  return !errors.username && !errors.password;
};

const handleCancel = () => {
  errors.username = '';
  errors.password = '';
  emit('update:visible', false);
};

const handleSubmit = async () => {
  if (!validate()) {
    toast.error('表单验证失败，请检查输入');
    return;
  }

  try {
    loading.value = true;

    if (props.formType === 'add') {
      await userApi.register({
        username: form.username,
        password: form.password,
        nickname: form.nickname,
        email: form.email,
      });
      toast.success('添加成功');
    } else {
      if (!props.formData) return;
      if (form.password) {
        await userApi.resetPassword(props.formData.id, { password: form.password });
      }
      await userApi.updateProfile({
        nickname: form.nickname,
        email: form.email,
      });
      toast.success('更新成功');
    }

    emit('success');
    emit('update:visible', false);
  } catch (error: any) {
    toast.error(error.response?.data?.error || '操作失败');
  } finally {
    loading.value = false;
  }
};
</script>
