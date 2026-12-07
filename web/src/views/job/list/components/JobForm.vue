<template>
  <Dialog v-model:open="modelVisible">
    <DialogContent class="flex max-h-[86dvh] flex-col gap-0 overflow-hidden p-0 sm:max-w-2xl">
      <DialogHeader class="shrink-0 border-b border-border-strong/75 bg-table-header px-6 py-4 pr-12">
        <DialogTitle>{{ isEdit ? '编辑任务' : '新建任务' }}</DialogTitle>
        <DialogDescription>
          配置任务基本信息、执行参数与 Cron 调度策略
        </DialogDescription>
      </DialogHeader>

      <div class="min-h-0 flex-1 space-y-6 overflow-y-auto px-6 py-5">
        <!-- 基本信息 -->
        <section class="space-y-4">
          <div class="flex items-center justify-between">
            <h3 class="brutalist-kicker">
              基本信息
            </h3>
          </div>

          <div class="space-y-2">
            <Label for="job-name">任务名称 <span class="text-destructive">*</span></Label>
            <Input
              id="job-name"
              v-model="form.name"
              placeholder="例如：每日订单表同步"
              :aria-invalid="!!errors.name"
              :class="errors.name ? 'border-destructive' : ''"
            />
            <p v-if="errors.name" class="text-xs text-destructive">{{ errors.name }}</p>
          </div>

          <div class="space-y-2">
            <Label>任务类型 <span class="text-destructive">*</span></Label>
            <RadioGroup
              :model-value="form.type"
              class="grid gap-2.5 sm:grid-cols-3"
              @update:model-value="setFormType"
            >
              <label
                for="job-type-shell"
                class="flex cursor-pointer items-start gap-2.5 rounded-none border p-3 transition-colors"
                :class="
                  form.type === 'shell'
                    ? 'border-border-strong bg-surface-subtle shadow-xs'
                    : 'border-border-strong/50 hover:bg-muted/40'
                "
              >
                <RadioGroupItem id="job-type-shell" value="shell" class="mt-0.5" />
                <div class="min-w-0 space-y-0.5">
                  <div class="flex items-center gap-1.5 text-sm font-medium text-foreground">
                    <Terminal class="size-3.5 text-info" />
                    Shell脚本
                  </div>
                  <p class="text-xs text-muted-foreground">执行本机命令行脚本</p>
                </div>
              </label>

              <label
                for="job-type-http"
                class="flex cursor-pointer items-start gap-2.5 rounded-none border p-3 transition-colors"
                :class="
                  form.type === 'http'
                    ? 'border-border-strong bg-surface-subtle shadow-xs'
                    : 'border-border-strong/50 hover:bg-muted/40'
                "
              >
                <RadioGroupItem id="job-type-http" value="http" class="mt-0.5" />
                <div class="min-w-0 space-y-0.5">
                  <div class="flex items-center gap-1.5 text-sm font-medium text-foreground">
                    <Globe class="size-3.5 text-success" />
                    HTTP请求
                  </div>
                  <p class="text-xs text-muted-foreground">定时触发 HTTP 接口</p>
                </div>
              </label>

              <label
                for="job-type-datax"
                class="flex cursor-pointer items-start gap-2.5 rounded-none border p-3 transition-colors"
                :class="
                  form.type === 'datax'
                    ? 'border-border-strong bg-surface-subtle shadow-xs'
                    : 'border-border-strong/50 hover:bg-muted/40'
                "
              >
                <RadioGroupItem id="job-type-datax" value="datax" class="mt-0.5" />
                <div class="min-w-0 space-y-0.5">
                  <div class="flex items-center gap-1.5 text-sm font-medium text-foreground">
                    <Database class="size-3.5 text-primary" />
                    DataX任务
                  </div>
                  <p class="text-xs text-muted-foreground">异构数据源离线同步</p>
                </div>
              </label>
            </RadioGroup>
            <p v-if="errors.type" class="text-xs text-destructive">{{ errors.type }}</p>
          </div>

          <div class="space-y-2">
            <Label for="job-description">任务描述</Label>
            <Textarea
              id="job-description"
              v-model="form.description"
              placeholder="简要说明任务用途或业务归属（可选）"
              :rows="2"
            />
          </div>
        </section>

        <!-- 执行配置 -->
        <section class="space-y-4 border-t border-border-strong/60 pt-5">
          <h3 class="brutalist-kicker">
            {{
              form.type === 'shell'
                ? 'Shell 执行配置'
                : form.type === 'http'
                  ? 'HTTP 请求配置'
                  : 'DataX 同步配置'
            }}
          </h3>

          <template v-if="form.type === 'http'">
            <div class="grid gap-3 sm:grid-cols-[136px_1fr]">
              <div class="space-y-2">
                <Label>请求方法 <span class="text-destructive">*</span></Label>
                <Select :model-value="form.method" @update:model-value="setFormMethod">
                  <SelectTrigger
                    class="w-full font-mono text-xs"
                    :class="errors.method ? 'border-destructive' : ''"
                  >
                    <SelectValue placeholder="方法" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="GET">GET</SelectItem>
                    <SelectItem value="POST">POST</SelectItem>
                    <SelectItem value="PUT">PUT</SelectItem>
                    <SelectItem value="DELETE">DELETE</SelectItem>
                    <SelectItem value="PATCH">PATCH</SelectItem>
                    <SelectItem value="HEAD">HEAD</SelectItem>
                  </SelectContent>
                </Select>
                <p v-if="errors.method" class="text-xs text-destructive">{{ errors.method }}</p>
              </div>

              <div class="space-y-2">
                <Label for="job-url">请求 URL <span class="text-destructive">*</span></Label>
                <Input
                  id="job-url"
                  v-model="form.url"
                  placeholder="https://api.example.com/v1/trigger"
                  class="font-mono text-xs"
                  :aria-invalid="!!errors.url"
                  :class="errors.url ? 'border-destructive' : ''"
                />
                <p v-if="errors.url" class="text-xs text-destructive">{{ errors.url }}</p>
              </div>
            </div>

            <div class="space-y-2">
              <Label for="job-success-codes">成功状态码</Label>
              <Input
                id="job-success-codes"
                v-model="form.success_codes"
                placeholder="多个状态码用逗号分隔，例如：200,201,204"
                class="font-mono text-xs tabular-nums"
              />
            </div>

            <div class="grid gap-4 sm:grid-cols-2">
              <div class="space-y-2">
                <Label for="job-headers">请求头 (JSON)</Label>
                <Textarea
                  id="job-headers"
                  v-model="form.headers"
                  placeholder='{"Content-Type": "application/json"}'
                  :rows="3"
                  class="font-mono text-xs"
                />
              </div>

              <div class="space-y-2">
                <Label for="job-body">请求体</Label>
                <Textarea
                  id="job-body"
                  v-model="form.body"
                  placeholder="请输入请求体内容"
                  :rows="3"
                  class="font-mono text-xs"
                />
              </div>
            </div>
          </template>

          <template v-if="form.type === 'shell'">
            <!-- 当前 Shell 安全策略状态提示 -->
            <div
              v-if="shellPolicy && !shellPolicy.enabled"
              role="alert"
              class="flex flex-wrap items-start justify-between gap-3 rounded-none border border-warning/50 bg-warning/10 px-3.5 py-2.5 text-xs"
            >
              <div class="flex min-w-0 flex-1 items-start gap-2">
                <TriangleAlert class="mt-0.5 size-4 shrink-0 text-warning" />
                <div class="space-y-0.5">
                  <p class="font-medium text-warning">Shell 任务当前未启用</p>
                  <p class="text-muted-foreground">
                    {{
                      canManageShellPolicy
                        ? '请在「Shell 安全策略」中开启并配置 AST 校验规则后再保存或执行。'
                        : '请联系管理员在「任务管理 - Shell 安全策略」中开启后再使用。'
                    }}
                  </p>
                </div>
              </div>
              <Button
                v-if="canManageShellPolicy"
                type="button"
                variant="outline"
                size="xs"
                class="shrink-0"
                @click="emit('open-shell-policy')"
              >
                <ShieldCheck class="size-3.5" />
                打开 Shell 安全策略
              </Button>
            </div>

            <div
              v-else-if="shellPolicy && shellPolicy.enabled"
              class="flex flex-wrap items-center justify-between gap-2 rounded-none border border-border-strong/80 bg-surface-subtle/70 px-3.5 py-2 text-xs text-muted-foreground"
            >
              <div class="flex flex-wrap items-center gap-1.5">
                <ShieldCheck class="size-3.5 shrink-0 text-success" />
                <span class="font-medium text-foreground">AST 策略已启用</span>
                <span class="text-border">·</span>
                <span>解释器：<code class="font-mono text-foreground">{{ shellPolicy.allowed_interpreters.join(', ') || '-' }}</code></span>
                <span class="text-border">·</span>
                <span class="tabular-nums">
                  {{
                    shellPolicy.allowed_commands.length > 0
                      ? `白名单 ${shellPolicy.allowed_commands.length} 项`
                      : '不限白名单'
                  }}
                  / 黑名单 {{ shellPolicy.blocked_commands.length }} 项
                </span>
                <template v-if="shellPolicy.block_command_subst">
                  <span class="text-border">·</span>
                  <span>禁止命令替换</span>
                </template>
              </div>
              <Button
                v-if="canViewShellPolicy"
                type="button"
                variant="ghost"
                size="xs"
                class="h-6 px-2 text-xs"
                @click="emit('open-shell-policy')"
              >
                {{ canManageShellPolicy ? '管理策略' : '查看策略' }}
              </Button>
            </div>

            <div class="grid gap-4 sm:grid-cols-[180px_1fr]">
              <div class="space-y-2">
                <Label>解释器</Label>
                <Select :model-value="form.interpreter" @update:model-value="setFormInterpreter">
                  <SelectTrigger class="w-full font-mono text-xs">
                    <SelectValue placeholder="选择解释器" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="bash">Bash</SelectItem>
                    <SelectItem value="sh">Sh</SelectItem>
                    <SelectItem value="python3">Python 3</SelectItem>
                  </SelectContent>
                </Select>
              </div>

              <div class="space-y-2">
                <Label for="job-working-dir">工作目录</Label>
                <Input
                  id="job-working-dir"
                  v-model="form.working_dir"
                  placeholder="留空默认使用服务当前目录，例如：/opt/scripts"
                  class="font-mono text-xs"
                />
              </div>
            </div>

            <div
              v-if="form.interpreter !== 'python3'"
              class="flex items-center justify-between gap-4 rounded-none border border-border-strong/80 bg-surface-subtle px-3.5 py-2.5"
            >
              <div class="space-y-0.5">
                <Label for="job-strict-mode" class="text-xs font-medium text-foreground">
                  遇错即停 (<code class="font-mono">set -euo pipefail</code>)
                </Label>
                <p class="text-xs text-muted-foreground">
                  命令返回非零状态码、引用未定义变量或管道出错时立即终止脚本
                </p>
              </div>
              <Switch id="job-strict-mode" v-model="form.strict_mode" />
            </div>

            <div class="space-y-2">
              <div class="flex items-center justify-between gap-2">
                <Label for="job-command">执行命令 <span class="text-destructive">*</span></Label>
                <Button
                  type="button"
                  variant="outline"
                  size="xs"
                  :disabled="validatingShell || !form.command.trim()"
                  @click="handleValidateShell"
                >
                  <Loader2 v-if="validatingShell" class="size-3 animate-spin" />
                  <ShieldCheck v-else class="size-3" />
                  校验脚本
                </Button>
              </div>
              <Textarea
                id="job-command"
                v-model="form.command"
                :placeholder="
                  form.interpreter === 'python3'
                    ? '请输入要执行的 Python 3 脚本内容'
                    : '请输入要执行的 Shell 命令或脚本'
                "
                :rows="5"
                class="font-mono text-xs leading-relaxed"
                :aria-invalid="!!errors.command"
                :class="errors.command ? 'border-destructive' : ''"
              />
              <p v-if="errors.command" class="text-xs text-destructive">{{ errors.command }}</p>
            </div>

            <!-- 服务端 AST 预检结果 -->
            <div
              v-if="shellCheckResult"
              class="space-y-2 rounded-none border px-3.5 py-2.5 text-xs"
              :class="
                shellCheckResult.allowed
                  ? 'border-success/35 bg-success/5'
                  : 'border-destructive/35 bg-destructive/5'
              "
            >
              <div class="flex flex-wrap items-center gap-2">
                <Badge :variant="shellCheckResult.allowed ? 'success' : 'danger'" class="gap-1">
                  <CheckCircle2 v-if="shellCheckResult.allowed" class="size-3" />
                  <XCircle v-else class="size-3" />
                  {{ shellCheckResult.allowed ? 'AST 校验通过' : 'AST 策略拦截' }}
                </Badge>
                <span
                  class="font-medium"
                  :class="shellCheckResult.allowed ? 'text-foreground' : 'text-destructive'"
                >
                  {{
                    shellCheckResult.reason ||
                      (shellCheckResult.allowed ? '脚本符合当前 Shell 安全策略' : '未通过安全校验')
                  }}
                </span>
              </div>

              <div
                v-if="shellCheckResult.extracted_commands?.length"
                class="flex flex-wrap items-center gap-1.5"
              >
                <span class="text-[11px] text-muted-foreground">提取命令：</span>
                <Badge
                  v-for="cmd in shellCheckResult.extracted_commands"
                  :key="cmd"
                  variant="outline"
                  class="font-mono text-[11px]"
                >
                  {{ cmd }}
                </Badge>
              </div>

              <div v-if="shellCheckResult.warnings?.length" class="space-y-1">
                <div
                  v-for="(warn, idx) in shellCheckResult.warnings"
                  :key="idx"
                  class="flex items-start gap-1.5 text-warning"
                >
                  <TriangleAlert class="mt-0.5 size-3.5 shrink-0" />
                  <span>{{ warn }}</span>
                </div>
              </div>
            </div>

            <div
              v-if="shellRiskWarnings.length > 0"
              role="alert"
              class="flex items-start gap-2.5 rounded-none border border-destructive/45 bg-destructive/5 px-3.5 py-2.5 text-xs"
            >
              <ShieldAlert class="mt-0.5 size-4 shrink-0 text-destructive" />
              <div class="min-w-0 space-y-1">
                <p class="font-medium text-destructive">
                  检测到高危命令风险，服务端安全策略将拦截保存与执行
                </p>
                <p class="text-muted-foreground">
                  命中规则：{{ shellRiskWarnings.join('、') }}
                </p>
              </div>
            </div>

            <div
              v-if="submitError"
              role="alert"
              class="flex items-start gap-2 rounded-none border border-destructive/45 bg-destructive/5 px-3.5 py-2.5 text-xs text-destructive"
            >
              <ShieldAlert class="mt-0.5 size-4 shrink-0" />
              <span>{{ submitError }}</span>
            </div>
          </template>

          <template v-if="form.type === 'datax'">
            <div class="space-y-2">
              <div class="flex items-center justify-between">
                <Label>任务参数</Label>
                <span class="text-xs text-muted-foreground">
                  通过 <code class="code-inline">-Dkey=value</code> 传递变量
                </span>
              </div>
              <div class="space-y-2">
                <div
                  v-for="(param, index) in form.datax_params.parameters"
                  :key="index"
                  class="flex items-center gap-2"
                >
                  <Input
                    v-model="param.key"
                    placeholder="参数名"
                    class="flex-1 font-mono text-xs"
                  />
                  <Input
                    v-model="param.value"
                    placeholder="参数值"
                    class="flex-1 font-mono text-xs"
                  />
                  <Button
                    type="button"
                    variant="ghost"
                    size="icon-sm"
                    class="shrink-0 text-destructive hover:bg-destructive/10 hover:text-destructive"
                    @click="removeParameter(index)"
                  >
                    <Trash2 class="size-3.5" />
                  </Button>
                </div>
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  class="w-full border-dashed"
                  @click="addParameter"
                >
                  <Plus class="size-3.5" />
                  添加参数
                </Button>
              </div>
            </div>

            <div class="space-y-2">
              <Label>任务内容 <span class="text-destructive">*</span></Label>
              <div
                class="space-y-3 rounded-none border bg-surface-subtle p-4"
                :class="errors.job_content ? 'border-destructive' : 'border-border-strong/80'"
              >
                <!-- 数据流向预览 -->
                <div class="flex flex-wrap items-center justify-between gap-2 text-xs">
                  <div class="flex flex-wrap items-center gap-2">
                    <Badge
                      :variant="dataxSummary.readerName ? 'info' : 'neutral'"
                      class="font-mono"
                    >
                      Reader: {{ dataxSummary.readerName || '未配置' }}
                    </Badge>
                    <ArrowRight class="size-3.5 text-muted-foreground" />
                    <Badge
                      :variant="dataxSummary.writerName ? 'success' : 'neutral'"
                      class="font-mono"
                    >
                      Writer: {{ dataxSummary.writerName || '未配置' }}
                    </Badge>
                  </div>
                  <span
                    v-if="dataxSummary.readerTable || dataxSummary.writerTable"
                    class="font-mono text-[11px] text-muted-foreground"
                  >
                    {{ dataxSummary.readerTable || '?' }} → {{ dataxSummary.writerTable || '?' }}
                  </span>
                </div>

                <div class="grid gap-2 sm:grid-cols-3">
                  <Button type="button" variant="outline" @click="handleConfigReader">
                    <Pencil class="size-3.5" />
                    Reader 配置
                  </Button>
                  <Button type="button" variant="outline" @click="handleConfigWriter">
                    <Pencil class="size-3.5" />
                    Writer 配置
                  </Button>
                  <Button type="button" variant="outline" @click="handleJsonUpload">
                    <FileJson class="size-3.5" />
                    JSON 解析
                  </Button>
                </div>
              </div>
              <p v-if="errors.job_content" class="text-xs text-destructive">
                {{ errors.job_content }}
              </p>
            </div>
          </template>
        </section>

        <!-- 调度与容错 -->
        <section class="space-y-4 border-t border-border-strong/60 pt-5">
          <h3 class="brutalist-kicker">
            调度与容错
          </h3>

          <div class="space-y-2">
            <Label for="job-cron">Cron 表达式 <span class="text-destructive">*</span></Label>
            <div class="flex gap-2">
              <Input
                id="job-cron"
                v-model="form.cron_expr"
                placeholder="例如：0 0 2 * * ?（秒 分 时 日 月 周）"
                class="font-mono text-xs tabular-nums"
                :aria-invalid="!!errors.cron_expr"
                :class="errors.cron_expr ? 'border-destructive' : ''"
              />
              <Button
                type="button"
                variant="outline"
                class="shrink-0"
                @click="showCronGenerator"
              >
                <Clock class="size-4" />
                生成表达式
              </Button>
            </div>
            <p v-if="errors.cron_expr" class="text-xs text-destructive">{{ errors.cron_expr }}</p>
          </div>

          <div class="grid gap-4 sm:grid-cols-3">
            <div class="space-y-2">
              <Label for="job-timeout">超时时间 (秒)</Label>
              <Input
                id="job-timeout"
                type="number"
                class="font-mono tabular-nums"
                :model-value="form.timeout"
                min="0"
                max="86400"
                step="1"
                placeholder="0 表示不限制"
                @update:model-value="(value) => (form.timeout = toNumber(value))"
              />
            </div>
            <div class="space-y-2">
              <Label for="job-retry-count">重试次数</Label>
              <Input
                id="job-retry-count"
                type="number"
                class="font-mono tabular-nums"
                :model-value="form.retry_count"
                min="0"
                max="10"
                step="1"
                placeholder="0"
                @update:model-value="(value) => (form.retry_count = toNumber(value))"
              />
            </div>
            <div class="space-y-2">
              <Label for="job-retry-delay">重试间隔 (秒)</Label>
              <Input
                id="job-retry-delay"
                type="number"
                class="font-mono tabular-nums"
                :model-value="form.retry_delay"
                min="1"
                max="3600"
                step="1"
                placeholder="0"
                @update:model-value="(value) => (form.retry_delay = toNumber(value))"
              />
            </div>
          </div>
        </section>
      </div>

      <DialogFooter class="m-0 shrink-0 px-6 py-3.5">
        <Button variant="outline" @click="handleCancel">取消</Button>
        <Button :disabled="submitting" @click="handleSubmit">
          <Loader2 v-if="submitting" class="size-4 animate-spin" />
          保存任务
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>

  <!-- JSON输入模态框 -->
  <Dialog v-model:open="showJsonModal">
    <DialogContent class="flex max-h-[85dvh] flex-col gap-0 overflow-hidden p-0 sm:max-w-2xl">
      <DialogHeader class="shrink-0 border-b border-border-strong/75 bg-table-header px-6 py-4 pr-12">
        <DialogTitle>JSON 解析</DialogTitle>
        <DialogDescription>
          粘贴标准 DataX 任务配置 JSON，系统将自动提取 Reader 与 Writer 参数
        </DialogDescription>
      </DialogHeader>
      <div class="min-h-0 flex-1 overflow-y-auto px-6 py-5">
        <Textarea
          v-model="jsonInputText"
          placeholder='{"job": {"content": [{"reader": {...}, "writer": {...}}]}}'
          :rows="14"
          class="font-mono text-xs leading-relaxed"
        />
      </div>
      <DialogFooter class="m-0 shrink-0 px-6 py-3.5">
        <Button variant="outline" @click="handleJsonModalCancel">取消</Button>
        <Button :disabled="!jsonInputText.trim()" @click="handleParseJson">解析并填充</Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>

  <!-- Reader配置弹窗 -->
  <Dialog v-model:open="showReaderModal">
    <DialogContent class="flex max-h-[86dvh] flex-col gap-0 overflow-hidden p-0 sm:max-w-2xl">
      <DialogHeader class="shrink-0 border-b border-border-strong/75 bg-table-header px-6 py-4 pr-12">
        <DialogTitle>Reader 配置</DialogTitle>
        <DialogDescription>配置 DataX 源数据库连接与数据抽取参数</DialogDescription>
      </DialogHeader>
      <div class="min-h-0 flex-1 overflow-y-auto px-6 py-5">
        <ReaderForm
          v-if="currentReader"
          v-model="currentReader"
          @update:model-value="handleReaderUpdate"
        />
      </div>
      <DialogFooter class="m-0 shrink-0 px-6 py-3.5">
        <Button variant="outline" @click="handleReaderModalCancel">取消</Button>
        <Button @click="handleReaderModalOk">确定</Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>

  <!-- Writer配置弹窗 -->
  <Dialog v-model:open="showWriterModal">
    <DialogContent class="flex max-h-[86dvh] flex-col gap-0 overflow-hidden p-0 sm:max-w-2xl">
      <DialogHeader class="shrink-0 border-b border-border-strong/75 bg-table-header px-6 py-4 pr-12">
        <DialogTitle>Writer 配置</DialogTitle>
        <DialogDescription>配置 DataX 目标数据库连接与写入策略</DialogDescription>
      </DialogHeader>
      <div class="min-h-0 flex-1 overflow-y-auto px-6 py-5">
        <WriterForm
          v-if="currentWriter"
          v-model="currentWriter"
          @update:model-value="handleWriterUpdate"
        />
      </div>
      <DialogFooter class="m-0 shrink-0 px-6 py-3.5">
        <Button variant="outline" @click="handleWriterModalCancel">取消</Button>
        <Button @click="handleWriterModalOk">确定</Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>

  <!-- Cron表达式生成器组件 -->
  <cron-generator
    v-model:visible="showCronModal"
    v-model:expression="form.cron_expr"
  />
</template>

<script lang="ts" setup>
import { ref, reactive, computed, watch } from 'vue';
import { toast } from 'vue-sonner';
import {
  ArrowRight,
  CheckCircle2,
  Clock,
  Database,
  FileJson,
  Globe,
  Loader2,
  Pencil,
  Plus,
  ShieldAlert,
  ShieldCheck,
  Terminal,
  Trash2,
  TriangleAlert,
  XCircle,
} from '@lucide/vue';
import type {
  Job,
  JobShellParams,
  JobHTTPParams,
  JobDataXParams,
  ShellInterpreter,
} from '@/api/types';
import {
  createJob,
  getShellPolicy,
  updateJob,
  validateShellScript,
  type ShellPolicyValidateResult,
  type ShellSecurityPolicy,
} from '@/api/job';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Switch } from '@/components/ui/switch';
import { Textarea } from '@/components/ui/textarea';
import { Label } from '@/components/ui/label';
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import CronGenerator from './CronGenerator.vue';
import ReaderForm from './ReaderForm.vue';
import WriterForm from './WriterForm.vue';

const props = defineProps<{
  visible: boolean;
  isEdit: boolean;
  jobData?: Job;
  canViewShellPolicy?: boolean;
  canManageShellPolicy?: boolean;
  shellPolicyVersion?: number;
}>();

const emit = defineEmits<{
  (e: 'update:visible', visible: boolean): void;
  (e: 'success'): void;
  (e: 'open-shell-policy'): void;
}>();

const showCronModal = ref(false);
const submitting = ref(false);
const submitError = ref('');
const shellPolicy = ref<ShellSecurityPolicy | null>(null);
const validatingShell = ref(false);
const shellCheckResult = ref<ShellPolicyValidateResult | null>(null);

// 状态变量
const showReaderModal = ref(false);
const showWriterModal = ref(false);
const showJsonModal = ref(false);
const jsonInputText = ref('');
const currentReader = ref<any>(null);
const currentWriter = ref<any>(null);

interface FormState {
  id: number;
  name: string;
  description: string;
  type: 'shell' | 'http' | 'datax';
  command: string;
  working_dir: string;
  interpreter: ShellInterpreter;
  strict_mode: boolean;
  shell_environment: Record<string, string>;
  url: string;
  method: string;
  headers: string;
  body: string;
  success_codes: string;
  cron_expr: string;
  timeout: number;
  retry_count: number;
  retry_delay: number;
  params: Record<string, any>;
  datax_params: {
    parameters: Array<{ key: string; value: string }>;
    job_content: string;
  };
}

// 初始化表单数据
const initFormState = (): FormState => ({
  id: 0,
  name: '',
  description: '',
  type: 'shell',
  command: '',
  working_dir: '',
  interpreter: 'bash',
  strict_mode: false,
  shell_environment: {},
  url: '',
  method: 'GET',
  headers: '{}',
  body: '',
  success_codes: '200',
  cron_expr: '',
  timeout: 0,
  retry_count: 0,
  retry_delay: 0,
  params: {},
  datax_params: {
    parameters: [],
    job_content: '',
  },
});

const form = reactive<FormState>(initFormState());

const dataxSummary = computed(() => {
  try {
    const content = JSON.parse(form.datax_params.job_content || '{}');
    const reader = content.job?.content?.[0]?.reader;
    const writer = content.job?.content?.[0]?.writer;
    return {
      readerName: reader?.name || '',
      writerName: writer?.name || '',
      readerTable: reader?.parameter?.table || '',
      writerTable: writer?.parameter?.table || '',
    };
  } catch {
    return {
      readerName: '',
      writerName: '',
      readerTable: '',
      writerTable: '',
    };
  }
});

// 表单错误信息
const errors = reactive<Record<string, string>>({});

const clearErrors = () => {
  submitError.value = '';
  Object.keys(errors).forEach((key) => {
    delete errors[key];
  });
};

const SHELL_RISK_RULES: Array<{ label: string; pattern: RegExp }> = [
  {
    label: '危险删除操作 (rm -rf 系统/根目录)',
    pattern:
      /\brm\s+(?:-[a-zA-Z]*[rR][a-zA-Z]*f|-[a-zA-Z]*f[a-zA-Z]*[rR]|--recursive|--force|-[rRf]\s+-[rRf])\b[^;\n|&]*(?:\s(?:\/+\*?|\.\.|~|\$HOME|\/(?:etc|usr|var|boot|sys|proc|dev)(?:\/|\b))|--no-preserve-root)/i,
  },
  {
    label: '全盘查找删除 (find / -delete)',
    pattern: /\bfind\s+\/(?:\s|$)[^;\n|&]*-delete\b/i,
  },
  {
    label: '磁盘/块设备破坏命令',
    pattern:
      /\b(?:mkfs(?:\.[a-z0-9]+)?|fdisk|parted|wipefs)\b|\bdd\b[^;\n|&]*\bof=\/dev\/|\bshred\b[^;\n|&]*\/dev\/|>\s*\/dev\/(?:sd|nvme|hd|vd)/i,
  },
  {
    label: '系统关机/重启命令',
    pattern: /\b(?:shutdown|reboot|poweroff|halt|telinit)\b|\binit\s+[06]\b/i,
  },
  {
    label: 'Fork 炸弹',
    pattern: /:\s*\(\s*\)\s*\{[^}]*:\s*\|\s*:[^}]*\}/,
  },
  {
    label: '提权或系统账户修改',
    pattern:
      /\b(?:sudo|passwd|chpasswd|visudo|usermod|useradd|userdel)\b|(?:^|[;&|\s])su(?:\s+-|\s+[a-zA-Z0-9_.-]+)|\bchmod\s+(?:-R\s+)?777\s+\/(?:\s|$)|\bchown\b[^;\n|&]*\/etc\b/i,
  },
  {
    label: '远程脚本直接管道执行',
    pattern: /\b(?:curl|wget)\b[^;\n]*\|\s*(?:ba)?sh\b|\b(?:ba)?sh\s+<\(\s*(?:curl|wget)\b/i,
  },
  {
    label: '反弹 Shell 特征',
    pattern: /\/dev\/(?:tcp|udp)\/|\bnc(?:at)?\b[^;\n|&]*\s-e\b|\bmkfifo\b[^;\n]*\bnc\b/i,
  },
  {
    label: '敏感凭据/配置文件访问',
    pattern: /config\.yaml|data\/encryption\.key|\/etc\/shadow/i,
  },
];

const shellRiskWarnings = computed(() => {
  if (form.type !== 'shell' || !form.command.trim()) return [];
  const cmd = form.command;
  return SHELL_RISK_RULES.filter((rule) => rule.pattern.test(cmd)).map((rule) => rule.label);
});

const setFormInterpreter = (value: unknown) => {
  const next = String(value);
  if (next === 'bash' || next === 'sh' || next === 'python3') {
    form.interpreter = next;
    if (next === 'python3') {
      form.strict_mode = false;
    }
  }
};

watch(
  () => [form.command, form.interpreter, form.working_dir],
  () => {
    if (submitError.value) {
      submitError.value = '';
    }
    if (shellCheckResult.value) {
      shellCheckResult.value = null;
    }
  },
);

const fetchActiveShellPolicy = async () => {
  try {
    const res = await getShellPolicy();
    shellPolicy.value = res.data?.data ?? null;
  } catch {
    // 无权限查看或接口暂不可用时静默降级
    shellPolicy.value = null;
  }
};

const handleValidateShell = async () => {
  if (!form.command.trim()) {
    toast.warning('请先输入执行命令');
    return;
  }
  validatingShell.value = true;
  try {
    const res = await validateShellScript({
      interpreter: form.interpreter,
      command: form.command,
      work_dir: form.working_dir.trim() || undefined,
    });
    shellCheckResult.value = res.data?.data ?? null;
  } catch (err: any) {
    const msg = err?.response?.data?.error || err?.response?.data?.message || '脚本校验失败';
    toast.error(msg);
  } finally {
    validatingShell.value = false;
  }
};

// 表单验证
const validateForm = () => {
  clearErrors();

  if (!form.name.trim()) {
    errors.name = '请输入任务名称';
  }
  if (!form.type) {
    errors.type = '请选择任务类型';
  }
  if (!form.cron_expr.trim()) {
    errors.cron_expr = '请输入 Cron 表达式';
  }

  if (form.type === 'http') {
    if (!form.url.trim()) {
      errors.url = '请输入请求URL';
    } else {
      try {
        new URL(form.url.trim());
      } catch {
        errors.url = '请输入有效的URL';
      }
    }
    if (!form.method) {
      errors.method = '请选择请求方法';
    }
  }

  if (form.type === 'shell' && !form.command.trim()) {
    errors.command = '请输入执行命令';
  }

  if (form.type === 'datax') {
    try {
      const content = JSON.parse(form.datax_params.job_content || '{}');
      const reader = content.job?.content?.[0]?.reader;
      const writer = content.job?.content?.[0]?.writer;
      if (!reader || !writer) {
        errors.job_content = '请配置DataX任务的Reader和Writer';
      }
    } catch {
      errors.job_content = '请配置DataX任务的Reader和Writer';
    }
  }

  return Object.keys(errors).length === 0;
};

// 数字输入转换
const toNumber = (value: string | number): number => {
  const num = typeof value === 'number' ? value : Number(value);
  return Number.isFinite(num) ? num : 0;
};

// 任务类型更新
const setFormType = (value: unknown) => {
  form.type = value as FormState['type'];
};

// 请求方法更新
const setFormMethod = (value: unknown) => {
  form.method = String(value);
};

// 重置表单
const resetForm = () => {
  // 只在新建时重置表单
  if (!props.isEdit) {
    Object.assign(form, initFormState());
    clearErrors();
  }
};

// 格式化 JSON
const handleFormatJson = () => {
  try {
    const content = JSON.parse(form.datax_params.job_content);
    form.datax_params.job_content = JSON.stringify(content, null, 2);
  } catch (err) {
    toast.error('JSON 格式错误，无法格式化');
  }
};

// 加载模板
const handleLoadTemplate = () => {
  const template = {
    job: {
      content: [{
        reader: {
          name: 'mysqlreader',
          parameter: {
            username: 'root',
            password: 'password',
            column: ['*'],
            connection: [
              {
                table: ['table'],
                jdbcUrl: ['jdbc:mysql://localhost:3306/database']
              }
            ]
          }
        },
        writer: {
          name: 'mysqlwriter',
          parameter: {
            username: 'root',
            password: 'password',
            column: ['*'],
            connection: [
              {
                table: ['table'],
                jdbcUrl: 'jdbc:mysql://localhost:3306/database'
              }
            ]
          }
        }
      }],
      setting: {
        speed: {
          channel: 24,
          bytes: 52428800
        },
        errorLimit: {
          record: 0,
          percentage: 0.02
        }
      }
    }
  };
  form.datax_params.job_content = JSON.stringify(template, null, 2);
};

// 显示Cron表达式生成器
const showCronGenerator = () => {
  showCronModal.value = true;
};

// 添加参数
const addParameter = () => {
  form.datax_params.parameters.push({ key: '', value: '' });
};

// 删除参数
const removeParameter = (index: number) => {
  form.datax_params.parameters.splice(index, 1);
};

// 处理JSON更新
const handleJsonUpdate = ({ value }: { path: string[], value: any }) => {
  try {
    form.datax_params.job_content = JSON.stringify(value, null, 2);
  } catch (err) {
    toast.error('JSON格式错误');
  }
};

// 提交表单
const handleSubmit = async () => {
  if (!validateForm()) {
    toast.error('表单验证失败，请检查输入');
    return;
  }

  submitting.value = true;

  try {
    let params: JobShellParams | JobHTTPParams | JobDataXParams;
    if (form.type === 'shell') {
      params = {
        command: form.command.trim(),
        work_dir: form.working_dir.trim(),
        environment: form.shell_environment || {},
        interpreter: form.interpreter,
        strict_mode: form.interpreter === 'python3' ? false : form.strict_mode,
      } as JobShellParams;
    } else if (form.type === 'http') {
      params = {
        url: form.url.trim(),
        method: form.method,
        headers: JSON.parse(form.headers),
        body: form.body,
        success_code: form.success_codes.split(',').map(code => parseInt(code.trim())).filter(code => !isNaN(code))
      } as JobHTTPParams;
    } else {
      // 处理DataX参数
      const parameters: Record<string, string> = {};
      form.datax_params.parameters.forEach(({ key, value }) => {
        if (key && value) {
          parameters[key] = value;
        }
      });

      try {
        // 解析当前的 job_content
        const currentContent = JSON.parse(form.datax_params.job_content || '{}');

        // 构造完整的 DataX 参数
        const jobConfig = {
          job: {
            content: [{
              reader: currentContent.job?.content?.[0]?.reader || {},
              writer: currentContent.job?.content?.[0]?.writer || {}
            }],
            setting: {
              speed: {
                channel: 24,
                bytes: 52428800
              },
              errorLimit: {
                record: 0,
                percentage: 0.02
              }
            }
          }
        };

        params = {
          job_config: JSON.stringify(jobConfig),
          parameters
        } as unknown as JobDataXParams;
      } catch (err) {
        console.error('构造DataX参数失败:', err);
        toast.error('构造DataX参数失败');
        return;
      }
    }

    const data = {
      name: form.name.trim(),
      description: form.description.trim(),
      type: form.type,
      cron_expr: form.cron_expr.trim(),
      timeout: form.timeout,
      retry_count: form.retry_count,
      retry_delay: form.retry_delay,
      params
    };

    console.log('提交的数据:', {
      id: props.jobData?.id,
      data
    });

    if (props.isEdit) {
      if (!props.jobData?.id) {
        toast.error('任务ID无效');
        return;
      }
      console.log('正在更新任务，ID:', props.jobData.id);
      await updateJob(props.jobData.id, data);
      toast.success('编辑任务成功');
    } else {
      console.log('正在创建新任务');
      await createJob(data);
      toast.success('创建任务成功');
    }

    emit('update:visible', false);
    emit('success');
  } catch (err: any) {
    console.error('表单提交失败:', err);
    const serverMsg = err.response?.data?.error || err.response?.data?.message;
    if (serverMsg) {
      submitError.value = serverMsg;
      toast.error(serverMsg);
    } else if (err.errors) {
      toast.error('表单验证失败，请检查输入');
    } else {
      toast.error(props.isEdit ? '编辑任务失败' : '创建任务失败');
    }
  } finally {
    submitting.value = false;
  }
};

// 取消表单
const handleCancel = () => {
  emit('update:visible', false);
};

// 监听visible变化，当弹窗关闭时重置表单
watch(() => props.visible, (newVal) => {
  if (newVal) {
    shellCheckResult.value = null;
    // 打开弹窗时，如果是新建模式，则初始化表单
    if (!props.isEdit) {
      Object.assign(form, initFormState());
      clearErrors();
    }
    if (form.type === 'shell') {
      fetchActiveShellPolicy();
    }
  }
});

watch(
  () => [form.type, props.shellPolicyVersion],
  () => {
    if (props.visible && form.type === 'shell') {
      fetchActiveShellPolicy();
    }
  },
);

// 监听jobData变化，更新表单数据
watch(() => props.jobData, (newVal: Job | undefined) => {
  if (newVal && props.visible) {
    console.log('编辑任务数据:', newVal);

    if (!newVal.id) {
      console.error('任务数据中缺少ID');
      toast.error('任务数据无效');
      return;
    }

    try {
      // 先解析参数
      let params: any;
      if (typeof newVal.params === 'string') {
        params = JSON.parse(newVal.params);
        console.log('解析后的参数:', params);
      } else {
        params = newVal.params;
      }

      // 根据任务类型设置表单数据
      if (newVal.type === 'shell') {
        const interp = params.interpreter;
        Object.assign(form, {
          id: newVal.id,
          name: newVal.name || '',
          description: newVal.description || '',
          type: newVal.type,
          cron_expr: newVal.cron_expr || '',
          timeout: newVal.timeout || 0,
          retry_count: newVal.retry_count || 0,
          retry_delay: newVal.retry_delay || 0,
          command: params.command || '',
          working_dir: params.work_dir || '',
          interpreter: interp === 'sh' || interp === 'python3' ? interp : 'bash',
          strict_mode: Boolean(params.strict_mode),
          shell_environment:
            params.environment && typeof params.environment === 'object' ? params.environment : {},
        });
        clearErrors();
      } else if (newVal.type === 'http') {
        Object.assign(form, {
          id: newVal.id,
          name: newVal.name || '',
          description: newVal.description || '',
          type: newVal.type,
          cron_expr: newVal.cron_expr || '',
          timeout: newVal.timeout || 0,
          retry_count: newVal.retry_count || 0,
          retry_delay: newVal.retry_delay || 0,
          url: params.url || '',
          method: params.method || 'GET',
          headers: typeof params.headers === 'string' ? params.headers : JSON.stringify(params.headers || {}, null, 2),
          body: params.body || '',
          success_codes: Array.isArray(params.success_code) ? params.success_code.join(',') : '200'
        });
      } else if (newVal.type === 'datax') {
        try {
          // 解析DataX参数
          const dataxParams = typeof params === 'string' ? JSON.parse(params) : params;
          console.log('DataX原始参数:', dataxParams);

          // 处理job_config
          let jobConfig = dataxParams.job_config;
          if (typeof jobConfig === 'string') {
            jobConfig = JSON.parse(jobConfig);
          }
          console.log('解析后的job_config:', jobConfig);

          Object.assign(form, {
            id: newVal.id,
            name: newVal.name || '',
            description: newVal.description || '',
            type: newVal.type,
            cron_expr: newVal.cron_expr || '',
            timeout: newVal.timeout || 0,
            retry_count: newVal.retry_count || 0,
            retry_delay: newVal.retry_delay || 0,
            datax_params: {
              parameters: Object.entries(dataxParams.parameters || {}).map(([key, value]) => ({
                key,
                value: String(value)
              })),
              job_content: JSON.stringify(jobConfig, null, 2)
            }
          });
        } catch (e) {
          console.error('解析DataX参数失败:', e);
          toast.error(`解析DataX参数失败: ${(e as Error).message}`);
        }
      }

      console.log('更新后的表单数据:', form);
    } catch (e) {
      console.error('解析任务参数失败:', e);
      toast.error(`解析任务参数失败: ${(e as Error).message}`);
    }
  }
}, { immediate: true });

// 处理visible的双向绑定
const modelVisible = computed({
  get: () => props.visible,
  set: (value) => emit('update:visible', value)
});

// 配置Reader
const handleConfigReader = () => {
  try {
    const content = JSON.parse(form.datax_params.job_content || '{}');
    console.log('Reader配置 - 当前内容:', content);

    // 从 job.content[0] 中获取 reader 配置
    const reader = content.job?.content?.[0]?.reader || {
      name: 'mysqlreader',
      parameter: {
        username: '',
        password: '',
        host: 'localhost',
        port: 3306,
        database: '',
        schema: 'public',
        table: '',
        columns: [],
        where: '1=1',
        batchSize: 20000
      }
    };

    currentReader.value = reader;
    console.log('Reader配置 - 解析结果:', currentReader.value);
    showReaderModal.value = true;
  } catch (err) {
    console.error('Reader配置解析失败:', err);
    toast.error('JSON格式错误，请先输入正确的JSON');
  }
};

// 配置Writer
const handleConfigWriter = () => {
  try {
    const content = JSON.parse(form.datax_params.job_content || '{}');
    console.log('Writer配置 - 当前内容:', content);

    // 从 job.content[0] 中获取 writer 配置
    const writer = content.job?.content?.[0]?.writer || {
      name: 'mysqlwriter',
      parameter: {
        username: '',
        password: '',
        host: 'localhost',
        port: 3306,
        database: '',
        schema: 'public',
        table: '',
        columns: [],
        writeMode: 'insert',
        batchSize: 10000,
        preSql: [],
        postSql: []
      }
    };

    currentWriter.value = writer;
    console.log('Writer配置 - 解析结果:', currentWriter.value);
    showWriterModal.value = true;
  } catch (err) {
    console.error('Writer配置解析失败:', err);
    toast.error('JSON格式错误，请先输入正确的JSON');
  }
};

// 处理Reader配置更新
const handleReaderUpdate = (val: any) => {
  currentReader.value = val;
};

// 处理Writer配置更新
const handleWriterUpdate = (val: any) => {
  currentWriter.value = val;
};

// 处理Reader配置对话框确认
const handleReaderModalOk = () => {
  try {
    const content = JSON.parse(form.datax_params.job_content || '{}');
    if (!content.job) {
      content.job = {
        content: [{}],
        setting: {
          speed: {
            channel: 24,
            bytes: 52428800
          },
          errorLimit: {
            record: 0,
            percentage: 0.02
          }
        }
      };
    }
    if (!content.job.content) {
      content.job.content = [{}];
    }
    if (!content.job.content[0]) {
      content.job.content[0] = {};
    }
    content.job.content[0].reader = currentReader.value;
    form.datax_params.job_content = JSON.stringify(content, null, 2);
    console.log('Reader配置保存后:', content);
    showReaderModal.value = false;
  } catch (err) {
    console.error('Reader配置保存失败:', err);
    toast.error('保存Reader配置失败');
  }
};

// 处理Writer配置对话框确认
const handleWriterModalOk = () => {
  try {
    const content = JSON.parse(form.datax_params.job_content || '{}');
    if (!content.job) {
      content.job = {
        content: [{}],
        setting: {
          speed: {
            channel: 24,
            bytes: 52428800
          },
          errorLimit: {
            record: 0,
            percentage: 0.02
          }
        }
      };
    }
    if (!content.job.content) {
      content.job.content = [{}];
    }
    if (!content.job.content[0]) {
      content.job.content[0] = {};
    }
    content.job.content[0].writer = currentWriter.value;
    form.datax_params.job_content = JSON.stringify(content, null, 2);
    console.log('Writer配置保存后:', content);
    showWriterModal.value = false;
  } catch (err) {
    console.error('Writer配置保存失败:', err);
    toast.error('保存Writer配置失败');
  }
};

// 处理Reader配置对话框取消
const handleReaderModalCancel = () => {
  showReaderModal.value = false;
};

// 处理Writer配置对话框取消
const handleWriterModalCancel = () => {
  showWriterModal.value = false;
};

// 处理JSON上传按钮点击
const handleJsonUpload = () => {
  jsonInputText.value = ''; // 清空之前的输入
  showJsonModal.value = true;
};

// 处理JSON模态框取消
const handleJsonModalCancel = () => {
  showJsonModal.value = false;
  jsonInputText.value = '';
};

// 解析SQL语句提取字段
const extractColumnsFromSql = (sql: string): string[] => {
  try {
    // 将SQL转换为小写以便处理
    const lowerSql = sql.toLowerCase();
    // 提取 SELECT 和 FROM 之间的内容
    const selectMatch = lowerSql.match(/select\s+(.*?)\s+from/i);
    if (!selectMatch) return [];

    const columnsStr = selectMatch[1];
    // 处理 SELECT * 的情况
    if (columnsStr.trim() === '*') return [];

    // 智能分割字段，处理括号内的逗号
    const columns: string[] = [];
    let parenthesisLevel = 0;
    let currentColumn = '';

    for (let i = 0; i < columnsStr.length; i++) {
      const char = columnsStr[i];
      if (char === '(') parenthesisLevel++;
      if (char === ')') parenthesisLevel--;

      if (char === ',' && parenthesisLevel === 0) {
        columns.push(currentColumn.trim());
        currentColumn = '';
      } else {
        currentColumn += char;
      }
    }
    if (currentColumn.trim()) {
      columns.push(currentColumn.trim());
    }

    // 分割字段并处理每个字段
    return columns
      .map(col => {
        // 处理字段别名
        const parts = col.trim().split(/\s+as\s+|\s+/);
        // 获取最后一个部分作为字段名
        const fieldName = parts[parts.length - 1].trim();
        // 移除可能存在的表名前缀
        return fieldName.includes('.') ? fieldName.split('.')[1] : fieldName;
      })
      .filter(Boolean); // 过滤空值
  } catch (error) {
    console.error('解析SQL出错:', error);
    return [];
  }
};

// 解析SQL语句提取表名和Schema
const extractTableFromSql = (sql: string): { schema: string, table: string } => {
  try {
    const lowerSql = sql.toLowerCase();
    const fromMatch = lowerSql.match(/from\s+([^\s]+)/i);
    if (!fromMatch) return { schema: '', table: '' };

    const fullTable = fromMatch[1];
    if (fullTable.includes('.')) {
      const parts = fullTable.split('.');
      return { schema: parts[0], table: parts[1] };
    }
    return { schema: '', table: fullTable };
  } catch (error) {
    console.error('解析SQL表名出错:', error);
    return { schema: '', table: '' };
  }
};

// 处理JSON解析
const handleParseJson = () => {
  if (!jsonInputText.value.trim()) {
    toast.warning('请先输入JSON内容');
    return;
  }

  try {
    const jsonData = JSON.parse(jsonInputText.value.trim());

    // 验证是否为有效的DataX配置
    if (!jsonData.job || !jsonData.job.content || !Array.isArray(jsonData.job.content)) {
      toast.error('无效的DataX配置格式');
      return;
    }

    // 创建一个完整的DataX配置对象
    const dataxConfig: any = {
      job: {
        content: [{}],
        setting: {
          speed: {
            channel: 24,
            bytes: 52428800
          },
          errorLimit: {
            record: 0,
            percentage: 0.02
          }
        }
      }
    };

    // 提取reader配置（如果有）并转换为表单期望的结构
    if (jsonData.job.content[0].reader) {
      const reader = jsonData.job.content[0].reader;

      reader.parameter.connection = reader.parameter.connection || [];
      if (Array.isArray(reader.parameter.connection) && reader.parameter.connection.length > 0) {
        const conn = reader.parameter.connection[0];
        if (Array.isArray(conn.jdbcUrl) && conn.jdbcUrl.length > 0) {
          const jdbcUrl = conn.jdbcUrl[0];
          const match = jdbcUrl.match(/:\/\/([^:/]+)(?::(\d+))?\/([^?]+)/);
          console.log('解析JDBC URL:', jdbcUrl, match);
          if (match) {
            reader.parameter.host = match[1];
            reader.parameter.port = match[2] ? parseInt(match[2], 10) : 3306;
            reader.parameter.database = match[3];
          }
        }
        if (Array.isArray(conn.table) && conn.table.length > 0) {
          reader.parameter.table = conn.table[0];
        }
        if (Array.isArray(conn.querySql) && conn.querySql.length > 0) {
          reader.parameter.selectSql = conn.querySql[0];

          // 如果没有显式配置column，尝试从SQL中解析
          if (!reader.parameter.column && !reader.parameter.columns) {
             const columns = extractColumnsFromSql(reader.parameter.selectSql);
             if (columns.length > 0) {
               reader.parameter.columns = columns;
             }
          }

          // 如果没有显式配置table，尝试从SQL中解析
          if (!reader.parameter.table) {
             const { schema, table } = extractTableFromSql(reader.parameter.selectSql);
             if (table) {
               reader.parameter.table = table;
             }
             if (schema) {
               reader.parameter.schema = schema;
             }
          }
        }
      }

      console.log('解析后的Reader参数:', reader);

      // 创建与表单一致的reader结构
      const readerConfig = {
        name: reader.name || 'mysqlreader',
        parameter: {
          username: reader.parameter?.username || '',
          password: reader.parameter?.password || '',
          host: reader.parameter?.host || 'localhost',
          port: reader.parameter?.port || 3306,
          database: reader.parameter?.database || '',
          schema: reader.parameter?.schema || 'public',
          table: reader.parameter?.table || '',
          columns: reader.parameter?.column || reader.parameter?.columns || [],
          where: reader.parameter?.where || '1=1',
          batchSize: reader.parameter?.batchSize || 20000,
          selectSql: reader.parameter?.selectSql || '',
          // 保留原始参数中的其他字段
          // ...reader.parameter
        }
      };

      // 设置到currentReader状态变量
      currentReader.value = readerConfig;
      console.log('设置的currentReader:', currentReader.value);

      // 添加到DataX配置中
      dataxConfig.job.content[0].reader = readerConfig;
    }

    // 提取writer配置（如果有）并转换为表单期望的结构
    if (jsonData.job.content[0].writer) {
      const writer = jsonData.job.content[0].writer;

      writer.parameter.connection = writer.parameter.connection || [];
      if (Array.isArray(writer.parameter.connection) && writer.parameter.connection.length > 0) {
        const conn = writer.parameter.connection[0];
        if (typeof conn.jdbcUrl === 'string') {
          const jdbcUrl = conn.jdbcUrl;
          const match = jdbcUrl.match(/:\/\/([^:/]+)(?::(\d+))?\/([^?]+)/);
          console.log('解析JDBC URL:', jdbcUrl, match);
          if (match) {
            writer.parameter.host = match[1];
            writer.parameter.port = match[2] ? parseInt(match[2], 10) : 3306;
            writer.parameter.database = match[3];
          }
        }
        if (Array.isArray(conn.table) && conn.table.length > 0) {
          writer.parameter.table = conn.table[0];
        }
      }

      // 创建与表单一致的writer结构
      const writerConfig = {
        name: writer.name || 'mysqlwriter',
        parameter: {
          username: writer.parameter?.username || '',
          password: writer.parameter?.password || '',
          host: writer.parameter?.host || 'localhost',
          port: writer.parameter?.port || 3306,
          database: writer.parameter?.database || '',
          schema: writer.parameter?.schema || 'public',
          table: writer.parameter?.table || '',
          columns: writer.parameter?.column || writer.parameter?.columns || [],
          writeMode: writer.parameter?.writeMode || 'replace',
          batchSize: writer.parameter?.batchSize || 10000,
          preSql: writer.parameter?.preSql || [],
          postSql: writer.parameter?.postSql || [],
          // 保留原始参数中的其他字段
          // ...writer.parameter
        }
      };

      // 设置到currentWriter状态变量
      currentWriter.value = writerConfig;

      // 添加到DataX配置中
      dataxConfig.job.content[0].writer = writerConfig;
    }

    // 将完整的DataX配置填充到表单
    form.datax_params.job_content = JSON.stringify(dataxConfig, null, 2);
    console.log('填充到表单的job_content:', form.datax_params.job_content);

    toast.success('JSON解析成功');
    showJsonModal.value = false;
    jsonInputText.value = '';
  } catch (err) {
    console.error('JSON解析失败:', err);
    toast.error('JSON解析失败，请检查JSON格式');
  }
};
</script>
