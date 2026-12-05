<template>
  <Dialog :open="visible" @update:open="handleOpenChange">
    <DialogContent class="flex max-h-[85dvh] flex-col gap-0 overflow-hidden p-0 sm:max-w-[500px]">
      <DialogHeader class="shrink-0 border-b border-border/70 px-6 py-4">
        <DialogTitle>{{ isEdit ? '编辑终端' : '新建终端' }}</DialogTitle>
        <DialogDescription>配置 SSH 主机连接参数与登录认证凭据</DialogDescription>
      </DialogHeader>

      <form class="min-h-0 flex-1 space-y-4 overflow-y-auto px-6 py-4" @submit.prevent="handleSubmit">
        <div class="space-y-2">
          <Label for="terminal-name">终端名称 <span class="text-destructive">*</span></Label>
          <Input id="terminal-name" v-model="formData.name" placeholder="例如：生产集群主节点" />
          <p v-if="errors.name" class="text-xs text-destructive">{{ errors.name }}</p>
        </div>

        <div class="grid grid-cols-1 gap-3 sm:grid-cols-[1fr_112px]">
          <div class="space-y-2">
            <Label for="terminal-host">主机地址 <span class="text-destructive">*</span></Label>
            <Input
              id="terminal-host"
              v-model="formData.host"
              class="font-mono text-xs"
              placeholder="192.168.1.100"
            />
            <p v-if="errors.host" class="text-xs text-destructive">{{ errors.host }}</p>
          </div>

          <div class="space-y-2">
            <Label for="terminal-port">SSH 端口 <span class="text-destructive">*</span></Label>
            <Input
              id="terminal-port"
              type="number"
              min="1"
              max="65535"
              class="font-mono text-xs tabular-nums"
              :model-value="formData.port"
              placeholder="22"
              @update:model-value="(value) => (formData.port = Number(value))"
            />
            <p v-if="errors.port" class="text-xs text-destructive">{{ errors.port }}</p>
          </div>
        </div>

        <div class="space-y-2">
          <Label for="terminal-username">用户名 <span class="text-destructive">*</span></Label>
          <Input
            id="terminal-username"
            v-model="formData.username"
            class="font-mono text-xs"
            placeholder="例如：root"
          />
          <p v-if="errors.username" class="text-xs text-destructive">{{ errors.username }}</p>
        </div>

        <div class="space-y-3 border-t border-border/70 pt-4">
          <div class="space-y-2">
            <Label>认证方式 <span class="text-destructive">*</span></Label>
            <RadioGroup v-model="authTypeModel" class="grid grid-cols-2 gap-2.5">
              <label
                for="terminal-auth-password"
                class="flex cursor-pointer items-center gap-2.5 rounded-lg border px-3 py-2.5 text-sm transition-colors duration-150"
                :class="
                  formData.authType === 'password'
                    ? 'border-primary/50 bg-primary/5 text-foreground'
                    : 'border-border/80 bg-background text-muted-foreground hover:bg-muted/40'
                "
              >
                <RadioGroupItem id="terminal-auth-password" value="password" />
                <Lock class="size-3.5 shrink-0" />
                <span class="font-medium">密码认证</span>
              </label>
              <label
                for="terminal-auth-key"
                class="flex cursor-pointer items-center gap-2.5 rounded-lg border px-3 py-2.5 text-sm transition-colors duration-150"
                :class="
                  formData.authType === 'key'
                    ? 'border-primary/50 bg-primary/5 text-foreground'
                    : 'border-border/80 bg-background text-muted-foreground hover:bg-muted/40'
                "
              >
                <RadioGroupItem id="terminal-auth-key" value="key" />
                <KeyRound class="size-3.5 shrink-0" />
                <span class="font-medium">密钥认证</span>
              </label>
            </RadioGroup>
            <p v-if="errors.authType" class="text-xs text-destructive">{{ errors.authType }}</p>
          </div>

          <div v-if="formData.authType === 'password'" class="space-y-2">
            <Label for="terminal-password">登录密码</Label>
            <div class="relative">
              <Input
                id="terminal-password"
                v-model="formData.password"
                :type="showPassword ? 'text' : 'password'"
                class="pr-9"
                :placeholder="isEdit ? '不修改请留空' : '请输入密码'"
              />
              <button
                type="button"
                class="absolute right-2.5 top-1/2 -translate-y-1/2 text-muted-foreground transition-colors hover:text-foreground"
                :aria-label="showPassword ? '隐藏密码' : '显示密码'"
                @click="showPassword = !showPassword"
              >
                <EyeOff v-if="showPassword" class="size-4" />
                <Eye v-else class="size-4" />
              </button>
            </div>
            <p v-if="errors.password" class="text-xs text-destructive">{{ errors.password }}</p>
          </div>

          <template v-if="formData.authType === 'key'">
            <div class="space-y-2">
              <Label>私钥文件</Label>
              <input
                ref="keyFileInput"
                type="file"
                class="hidden"
                accept=".pem,.key,.ppk"
                @change="handleKeyFileInputChange"
              />
              <div class="flex flex-wrap items-center gap-2.5">
                <Button type="button" variant="outline" @click="keyFileInput?.click()">
                  <Upload class="size-4" />
                  选择密钥文件
                </Button>
                <span
                  v-if="keyFileName"
                  class="code-inline inline-flex max-w-[260px] items-center gap-1.5 truncate text-primary"
                >
                  <KeyRound class="size-3 shrink-0" />
                  <span class="truncate">{{ keyFileName }}</span>
                </span>
              </div>
              <p v-if="errors.keyFile" class="text-xs text-destructive">{{ errors.keyFile }}</p>
            </div>

            <div class="space-y-2">
              <Label for="terminal-key-passphrase">密钥密码（可选）</Label>
              <div class="relative">
                <Input
                  id="terminal-key-passphrase"
                  v-model="formData.keyPassphrase"
                  :type="showKeyPassphrase ? 'text' : 'password'"
                  class="pr-9"
                  placeholder="如果密钥文件有密码请输入"
                />
                <button
                  type="button"
                  class="absolute right-2.5 top-1/2 -translate-y-1/2 text-muted-foreground transition-colors hover:text-foreground"
                  :aria-label="showKeyPassphrase ? '隐藏密码' : '显示密码'"
                  @click="showKeyPassphrase = !showKeyPassphrase"
                >
                  <EyeOff v-if="showKeyPassphrase" class="size-4" />
                  <Eye v-else class="size-4" />
                </button>
              </div>
            </div>
          </template>
        </div>
      </form>

      <DialogFooter class="m-0 shrink-0 px-6 py-3">
        <Button variant="outline" type="button" @click="handleCancel">取消</Button>
        <Button type="button" :disabled="submitting" @click="handleSubmit">
          <Loader2 v-if="submitting" class="size-4 animate-spin" />
          {{ isEdit ? '保存修改' : '创建终端' }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>

<script lang="ts" setup>
import { ref, reactive, computed, watch } from 'vue';
import { Eye, EyeOff, KeyRound, Loader2, Lock, Upload } from '@lucide/vue';
import { toast } from 'vue-sonner';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import terminalApi from '@/api/terminal';
import type { TerminalInfo, CreateTerminalData, UpdateTerminalData } from '@/types/terminal';

const props = defineProps<{
  visible: boolean;
  isEdit: boolean;
  data?: TerminalInfo;
}>();

const emit = defineEmits(['update:visible', 'success']);

interface KeyFileItem {
  name: string;
  file: File;
}

const formRef = ref();
const keyFileInput = ref<HTMLInputElement>();
const keyFileList = ref<KeyFileItem[]>([]);
const keyFileName = ref('');
const submitting = ref(false);
const showPassword = ref(false);
const showKeyPassphrase = ref(false);
const errors = reactive<Record<string, string>>({});

const formData = reactive<CreateTerminalData>({
  name: '',
  host: '',
  port: 22,
  username: '',
  authType: 'password',
  password: '',
  keyFile: '',
  keyPassphrase: '',
});

const authTypeModel = computed({
  get: () => formData.authType,
  set: (value: string) => {
    formData.authType = value === 'key' ? 'key' : 'password';
  },
});

// 表单验证
const validate = () => {
  Object.keys(errors).forEach((key) => delete errors[key]);

  if (!formData.name.trim()) errors.name = '请输入终端名称';
  if (!formData.host.trim()) errors.host = '请输入主机地址';
  if (!formData.port) {
    errors.port = '请输入SSH端口';
  } else if (formData.port < 1 || formData.port > 65535) {
    errors.port = '端口范围为1-65535';
  }
  if (!formData.username.trim()) errors.username = '请输入用户名';
  if (!formData.authType) errors.authType = '请选择认证方式';
  if (formData.authType === 'password' && !props.isEdit && !formData.password) {
    errors.password = '请输入密码';
  }
  if (formData.authType === 'key' && !formData.keyFile) {
    errors.keyFile = '请选择密钥文件';
  }

  return Object.keys(errors).length === 0;
};

// 处理密钥文件上传
const handleKeyFileChange = (fileList: KeyFileItem[]) => {
  if (fileList.length > 0) {
    const file = fileList[0];
    keyFileName.value = file.name || '';

    // 读取文件内容
    const reader = new FileReader();
    reader.onload = (e) => {
      formData.keyFile = e.target?.result as string;
    };
    reader.readAsText(file.file as File);
  } else {
    keyFileName.value = '';
    formData.keyFile = '';
  }
};

const handleKeyFileInputChange = (event: Event) => {
  const input = event.target as HTMLInputElement;
  const file = input.files?.[0];
  if (file) {
    handleKeyFileChange([{ name: file.name, file }]);
  } else {
    handleKeyFileChange([]);
  }
  input.value = '';
};

// 监听数据变化
watch(
  () => props.data,
  (newVal) => {
    if (newVal) {
      const { name, host, port, username, authType, hasKeyFile } = newVal;
      Object.assign(formData, {
        name,
        host,
        port,
        username,
        authType: authType || 'password',
        keyFile: '',
        keyPassphrase: ''
      });
      if (hasKeyFile) {
        keyFileName.value = '已设置密钥文件（不修改请留空）';
      }
    }
  },
  { immediate: true },
);

// 弹窗开关
const handleOpenChange = (open: boolean) => {
  if (open) {
    emit('update:visible', true);
  } else {
    handleCancel();
  }
};

// 提交表单
const handleSubmit = async () => {
  if (!validate()) return;

  try {
    submitting.value = true;

    if (props.isEdit && props.data) {
      const updateData: UpdateTerminalData = {
        name: formData.name,
        host: formData.host,
        port: formData.port,
        username: formData.username,
        authType: formData.authType,
        keyFile: formData.keyFile,
        keyPassphrase: formData.keyPassphrase,
      };
      if (formData.password) {
        updateData.password = formData.password;
      }
      await terminalApi.updateTerminal(props.data.id, updateData);
      toast.success('更新成功');
    } else {
      await terminalApi.createTerminal(formData);
      toast.success('创建成功');
    }
    emit('success');
    handleCancel();
  } catch (error) {
    // 表单验证失败或请求失败
  } finally {
    submitting.value = false;
  }
};

// 取消
const handleCancel = () => {
  formData.name = '';
  formData.host = '';
  formData.port = 22;
  formData.username = '';
  formData.password = '';
  formData.authType = 'password';
  formData.keyFile = '';
  formData.keyPassphrase = '';
  Object.keys(errors).forEach((key) => delete errors[key]);
  keyFileList.value = [];
  keyFileName.value = '';
  showPassword.value = false;
  showKeyPassphrase.value = false;
  emit('update:visible', false);
};
</script>
