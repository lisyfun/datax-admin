<template>
  <Dialog v-model:open="modelVisible">
    <DialogContent class="flex max-h-[86dvh] flex-col gap-0 overflow-hidden p-0 sm:max-w-[700px]">
      <DialogHeader class="shrink-0 border-b border-border-strong/75 bg-table-header px-6 py-4 pr-12">
        <DialogTitle>生成 Cron 表达式</DialogTitle>
        <DialogDescription>按秒、分、时、日、月、周配置调度周期，或直接选择常用预设</DialogDescription>
      </DialogHeader>

      <div class="min-h-0 flex-1 space-y-5 overflow-y-auto px-6 py-5">
        <!-- 表达式预览与常用预设 -->
        <div class="space-y-3 rounded-none border border-border-strong/80 bg-surface-subtle p-4">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <span class="text-xs font-medium text-muted-foreground">表达式预览</span>
            <div class="flex flex-wrap items-center gap-1.5">
              <Button
                v-for="preset in cronPresets"
                :key="preset.label"
                type="button"
                variant="outline"
                size="xs"
                @click="applyPreset(preset.config)"
              >
                {{ preset.label }}
              </Button>
            </div>
          </div>

          <div
            class="rounded-none border border-border-strong/75 bg-background px-4 py-2.5 text-center font-mono text-lg font-bold tracking-wider text-foreground tabular-nums"
          >
            {{ cronExpression }}
          </div>

          <div class="grid grid-cols-6 gap-1.5">
            <div
              v-for="slot in cronSlots"
              :key="slot.label"
              class="flex flex-col items-center rounded-none border border-border-strong/60 bg-background/80 px-1.5 py-1.5"
            >
              <span class="text-[10px] text-muted-foreground">{{ slot.label }}</span>
              <span
                class="max-w-full truncate font-mono text-xs font-medium text-foreground tabular-nums"
                :title="slot.value"
              >
                {{ slot.value }}
              </span>
            </div>
          </div>
        </div>

        <Tabs default-value="second" class="gap-3">
          <TabsList class="grid w-full grid-cols-3 sm:grid-cols-6">
            <TabsTrigger value="second">秒</TabsTrigger>
            <TabsTrigger value="minute">分</TabsTrigger>
            <TabsTrigger value="hour">时</TabsTrigger>
            <TabsTrigger value="day">日</TabsTrigger>
            <TabsTrigger value="month">月</TabsTrigger>
            <TabsTrigger value="week">周</TabsTrigger>
          </TabsList>

          <!-- 秒 -->
          <TabsContent value="second">
            <div class="rounded-none border border-border-strong/80 bg-surface-subtle/50 p-3">
              <RadioGroup
                :model-value="cronForm.second.type"
                class="gap-2"
                @update:model-value="(value) => setFieldType(cronForm.second, value)"
              >
                <div
                  class="flex items-start gap-3 rounded-none border p-2.5 transition-colors"
                  :class="rowActiveClass(cronForm.second.type === '*')"
                >
                  <RadioGroupItem id="cron-second-all" value="*" class="mt-0.5" />
                  <div class="space-y-0.5">
                    <Label for="cron-second-all" class="font-medium">每秒</Label>
                    <p class="text-xs text-muted-foreground">每秒钟触发一次</p>
                  </div>
                </div>
                <div
                  class="flex items-start gap-3 rounded-none border p-2.5 transition-colors"
                  :class="rowActiveClass(cronForm.second.type === 'cycle')"
                >
                  <RadioGroupItem id="cron-second-cycle" value="cycle" class="mt-0.5" />
                  <div class="flex-1 space-y-1.5">
                    <Label for="cron-second-cycle" class="font-medium">周期</Label>
                    <div class="flex flex-wrap items-center gap-1.5 text-xs text-muted-foreground">
                      从
                      <Input
                        type="number"
                        class="h-7 w-16 text-center font-mono text-xs tabular-nums"
                        :model-value="cronForm.second.start"
                        min="0"
                        max="59"
                        @update:model-value="(value) => (cronForm.second.start = toNumber(value))"
                      />
                      秒开始，每
                      <Input
                        type="number"
                        class="h-7 w-16 text-center font-mono text-xs tabular-nums"
                        :model-value="cronForm.second.interval"
                        min="1"
                        max="59"
                        @update:model-value="(value) => (cronForm.second.interval = toNumber(value))"
                      />
                      秒执行一次
                    </div>
                  </div>
                </div>
                <div
                  class="flex items-start gap-3 rounded-none border p-2.5 transition-colors"
                  :class="rowActiveClass(cronForm.second.type === '-')"
                >
                  <RadioGroupItem id="cron-second-range" value="-" class="mt-0.5" />
                  <div class="flex-1 space-y-1.5">
                    <Label for="cron-second-range" class="font-medium">区间</Label>
                    <div class="flex flex-wrap items-center gap-1.5 text-xs text-muted-foreground">
                      从
                      <Input
                        type="number"
                        class="h-7 w-16 text-center font-mono text-xs tabular-nums"
                        :model-value="cronForm.second.from"
                        min="0"
                        max="59"
                        @update:model-value="(value) => (cronForm.second.from = toNumber(value))"
                      />
                      到
                      <Input
                        type="number"
                        class="h-7 w-16 text-center font-mono text-xs tabular-nums"
                        :model-value="cronForm.second.to"
                        min="0"
                        max="59"
                        @update:model-value="(value) => (cronForm.second.to = toNumber(value))"
                      />
                      秒之间的每秒钟触发
                    </div>
                  </div>
                </div>
                <div
                  class="flex items-start gap-3 rounded-none border p-2.5 transition-colors"
                  :class="rowActiveClass(cronForm.second.type === '/')"
                >
                  <RadioGroupItem id="cron-second-specify" value="/" class="mt-0.5" />
                  <div class="flex-1 space-y-1.5">
                    <Label for="cron-second-specify" class="font-medium">指定</Label>
                    <div class="grid max-h-36 grid-cols-6 gap-x-2 gap-y-1.5 overflow-y-auto pt-0.5 sm:grid-cols-10">
                      <div v-for="i in 60" :key="i - 1" class="flex items-center gap-1.5">
                        <Checkbox
                          :id="`cron-second-spec-${i - 1}`"
                          :model-value="cronForm.second.specify.includes(i - 1)"
                          @update:model-value="(checked) => toggleSpecify(cronForm.second, i - 1, checked === true)"
                        />
                        <Label
                          :for="`cron-second-spec-${i - 1}`"
                          class="font-mono text-xs font-normal tabular-nums"
                        >
                          {{ i - 1 }}秒
                        </Label>
                      </div>
                    </div>
                  </div>
                </div>
              </RadioGroup>
            </div>
          </TabsContent>

          <!-- 分 -->
          <TabsContent value="minute">
            <div class="rounded-none border border-border-strong/80 bg-surface-subtle/50 p-3">
              <RadioGroup
                :model-value="cronForm.minute.type"
                class="gap-2"
                @update:model-value="(value) => setFieldType(cronForm.minute, value)"
              >
                <div
                  class="flex items-start gap-3 rounded-none border p-2.5 transition-colors"
                  :class="rowActiveClass(cronForm.minute.type === '*')"
                >
                  <RadioGroupItem id="cron-minute-all" value="*" class="mt-0.5" />
                  <div class="space-y-0.5">
                    <Label for="cron-minute-all" class="font-medium">每分</Label>
                    <p class="text-xs text-muted-foreground">每分钟触发一次</p>
                  </div>
                </div>
                <div
                  class="flex items-start gap-3 rounded-none border p-2.5 transition-colors"
                  :class="rowActiveClass(cronForm.minute.type === 'cycle')"
                >
                  <RadioGroupItem id="cron-minute-cycle" value="cycle" class="mt-0.5" />
                  <div class="flex-1 space-y-1.5">
                    <Label for="cron-minute-cycle" class="font-medium">周期</Label>
                    <div class="flex flex-wrap items-center gap-1.5 text-xs text-muted-foreground">
                      从
                      <Input
                        type="number"
                        class="h-7 w-16 text-center font-mono text-xs tabular-nums"
                        :model-value="cronForm.minute.start"
                        min="0"
                        max="59"
                        @update:model-value="(value) => (cronForm.minute.start = toNumber(value))"
                      />
                      分开始，每
                      <Input
                        type="number"
                        class="h-7 w-16 text-center font-mono text-xs tabular-nums"
                        :model-value="cronForm.minute.interval"
                        min="1"
                        max="59"
                        @update:model-value="(value) => (cronForm.minute.interval = toNumber(value))"
                      />
                      分执行一次
                    </div>
                  </div>
                </div>
                <div
                  class="flex items-start gap-3 rounded-none border p-2.5 transition-colors"
                  :class="rowActiveClass(cronForm.minute.type === '-')"
                >
                  <RadioGroupItem id="cron-minute-range" value="-" class="mt-0.5" />
                  <div class="flex-1 space-y-1.5">
                    <Label for="cron-minute-range" class="font-medium">区间</Label>
                    <div class="flex flex-wrap items-center gap-1.5 text-xs text-muted-foreground">
                      从
                      <Input
                        type="number"
                        class="h-7 w-16 text-center font-mono text-xs tabular-nums"
                        :model-value="cronForm.minute.from"
                        min="0"
                        max="59"
                        @update:model-value="(value) => (cronForm.minute.from = toNumber(value))"
                      />
                      到
                      <Input
                        type="number"
                        class="h-7 w-16 text-center font-mono text-xs tabular-nums"
                        :model-value="cronForm.minute.to"
                        min="0"
                        max="59"
                        @update:model-value="(value) => (cronForm.minute.to = toNumber(value))"
                      />
                      分之间的每分钟触发
                    </div>
                  </div>
                </div>
                <div
                  class="flex items-start gap-3 rounded-none border p-2.5 transition-colors"
                  :class="rowActiveClass(cronForm.minute.type === '/')"
                >
                  <RadioGroupItem id="cron-minute-specify" value="/" class="mt-0.5" />
                  <div class="flex-1 space-y-1.5">
                    <Label for="cron-minute-specify" class="font-medium">指定</Label>
                    <div class="grid max-h-36 grid-cols-6 gap-x-2 gap-y-1.5 overflow-y-auto pt-0.5 sm:grid-cols-10">
                      <div v-for="i in 60" :key="i - 1" class="flex items-center gap-1.5">
                        <Checkbox
                          :id="`cron-minute-spec-${i - 1}`"
                          :model-value="cronForm.minute.specify.includes(i - 1)"
                          @update:model-value="(checked) => toggleSpecify(cronForm.minute, i - 1, checked === true)"
                        />
                        <Label
                          :for="`cron-minute-spec-${i - 1}`"
                          class="font-mono text-xs font-normal tabular-nums"
                        >
                          {{ i - 1 }}分
                        </Label>
                      </div>
                    </div>
                  </div>
                </div>
              </RadioGroup>
            </div>
          </TabsContent>

          <!-- 时 -->
          <TabsContent value="hour">
            <div class="rounded-none border border-border-strong/80 bg-surface-subtle/50 p-3">
              <RadioGroup
                :model-value="cronForm.hour.type"
                class="gap-2"
                @update:model-value="(value) => setFieldType(cronForm.hour, value)"
              >
                <div
                  class="flex items-start gap-3 rounded-none border p-2.5 transition-colors"
                  :class="rowActiveClass(cronForm.hour.type === '*')"
                >
                  <RadioGroupItem id="cron-hour-all" value="*" class="mt-0.5" />
                  <div class="space-y-0.5">
                    <Label for="cron-hour-all" class="font-medium">每小时</Label>
                    <p class="text-xs text-muted-foreground">每小时触发一次</p>
                  </div>
                </div>
                <div
                  class="flex items-start gap-3 rounded-none border p-2.5 transition-colors"
                  :class="rowActiveClass(cronForm.hour.type === 'cycle')"
                >
                  <RadioGroupItem id="cron-hour-cycle" value="cycle" class="mt-0.5" />
                  <div class="flex-1 space-y-1.5">
                    <Label for="cron-hour-cycle" class="font-medium">周期</Label>
                    <div class="flex flex-wrap items-center gap-1.5 text-xs text-muted-foreground">
                      从
                      <Input
                        type="number"
                        class="h-7 w-16 text-center font-mono text-xs tabular-nums"
                        :model-value="cronForm.hour.start"
                        min="0"
                        max="23"
                        @update:model-value="(value) => (cronForm.hour.start = toNumber(value))"
                      />
                      时开始，每
                      <Input
                        type="number"
                        class="h-7 w-16 text-center font-mono text-xs tabular-nums"
                        :model-value="cronForm.hour.interval"
                        min="1"
                        max="23"
                        @update:model-value="(value) => (cronForm.hour.interval = toNumber(value))"
                      />
                      小时执行一次
                    </div>
                  </div>
                </div>
                <div
                  class="flex items-start gap-3 rounded-none border p-2.5 transition-colors"
                  :class="rowActiveClass(cronForm.hour.type === '-')"
                >
                  <RadioGroupItem id="cron-hour-range" value="-" class="mt-0.5" />
                  <div class="flex-1 space-y-1.5">
                    <Label for="cron-hour-range" class="font-medium">区间</Label>
                    <div class="flex flex-wrap items-center gap-1.5 text-xs text-muted-foreground">
                      从
                      <Input
                        type="number"
                        class="h-7 w-16 text-center font-mono text-xs tabular-nums"
                        :model-value="cronForm.hour.from"
                        min="0"
                        max="23"
                        @update:model-value="(value) => (cronForm.hour.from = toNumber(value))"
                      />
                      到
                      <Input
                        type="number"
                        class="h-7 w-16 text-center font-mono text-xs tabular-nums"
                        :model-value="cronForm.hour.to"
                        min="0"
                        max="23"
                        @update:model-value="(value) => (cronForm.hour.to = toNumber(value))"
                      />
                      时之间的每小时触发
                    </div>
                  </div>
                </div>
                <div
                  class="flex items-start gap-3 rounded-none border p-2.5 transition-colors"
                  :class="rowActiveClass(cronForm.hour.type === '/')"
                >
                  <RadioGroupItem id="cron-hour-specify" value="/" class="mt-0.5" />
                  <div class="flex-1 space-y-1.5">
                    <Label for="cron-hour-specify" class="font-medium">指定</Label>
                    <div class="grid max-h-36 grid-cols-6 gap-x-2 gap-y-1.5 overflow-y-auto pt-0.5 sm:grid-cols-8">
                      <div v-for="i in 24" :key="i - 1" class="flex items-center gap-1.5">
                        <Checkbox
                          :id="`cron-hour-spec-${i - 1}`"
                          :model-value="cronForm.hour.specify.includes(i - 1)"
                          @update:model-value="(checked) => toggleSpecify(cronForm.hour, i - 1, checked === true)"
                        />
                        <Label
                          :for="`cron-hour-spec-${i - 1}`"
                          class="font-mono text-xs font-normal tabular-nums"
                        >
                          {{ i - 1 }}时
                        </Label>
                      </div>
                    </div>
                  </div>
                </div>
              </RadioGroup>
            </div>
          </TabsContent>

          <!-- 日 -->
          <TabsContent value="day">
            <div class="rounded-none border border-border-strong/80 bg-surface-subtle/50 p-3">
              <RadioGroup
                :model-value="cronForm.day.type"
                class="gap-2"
                @update:model-value="(value) => setFieldType(cronForm.day, value)"
              >
                <div
                  class="flex items-start gap-3 rounded-none border p-2.5 transition-colors"
                  :class="rowActiveClass(cronForm.day.type === '*')"
                >
                  <RadioGroupItem id="cron-day-all" value="*" class="mt-0.5" />
                  <div class="space-y-0.5">
                    <Label for="cron-day-all" class="font-medium">每日</Label>
                    <p class="text-xs text-muted-foreground">每天触发</p>
                  </div>
                </div>
                <div
                  class="flex items-start gap-3 rounded-none border p-2.5 transition-colors"
                  :class="rowActiveClass(cronForm.day.type === '?')"
                >
                  <RadioGroupItem id="cron-day-unspecified" value="?" class="mt-0.5" />
                  <div class="space-y-0.5">
                    <Label for="cron-day-unspecified" class="font-medium">不指定</Label>
                    <p class="text-xs text-muted-foreground">使用星期时必须选择此项</p>
                  </div>
                </div>
                <div
                  class="flex items-start gap-3 rounded-none border p-2.5 transition-colors"
                  :class="rowActiveClass(cronForm.day.type === 'L')"
                >
                  <RadioGroupItem id="cron-day-last" value="L" class="mt-0.5" />
                  <div class="space-y-0.5">
                    <Label for="cron-day-last" class="font-medium">最后一天</Label>
                    <p class="text-xs text-muted-foreground">每月最后一天触发</p>
                  </div>
                </div>
                <div
                  class="flex items-start gap-3 rounded-none border p-2.5 transition-colors"
                  :class="rowActiveClass(cronForm.day.type === 'W')"
                >
                  <RadioGroupItem id="cron-day-workday" value="W" class="mt-0.5" />
                  <div class="space-y-0.5">
                    <Label for="cron-day-workday" class="font-medium">工作日</Label>
                    <p class="text-xs text-muted-foreground">每月最近的工作日触发</p>
                  </div>
                </div>
                <div
                  class="flex items-start gap-3 rounded-none border p-2.5 transition-colors"
                  :class="rowActiveClass(cronForm.day.type === 'cycle')"
                >
                  <RadioGroupItem id="cron-day-cycle" value="cycle" class="mt-0.5" />
                  <div class="flex-1 space-y-1.5">
                    <Label for="cron-day-cycle" class="font-medium">周期</Label>
                    <div class="flex flex-wrap items-center gap-1.5 text-xs text-muted-foreground">
                      从
                      <Input
                        type="number"
                        class="h-7 w-16 text-center font-mono text-xs tabular-nums"
                        :model-value="cronForm.day.start"
                        min="1"
                        max="31"
                        @update:model-value="(value) => (cronForm.day.start = toNumber(value))"
                      />
                      日开始，每
                      <Input
                        type="number"
                        class="h-7 w-16 text-center font-mono text-xs tabular-nums"
                        :model-value="cronForm.day.interval"
                        min="1"
                        max="31"
                        @update:model-value="(value) => (cronForm.day.interval = toNumber(value))"
                      />
                      天执行一次
                    </div>
                  </div>
                </div>
                <div
                  class="flex items-start gap-3 rounded-none border p-2.5 transition-colors"
                  :class="rowActiveClass(cronForm.day.type === '-')"
                >
                  <RadioGroupItem id="cron-day-range" value="-" class="mt-0.5" />
                  <div class="flex-1 space-y-1.5">
                    <Label for="cron-day-range" class="font-medium">区间</Label>
                    <div class="flex flex-wrap items-center gap-1.5 text-xs text-muted-foreground">
                      从
                      <Input
                        type="number"
                        class="h-7 w-16 text-center font-mono text-xs tabular-nums"
                        :model-value="cronForm.day.from"
                        min="1"
                        max="31"
                        @update:model-value="(value) => (cronForm.day.from = toNumber(value))"
                      />
                      到
                      <Input
                        type="number"
                        class="h-7 w-16 text-center font-mono text-xs tabular-nums"
                        :model-value="cronForm.day.to"
                        min="1"
                        max="31"
                        @update:model-value="(value) => (cronForm.day.to = toNumber(value))"
                      />
                      日之间的每天触发
                    </div>
                  </div>
                </div>
                <div
                  class="flex items-start gap-3 rounded-none border p-2.5 transition-colors"
                  :class="rowActiveClass(cronForm.day.type === '/')"
                >
                  <RadioGroupItem id="cron-day-specify" value="/" class="mt-0.5" />
                  <div class="flex-1 space-y-1.5">
                    <Label for="cron-day-specify" class="font-medium">指定</Label>
                    <div class="grid max-h-36 grid-cols-6 gap-x-2 gap-y-1.5 overflow-y-auto pt-0.5 sm:grid-cols-8">
                      <div v-for="i in 31" :key="i" class="flex items-center gap-1.5">
                        <Checkbox
                          :id="`cron-day-spec-${i}`"
                          :model-value="cronForm.day.specify.includes(i)"
                          @update:model-value="(checked) => toggleSpecify(cronForm.day, i, checked === true)"
                        />
                        <Label
                          :for="`cron-day-spec-${i}`"
                          class="font-mono text-xs font-normal tabular-nums"
                        >
                          {{ i }}日
                        </Label>
                      </div>
                    </div>
                  </div>
                </div>
              </RadioGroup>
            </div>
          </TabsContent>

          <!-- 月 -->
          <TabsContent value="month">
            <div class="rounded-none border border-border-strong/80 bg-surface-subtle/50 p-3">
              <RadioGroup
                :model-value="cronForm.month.type"
                class="gap-2"
                @update:model-value="(value) => setFieldType(cronForm.month, value)"
              >
                <div
                  class="flex items-start gap-3 rounded-none border p-2.5 transition-colors"
                  :class="rowActiveClass(cronForm.month.type === '*')"
                >
                  <RadioGroupItem id="cron-month-all" value="*" class="mt-0.5" />
                  <div class="space-y-0.5">
                    <Label for="cron-month-all" class="font-medium">每月</Label>
                    <p class="text-xs text-muted-foreground">每月触发</p>
                  </div>
                </div>
                <div
                  class="flex items-start gap-3 rounded-none border p-2.5 transition-colors"
                  :class="rowActiveClass(cronForm.month.type === 'cycle')"
                >
                  <RadioGroupItem id="cron-month-cycle" value="cycle" class="mt-0.5" />
                  <div class="flex-1 space-y-1.5">
                    <Label for="cron-month-cycle" class="font-medium">周期</Label>
                    <div class="flex flex-wrap items-center gap-1.5 text-xs text-muted-foreground">
                      从
                      <Input
                        type="number"
                        class="h-7 w-16 text-center font-mono text-xs tabular-nums"
                        :model-value="cronForm.month.start"
                        min="1"
                        max="12"
                        @update:model-value="(value) => (cronForm.month.start = toNumber(value))"
                      />
                      月开始，每
                      <Input
                        type="number"
                        class="h-7 w-16 text-center font-mono text-xs tabular-nums"
                        :model-value="cronForm.month.interval"
                        min="1"
                        max="12"
                        @update:model-value="(value) => (cronForm.month.interval = toNumber(value))"
                      />
                      月执行一次
                    </div>
                  </div>
                </div>
                <div
                  class="flex items-start gap-3 rounded-none border p-2.5 transition-colors"
                  :class="rowActiveClass(cronForm.month.type === '-')"
                >
                  <RadioGroupItem id="cron-month-range" value="-" class="mt-0.5" />
                  <div class="flex-1 space-y-1.5">
                    <Label for="cron-month-range" class="font-medium">区间</Label>
                    <div class="flex flex-wrap items-center gap-1.5 text-xs text-muted-foreground">
                      从
                      <Input
                        type="number"
                        class="h-7 w-16 text-center font-mono text-xs tabular-nums"
                        :model-value="cronForm.month.from"
                        min="1"
                        max="12"
                        @update:model-value="(value) => (cronForm.month.from = toNumber(value))"
                      />
                      到
                      <Input
                        type="number"
                        class="h-7 w-16 text-center font-mono text-xs tabular-nums"
                        :model-value="cronForm.month.to"
                        min="1"
                        max="12"
                        @update:model-value="(value) => (cronForm.month.to = toNumber(value))"
                      />
                      月之间的每月触发
                    </div>
                  </div>
                </div>
                <div
                  class="flex items-start gap-3 rounded-none border p-2.5 transition-colors"
                  :class="rowActiveClass(cronForm.month.type === '/')"
                >
                  <RadioGroupItem id="cron-month-specify" value="/" class="mt-0.5" />
                  <div class="flex-1 space-y-1.5">
                    <Label for="cron-month-specify" class="font-medium">指定</Label>
                    <div class="grid max-h-36 grid-cols-4 gap-x-2 gap-y-1.5 overflow-y-auto pt-0.5 sm:grid-cols-6">
                      <div v-for="i in 12" :key="i" class="flex items-center gap-1.5">
                        <Checkbox
                          :id="`cron-month-spec-${i}`"
                          :model-value="cronForm.month.specify.includes(i)"
                          @update:model-value="(checked) => toggleSpecify(cronForm.month, i, checked === true)"
                        />
                        <Label
                          :for="`cron-month-spec-${i}`"
                          class="font-mono text-xs font-normal tabular-nums"
                        >
                          {{ i }}月
                        </Label>
                      </div>
                    </div>
                  </div>
                </div>
              </RadioGroup>
            </div>
          </TabsContent>

          <!-- 周 -->
          <TabsContent value="week">
            <div class="rounded-none border border-border-strong/80 bg-surface-subtle/50 p-3">
              <RadioGroup
                :model-value="cronForm.week.type"
                class="gap-2"
                @update:model-value="(value) => setFieldType(cronForm.week, value)"
              >
                <div
                  class="flex items-start gap-3 rounded-none border p-2.5 transition-colors"
                  :class="rowActiveClass(cronForm.week.type === '*')"
                >
                  <RadioGroupItem id="cron-week-all" value="*" class="mt-0.5" />
                  <div class="space-y-0.5">
                    <Label for="cron-week-all" class="font-medium">每周</Label>
                    <p class="text-xs text-muted-foreground">每周的每一天触发</p>
                  </div>
                </div>
                <div
                  class="flex items-start gap-3 rounded-none border p-2.5 transition-colors"
                  :class="rowActiveClass(cronForm.week.type === '?')"
                >
                  <RadioGroupItem id="cron-week-unspecified" value="?" class="mt-0.5" />
                  <div class="space-y-0.5">
                    <Label for="cron-week-unspecified" class="font-medium">不指定</Label>
                    <p class="text-xs text-muted-foreground">使用日期时必须选择此项</p>
                  </div>
                </div>
                <div
                  class="flex items-start gap-3 rounded-none border p-2.5 transition-colors"
                  :class="rowActiveClass(cronForm.week.type === 'L')"
                >
                  <RadioGroupItem id="cron-week-last" value="L" class="mt-0.5" />
                  <div class="space-y-0.5">
                    <Label for="cron-week-last" class="font-medium">最后一周</Label>
                    <p class="text-xs text-muted-foreground">每月最后一个星期几触发</p>
                  </div>
                </div>
                <div
                  class="flex items-start gap-3 rounded-none border p-2.5 transition-colors"
                  :class="rowActiveClass(cronForm.week.type === 'cycle')"
                >
                  <RadioGroupItem id="cron-week-cycle" value="cycle" class="mt-0.5" />
                  <div class="flex-1 space-y-1.5">
                    <Label for="cron-week-cycle" class="font-medium">周期</Label>
                    <div class="flex flex-wrap items-center gap-1.5 text-xs text-muted-foreground">
                      从星期
                      <Input
                        type="number"
                        class="h-7 w-16 text-center font-mono text-xs tabular-nums"
                        :model-value="cronForm.week.start"
                        min="1"
                        max="7"
                        @update:model-value="(value) => (cronForm.week.start = toNumber(value))"
                      />
                      开始，每隔
                      <Input
                        type="number"
                        class="h-7 w-16 text-center font-mono text-xs tabular-nums"
                        :model-value="cronForm.week.interval"
                        min="1"
                        max="7"
                        @update:model-value="(value) => (cronForm.week.interval = toNumber(value))"
                      />
                      天执行一次
                    </div>
                  </div>
                </div>
                <div
                  class="flex items-start gap-3 rounded-none border p-2.5 transition-colors"
                  :class="rowActiveClass(cronForm.week.type === '-')"
                >
                  <RadioGroupItem id="cron-week-range" value="-" class="mt-0.5" />
                  <div class="flex-1 space-y-1.5">
                    <Label for="cron-week-range" class="font-medium">区间</Label>
                    <div class="flex flex-wrap items-center gap-1.5 text-xs text-muted-foreground">
                      从星期
                      <Input
                        type="number"
                        class="h-7 w-16 text-center font-mono text-xs tabular-nums"
                        :model-value="cronForm.week.from"
                        min="1"
                        max="7"
                        @update:model-value="(value) => (cronForm.week.from = toNumber(value))"
                      />
                      到星期
                      <Input
                        type="number"
                        class="h-7 w-16 text-center font-mono text-xs tabular-nums"
                        :model-value="cronForm.week.to"
                        min="1"
                        max="7"
                        @update:model-value="(value) => (cronForm.week.to = toNumber(value))"
                      />
                      之间的每天触发
                    </div>
                  </div>
                </div>
                <div
                  class="flex items-start gap-3 rounded-none border p-2.5 transition-colors"
                  :class="rowActiveClass(cronForm.week.type === '/')"
                >
                  <RadioGroupItem id="cron-week-specify" value="/" class="mt-0.5" />
                  <div class="flex-1 space-y-1.5">
                    <Label for="cron-week-specify" class="font-medium">指定</Label>
                    <div class="grid max-h-36 grid-cols-4 gap-x-2 gap-y-1.5 overflow-y-auto pt-0.5 sm:grid-cols-7">
                      <div v-for="i in 7" :key="i" class="flex items-center gap-1.5">
                        <Checkbox
                          :id="`cron-week-spec-${i}`"
                          :model-value="cronForm.week.specify.includes(i)"
                          @update:model-value="(checked) => toggleSpecify(cronForm.week, i, checked === true)"
                        />
                        <Label :for="`cron-week-spec-${i}`" class="text-xs font-normal">
                          星期{{ ['日', '一', '二', '三', '四', '五', '六'][i % 7] }}
                        </Label>
                      </div>
                    </div>
                  </div>
                </div>
              </RadioGroup>
            </div>
          </TabsContent>
        </Tabs>
      </div>

      <DialogFooter class="m-0 shrink-0 px-6 py-3.5">
        <Button variant="outline" @click="handleCancel">取消</Button>
        <Button @click="handleSubmit">应用表达式</Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>

<script lang="ts" setup>
import { reactive, computed, watch } from 'vue';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Checkbox } from '@/components/ui/checkbox';
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';

const props = defineProps<{
  visible: boolean;
  expression: string;
}>();

const emit = defineEmits<{
  (e: 'update:visible', visible: boolean): void;
  (e: 'update:expression', expression: string): void;
}>();

interface CronField {
  type: '*' | '?' | '-' | '/' | 'L' | 'W' | 'cycle';
  start: number;
  interval: number;
  from: number;
  to: number;
  specify: number[];
}

interface CronForm {
  second: CronField;
  minute: CronField;
  hour: CronField;
  day: CronField;
  month: CronField;
  week: CronField;
}

const cronForm = reactive<CronForm>({
  second: { type: '*', start: 0, interval: 1, from: 0, to: 59, specify: [] },
  minute: { type: '*', start: 0, interval: 1, from: 0, to: 59, specify: [] },
  hour: { type: '*', start: 0, interval: 1, from: 0, to: 23, specify: [] },
  day: { type: '*', start: 1, interval: 1, from: 1, to: 31, specify: [] },
  month: { type: '*', start: 1, interval: 1, from: 1, to: 12, specify: [] },
  week: { type: '?', start: 1, interval: 1, from: 1, to: 7, specify: [] }
});

// 数字输入转换
const toNumber = (value: string | number): number => {
  const num = typeof value === 'number' ? value : Number(value);
  return Number.isFinite(num) ? num : 0;
};

// 更新字段类型
const setFieldType = (field: CronField, value: unknown) => {
  field.type = value as CronField['type'];
};

// 切换指定值
const toggleSpecify = (field: CronField, value: number, checked: boolean) => {
  if (checked) {
    if (!field.specify.includes(value)) {
      field.specify.push(value);
    }
  } else {
    const index = field.specify.indexOf(value);
    if (index !== -1) {
      field.specify.splice(index, 1);
    }
  }
};

// 生成Cron表达式
const generateCronExpression = (field: CronField): string => {
  switch (field.type) {
    case '*':
      return '*';
    case '?':
      return '?';
    case '-':
      return `${field.from}-${field.to}`;
    case '/':
      return field.specify.sort((a, b) => a - b).join(',');
    case 'L':
      return 'L';
    case 'W':
      return 'W';
    case 'cycle':
      return `${field.start}/${field.interval}`;
    default:
      return '*';
  }
};

const rowActiveClass = (active: boolean) =>
  active
    ? 'border-border-strong bg-card'
    : 'border-transparent hover:bg-muted/50';

const cronPresets: Array<{
  label: string;
  config: Partial<Record<keyof CronForm, Partial<CronField>>>;
}> = [
  {
    label: '每分钟',
    config: {
      second: { type: '/', specify: [0] },
      minute: { type: '*' },
      hour: { type: '*' },
      day: { type: '*' },
      month: { type: '*' },
      week: { type: '?' },
    },
  },
  {
    label: '每小时',
    config: {
      second: { type: '/', specify: [0] },
      minute: { type: '/', specify: [0] },
      hour: { type: '*' },
      day: { type: '*' },
      month: { type: '*' },
      week: { type: '?' },
    },
  },
  {
    label: '每天 00:00',
    config: {
      second: { type: '/', specify: [0] },
      minute: { type: '/', specify: [0] },
      hour: { type: '/', specify: [0] },
      day: { type: '*' },
      month: { type: '*' },
      week: { type: '?' },
    },
  },
  {
    label: '每周一 00:00',
    config: {
      second: { type: '/', specify: [0] },
      minute: { type: '/', specify: [0] },
      hour: { type: '/', specify: [0] },
      day: { type: '?' },
      month: { type: '*' },
      week: { type: '/', specify: [1] },
    },
  },
];

const applyPreset = (config: Partial<Record<keyof CronForm, Partial<CronField>>>) => {
  (Object.keys(config) as Array<keyof CronForm>).forEach((key) => {
    const patch = config[key];
    if (patch) {
      Object.assign(cronForm[key], {
        ...patch,
        specify: patch.specify ? [...patch.specify] : [],
      });
    }
  });
};

const cronExpression = computed(() => {
  const second = generateCronExpression(cronForm.second);
  const minute = generateCronExpression(cronForm.minute);
  const hour = generateCronExpression(cronForm.hour);
  let day = generateCronExpression(cronForm.day);
  const month = generateCronExpression(cronForm.month);
  let week = generateCronExpression(cronForm.week);

  if (week !== '?' && week !== '*') {
    day = '?';
  }
  else if (day !== '?' && day !== '*') {
    week = '?';
  }
  else if (day === '*' && week === '*') {
    week = '?';
  }

  return `${second} ${minute} ${hour} ${day} ${month} ${week}`;
});

const cronSlots = computed(() => {
  const parts = cronExpression.value.split(' ');
  const labels = ['秒', '分', '时', '日', '月', '周'];
  return labels.map((label, idx) => ({
    label,
    value: parts[idx] || '*',
  }));
});

// 监听日期和星期的变化，自动处理互斥关系
watch(() => cronForm.day.type, (newType) => {
  if (newType !== '?' && newType !== '*') {
    // 如果日期被指定了具体值，则星期必须设置为不指定
    cronForm.week.type = '?';
  }
});

watch(() => cronForm.week.type, (newType) => {
  if (newType !== '?' && newType !== '*') {
    // 如果星期被指定了具体值，则日期必须设置为不指定
    cronForm.day.type = '?';
  }
});

// 处理对话框
const handleCancel = () => {
  // 重置表单状态
  cronForm.second.type = '*';
  cronForm.minute.type = '*';
  cronForm.hour.type = '*';
  cronForm.day.type = '*';
  cronForm.month.type = '*';
  cronForm.week.type = '?';
  emit('update:visible', false);
};

const handleSubmit = () => {
  emit('update:expression', cronExpression.value);
  emit('update:visible', false);
};

// 处理visible的双向绑定
const modelVisible = computed({
  get: () => props.visible,
  set: (value) => {
    if (value) {
      emit('update:visible', true);
    } else {
      // 点击遮罩或关闭按钮时与取消行为一致
      handleCancel();
    }
  }
});
</script>
