<template>
  <div class="flex h-full min-h-0 flex-1 flex-col gap-4 lg:overflow-hidden">
    <PageHeader title="终端管理" description="管理 SSH 终端连接，支持在线终端会话、批量文件上传与远程目录浏览" class="shrink-0">
      <template #badge>
        <Badge v-if="pagination.total > 0" variant="neutral" class="font-mono tabular-nums">
          {{ pagination.total }} 台
        </Badge>
      </template>
      <template #actions>
        <Button variant="outline" @click="() => fetchData(pagination.current)">
          <RefreshCw class="size-4" :class="{ 'animate-spin': loading }" />
          刷新
        </Button>
        <Button
          v-permission="'terminal.list.upload'"
          variant="outline"
          @click="handleBatchUpload"
        >
          <Upload class="size-4" />
          批量上传
          <span
            v-if="selectedKeys.length"
            class="ml-0.5 rounded-none border border-border-strong/60 bg-surface-subtle px-1.5 py-0.5 font-mono text-[11px] font-semibold tabular-nums text-foreground"
          >
            {{ selectedKeys.length }}
          </span>
        </Button>
        <Button
          v-permission="'terminal.list.download'"
          variant="outline"
          :disabled="selectedKeys.length === 0"
          @click="handleBatchDownload"
        >
          <Download class="size-4" />
          批量下载
          <span
            v-if="selectedKeys.length"
            class="ml-0.5 rounded-none border border-border-strong/60 bg-surface-subtle px-1.5 py-0.5 font-mono text-[11px] font-semibold tabular-nums text-foreground"
          >
            {{ selectedKeys.length }}
          </span>
        </Button>
        <Button v-permission="'terminal.list.create'" @click="handleAdd">
          <Plus class="size-4" />
          新建终端
        </Button>
      </template>
    </PageHeader>

    <Card class="flex min-h-0 flex-1 flex-col gap-0 overflow-hidden py-0">
      <CardHeader class="flex shrink-0 flex-col gap-3 border-b border-border-strong/75 bg-table-header px-4 py-3 sm:flex-row sm:items-center sm:justify-between">
        <div class="flex flex-wrap items-center gap-2">
          <div class="relative w-full sm:w-44 lg:w-48">
            <Search
              class="pointer-events-none absolute left-2.5 top-1/2 size-4 -translate-y-1/2 text-muted-foreground"
            />
            <Input
              v-model="searchForm.name"
              class="pl-8"
              placeholder="搜索终端名称"
              @keyup.enter="handleSearch"
            />
          </div>
          <div class="relative w-full sm:w-44 lg:w-48">
            <Server
              class="pointer-events-none absolute left-2.5 top-1/2 size-4 -translate-y-1/2 text-muted-foreground"
            />
            <Input
              v-model="searchForm.host"
              class="pl-8 font-mono text-xs"
              placeholder="筛选主机地址"
              @keyup.enter="handleSearch"
            />
          </div>
          <Select :model-value="searchForm.status || 'all'" @update:model-value="handleStatusChange">
            <SelectTrigger class="w-[116px]">
              <SelectValue placeholder="全部状态" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="all">全部状态</SelectItem>
              <SelectItem value="online">在线</SelectItem>
              <SelectItem value="offline">离线</SelectItem>
            </SelectContent>
          </Select>
          <Button variant="secondary" @click="handleSearch">
            <Search class="size-4" />
            搜索
          </Button>
          <Button
            v-if="hasActiveFilters"
            variant="ghost"
            size="sm"
            class="text-muted-foreground hover:text-foreground"
            @click="handleResetFilters"
          >
            <RotateCcw class="size-3.5" />
            重置
          </Button>
        </div>

        <div class="flex shrink-0 items-center gap-3 text-xs text-muted-foreground">
          <div
            v-if="selectedKeys.length"
            class="inline-flex items-center gap-2 rounded-none border border-border-strong bg-card px-2.5 py-1 font-mono text-[11px] text-foreground"
          >
            <span class="tabular-nums font-semibold">已选 {{ selectedKeys.length }} 项</span>
            <button
              type="button"
              class="text-muted-foreground transition-colors hover:text-foreground"
              aria-label="取消选择"
              @click="onSelectionChange([])"
            >
              清空
            </button>
          </div>
          <span class="brutalist-telemetry hidden sm:inline">共 {{ pagination.total }} 条记录</span>
        </div>
      </CardHeader>

      <CardContent class="flex min-h-0 flex-1 flex-col overflow-hidden p-0">
        <Table>
          <TableHeader class="sticky top-0 z-10">
            <TableRow class="hover:bg-transparent">
                <TableHead class="w-10 pl-4">
                  <Checkbox
                    :model-value="someSelected ? 'indeterminate' : allSelected"
                    :disabled="tableData.length === 0"
                    aria-label="全选"
                    @update:model-value="toggleAll"
                  />
                </TableHead>
                <TableHead class="w-[56px]">ID</TableHead>
                <TableHead class="min-w-[128px]">终端名称</TableHead>
                <TableHead class="min-w-[155px]">主机 / 端口</TableHead>
                <TableHead class="w-[96px]">用户名</TableHead>
                <TableHead class="w-[82px]">状态</TableHead>
                <TableHead class="w-[150px]">最后在线</TableHead>
                <TableHead class="hidden w-[150px] 2xl:table-cell">创建时间</TableHead>
                <TableHead class="w-[176px] pr-4 text-right">操作</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow v-if="loading">
                <TableCell :colspan="9" class="h-32 text-center">
                  <div class="inline-flex items-center gap-2 text-sm text-muted-foreground">
                    <Loader2 class="size-4 animate-spin" />
                    <span>正在加载终端列表…</span>
                  </div>
                </TableCell>
              </TableRow>
              <TableRow v-else-if="tableData.length === 0" class="hover:bg-transparent">
                <TableCell :colspan="9" class="p-0">
                  <EmptyState
                    :title="hasActiveFilters ? '未找到匹配的终端' : '暂无 SSH 终端'"
                    :description="
                      hasActiveFilters
                        ? '请调整名称、主机地址或状态筛选条件后重试'
                        : '添加第一台 SSH 服务器后即可直接发起在线终端连接或传输文件'
                    "
                    compact
                  >
                    <template #icon>
                      <Terminal class="size-5 text-muted-foreground" />
                    </template>
                    <template #action>
                      <Button v-if="hasActiveFilters" variant="outline" size="sm" @click="handleResetFilters">
                        <RotateCcw class="size-3.5" />
                        重置筛选
                      </Button>
                      <Button v-else v-permission="'terminal.list.create'" size="sm" @click="handleAdd">
                        <Plus class="size-3.5" />
                        新建终端
                      </Button>
                    </template>
                  </EmptyState>
                </TableCell>
              </TableRow>
              <template v-else>
                <TableRow
                  v-for="record in tableData"
                  :key="record.id"
                  :data-state="selectedKeys.includes(record.id) ? 'selected' : undefined"
                  class="group transition-colors duration-150"
                >
                  <TableCell class="pl-4">
                    <Checkbox
                      :model-value="selectedKeys.includes(record.id)"
                      :aria-label="`选择 ${record.name}`"
                      @update:model-value="(val) => toggleRow(record, val)"
                    />
                  </TableCell>
                  <TableCell class="font-mono text-xs tabular-nums text-muted-foreground">
                    #{{ record.id }}
                  </TableCell>
                  <TableCell>
                    <div class="flex min-w-0 items-center gap-2">
                      <span
                        class="flex size-6.5 shrink-0 items-center justify-center rounded-none border border-border-strong/70 bg-surface-subtle text-muted-foreground transition-colors group-hover:border-border-strong group-hover:text-foreground"
                      >
                        <Terminal class="size-3.5" />
                      </span>
                      <span class="max-w-[160px] truncate font-medium text-foreground" :title="record.name">
                        {{ record.name }}
                      </span>
                    </div>
                  </TableCell>
                  <TableCell>
                    <span
                      class="code-inline inline-flex max-w-[190px] items-center gap-0.5 truncate tabular-nums"
                      :title="`${record.host}:${record.port}`"
                    >
                      <span class="truncate text-foreground">{{ record.host }}</span>
                      <span class="text-muted-foreground/60">:</span>
                      <span class="text-muted-foreground">{{ record.port }}</span>
                    </span>
                  </TableCell>
                  <TableCell>
                    <span class="inline-flex max-w-[90px] items-center gap-1 font-mono text-xs text-foreground/85">
                      <User class="size-3 shrink-0 text-muted-foreground" />
                      <span class="truncate" :title="record.username">{{ record.username }}</span>
                    </span>
                  </TableCell>
                  <TableCell>
                    <Badge :variant="record.status === 'online' ? 'success' : 'neutral'" class="gap-1.5">
                      <span
                        class="size-1.5 rounded-none"
                        :class="record.status === 'online' ? 'bg-success' : 'bg-muted-foreground/50'"
                      />
                      {{ record.status === 'online' ? '在线' : '离线' }}
                    </Badge>
                  </TableCell>
                  <TableCell class="whitespace-nowrap font-mono text-xs tabular-nums text-muted-foreground">
                    {{ formatDate(record.lastSeen) }}
                  </TableCell>
                  <TableCell class="hidden whitespace-nowrap font-mono text-xs tabular-nums text-muted-foreground 2xl:table-cell">
                    {{ formatDate(record.createdAt) }}
                  </TableCell>
                  <TableCell class="pr-4">
                    <div class="flex items-center justify-end gap-0.5">
                      <Button
                        v-permission="'terminal.list.connect'"
                        size="xs"
                        variant="outline"
                        class="mr-0.5 border-primary/25 text-primary hover:bg-primary/10 hover:text-primary"
                        title="连接终端"
                        @click="handleConnect(record)"
                      >
                        <Terminal class="size-3" />
                        连接
                      </Button>
                      <Button
                        v-permission="'terminal.list.upload'"
                        size="icon-xs"
                        variant="ghost"
                        class="text-muted-foreground hover:text-foreground"
                        title="上传文件"
                        aria-label="上传文件"
                        @click="handleUpload(record)"
                      >
                        <Upload class="size-3.5" />
                      </Button>
                      <Button
                        v-permission="'terminal.list.download'"
                        size="icon-xs"
                        variant="ghost"
                        class="text-muted-foreground hover:text-foreground"
                        title="浏览/下载文件"
                        aria-label="下载文件"
                        @click="handleDownload(record)"
                      >
                        <Download class="size-3.5" />
                      </Button>
                      <Button
                        v-permission="'terminal.list.update'"
                        size="icon-xs"
                        variant="ghost"
                        class="text-muted-foreground hover:text-foreground"
                        title="编辑信息"
                        aria-label="编辑信息"
                        @click="handleEdit(record)"
                      >
                        <Pencil class="size-3.5" />
                      </Button>
                      <Button
                        v-permission="'terminal.list.delete'"
                        size="icon-xs"
                        variant="ghost"
                        class="text-muted-foreground hover:bg-destructive/10 hover:text-destructive"
                        title="删除终端"
                        aria-label="删除终端"
                        @click="openDeleteConfirm(record)"
                      >
                        <Trash2 class="size-3.5" />
                      </Button>
                    </div>
                  </TableCell>
                </TableRow>
              </template>
            </TableBody>
          </Table>
        <Separator class="shrink-0" />
        <DataPagination
          class="shrink-0"
          :page="pagination.current"
          :page-size="pagination.pageSize"
          :total="pagination.total"
          :page-size-options="pagination.pageSizeOptions"
          @update:page="onPageChange"
          @update:page-size="onPageSizeChange"
        />
      </CardContent>
    </Card>

    <!-- 终端表单对话框 -->
    <Dialog :open="visible" @update:open="handleFormOpenChange">
      <DialogContent class="flex max-h-[85dvh] flex-col gap-0 overflow-hidden p-0 sm:max-w-[500px]">
        <DialogHeader class="shrink-0 border-b border-border-strong/75 bg-table-header px-6 py-4">
          <DialogTitle>{{ formTitle }}</DialogTitle>
          <DialogDescription>配置 SSH 主机连接参数与登录认证凭据</DialogDescription>
        </DialogHeader>

        <form ref="formRef" class="min-h-0 flex-1 space-y-4 overflow-y-auto px-6 py-4" @submit.prevent="handleSubmit">
          <div class="space-y-2">
            <Label for="terminal-form-name">终端名称 <span class="text-destructive">*</span></Label>
            <div class="relative">
              <Tag class="pointer-events-none absolute left-2.5 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
              <Input id="terminal-form-name" v-model="formData.name" class="pl-8" placeholder="例如：生产集群主节点" />
            </div>
            <p v-if="formErrors.name" class="text-xs text-destructive">{{ formErrors.name }}</p>
          </div>

          <div class="grid grid-cols-1 gap-3 sm:grid-cols-[1fr_112px]">
            <div class="space-y-2">
              <Label for="terminal-form-host">主机地址 <span class="text-destructive">*</span></Label>
              <div class="relative">
                <Server class="pointer-events-none absolute left-2.5 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
                <Input
                  id="terminal-form-host"
                  v-model="formData.host"
                  class="pl-8 font-mono text-xs"
                  placeholder="192.168.1.100 或域名"
                />
              </div>
              <p v-if="formErrors.host" class="text-xs text-destructive">{{ formErrors.host }}</p>
            </div>

            <div class="space-y-2">
              <Label for="terminal-form-port">SSH 端口 <span class="text-destructive">*</span></Label>
              <Input
                id="terminal-form-port"
                type="number"
                min="1"
                max="65535"
                class="font-mono text-xs tabular-nums"
                :model-value="formData.port"
                placeholder="22"
                @update:model-value="(value) => (formData.port = Number(value))"
              />
              <p v-if="formErrors.port" class="text-xs text-destructive">{{ formErrors.port }}</p>
            </div>
          </div>

          <div class="space-y-2">
            <Label for="terminal-form-username">用户名 <span class="text-destructive">*</span></Label>
            <div class="relative">
              <User class="pointer-events-none absolute left-2.5 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
              <Input
                id="terminal-form-username"
                v-model="formData.username"
                class="pl-8 font-mono text-xs"
                placeholder="例如：root"
              />
            </div>
            <p v-if="formErrors.username" class="text-xs text-destructive">{{ formErrors.username }}</p>
          </div>

          <div class="space-y-3 border-t border-border-strong/60 pt-4">
            <div class="space-y-2">
              <Label>认证方式 <span class="text-destructive">*</span></Label>
              <RadioGroup v-model="authTypeModel" class="grid grid-cols-2 gap-2.5">
                <label
                  for="terminal-form-auth-password"
                  class="flex cursor-pointer items-center gap-2.5 rounded-none border px-3 py-2.5 text-sm transition-colors duration-150"
                  :class="
                    formData.authType === 'password'
                      ? 'border-border-strong bg-surface-subtle text-foreground'
                      : 'border-border-strong/50 bg-background text-muted-foreground hover:bg-muted/40'
                  "
                >
                  <RadioGroupItem id="terminal-form-auth-password" value="password" />
                  <Lock class="size-3.5 shrink-0" />
                  <span class="font-medium">密码认证</span>
                </label>
                <label
                  for="terminal-form-auth-key"
                  class="flex cursor-pointer items-center gap-2.5 rounded-none border px-3 py-2.5 text-sm transition-colors duration-150"
                  :class="
                    formData.authType === 'key'
                      ? 'border-border-strong bg-surface-subtle text-foreground'
                      : 'border-border-strong/50 bg-background text-muted-foreground hover:bg-muted/40'
                  "
                >
                  <RadioGroupItem id="terminal-form-auth-key" value="key" />
                  <KeyRound class="size-3.5 shrink-0" />
                  <span class="font-medium">密钥认证</span>
                </label>
              </RadioGroup>
            </div>

            <div v-if="formData.authType === 'password'" class="space-y-2">
              <Label for="terminal-form-password">登录密码</Label>
              <div class="relative">
                <Lock class="pointer-events-none absolute left-2.5 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
                <Input
                  id="terminal-form-password"
                  v-model="formData.password"
                  :type="showFormPassword ? 'text' : 'password'"
                  class="px-8"
                  :placeholder="formData.id ? '不修改请留空' : '请输入 SSH 登录密码'"
                />
                <button
                  type="button"
                  class="absolute right-2.5 top-1/2 -translate-y-1/2 text-muted-foreground transition-colors hover:text-foreground"
                  :aria-label="showFormPassword ? '隐藏密码' : '显示密码'"
                  @click="showFormPassword = !showFormPassword"
                >
                  <EyeOff v-if="showFormPassword" class="size-4" />
                  <Eye v-else class="size-4" />
                </button>
              </div>
              <p class="text-xs text-muted-foreground">
                {{ formData.id ? '留空将保留当前已保存的凭据' : '凭据将以加密形式存储' }}
              </p>
            </div>

            <template v-if="formData.authType === 'key'">
              <div class="space-y-2">
                <Label>私钥文件</Label>
                <input
                  ref="keyFileInput"
                  type="file"
                  class="hidden"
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
                <p class="text-xs text-muted-foreground">
                  {{ formData.id ? '不修改请留空' : '选择私钥文件（pem / key / ppk 或 id_rsa 等任意文件名）' }}
                </p>
              </div>

              <div class="space-y-2">
                <Label for="terminal-form-key-passphrase">密钥密码（可选）</Label>
                <div class="relative">
                  <Lock class="pointer-events-none absolute left-2.5 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
                  <Input
                    id="terminal-form-key-passphrase"
                    v-model="formData.keyPassphrase"
                    :type="showKeyPassphrase ? 'text' : 'password'"
                    class="px-8"
                    :placeholder="formData.id ? '不修改请留空' : '若私钥设置了密码短语请输入'"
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
          <Button type="button" :disabled="submitLoading" @click="handleSubmit">
            <Loader2 v-if="submitLoading" class="size-4 animate-spin" />
            {{ formData.id ? '保存修改' : '创建终端' }}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <!-- 上传对话框 -->
    <Dialog :open="uploadVisible" @update:open="handleUploadOpenChange">
      <DialogContent
        :show-close-button="false"
        class="flex max-h-[85dvh] flex-col gap-0 overflow-hidden p-0 sm:max-w-[560px]"
        @interact-outside.prevent="minimizeUploadDialog"
        @escape-key-down.prevent="minimizeUploadDialog"
      >
        <DialogHeader class="shrink-0 border-b border-border-strong/75 bg-table-header px-6 py-4">
          <div class="flex items-start justify-between gap-3">
            <div class="space-y-1">
              <DialogTitle>上传文件到终端</DialogTitle>
              <DialogDescription>
                将本地文件并发传输至 {{ uploadTargets.length }} 台目标终端，最小化或关闭窗口不会中断后台传输
              </DialogDescription>
            </div>
            <div class="flex shrink-0 items-center gap-1">
              <Button
                type="button"
                variant="outline"
                size="xs"
                class="h-7 gap-1 bg-card px-2"
                title="最小化到右下角悬浮按钮"
                @click="minimizeUploadDialog"
              >
                <Minus class="size-3.5" />
                最小化
              </Button>
              <Button
                type="button"
                variant="ghost"
                size="icon-xs"
                class="size-7 text-muted-foreground hover:text-foreground"
                title="关闭窗口"
                aria-label="关闭窗口"
                @click="handleUploadClose"
              >
                <X class="size-4" />
              </Button>
            </div>
          </div>
          <div v-if="uploadTargets.length > 0" class="flex flex-wrap items-center gap-1.5 pt-2">
            <Badge
              v-for="target in uploadTargets.slice(0, 4)"
              :key="target.id"
              variant="neutral"
              class="font-mono text-[11px]"
            >
              {{ target.name }}
            </Badge>
            <Badge
              v-if="uploadTargets.length > 4"
              variant="neutral"
              class="font-mono text-[11px]"
            >
              +{{ uploadTargets.length - 4 }} 台
            </Badge>
          </div>
        </DialogHeader>

        <div class="min-h-0 flex-1 space-y-4 overflow-y-auto px-6 py-4">
          <div class="space-y-2">
            <Label for="terminal-upload-path">远程目标路径</Label>
            <div class="relative">
              <Folder class="pointer-events-none absolute left-2.5 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
              <Input
                id="terminal-upload-path"
                v-model="uploadPath"
                class="pl-8 font-mono text-xs"
                placeholder="/tmp"
              />
            </div>
          </div>

          <div class="space-y-2">
            <Label>选择上传文件</Label>
            <input ref="uploadInput" type="file" class="hidden" multiple @change="handleFilesSelected" />
            <button
              type="button"
              class="flex w-full cursor-pointer flex-col items-center justify-center gap-2 rounded-none border border-dashed border-border-strong/70 bg-surface-subtle/60 px-4 py-7 text-sm text-muted-foreground transition-colors duration-150 hover:border-border-strong hover:bg-muted/50 hover:text-foreground"
              @click="uploadInput?.click()"
            >
              <span class="flex size-10 items-center justify-center rounded-none border border-border-strong bg-background">
                <Upload class="size-4 text-foreground" />
              </span>
              <span class="font-medium text-foreground">点击选择文件，支持多选</span>
              <span class="text-xs text-muted-foreground">选择后将立即上传至远程路径 {{ uploadPath || '/tmp' }}</span>
            </button>
            <div v-if="fileList.length > 0" class="flex flex-wrap gap-1.5 pt-1">
              <span
                v-for="(file, index) in fileList"
                :key="`${file.name}-${index}`"
                class="code-inline inline-flex max-w-[220px] items-center gap-1.5 truncate text-muted-foreground"
              >
                <File class="size-3 shrink-0" />
                <span class="truncate">{{ file.name }}</span>
              </span>
            </div>
          </div>

          <template v-if="dialogUploadTasks.length > 0">
            <div class="space-y-2 border-t border-border-strong/60 pt-4">
              <div class="flex items-center justify-between">
                <span class="brutalist-kicker">传输记录</span>
                <span class="font-mono text-xs tabular-nums text-muted-foreground">
                  {{ dialogUploadTasks.length }} 项
                </span>
              </div>
              <div class="max-h-[200px] divide-y divide-border/70 overflow-y-auto rounded-none border border-border-strong/80">
                <div
                  v-for="item in dialogUploadTasks"
                  :key="item.id"
                  class="space-y-1.5 px-3 py-2 text-xs"
                >
                  <div class="flex items-center gap-3">
                    <span class="w-[110px] shrink-0 truncate font-medium text-foreground">{{ item.terminalName }}</span>
                    <span class="flex-1 truncate font-mono text-muted-foreground" :title="item.fileName">{{ item.fileName }}</span>
                    <Badge :variant="getStatusBadgeVariant(item.status)">
                      {{ getStatusText(item.status) }}
                    </Badge>
                    <Button
                      v-if="item.status === 'running'"
                      type="button"
                      variant="ghost"
                      size="icon-xs"
                      class="size-5 shrink-0 text-muted-foreground hover:bg-destructive/10 hover:text-destructive"
                      title="取消上传"
                      aria-label="取消上传"
                      @click="cancelTask(item.id)"
                    >
                      <X class="size-3.5" />
                    </Button>
                    <span
                      v-if="item.status === 'error' && item.error"
                      class="max-w-[140px] shrink-0 truncate text-destructive"
                      :title="item.error"
                    >
                      {{ item.error }}
                    </span>
                  </div>
                  <div v-if="item.status === 'running'" class="space-y-1">
                    <div class="flex items-center gap-2">
                      <Progress :model-value="item.progress" class="h-1.5" />
                      <span class="w-9 shrink-0 text-right font-mono text-[10px] tabular-nums text-muted-foreground">
                        {{ item.progress }}%
                      </span>
                    </div>
                    <p
                      v-if="item.message"
                      class="flex items-center gap-1.5 font-mono text-[11px] tabular-nums text-muted-foreground"
                    >
                      <Loader2 class="size-3 shrink-0 animate-spin" />
                      <span>{{ item.message }}</span>
                    </p>
                  </div>
                </div>
              </div>
            </div>
          </template>
        </div>

        <DialogFooter class="m-0 shrink-0 px-6 py-3">
          <Button variant="outline" type="button" @click="minimizeUploadDialog">
            <Minus class="size-3.5" />
            最小化到后台
          </Button>
          <Button variant="secondary" type="button" @click="handleUploadClose">关闭</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <!-- 批量下载对话框 -->
    <Dialog :open="batchDownloadVisible" @update:open="handleBatchDownloadOpenChange">
      <DialogContent
        class="flex max-h-[85dvh] flex-col gap-0 overflow-hidden p-0 sm:max-w-[520px]"
        @interact-outside.prevent
        @pointer-down-outside.prevent
      >
        <DialogHeader class="shrink-0 border-b border-border-strong/75 bg-table-header px-6 py-4">
          <DialogTitle>批量下载远程文件</DialogTitle>
          <DialogDescription>
            从已选的 {{ batchDownloadTargets.length }} 台服务器并发下载同一路径的文件
          </DialogDescription>
          <div v-if="batchDownloadTargets.length > 0" class="flex flex-wrap items-center gap-1.5 pt-2">
            <Badge
              v-for="target in batchDownloadTargets.slice(0, 4)"
              :key="target.id"
              variant="neutral"
              class="font-mono text-[11px]"
            >
              {{ target.name }}
            </Badge>
            <Badge
              v-if="batchDownloadTargets.length > 4"
              variant="neutral"
              class="font-mono text-[11px]"
            >
              +{{ batchDownloadTargets.length - 4 }} 台
            </Badge>
          </div>
        </DialogHeader>

        <form class="space-y-4 px-6 py-4" @submit.prevent="submitBatchDownload">
          <div class="space-y-2">
            <Label for="terminal-batch-download-path">远程文件路径 <span class="text-destructive">*</span></Label>
            <div class="relative">
              <File class="pointer-events-none absolute left-2.5 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
              <Input
                id="terminal-batch-download-path"
                v-model="batchDownloadPath"
                class="pl-8 font-mono text-xs"
                placeholder="例如：/tmp/app.log 或 /var/log/nginx/error.log"
              />
            </div>
            <p class="text-xs text-muted-foreground">
              多台服务器同时下载时，保存的文件名将自动添加 <span class="font-mono text-foreground">&lt;终端名称&gt;-</span> 前缀以防重名覆盖；所有任务将在右下角传输管理器中并发执行。
            </p>
          </div>
        </form>

        <DialogFooter class="m-0 shrink-0 px-6 py-3">
          <Button variant="outline" type="button" @click="batchDownloadVisible = false">取消</Button>
          <Button type="button" :disabled="!batchDownloadPath.trim()" @click="submitBatchDownload">
            <Download class="size-4" />
            开始批量下载
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <!-- 文件列表对话框 -->
    <Dialog :open="fileListVisible" @update:open="handleFileListOpenChange">
      <DialogContent
        :show-close-button="false"
        class="flex h-[80vh] flex-col gap-0 overflow-hidden p-0 sm:max-w-[820px]"
        @interact-outside.prevent="minimizeFileBrowserDialog"
        @escape-key-down.prevent="minimizeFileBrowserDialog"
      >
        <DialogHeader class="shrink-0 border-b border-border-strong/75 bg-table-header px-5 py-3.5">
          <div class="flex items-start justify-between gap-3">
            <div class="space-y-1">
              <div class="flex flex-wrap items-center gap-2">
                <DialogTitle>远程文件浏览</DialogTitle>
                <Badge v-if="currentTerminal" variant="neutral" class="font-mono text-[11px]">
                  {{ currentTerminal.name }} · {{ currentTerminal.host }}
                </Badge>
              </div>
              <DialogDescription>浏览远程服务器目录并按需下载文件，下载任务在后台运行且支持多服务器并发</DialogDescription>
            </div>
            <div class="flex shrink-0 items-center gap-1">
              <Button
                type="button"
                variant="outline"
                size="xs"
                class="h-7 gap-1 bg-card px-2"
                title="最小化到右下角悬浮按钮"
                @click="minimizeFileBrowserDialog"
              >
                <Minus class="size-3.5" />
                最小化
              </Button>
              <Button
                type="button"
                variant="ghost"
                size="icon-xs"
                class="size-7 text-muted-foreground hover:text-foreground"
                title="关闭窗口"
                aria-label="关闭窗口"
                @click="handleFileListClose"
              >
                <X class="size-4" />
              </Button>
            </div>
          </div>
        </DialogHeader>

        <div class="flex shrink-0 flex-wrap items-center justify-between gap-2 border-b border-border-strong/75 bg-surface-subtle/80 px-5 py-2.5">
          <div class="flex flex-1 flex-wrap items-center gap-2">
            <Button variant="outline" size="sm" :disabled="!canNavigateUp" @click="handleNavigateUp">
              <CornerUpLeft class="size-3.5" />
              上级目录
            </Button>
            <div class="relative flex-1 sm:max-w-[360px]">
              <Folder class="pointer-events-none absolute left-2.5 top-1/2 size-3.5 -translate-y-1/2 text-muted-foreground" />
              <Input
                v-model="currentPath"
                class="h-8 pl-8 font-mono text-xs"
                placeholder="输入路径并按回车跳转"
                @keyup.enter="handlePathChange"
              />
            </div>
            <Button variant="secondary" size="sm" @click="handlePathChange">
              跳转
            </Button>
          </div>
          <span v-if="totalFiles > 0" class="shrink-0 font-mono text-xs tabular-nums text-muted-foreground">
            已显示 {{ serverFileList.length }} / {{ totalFiles }}
          </span>
        </div>

        <div ref="fileListContentRef" class="flex-1 overflow-auto" @scroll="handleScroll">
          <Table>
            <TableHeader>
              <TableRow class="bg-surface-subtle/40 hover:bg-surface-subtle/40">
                <TableHead class="pl-5">名称</TableHead>
                <TableHead class="w-[112px] text-right">大小</TableHead>
                <TableHead class="w-[172px]">修改时间</TableHead>
                <TableHead class="w-[112px] pr-5 text-right">操作</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow v-if="fileListLoading">
                <TableCell :colspan="4" class="h-32 text-center">
                  <div class="inline-flex items-center gap-2 text-sm text-muted-foreground">
                    <Loader2 class="size-4 animate-spin" />
                    <span>正在读取目录…</span>
                  </div>
                </TableCell>
              </TableRow>
              <TableRow v-else-if="serverFileList.length === 0" class="hover:bg-transparent">
                <TableCell :colspan="4" class="p-0">
                  <EmptyState title="当前目录为空" description="切换其他路径或返回上级目录继续浏览" compact>
                    <template #icon>
                      <FolderOpen class="size-5 text-muted-foreground" />
                    </template>
                  </EmptyState>
                </TableCell>
              </TableRow>
              <template v-else>
                <TableRow
                  v-for="record in serverFileList"
                  :key="record.path"
                  class="transition-colors duration-150"
                  :class="record.isDir ? 'cursor-pointer' : ''"
                  @click="record.isDir && handleFileClick(record)"
                >
                  <TableCell class="pl-5">
                    <div class="flex min-w-0 items-center gap-2">
                      <Folder v-if="record.isDir" class="size-4 shrink-0 text-warning" />
                      <File v-else class="size-4 shrink-0 text-muted-foreground" />
                      <button
                        v-if="record.isDir"
                        type="button"
                        class="max-w-[340px] truncate text-left font-mono text-xs font-medium text-foreground transition-colors hover:text-primary"
                        :title="record.name"
                        @click.stop="handleFileClick(record)"
                      >
                        {{ record.name }}/
                      </button>
                      <span v-else class="max-w-[340px] truncate font-mono text-xs text-foreground/90" :title="record.name">
                        {{ record.name }}
                      </span>
                    </div>
                  </TableCell>
                  <TableCell class="text-right font-mono text-xs tabular-nums text-muted-foreground">
                    {{ record.isDir ? '-' : formatFileSize(record.size) }}
                  </TableCell>
                  <TableCell class="font-mono text-xs tabular-nums text-muted-foreground">
                    {{ formatDate(record.modTime) }}
                  </TableCell>
                  <TableCell class="pr-5 text-right">
                    <Button
                      v-if="!record.isDir"
                      size="xs"
                      variant="outline"
                      :disabled="Boolean(currentTerminal && getActiveDownloadTask(currentTerminal.id, record.path))"
                      @click.stop="handleDownloadFile(record)"
                    >
                      <Loader2
                        v-if="currentTerminal && getActiveDownloadTask(currentTerminal.id, record.path)"
                        class="size-3 animate-spin"
                      />
                      <Download v-else class="size-3" />
                      {{ getFileDownloadButtonLabel(record) }}
                    </Button>
                  </TableCell>
                </TableRow>
              </template>
            </TableBody>
          </Table>

          <!-- 加载更多指示器 -->
          <div v-if="loadingMore" class="flex items-center justify-center gap-2 py-4 text-xs text-muted-foreground">
            <Loader2 class="size-3.5 animate-spin" />
            <span>正在加载更多文件…</span>
          </div>

          <!-- 手动加载更多按钮 -->
          <div v-else-if="hasMore && !loadingMore" class="flex items-center justify-center py-4">
            <Button variant="outline" size="sm" :disabled="loadingMore" @click="loadMoreFiles">
              加载更多（剩余 {{ totalFiles - serverFileList.length }} 个）
            </Button>
          </div>

          <!-- 没有更多数据提示 -->
          <div
            v-else-if="!hasMore && serverFileList.length > 0"
            class="flex items-center justify-center py-3 text-xs text-muted-foreground"
          >
            已显示全部 {{ serverFileList.length }} 项
          </div>
        </div>
      </DialogContent>
    </Dialog>

    <!-- 删除确认 -->
    <ConfirmDialog
      v-model:open="deleteOpen"
      title="删除终端"
      :description="deleteTarget ? `确定要删除终端「${deleteTarget.name}」吗？此操作不可撤销。` : '确定要删除这个终端吗？'"
      confirm-text="删除"
      destructive
      :loading="deleteLoading"
      @confirm="confirmDelete"
    />
  </div>
</template>

<script lang="ts" setup>
import { ref, reactive, computed, onMounted, onBeforeUnmount } from 'vue';
import { toast } from 'vue-sonner';
import type { AcceptableValue } from 'reka-ui';
import {
  Plus,
  RefreshCw,
  Search,
  Upload,
  Download,
  Pencil,
  Trash2,
  Folder,
  FolderOpen,
  File,
  CornerUpLeft,
  Server,
  Terminal,
  KeyRound,
  RotateCcw,
  User,
  Loader2,
  Tag,
  Lock,
  Eye,
  EyeOff,
  Minus,
  X,
} from '@lucide/vue';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardHeader } from '@/components/ui/card';
import { Checkbox } from '@/components/ui/checkbox';
import { Separator } from '@/components/ui/separator';
import { Progress } from '@/components/ui/progress';
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table';
import PageHeader from '@/components/common/PageHeader.vue';
import DataPagination from '@/components/common/DataPagination.vue';
import ConfirmDialog from '@/components/common/ConfirmDialog.vue';
import EmptyState from '@/components/common/EmptyState.vue';
import type { TerminalInfo } from '@/types/terminal';
import axios from 'axios';
import type { FileInfo } from '@/api/terminal';
import terminalApi from '@/api/terminal';
import {
  useTransferManager,
  type TransferStatus,
  type TransferTarget,
} from './useTransferManager';

interface KeyFileItem {
  name: string;
  file: File;
}

const loading = ref(false);
const submitLoading = ref(false);
const uploadVisible = ref(false);
const batchDownloadVisible = ref(false);
const batchDownloadPath = ref('/tmp/');
const currentTerminal = ref<TerminalInfo | null>(null);
const uploadTargets = ref<TransferTarget[]>([]);
const batchDownloadTargets = ref<TransferTarget[]>([]);
const fileList = ref<File[]>([]);
const keyFileList = ref<KeyFileItem[]>([]);
const keyFileName = ref('');
const uploadPath = ref('/tmp');
const tableData = ref<TerminalInfo[]>([]);
const selectedKeys = ref<number[]>([]);
const selectedTerminalsMap = reactive<Record<number, TerminalInfo>>({});

const {
  tasks: transferTasks,
  activeUploadCount,
  activeDownloadCount,
  startUpload,
  startDownload,
  startBatchDownload,
  getActiveDownloadTask,
  cancelTask,
  setMinimizedUpload,
  setMinimizedFileBrowser,
  registerRestoreHandlers,
  formatFileSize,
} = useTransferManager();

const dialogUploadTasks = computed(() => {
  const targetIds = new Set(uploadTargets.value.map((t) => t.id));
  return transferTasks.value.filter(
    (task) => task.direction === 'upload' && (targetIds.size === 0 || targetIds.has(task.terminalId)),
  );
});
const pagination = reactive({
  total: 0,
  current: 1,
  pageSize: 10,
  showTotal: true,
  showJumper: true,
  showPageSize: true,
  pageSizeOptions: [10, 20, 50, 100],
});

// 搜索表单
const searchForm = reactive({
  name: '',
  host: '',
  status: '',
});

// 表单相关
const visible = ref(false);
const formTitle = ref('新建终端');
const formRef = ref();
const keyFileInput = ref<HTMLInputElement>();
const uploadInput = ref<HTMLInputElement>();
const showFormPassword = ref(false);
const showKeyPassphrase = ref(false);
const formErrors = reactive<Record<string, string>>({});
const formData = reactive({
  id: undefined as number | undefined,
  name: '',
  host: '',
  port: 22,
  username: '',
  authType: 'password' as 'password' | 'key',
  password: '',
  keyFile: '',
  keyPassphrase: '',
});

// 表单验证规则
const rules = {
  name: [{ required: true, message: '请输入终端名称' }],
  host: [{ required: true, message: '请输入主机地址' }],
  port: [{ required: true, message: '请输入SSH端口' }],
  username: [{ required: true, message: '请输入用户名' }],
};

const authTypeModel = computed({
  get: () => formData.authType,
  set: (value: string) => {
    formData.authType = value === 'key' ? 'key' : 'password';
  },
});

// 删除确认
const deleteOpen = ref(false);
const deleteLoading = ref(false);
const deleteTarget = ref<TerminalInfo | null>(null);

// 获取终端列表
const fetchData = async (page = 1, pageSize = pagination.pageSize) => {
  loading.value = true;
  try {
    const res = await terminalApi.getTerminalList({
      page,
      pageSize,
      ...searchForm,
    });
    tableData.value = res.data.list;
    pagination.total = res.data.total;
    res.data.list.forEach((item) => {
      if (selectedKeys.value.includes(item.id)) {
        selectedTerminalsMap[item.id] = item;
      }
    });
  } catch (error) {
    toast.error('获取终端列表失败');
  } finally {
    loading.value = false;
  }
};

// 搜索
const hasActiveFilters = computed(
  () => Boolean(searchForm.name.trim() || searchForm.host.trim() || searchForm.status),
);

const handleSearch = () => {
  pagination.current = 1;
  fetchData();
};

const handleResetFilters = () => {
  searchForm.name = '';
  searchForm.host = '';
  searchForm.status = '';
  pagination.current = 1;
  fetchData();
};

const handleStatusChange = (value: AcceptableValue) => {
  const next = value === null ? '' : String(value);
  searchForm.status = next === 'all' ? '' : next;
  handleSearch();
};

// 分页变化
const onPageChange = (current: number) => {
  pagination.current = current;
  fetchData(current);
};

const onPageSizeChange = (pageSize: number) => {
  pagination.pageSize = pageSize;
  pagination.current = 1;
  fetchData(1, pageSize);
};

// 全选 / 单选
const allSelected = computed(
  () => tableData.value.length > 0 && tableData.value.every((record) => selectedKeys.value.includes(record.id)),
);
const someSelected = computed(
  () => tableData.value.some((record) => selectedKeys.value.includes(record.id)) && !allSelected.value,
);

const toggleAll = (checked?: boolean | 'indeterminate') => {
  if (tableData.value.length === 0) return;
  const shouldSelect = checked === true || (!allSelected.value && checked !== false);
  const next = new Set(selectedKeys.value);
  if (shouldSelect) {
    tableData.value.forEach((record) => {
      next.add(record.id);
      selectedTerminalsMap[record.id] = record;
    });
  } else {
    tableData.value.forEach((record) => {
      next.delete(record.id);
      delete selectedTerminalsMap[record.id];
    });
  }
  onSelectionChange(Array.from(next));
};

const toggleRow = (record: TerminalInfo, checked?: boolean | 'indeterminate') => {
  const next = new Set(selectedKeys.value);
  const shouldSelect = typeof checked === 'boolean' ? checked : !next.has(record.id);
  if (shouldSelect) {
    next.add(record.id);
    selectedTerminalsMap[record.id] = record;
  } else {
    next.delete(record.id);
    delete selectedTerminalsMap[record.id];
  }
  onSelectionChange(Array.from(next));
};

const resolveSelectedTargets = (): TransferTarget[] => {
  return selectedKeys.value.map((id) => {
    const info = selectedTerminalsMap[id] || tableData.value.find((t) => t.id === id);
    return {
      id,
      name: info?.name || `终端${id}`,
      host: info?.host,
    };
  });
};

// 格式化日期
const formatDate = (date: string) => {
  if (!date) return '-';
  return new Date(date).toLocaleString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
    hour12: false
  });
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

// 新建终端
const handleAdd = () => {
  formTitle.value = '新建终端';
  formData.id = undefined;
  formData.name = '';
  formData.host = '';
  formData.port = 22;
  formData.username = '';
  formData.authType = 'password';
  formData.password = '';
  formData.keyFile = '';
  formData.keyPassphrase = '';
  keyFileList.value = [];
  keyFileName.value = '';
  visible.value = true;
};

// 编辑终端
const handleEdit = (record: TerminalInfo) => {
  formTitle.value = '编辑终端';
  formData.id = record.id;
  formData.name = record.name;
  formData.host = record.host;
  formData.port = record.port;
  formData.username = record.username;
  formData.authType = record.authType || 'password';
  formData.password = '';
  formData.keyFile = '';
  formData.keyPassphrase = '';
  keyFileList.value = [];
  keyFileName.value = record.hasKeyFile ? '已设置密钥文件（不修改请留空）' : '';
  visible.value = true;
};

// 删除终端
const handleDelete = async (record: TerminalInfo) => {
  try {
    await terminalApi.deleteTerminal(record.id);
    toast.success('删除成功');
    if (selectedKeys.value.includes(record.id)) {
      selectedKeys.value = selectedKeys.value.filter((id) => id !== record.id);
      delete selectedTerminalsMap[record.id];
    }
    if (tableData.value.length === 1 && pagination.current > 1) {
      pagination.current -= 1;
    }
    fetchData(pagination.current);
  } catch (error) {
    toast.error('删除失败');
  }
};

const openDeleteConfirm = (record: TerminalInfo) => {
  deleteTarget.value = record;
  deleteOpen.value = true;
};

const confirmDelete = async () => {
  if (!deleteTarget.value) return;
  deleteLoading.value = true;
  try {
    await handleDelete(deleteTarget.value);
  } finally {
    deleteLoading.value = false;
    deleteOpen.value = false;
  }
};

// 连接终端
const handleConnect = (record: TerminalInfo) => {
  const terminalPath = `/datax/#/terminal/connect/${record.id}`;
  const terminalUrl = `${window.location.origin}${terminalPath}`;
  // 设置打开新窗口标题
  const windowTitle = `终端连接 - ${record.name}`;
  let newWindow = window.open(terminalUrl, '', 'width=1024,height=768,menubar=no,toolbar=no,location=no,status=no');
  if (newWindow) {
    setTimeout(() => newWindow!.document.title = windowTitle, 300);
  }
};


// 打开单台终端上传对话框（不覆盖列表多选状态）
const handleUpload = (record: TerminalInfo) => {
  uploadTargets.value = [{ id: record.id, name: record.name, host: record.host }];
  uploadPath.value = '/tmp';
  fileList.value = [];
  setMinimizedUpload(false);
  uploadVisible.value = true;
};

// 处理选择变化
const onSelectionChange = (keys: number[]) => {
  selectedKeys.value = keys;
  if (keys.length === 0) {
    Object.keys(selectedTerminalsMap).forEach((key) => delete selectedTerminalsMap[Number(key)]);
  }
};

// 打开批量上传对话框
const handleBatchUpload = () => {
  if (!selectedKeys.value.length) {
    toast.warning('请先选择要上传的终端');
    return;
  }
  uploadTargets.value = resolveSelectedTargets();
  uploadPath.value = '/tmp';
  fileList.value = [];
  setMinimizedUpload(false);
  uploadVisible.value = true;
};

// 打开批量下载对话框
const handleBatchDownload = () => {
  if (!selectedKeys.value.length) {
    toast.warning('请先选择要下载的终端');
    return;
  }
  batchDownloadTargets.value = resolveSelectedTargets();
  if (!batchDownloadPath.value.trim()) {
    batchDownloadPath.value = '/tmp/';
  }
  batchDownloadVisible.value = true;
};

const handleBatchDownloadOpenChange = (open: boolean) => {
  batchDownloadVisible.value = open;
};

const submitBatchDownload = () => {
  const remotePath = batchDownloadPath.value.trim();
  if (!remotePath || remotePath.endsWith('/')) {
    toast.warning('请输入完整的远程文件路径（例如 /tmp/app.log）');
    return;
  }
  if (!batchDownloadTargets.value.length) {
    toast.warning('请先选择要下载的终端');
    return;
  }
  startBatchDownload(batchDownloadTargets.value, remotePath);
  batchDownloadVisible.value = false;
};

const handleFilesSelected = (event: Event) => {
  const input = event.target as HTMLInputElement;
  const files = Array.from(input.files || []);
  if (files.length > 0 && uploadTargets.value.length > 0) {
    fileList.value.push(...files);
    startUpload(uploadTargets.value, files, uploadPath.value);
  }
  input.value = '';
};

// 最小化上传对话框（后台持续传输，不断连）
const minimizeUploadDialog = () => {
  uploadVisible.value = false;
  setMinimizedUpload(true);
};

// 恢复上传对话框
const restoreUploadDialog = () => {
  setMinimizedUpload(false);
  if (uploadTargets.value.length === 0) return;
  uploadVisible.value = true;
};

// 关闭上传对话框（不取消进行中的上传任务）
const handleUploadClose = () => {
  uploadVisible.value = false;
  setMinimizedUpload(false);
  fileList.value = [];
  if (activeUploadCount.value > 0) {
    toast.info('上传任务仍在后台继续，可在右下角传输管理器查看进度');
  }
};

const handleUploadOpenChange = (open: boolean) => {
  if (!open) handleUploadClose();
};

// 获取状态文本
const getStatusText = (status: TransferStatus) => {
  switch (status) {
    case 'running':
      return '上传中';
    case 'success':
      return '已完成';
    case 'error':
      return '失败';
    case 'canceled':
      return '已取消';
  }
};

const getStatusBadgeVariant = (status: TransferStatus) => {
  switch (status) {
    case 'running':
      return 'info' as const;
    case 'success':
      return 'success' as const;
    case 'error':
      return 'danger' as const;
    case 'canceled':
      return 'neutral' as const;
  }
};

// 表单校验
const validateForm = () => {
  Object.keys(formErrors).forEach((key) => delete formErrors[key]);

  if (!formData.name.trim()) formErrors.name = '请输入终端名称';
  if (!formData.host.trim()) formErrors.host = '请输入主机地址';
  if (!formData.port) {
    formErrors.port = '请输入SSH端口';
  } else if (formData.port < 1 || formData.port > 65535) {
    formErrors.port = '端口范围为1-65535';
  }
  if (!formData.username.trim()) formErrors.username = '请输入用户名';

  return Object.keys(formErrors).length === 0;
};

// 提交表单
const handleSubmit = async () => {
  if (!validateForm()) return;
  try {
    submitLoading.value = true;

    if (formData.id) {
      await terminalApi.updateTerminal(formData.id, {
        name: formData.name,
        host: formData.host,
        port: formData.port,
        username: formData.username,
        authType: formData.authType,
        password: formData.password || undefined,
        keyFile: formData.keyFile,
        keyPassphrase: formData.keyPassphrase,
      });
      toast.success('更新成功');
    } else {
      await terminalApi.createTerminal({
        name: formData.name,
        host: formData.host,
        port: formData.port,
        username: formData.username,
        authType: formData.authType,
        password: formData.password,
        keyFile: formData.keyFile,
        keyPassphrase: formData.keyPassphrase,
      });
      toast.success('创建成功');
    }
    visible.value = false;
    fetchData(pagination.current);
  } catch (error: unknown) {
    // 表单验证错误
    if (error && typeof error === 'object' && 'name' in error && error.name === 'FormValidateError') {
      return;
    }
    toast.error(formData.id ? '更新失败' : '创建失败');
  } finally {
    submitLoading.value = false;
  }
};

// 取消表单
const handleCancel = () => {
  visible.value = false;
  Object.keys(formErrors).forEach((key) => delete formErrors[key]);
  formData.id = undefined;
  formData.name = '';
  formData.host = '';
  formData.port = 22;
  formData.username = '';
  formData.password = '';
  formData.authType = 'password';
  formData.keyFile = '';
  formData.keyPassphrase = '';
  keyFileList.value = [];
  keyFileName.value = '';
  showFormPassword.value = false;
  showKeyPassphrase.value = false;
};

const handleFormOpenChange = (open: boolean) => {
  if (!open) handleCancel();
};

// 文件列表相关
const fileListVisible = ref(false);
const fileListLoading = ref(false);
const loadingMore = ref(false);
const serverFileList = ref<FileInfo[]>([]);
const currentPath = ref('.');
const currentPage = ref(1);
const pageSize = ref(100);
const totalFiles = ref(0);
const hasMore = ref(false);
const fileListContentRef = ref<HTMLElement>();

const canNavigateUp = computed(() => {
  const trimmed = currentPath.value.trim();
  return trimmed !== '/' && trimmed !== '';
});

const getParentPath = (rawPath: string): string => {
  const trimmed = rawPath.trim();
  if (!trimmed || trimmed === '/') return '/';
  if (trimmed === '.') return '..';
  const normalized = trimmed.replace(/\/+$/, '') || '/';
  if (normalized === '/') return '/';
  const idx = normalized.lastIndexOf('/');
  if (idx < 0) return '.';
  if (idx === 0) return '/';
  return normalized.slice(0, idx);
};

// 获取文件列表（重置列表）
const fetchFileList = async (path: string, fallbackPath?: string) => {
  if (!currentTerminal.value) return;

  const targetPath = path.trim() || '.';
  fileListLoading.value = true;
  currentPage.value = 1;

  try {
    const res = await terminalApi.getFileList(currentTerminal.value.id, targetPath, 1, pageSize.value);

    serverFileList.value = res.data.data || [];
    totalFiles.value = res.data.total || 0;
    hasMore.value = res.data.hasMore || false;
    currentPage.value = res.data.page || 1;
    if (res.data.currentPath) {
      currentPath.value = res.data.currentPath;
    } else {
      currentPath.value = targetPath;
    }
  } catch (error) {
    if (!axios.isAxiosError(error)) {
      toast.error('获取文件列表失败');
    }
    if (fallbackPath !== undefined) {
      currentPath.value = fallbackPath;
    } else {
      serverFileList.value = [];
      totalFiles.value = 0;
      hasMore.value = false;
    }
  } finally {
    fileListLoading.value = false;
  }
};

// 加载更多文件
const loadMoreFiles = async () => {
  if (!currentTerminal.value || !hasMore.value || loadingMore.value) return;

  loadingMore.value = true;
  const nextPage = currentPage.value + 1;

  try {
    const res = await terminalApi.getFileList(currentTerminal.value.id, currentPath.value, nextPage, pageSize.value);

    // 追加新数据到现有列表
    serverFileList.value.push(...(res.data.data || []));
    hasMore.value = res.data.hasMore || false;
    currentPage.value = res.data.page || nextPage;
  } catch (error) {
    if (!axios.isAxiosError(error)) {
      toast.error('加载更多文件失败');
    }
  } finally {
    loadingMore.value = false;
  }
};

// 处理滚动事件
const handleScroll = (event: Event) => {
  const target = event.target as HTMLElement;
  const { scrollTop, scrollHeight, clientHeight } = target;

  // 当滚动到底部附近时（距离底部50px以内）触发加载更多
  if (scrollHeight - scrollTop - clientHeight < 50) {
    loadMoreFiles();
  }
};

// 处理文件点击
const handleFileClick = (file: FileInfo) => {
  if (file.isDir) {
    const prevPath = currentPath.value;
    currentPath.value = file.path;
    fetchFileList(file.path, prevPath);
  }
};

// 处理路径变化
const handlePathChange = () => {
  fetchFileList(currentPath.value);
};

// 返回上级目录
const handleNavigateUp = () => {
  if (!canNavigateUp.value) return;
  const prevPath = currentPath.value;
  const parentPath = getParentPath(prevPath);
  currentPath.value = parentPath;
  fetchFileList(parentPath, prevPath);
};

// 打开文件列表对话框
const handleDownload = async (record: TerminalInfo) => {
  currentTerminal.value = record;
  currentPath.value = '.';
  setMinimizedFileBrowser(false);
  fileListVisible.value = true;
  await fetchFileList('.');
};

const getFileDownloadButtonLabel = (file: FileInfo): string => {
  if (!currentTerminal.value) return '下载';
  const task = getActiveDownloadTask(currentTerminal.value.id, file.path);
  if (!task) return '下载';
  return task.progress > 0 ? `${task.progress}%` : '下载中';
};

// 下载文件（委托给统一传输管理器，后台并发执行）
const handleDownloadFile = (file: FileInfo) => {
  if (!currentTerminal.value) return;
  startDownload(
    {
      id: currentTerminal.value.id,
      name: currentTerminal.value.name,
      host: currentTerminal.value.host,
    },
    file.path,
    {
      fileName: file.name,
      fileSize: file.size,
    },
  );
};

// 最小化文件列表对话框（保留当前服务器与目录状态，下载继续运行）
const minimizeFileBrowserDialog = () => {
  fileListVisible.value = false;
  setMinimizedFileBrowser(true);
};

// 恢复文件列表对话框
const restoreFileBrowserDialog = () => {
  setMinimizedFileBrowser(false);
  if (!currentTerminal.value) return;
  fileListVisible.value = true;
};

// 关闭文件列表对话框（不中断进行中的下载）
const handleFileListClose = () => {
  fileListVisible.value = false;
  setMinimizedFileBrowser(false);
  if (activeDownloadCount.value > 0) {
    toast.info('下载任务仍在后台继续，可在右下角传输管理器查看进度');
  }
};

const handleFileListOpenChange = (open: boolean) => {
  if (!open) handleFileListClose();
};

let unregisterRestoreHandlers: (() => void) | null = null;

onMounted(() => {
  unregisterRestoreHandlers = registerRestoreHandlers({
    onRestoreUpload: restoreUploadDialog,
    onRestoreFileBrowser: restoreFileBrowserDialog,
  });
});

// 组件卸载时注销恢复回调并重置挂起窗口标记（保留后台传输任务继续执行）
onBeforeUnmount(() => {
  unregisterRestoreHandlers?.();
  unregisterRestoreHandlers = null;
  setMinimizedUpload(false);
  setMinimizedFileBrowser(false);
});

// 初始加载数据
fetchData();
</script>
