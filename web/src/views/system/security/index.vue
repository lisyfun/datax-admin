<template>
  <div class="flex min-h-0 flex-1 flex-col gap-4">
    <PageHeader
      title="安全设置"
      description="集中管理 SSH、Kafka、Redis 的安全校验策略；保存后立即生效，无需修改 config.yaml 或重启服务。"
    >
      <template #badge>
        <Badge variant="outline" class="gap-1 font-mono text-[11px]">
          <Zap class="size-3 text-primary" />
          实时生效
        </Badge>
      </template>
      <template #actions>
        <Button variant="outline" :disabled="loading || saving || !dirty" @click="resetForm">
          <RotateCcw class="size-4" />
          撤销修改
        </Button>
        <Button :disabled="loading || saving || !dirty" @click="handleSave">
          <Loader2 v-if="saving" class="size-4 animate-spin" />
          <Save v-else class="size-4" />
          保存并立即生效
        </Button>
      </template>
    </PageHeader>

    <div v-if="loading" class="flex min-h-[240px] flex-1 items-center justify-center">
      <div class="flex items-center gap-2 text-xs text-muted-foreground">
        <Loader2 class="size-4 animate-spin text-primary" />
        正在加载安全设置…
      </div>
    </div>

    <div v-else class="min-h-0 flex-1 space-y-4 overflow-y-auto pr-1">
      <!-- 风险提示 -->
      <div
        class="flex items-start gap-2.5 border border-border-strong/80 bg-surface-subtle/60 px-4 py-3"
      >
        <ShieldCheck class="mt-0.5 size-4 shrink-0 text-primary" />
        <div class="space-y-0.5 text-xs leading-relaxed text-muted-foreground">
          <p class="font-medium text-foreground">这些开关直接决定连接的安全强度</p>
          <p>
            关闭证书/主机密钥校验会显著增加中间人攻击风险，请仅在内网自签或测试环境临时使用，并在恢复后及时改回。
          </p>
        </div>
      </div>

      <!-- SSH -->
      <Card>
        <CardHeader class="border-b border-border-strong/60">
          <div class="flex flex-wrap items-center gap-2">
            <Terminal class="size-4 text-primary" />
            <CardTitle>SSH 主机密钥校验</CardTitle>
            <Badge variant="outline" class="text-[11px]">终端连接</Badge>
            <Badge v-if="form.ssh_insecure_ignore_host_key" variant="warning" class="text-[10px]">
              当前已跳过校验
            </Badge>
          </div>
          <p class="text-xs text-muted-foreground">
            known_hosts 文件路径仍由 config.yaml 的 ssh.known_hosts_path 决定，修改路径需重启。
          </p>
        </CardHeader>
        <CardContent class="divide-y divide-border-strong/50 p-0">
          <div class="flex items-start justify-between gap-4 px-4 py-3.5">
            <div class="min-w-0 space-y-0.5">
              <Label for="ssh-insecure-ignore" class="text-sm font-medium">跳过主机密钥校验</Label>
              <p class="text-xs leading-relaxed text-muted-foreground">
                完全信任任意主机密钥（等价于 ssh.insecure_ignore_host_key）。危险，仅测试环境使用。
              </p>
            </div>
            <Switch id="ssh-insecure-ignore" v-model="form.ssh_insecure_ignore_host_key" />
          </div>

          <div class="flex items-start justify-between gap-4 px-4 py-3.5">
            <div class="min-w-0 space-y-0.5">
              <Label for="ssh-strict" class="text-sm font-medium">严格主机密钥校验</Label>
              <p class="text-xs leading-relaxed text-muted-foreground">
                拒绝 known_hosts 中不存在的主机，防止中间人攻击。建议保持开启。
              </p>
            </div>
            <Switch id="ssh-strict" v-model="form.ssh_strict_host_key_checking" />
          </div>

          <div class="flex items-start justify-between gap-4 px-4 py-3.5">
            <div class="min-w-0 space-y-0.5">
              <Label for="ssh-tofu" class="text-sm font-medium">首次连接自动记录主机密钥（TOFU）</Label>
              <p class="text-xs leading-relaxed text-muted-foreground">
                首次连接未知主机时把其密钥写入 known_hosts 并放行，便于自动化纳管新主机。
              </p>
            </div>
            <Switch id="ssh-tofu" v-model="form.ssh_trust_on_first_use" />
          </div>
        </CardContent>
      </Card>

      <!-- Kafka -->
      <Card>
        <CardHeader class="border-b border-border-strong/60">
          <div class="flex flex-wrap items-center gap-2">
            <Radio class="size-4 text-primary" />
            <CardTitle>Kafka TLS 校验</CardTitle>
            <Badge v-if="form.kafka_insecure_skip_verify" variant="warning" class="text-[10px]">
              当前已跳过校验
            </Badge>
          </div>
          <p class="text-xs text-muted-foreground">
            自签 CA 证书路径仍由 config.yaml 的 kafka.ca_file 决定；此开关只控制是否校验 broker 证书与主机名。
          </p>
        </CardHeader>
        <CardContent class="p-0">
          <div class="flex items-start justify-between gap-4 px-4 py-3.5">
            <div class="min-w-0 space-y-0.5">
              <Label for="kafka-skip-verify" class="text-sm font-medium">跳过 TLS 证书校验</Label>
              <p class="text-xs leading-relaxed text-muted-foreground">
                等价于 kafka.insecure_skip_verify。生产环境应配置可信 CA 并保持关闭。
              </p>
            </div>
            <Switch id="kafka-skip-verify" v-model="form.kafka_insecure_skip_verify" />
          </div>
        </CardContent>
      </Card>

      <!-- Redis -->
      <Card>
        <CardHeader class="border-b border-border-strong/60">
          <div class="flex flex-wrap items-center gap-2">
            <Database class="size-4 text-primary" />
            <CardTitle>Redis 连接安全</CardTitle>
            <Badge v-if="form.redis_insecure_skip_verify" variant="warning" class="text-[10px]">
              当前已跳过 TLS 校验
            </Badge>
            <Badge
              v-if="form.redis_allow_dangerous_commands"
              variant="destructive"
              class="text-[10px]"
            >
              危险命令已放行
            </Badge>
          </div>
          <p class="text-xs text-muted-foreground">
            自签 CA 证书路径仍由 config.yaml 的 redis.ca_file 决定。
          </p>
        </CardHeader>
        <CardContent class="divide-y divide-border-strong/50 p-0">
          <div class="flex items-start justify-between gap-4 px-4 py-3.5">
            <div class="min-w-0 space-y-0.5">
              <Label for="redis-skip-verify" class="text-sm font-medium">跳过 TLS 证书校验</Label>
              <p class="text-xs leading-relaxed text-muted-foreground">
                等价于 redis.insecure_skip_verify。生产环境应配置可信 CA 并保持关闭。
              </p>
            </div>
            <Switch id="redis-skip-verify" v-model="form.redis_insecure_skip_verify" />
          </div>

          <div class="space-y-2.5 px-4 py-3.5">
            <div class="space-y-0.5">
              <Label class="text-sm font-medium">允许连接的主机白名单</Label>
              <p class="text-xs leading-relaxed text-muted-foreground">
                支持精确主机名、IP 或 CIDR（如 10.0.0.0/8）。留空表示不限制，生产环境建议配置以缩小可探测范围。
              </p>
            </div>

            <div class="flex items-center gap-2">
              <Input
                v-model="hostInput"
                placeholder="输入主机名 / IP / CIDR，回车或逗号分隔"
                class="font-mono text-xs"
                @keyup.enter.prevent="addHosts"
              />
              <Button type="button" variant="secondary" size="sm" @click="addHosts">
                <Plus class="size-3.5" />
                添加
              </Button>
            </div>

            <div
              class="flex min-h-10 flex-wrap items-center gap-1.5 border border-border-strong/80 bg-surface-subtle/50 p-2.5"
            >
              <span v-if="form.redis_allowed_hosts.length === 0" class="text-xs text-muted-foreground">
                未设置白名单（不限制连接目标）
              </span>
              <Badge
                v-for="(host, index) in form.redis_allowed_hosts"
                :key="host"
                variant="secondary"
                class="gap-1 font-mono text-[11px]"
              >
                <span>{{ host }}</span>
                <button
                  type="button"
                  class="p-0.5 text-muted-foreground transition-colors hover:bg-foreground/10 hover:text-foreground"
                  :aria-label="`移除白名单主机 ${host}`"
                  @click="removeHost(index)"
                >
                  <X class="size-2.5" />
                </button>
              </Badge>
            </div>
          </div>

          <div class="flex items-start justify-between gap-4 px-4 py-3.5">
            <div class="min-w-0 space-y-0.5">
              <Label for="redis-dangerous" class="text-sm font-medium">允许执行危险命令</Label>
              <p class="text-xs leading-relaxed text-muted-foreground">
                等价于 redis.allow_dangerous_commands。放行 CONFIG / SLAVEOF / MODULE / DEBUG / FLUSHALL 等命令，强烈不建议开启。
              </p>
            </div>
            <Switch id="redis-dangerous" v-model="form.redis_allow_dangerous_commands" />
          </div>
        </CardContent>
      </Card>

      <p v-if="meta.updated_at" class="px-1 pb-2 font-mono text-[11px] text-muted-foreground">
        最后更新：{{ meta.updated_by_name || '—' }} · {{ formatDateTime(meta.updated_at) }}
      </p>
    </div>

    <ConfirmDialog
      v-model:open="confirmOpen"
      title="确认降低安全校验强度？"
      :description="confirmDescription"
      confirm-text="仍然保存"
      destructive
      :loading="saving"
      @confirm="doSave"
    />
  </div>
</template>

<script lang="ts" setup>
import { computed, onMounted, reactive, ref } from 'vue';
import { toast } from 'vue-sonner';
import {
  Database,
  Loader2,
  Plus,
  Radio,
  RotateCcw,
  Save,
  ShieldCheck,
  Terminal,
  X,
  Zap,
} from '@lucide/vue';
import {
  getSecuritySettings,
  updateSecuritySettings,
  type SecuritySettings,
  type SecuritySettingsInput,
} from '@/api/security';
import { formatDateTime } from '@/utils/date';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Switch } from '@/components/ui/switch';
import PageHeader from '@/components/common/PageHeader.vue';
import ConfirmDialog from '@/components/common/ConfirmDialog.vue';

const loading = ref(false);
const saving = ref(false);
const confirmOpen = ref(false);
const hostInput = ref('');
const baseline = ref('');

const form = reactive<SecuritySettingsInput>({
  ssh_insecure_ignore_host_key: false,
  ssh_strict_host_key_checking: true,
  ssh_trust_on_first_use: false,
  kafka_insecure_skip_verify: false,
  redis_insecure_skip_verify: false,
  redis_allowed_hosts: [],
  redis_allow_dangerous_commands: false,
});

const meta = reactive<{ updated_by_name?: string; updated_at?: string }>({
  updated_by_name: '',
  updated_at: '',
});

const serialize = () =>
  JSON.stringify({
    ssh_insecure_ignore_host_key: form.ssh_insecure_ignore_host_key,
    ssh_strict_host_key_checking: form.ssh_strict_host_key_checking,
    ssh_trust_on_first_use: form.ssh_trust_on_first_use,
    kafka_insecure_skip_verify: form.kafka_insecure_skip_verify,
    redis_insecure_skip_verify: form.redis_insecure_skip_verify,
    redis_allowed_hosts: form.redis_allowed_hosts,
    redis_allow_dangerous_commands: form.redis_allow_dangerous_commands,
  });

const dirty = computed(() => serialize() !== baseline.value);

const dangerousEnabled = computed(() => {
  const items: string[] = [];
  if (form.ssh_insecure_ignore_host_key) items.push('SSH 主机密钥校验');
  if (form.kafka_insecure_skip_verify) items.push('Kafka TLS 证书校验');
  if (form.redis_insecure_skip_verify) items.push('Redis TLS 证书校验');
  if (form.redis_allow_dangerous_commands) items.push('Redis 危险命令拦截');
  return items;
});

const confirmDescription = computed(() => {
  const list = dangerousEnabled.value.join('、');
  return `保存后将立即对${list}生效，连接安全性会下降，可能遭受中间人攻击或误执行破坏性命令。`;
});

function applySettings(data: SecuritySettings) {
  form.ssh_insecure_ignore_host_key = Boolean(data.ssh_insecure_ignore_host_key);
  form.ssh_strict_host_key_checking = Boolean(data.ssh_strict_host_key_checking);
  form.ssh_trust_on_first_use = Boolean(data.ssh_trust_on_first_use);
  form.kafka_insecure_skip_verify = Boolean(data.kafka_insecure_skip_verify);
  form.redis_insecure_skip_verify = Boolean(data.redis_insecure_skip_verify);
  form.redis_allowed_hosts = Array.isArray(data.redis_allowed_hosts)
    ? [...data.redis_allowed_hosts]
    : [];
  form.redis_allow_dangerous_commands = Boolean(data.redis_allow_dangerous_commands);
  meta.updated_by_name = data.updated_by_name || '';
  meta.updated_at = data.updated_at || '';
  baseline.value = serialize();
}

async function fetchSettings() {
  loading.value = true;
  hostInput.value = '';
  try {
    const res = await getSecuritySettings();
    if (res.data?.data) {
      applySettings(res.data.data);
    }
  } catch {
    // 错误提示由 request 响应拦截器统一展示，避免重复弹出。
  } finally {
    loading.value = false;
  }
}

function resetForm() {
  if (saving.value) return;
  fetchSettings();
}

function addHosts() {
  const tokens = hostInput.value
    .split(/[\s,，;；]+/)
    .map((item) => item.trim())
    .filter(Boolean);
  if (tokens.length === 0) return;

  const existing = new Set(form.redis_allowed_hosts.map((item) => item.toLowerCase()));
  for (const token of tokens) {
    const key = token.toLowerCase();
    if (!existing.has(key)) {
      form.redis_allowed_hosts.push(token);
      existing.add(key);
    }
  }
  hostInput.value = '';
}

function removeHost(index: number) {
  form.redis_allowed_hosts.splice(index, 1);
}

async function doSave() {
  if (saving.value) return;
  saving.value = true;
  try {
    const res = await updateSecuritySettings({
      ssh_insecure_ignore_host_key: form.ssh_insecure_ignore_host_key,
      ssh_strict_host_key_checking: form.ssh_strict_host_key_checking,
      ssh_trust_on_first_use: form.ssh_trust_on_first_use,
      kafka_insecure_skip_verify: form.kafka_insecure_skip_verify,
      redis_insecure_skip_verify: form.redis_insecure_skip_verify,
      redis_allowed_hosts: [...form.redis_allowed_hosts],
      redis_allow_dangerous_commands: form.redis_allow_dangerous_commands,
    });
    if (res.data?.data) {
      applySettings(res.data.data);
    }
    confirmOpen.value = false;
    toast.success('安全设置已保存并立即生效');
  } catch {
    // 错误提示由 request 响应拦截器统一展示；保持确认弹窗打开，便于用户修正后重试。
  } finally {
    saving.value = false;
  }
}

function handleSave() {
  if (saving.value) return;
  // 输入框里尚未确认的主机，保存前自动加入，避免用户误以为已保存。
  if (hostInput.value.trim()) {
    addHosts();
  }
  if (dangerousEnabled.value.length > 0) {
    confirmOpen.value = true;
    return;
  }
  doSave();
}

onMounted(fetchSettings);
</script>
