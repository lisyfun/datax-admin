<template>
  <Dialog :open="open" @update:open="handleOpenChange">
    <DialogContent class="flex max-h-[88dvh] flex-col gap-0 overflow-hidden p-0 sm:max-w-3xl">
      <DialogHeader class="shrink-0 border-b border-border-strong/75 bg-table-header px-6 py-4 pr-12">
        <div class="flex flex-wrap items-center gap-2">
          <DialogTitle class="flex items-center gap-2">
            <ShieldCheck class="size-4 text-primary" />
            Shell 安全策略
          </DialogTitle>
          <Badge :variant="form.enabled ? 'success' : 'neutral'">
            <span
              class="size-1.5 rounded-none"
              :class="form.enabled ? 'bg-success' : 'bg-muted-foreground/60'"
            />
            {{ form.enabled ? '已启用' : '未启用' }}
          </Badge>
          <Badge v-if="!canEdit" variant="outline" class="text-[11px]">
            只读
          </Badge>
        </div>
        <DialogDescription>
          基于 Bash AST 动态管控 Shell 任务解释器、命令白/黑名单、工作目录与语法防绕过规则，保存后实时生效
        </DialogDescription>
      </DialogHeader>

      <div v-if="loading" class="flex min-h-[260px] flex-1 items-center justify-center">
        <div class="flex items-center gap-2 text-xs text-muted-foreground">
          <Loader2 class="size-4 animate-spin text-primary" />
          正在加载 Shell 安全策略…
        </div>
      </div>

      <div v-else class="min-h-0 flex-1 space-y-5 overflow-y-auto px-6 py-5">
        <!-- 总开关 -->
        <section
          class="flex items-center justify-between gap-4 rounded-none border border-border-strong/80 bg-surface-subtle/70 px-4 py-3.5"
        >
          <div class="space-y-0.5">
            <Label for="shell-policy-enabled" class="text-sm font-medium text-foreground">
              启用 Shell 任务执行
            </Label>
            <p class="text-xs text-muted-foreground">
              关闭时将拦截所有 Shell 任务的创建、启动与执行；无需修改 config.yaml 或重启服务
            </p>
          </div>
          <Switch
            id="shell-policy-enabled"
            v-model="form.enabled"
            :disabled="!canEdit"
          />
        </section>

        <!-- 允许的解释器 -->
        <section class="space-y-3 border-t border-border-strong/60 pt-4">
          <div class="flex items-center justify-between gap-2">
            <div>
              <h3 class="text-xs font-semibold tracking-wider text-muted-foreground uppercase">
                允许的解释器
              </h3>
              <p class="mt-0.5 text-xs text-muted-foreground">
                至少选择一种允许的脚本解释器
              </p>
            </div>
            <span class="font-mono text-xs text-muted-foreground tabular-nums">
              已选 {{ form.allowed_interpreters.length }} / 3
            </span>
          </div>

          <div class="grid gap-2.5 sm:grid-cols-3">
            <label
              v-for="item in INTERPRETER_OPTIONS"
              :key="item.value"
              class="flex items-start gap-2.5 rounded-none border px-3.5 py-2.5 transition-colors"
              :class="[
                form.allowed_interpreters.includes(item.value)
                  ? 'border-border-strong bg-surface-subtle text-foreground'
                  : 'border-border-strong/50 bg-background text-muted-foreground',
                canEdit ? 'cursor-pointer hover:bg-muted/40' : 'cursor-not-allowed opacity-75',
              ]"
            >
              <Checkbox
                :model-value="form.allowed_interpreters.includes(item.value)"
                :disabled="!canEdit"
                class="mt-0.5"
                @update:model-value="(checked) => toggleInterpreter(item.value, Boolean(checked))"
              />
              <div class="min-w-0 space-y-0.5">
                <div class="flex items-center gap-1.5 font-mono text-xs font-medium text-foreground">
                  <span>{{ item.label }}</span>
                  <Badge v-if="item.warning" variant="warning" class="px-1.5 py-0 text-[10px]">
                    高风险
                  </Badge>
                </div>
                <p class="text-[11px] leading-relaxed text-muted-foreground">
                  {{ item.desc }}
                </p>
              </div>
            </label>
          </div>

          <div
            v-if="form.allowed_interpreters.includes('python3')"
            role="alert"
            class="flex items-start gap-2.5 rounded-none border border-warning/50 bg-warning/10 px-3.5 py-2.5 text-xs text-foreground"
          >
            <TriangleAlert class="mt-0.5 size-4 shrink-0 text-warning" />
            <div class="space-y-0.5 leading-relaxed">
              <p class="font-medium text-warning">Python 3 不受 Bash AST 命令白/黑名单解析约束</p>
              <p class="text-muted-foreground">
                启用 <code class="code-inline">python3</code> 仅校验开关、脚本长度与工作目录，无法通过 Bash AST 拦截脚本内的子进程或文件操作，请谨慎授权。
              </p>
            </div>
          </div>
        </section>

        <!-- 命令白名单 -->
        <section class="space-y-2.5 border-t border-border-strong/60 pt-4">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div>
              <h3 class="text-xs font-semibold tracking-wider text-muted-foreground uppercase">
                命令白名单
              </h3>
              <p class="mt-0.5 text-xs text-muted-foreground">
                留空表示不限白名单（仅受黑名单约束）；非空时仅允许列表内的静态命令通过 AST 校验
              </p>
            </div>
            <div v-if="canEdit" class="flex items-center gap-1.5">
              <Button type="button" variant="outline" size="xs" @click="applyReadonlyPreset">
                <Sparkles class="size-3" />
                常用只读/数据处理预设
              </Button>
              <Button
                v-if="form.allowed_commands.length > 0"
                type="button"
                variant="ghost"
                size="xs"
                class="text-muted-foreground hover:text-destructive"
                @click="form.allowed_commands = []"
              >
                清空
              </Button>
            </div>
          </div>

          <div v-if="canEdit" class="flex items-center gap-2">
            <Input
              v-model="allowedCmdInput"
              placeholder="输入命令名（支持逗号或空格分隔批量添加，回车确认），如：ls, cat, awk"
              class="font-mono text-xs"
              @keyup.enter.prevent="addAllowedCommands"
            />
            <Button type="button" variant="secondary" size="sm" @click="addAllowedCommands">
              <Plus class="size-3.5" />
              添加
            </Button>
          </div>

          <div
            class="flex min-h-10 flex-wrap items-center gap-1.5 rounded-none border border-border-strong/80 bg-surface-subtle/50 p-2.5"
          >
            <span
              v-if="form.allowed_commands.length === 0"
              class="text-xs text-muted-foreground"
            >
              未设置白名单（允许黑名单之外的所有静态命令）
            </span>
            <Badge
              v-for="cmd in form.allowed_commands"
              :key="cmd"
              variant="secondary"
              class="gap-1 font-mono text-[11px]"
            >
              <span>{{ cmd }}</span>
              <button
                v-if="canEdit"
                type="button"
                class="rounded-none p-0.5 text-muted-foreground transition-colors hover:bg-foreground/10 hover:text-foreground"
                :aria-label="`移除白名单命令 ${cmd}`"
                @click="removeTag(form.allowed_commands, cmd)"
              >
                <X class="size-2.5" />
              </button>
            </Badge>
          </div>
        </section>

        <!-- 命令黑名单 -->
        <section class="space-y-2.5 border-t border-border-strong/60 pt-4">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div>
              <h3 class="text-xs font-semibold tracking-wider text-muted-foreground uppercase">
                命令黑名单
              </h3>
              <p class="mt-0.5 text-xs text-muted-foreground">
                黑名单优先级高于白名单，同时匹配原始命令名与路径基名（如 <code class="code-inline">/bin/rm</code> 命中 <code class="code-inline">rm</code>）
              </p>
            </div>
            <Button
              v-if="canEdit"
              type="button"
              variant="outline"
              size="xs"
              @click="restoreDefaultBlocked"
            >
              <RotateCcw class="size-3" />
              恢复默认黑名单
            </Button>
          </div>

          <div v-if="canEdit" class="flex items-center gap-2">
            <Input
              v-model="blockedCmdInput"
              placeholder="输入禁止执行的命令名（逗号或空格分隔，回车添加），如：rm, sudo, eval"
              class="font-mono text-xs"
              @keyup.enter.prevent="addBlockedCommands"
            />
            <Button type="button" variant="secondary" size="sm" @click="addBlockedCommands">
              <Plus class="size-3.5" />
              添加
            </Button>
          </div>

          <div
            class="flex min-h-10 flex-wrap items-center gap-1.5 rounded-none border border-border-strong/80 bg-surface-subtle/50 p-2.5"
          >
            <span
              v-if="form.blocked_commands.length === 0"
              class="text-xs text-muted-foreground"
            >
              未设置黑名单命令
            </span>
            <Badge
              v-for="cmd in form.blocked_commands"
              :key="cmd"
              variant="danger"
              class="gap-1 font-mono text-[11px]"
            >
              <span>{{ cmd }}</span>
              <button
                v-if="canEdit"
                type="button"
                class="rounded-none p-0.5 transition-colors hover:bg-destructive/20"
                :aria-label="`移除黑名单命令 ${cmd}`"
                @click="removeTag(form.blocked_commands, cmd)"
              >
                <X class="size-2.5" />
              </button>
            </Badge>
          </div>
        </section>

        <!-- 允许的工作目录 -->
        <section class="space-y-2.5 border-t border-border-strong/60 pt-4">
          <div>
            <h3 class="text-xs font-semibold tracking-wider text-muted-foreground uppercase">
              允许的工作目录前缀
            </h3>
            <p class="mt-0.5 text-xs text-muted-foreground">
              留空表示不限制工作目录；非空时仅允许任务工作目录位于指定目录及其子目录下（自动阻止 <code class="code-inline">..</code> 路径穿越）
            </p>
          </div>

          <div v-if="canEdit" class="flex items-center gap-2">
            <Input
              v-model="workDirInput"
              placeholder="输入允许的目录绝对路径前缀，例如：/opt/datax/scripts"
              class="font-mono text-xs"
              @keyup.enter.prevent="addWorkDir"
            />
            <Button type="button" variant="secondary" size="sm" @click="addWorkDir">
              <Plus class="size-3.5" />
              添加
            </Button>
          </div>

          <div
            class="flex min-h-10 flex-wrap items-center gap-1.5 rounded-none border border-border-strong/80 bg-surface-subtle/50 p-2.5"
          >
            <span
              v-if="form.allowed_work_dirs.length === 0"
              class="text-xs text-muted-foreground"
            >
              不限制工作目录
            </span>
            <Badge
              v-for="dir in form.allowed_work_dirs"
              :key="dir"
              variant="outline"
              class="gap-1 font-mono text-[11px]"
            >
              <Folder class="size-3 text-muted-foreground" />
              <span>{{ dir }}</span>
              <button
                v-if="canEdit"
                type="button"
                class="rounded-none p-0.5 text-muted-foreground transition-colors hover:bg-foreground/10 hover:text-foreground"
                :aria-label="`移除目录 ${dir}`"
                @click="removeTag(form.allowed_work_dirs, dir)"
              >
                <X class="size-2.5" />
              </button>
            </Badge>
          </div>
        </section>

        <!-- 语法防绕过选项与长度限制 -->
        <section class="space-y-3 border-t border-border-strong/60 pt-4">
          <h3 class="text-xs font-semibold tracking-wider text-muted-foreground uppercase">
            语法防绕过与长度限制
          </h3>

          <div class="grid gap-2.5 sm:grid-cols-2">
            <div
              class="flex items-center justify-between gap-3 rounded-none border border-border-strong/75 bg-surface-subtle/40 px-3.5 py-2.5"
            >
              <div class="space-y-0.5">
                <Label for="policy-block-subst" class="text-xs font-medium text-foreground">
                  禁止命令替换 <code class="font-mono">$() / ``</code>
                </Label>
                <p class="text-[11px] text-muted-foreground">
                  拦截子命令替换与进程替换，防止绕过命令检查
                </p>
              </div>
              <Switch
                id="policy-block-subst"
                v-model="form.block_command_subst"
                :disabled="!canEdit"
              />
            </div>

            <div
              class="flex items-center justify-between gap-3 rounded-none border border-border-strong/75 bg-surface-subtle/40 px-3.5 py-2.5"
            >
              <div class="space-y-0.5">
                <Label for="policy-block-pipe" class="text-xs font-medium text-foreground">
                  禁止管道 <code class="font-mono">|</code>
                </Label>
                <p class="text-[11px] text-muted-foreground">
                  禁用管道串联多个命令执行
                </p>
              </div>
              <Switch
                id="policy-block-pipe"
                v-model="form.block_pipe"
                :disabled="!canEdit"
              />
            </div>

            <div
              class="flex items-center justify-between gap-3 rounded-none border border-border-strong/75 bg-surface-subtle/40 px-3.5 py-2.5"
            >
              <div class="space-y-0.5">
                <Label for="policy-block-redirect" class="text-xs font-medium text-foreground">
                  禁止文件重定向 <code class="font-mono">&gt; / &lt;</code>
                </Label>
                <p class="text-[11px] text-muted-foreground">
                  禁止重定向读写（敏感路径始终强制拦截）
                </p>
              </div>
              <Switch
                id="policy-block-redirect"
                v-model="form.block_redirect"
                :disabled="!canEdit"
              />
            </div>

            <div
              class="flex items-center justify-between gap-3 rounded-none border border-border-strong/75 bg-surface-subtle/40 px-3.5 py-2.5"
            >
              <div class="space-y-0.5">
                <Label for="policy-max-length" class="text-xs font-medium text-foreground">
                  脚本最大长度
                </Label>
                <p class="text-[11px] text-muted-foreground">
                  单条 Shell 脚本允许的最大字节/字符数
                </p>
              </div>
              <Input
                id="policy-max-length"
                type="number"
                :min="64"
                :max="1048576"
                :disabled="!canEdit"
                :model-value="form.max_script_length"
                class="h-8 w-28 font-mono text-xs tabular-nums"
                @update:model-value="handleMaxLengthInput"
              />
            </div>
          </div>
        </section>

        <!-- AST 预检测试区 -->
        <section class="space-y-3 border-t border-border-strong/60 pt-4">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div>
              <h3 class="text-xs font-semibold tracking-wider text-muted-foreground uppercase">
                AST 预检测试
              </h3>
              <p class="mt-0.5 text-xs text-muted-foreground">
                {{
                  canEdit
                    ? '使用当前表单中的策略草稿实时预检脚本，保存前即可验证拦截效果'
                    : '使用当前生效的 Shell 安全策略预检脚本'
                }}
              </p>
            </div>
            <Button
              type="button"
              variant="secondary"
              size="sm"
              :disabled="testing || !testScript.trim()"
              @click="handleTestValidate"
            >
              <Loader2 v-if="testing" class="size-3.5 animate-spin" />
              <Play v-else class="size-3.5" />
              测试校验
            </Button>
          </div>

          <div class="grid gap-3 sm:grid-cols-[160px_1fr]">
            <div class="space-y-1.5">
              <Label for="policy-test-interpreter" class="text-xs">解释器</Label>
              <Select
                :model-value="testInterpreter"
                @update:model-value="setTestInterpreter"
              >
                <SelectTrigger id="policy-test-interpreter" class="w-full font-mono text-xs">
                  <SelectValue placeholder="选择解释器" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="bash">Bash</SelectItem>
                  <SelectItem value="sh">Sh</SelectItem>
                  <SelectItem value="python3">Python 3</SelectItem>
                </SelectContent>
              </Select>
            </div>

            <div class="space-y-1.5">
              <Label for="policy-test-workdir" class="text-xs">工作目录（可选）</Label>
              <Input
                id="policy-test-workdir"
                v-model="testWorkDir"
                placeholder="例如：/opt/scripts"
                class="font-mono text-xs"
              />
            </div>
          </div>

          <Textarea
            v-model="testScript"
            :rows="3"
            spellcheck="false"
            placeholder="粘贴待测试的 Shell 脚本，例如：echo hello && ls -la /tmp"
            class="font-mono text-xs leading-relaxed"
          />

          <div
            v-if="testResult"
            class="space-y-2.5 rounded-none border px-3.5 py-3 text-xs"
            :class="
              testResult.allowed
                ? 'border-success/35 bg-success/5'
                : 'border-destructive/35 bg-destructive/5'
            "
          >
            <div class="flex flex-wrap items-center gap-2">
              <Badge :variant="testResult.allowed ? 'success' : 'danger'" class="gap-1">
                <CheckCircle2 v-if="testResult.allowed" class="size-3" />
                <XCircle v-else class="size-3" />
                {{ testResult.allowed ? '校验通过' : '策略拦截' }}
              </Badge>
              <span
                class="font-medium"
                :class="testResult.allowed ? 'text-foreground' : 'text-destructive'"
              >
                {{ testResult.reason || (testResult.allowed ? '脚本符合当前 AST 安全策略' : '未通过校验') }}
              </span>
            </div>

            <div v-if="testResult.extracted_commands?.length" class="flex flex-wrap items-center gap-1.5">
              <span class="text-[11px] text-muted-foreground">AST 提取命令：</span>
              <Badge
                v-for="cmd in testResult.extracted_commands"
                :key="cmd"
                variant="outline"
                class="font-mono text-[11px]"
              >
                {{ cmd }}
              </Badge>
            </div>

            <div v-if="testResult.warnings?.length" class="space-y-1">
              <div
                v-for="(warn, idx) in testResult.warnings"
                :key="idx"
                class="flex items-start gap-1.5 text-warning"
              >
                <TriangleAlert class="mt-0.5 size-3.5 shrink-0" />
                <span>{{ warn }}</span>
              </div>
            </div>
          </div>
        </section>
      </div>

      <DialogFooter
        class="m-0 flex shrink-0 flex-wrap items-center justify-between gap-2 border-t border-border-strong/75 px-6 py-3.5 sm:justify-between"
      >
        <div class="text-xs text-muted-foreground">
          <template v-if="meta.updated_by_name || meta.updated_at">
            <span>最近更新：</span>
            <span class="font-medium text-foreground">{{ meta.updated_by_name || '-' }}</span>
            <span v-if="meta.updated_at" class="ml-1.5 font-mono tabular-nums">
              {{ formatDateTime(meta.updated_at) }}
            </span>
          </template>
          <span v-else>当前为系统默认策略</span>
        </div>

        <div class="flex items-center gap-2">
          <Button type="button" variant="outline" :disabled="saving" @click="closeDialog">
            {{ canEdit ? '取消' : '关闭' }}
          </Button>
          <Button v-if="canEdit" type="button" :disabled="saving || loading" @click="handleSave">
            <Loader2 v-if="saving" class="size-4 animate-spin" />
            保存策略
          </Button>
        </div>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>

<script lang="ts" setup>
import { reactive, ref, watch } from 'vue';
import { toast } from 'vue-sonner';
import {
  CheckCircle2,
  Folder,
  Loader2,
  Play,
  Plus,
  RotateCcw,
  ShieldCheck,
  Sparkles,
  TriangleAlert,
  X,
  XCircle,
} from '@lucide/vue';
import {
  getShellPolicy,
  updateShellPolicy,
  validateShellScript,
  type ShellInterpreter,
  type ShellPolicyValidateResult,
  type ShellSecurityPolicy,
  type ShellSecurityPolicyInput,
} from '@/api/job';
import { formatDateTime } from '@/utils/date';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Checkbox } from '@/components/ui/checkbox';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { Switch } from '@/components/ui/switch';
import { Textarea } from '@/components/ui/textarea';

const props = defineProps<{
  open: boolean;
  canEdit: boolean;
}>();

const emit = defineEmits<{
  (e: 'update:open', open: boolean): void;
  (e: 'saved', policy: ShellSecurityPolicy): void;
}>();

const INTERPRETER_OPTIONS: Array<{
  value: ShellInterpreter;
  label: string;
  desc: string;
  warning?: boolean;
}> = [
  { value: 'bash', label: 'bash', desc: '支持 Bash AST 语法解析与命令过滤' },
  { value: 'sh', label: 'sh', desc: '支持 POSIX Shell AST 解析与命令过滤' },
  { value: 'python3', label: 'python3', desc: '无 Bash AST 命令过滤，仅做开关与目录校验', warning: true },
];

const READONLY_COMMAND_PRESET = [
  'ls',
  'cat',
  'head',
  'tail',
  'grep',
  'awk',
  'sed',
  'echo',
  'date',
  'wc',
  'sort',
  'uniq',
];

const DEFAULT_BLOCKED_COMMANDS = [
  'rm',
  'mkfs',
  'dd',
  'shutdown',
  'reboot',
  'halt',
  'poweroff',
  'chmod',
  'chown',
  'useradd',
  'userdel',
  'usermod',
  'passwd',
  'su',
  'sudo',
  'nc',
  'ncat',
  'eval',
  'exec',
  'source',
  '.',
];

const loading = ref(false);
const saving = ref(false);
const testing = ref(false);

const form = reactive<ShellSecurityPolicyInput>({
  enabled: false,
  allowed_interpreters: ['bash', 'sh'],
  allowed_commands: [],
  blocked_commands: [...DEFAULT_BLOCKED_COMMANDS],
  allowed_work_dirs: [],
  block_command_subst: true,
  block_pipe: false,
  block_redirect: false,
  max_script_length: 16384,
});

const meta = reactive<{ updated_by_name?: string; updated_at?: string }>({
  updated_by_name: '',
  updated_at: '',
});

const allowedCmdInput = ref('');
const blockedCmdInput = ref('');
const workDirInput = ref('');

const testInterpreter = ref<ShellInterpreter>('bash');
const testWorkDir = ref('');
const testScript = ref('');
const testResult = ref<ShellPolicyValidateResult | null>(null);

const normalizeInterpreters = (list?: string[]): ShellInterpreter[] => {
  if (!Array.isArray(list)) return ['bash', 'sh'];
  return list.filter(
    (item): item is ShellInterpreter => item === 'bash' || item === 'sh' || item === 'python3',
  );
};

const applyPolicyToForm = (policy: ShellSecurityPolicy) => {
  form.enabled = Boolean(policy.enabled);
  form.allowed_interpreters = normalizeInterpreters(policy.allowed_interpreters);
  form.allowed_commands = Array.isArray(policy.allowed_commands) ? [...policy.allowed_commands] : [];
  form.blocked_commands = Array.isArray(policy.blocked_commands) ? [...policy.blocked_commands] : [];
  form.allowed_work_dirs = Array.isArray(policy.allowed_work_dirs)
    ? [...policy.allowed_work_dirs]
    : [];
  form.block_command_subst = Boolean(policy.block_command_subst);
  form.block_pipe = Boolean(policy.block_pipe);
  form.block_redirect = Boolean(policy.block_redirect);
  form.max_script_length =
    typeof policy.max_script_length === 'number' && policy.max_script_length > 0
      ? policy.max_script_length
      : 16384;
  meta.updated_by_name = policy.updated_by_name || '';
  meta.updated_at = policy.updated_at || '';
};

const buildPolicyPayload = (): ShellSecurityPolicyInput => ({
  enabled: form.enabled,
  allowed_interpreters: [...form.allowed_interpreters],
  allowed_commands: [...form.allowed_commands],
  blocked_commands: [...form.blocked_commands],
  allowed_work_dirs: [...form.allowed_work_dirs],
  block_command_subst: form.block_command_subst,
  block_pipe: form.block_pipe,
  block_redirect: form.block_redirect,
  max_script_length: Math.max(64, Math.min(1048576, Number(form.max_script_length) || 16384)),
});

const fetchPolicy = async () => {
  loading.value = true;
  try {
    const res = await getShellPolicy();
    if (res.data?.data) {
      applyPolicyToForm(res.data.data);
    }
  } catch {
    toast.error('获取 Shell 安全策略失败');
  } finally {
    loading.value = false;
  }
};

const toggleInterpreter = (value: ShellInterpreter, checked: boolean) => {
  if (!props.canEdit) return;
  if (checked) {
    if (!form.allowed_interpreters.includes(value)) {
      form.allowed_interpreters = [...form.allowed_interpreters, value];
    }
  } else {
    form.allowed_interpreters = form.allowed_interpreters.filter((item) => item !== value);
  }
};

const parseTokenList = (raw: string): string[] =>
  raw
    .split(/[\s,，;；]+/)
    .map((s) => s.trim())
    .filter(Boolean);

const addTags = (target: string[], raw: string): string[] => {
  const existing = new Set(target);
  for (const token of parseTokenList(raw)) {
    existing.add(token);
  }
  return [...existing];
};

const addAllowedCommands = () => {
  if (!allowedCmdInput.value.trim()) return;
  form.allowed_commands = addTags(form.allowed_commands, allowedCmdInput.value);
  allowedCmdInput.value = '';
};

const addBlockedCommands = () => {
  if (!blockedCmdInput.value.trim()) return;
  form.blocked_commands = addTags(form.blocked_commands, blockedCmdInput.value);
  blockedCmdInput.value = '';
};

const addWorkDir = () => {
  const dir = workDirInput.value.trim();
  if (!dir) return;
  if (!form.allowed_work_dirs.includes(dir)) {
    form.allowed_work_dirs = [...form.allowed_work_dirs, dir];
  }
  workDirInput.value = '';
};

const removeTag = (list: string[], value: string) => {
  const idx = list.indexOf(value);
  if (idx >= 0) {
    list.splice(idx, 1);
  }
};

const applyReadonlyPreset = () => {
  const merged = new Set([...form.allowed_commands, ...READONLY_COMMAND_PRESET]);
  form.allowed_commands = [...merged];
};

const restoreDefaultBlocked = () => {
  form.blocked_commands = [...DEFAULT_BLOCKED_COMMANDS];
};

const handleMaxLengthInput = (value: string | number) => {
  const num = Number(value);
  if (Number.isFinite(num) && num >= 0) {
    form.max_script_length = num;
  }
};

const setTestInterpreter = (value: unknown) => {
  const next = String(value);
  if (next === 'bash' || next === 'sh' || next === 'python3') {
    testInterpreter.value = next;
  }
};

const handleTestValidate = async () => {
  if (!testScript.value.trim()) {
    toast.warning('请输入要校验的测试脚本');
    return;
  }
  testing.value = true;
  try {
    const res = await validateShellScript({
      interpreter: testInterpreter.value,
      command: testScript.value,
      work_dir: testWorkDir.value.trim() || undefined,
      policy: props.canEdit ? buildPolicyPayload() : undefined,
    });
    testResult.value = res.data?.data ?? null;
  } catch (err: any) {
    const msg = err?.response?.data?.error || err?.response?.data?.message || 'AST 预检请求失败';
    toast.error(msg);
  } finally {
    testing.value = false;
  }
};

const handleSave = async () => {
  if (!props.canEdit || saving.value) return;
  if (form.allowed_interpreters.length === 0) {
    toast.warning('请至少选择一个允许的解释器');
    return;
  }

  saving.value = true;
  try {
    const payload = buildPolicyPayload();
    const res = await updateShellPolicy(payload);
    const updated = res.data?.data;
    if (updated) {
      applyPolicyToForm(updated);
      emit('saved', updated);
    }
    toast.success('Shell 安全策略已保存并生效');
    emit('update:open', false);
  } catch (err: any) {
    const msg = err?.response?.data?.error || err?.response?.data?.message || '保存安全策略失败';
    toast.error(msg);
  } finally {
    saving.value = false;
  }
};

const closeDialog = () => {
  emit('update:open', false);
};

const handleOpenChange = (next: boolean) => {
  emit('update:open', next);
};

watch(
  () => props.open,
  (isOpen) => {
    if (isOpen) {
      testResult.value = null;
      allowedCmdInput.value = '';
      blockedCmdInput.value = '';
      workDirInput.value = '';
      fetchPolicy();
    }
  },
);
</script>
