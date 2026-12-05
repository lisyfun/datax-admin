<template>
  <div class="space-y-5">
    <!-- 连接配置 -->
    <section class="space-y-4">
      <h4 class="text-xs font-semibold tracking-wider text-muted-foreground uppercase">
        连接配置
      </h4>

      <div class="space-y-2">
        <Label>数据源类型 <span class="text-destructive">*</span></Label>
        <Select :model-value="modelValue.name" @update:model-value="setName">
          <SelectTrigger class="w-full">
            <SelectValue placeholder="请选择数据源类型" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="mysqlwriter">MySQL</SelectItem>
            <SelectItem value="postgresqlwriter">PostgreSQL</SelectItem>
            <SelectItem value="sqlserverwriter">SQLServer</SelectItem>
            <SelectItem value="oraclewriter">Oracle</SelectItem>
          </SelectContent>
        </Select>
      </div>

      <div class="grid gap-4 sm:grid-cols-[1fr_140px]">
        <div class="space-y-2">
          <Label for="writer-host">主机地址 <span class="text-destructive">*</span></Label>
          <Input
            id="writer-host"
            v-model="modelValue.parameter.host"
            placeholder="例如：127.0.0.1"
            class="font-mono text-xs"
          />
        </div>

        <div class="space-y-2">
          <Label for="writer-port">端口 <span class="text-destructive">*</span></Label>
          <Input
            id="writer-port"
            type="number"
            class="font-mono tabular-nums"
            :model-value="modelValue.parameter.port"
            min="1"
            max="65535"
            placeholder="3306"
            @update:model-value="(value) => (modelValue.parameter.port = toNumber(value))"
          />
        </div>
      </div>

      <div
        class="grid gap-4"
        :class="modelValue.name === 'postgresqlwriter' ? 'sm:grid-cols-2' : ''"
      >
        <div class="space-y-2">
          <Label for="writer-database">数据库 <span class="text-destructive">*</span></Label>
          <Input
            id="writer-database"
            v-model="modelValue.parameter.database"
            placeholder="请输入数据库名"
            class="font-mono text-xs"
          />
        </div>

        <div v-if="modelValue.name === 'postgresqlwriter'" class="space-y-2">
          <Label for="writer-schema">Schema</Label>
          <Input
            id="writer-schema"
            v-model="modelValue.parameter.schema"
            placeholder="默认为 public"
            class="font-mono text-xs"
          />
        </div>
      </div>

      <div class="grid gap-4 sm:grid-cols-2">
        <div class="space-y-2">
          <Label for="writer-username">用户名 <span class="text-destructive">*</span></Label>
          <Input
            id="writer-username"
            v-model="modelValue.parameter.username"
            placeholder="请输入用户名"
          />
        </div>

        <div class="space-y-2">
          <Label for="writer-password">密码 <span class="text-destructive">*</span></Label>
          <div class="relative">
            <Input
              id="writer-password"
              v-model="modelValue.parameter.password"
              :type="showPassword ? 'text' : 'password'"
              placeholder="请输入密码"
              class="pr-10"
            />
            <Button
              type="button"
              variant="ghost"
              size="icon-sm"
              class="absolute top-1/2 right-1 -translate-y-1/2"
              :aria-label="showPassword ? '隐藏密码' : '显示密码'"
              @click="showPassword = !showPassword"
            >
              <EyeOff v-if="showPassword" class="size-4" />
              <Eye v-else class="size-4" />
            </Button>
          </div>
        </div>
      </div>
    </section>

    <!-- 写入配置 -->
    <section class="space-y-4 border-t border-border/70 pt-4">
      <h4 class="text-xs font-semibold tracking-wider text-muted-foreground uppercase">
        写入配置
      </h4>

      <div class="grid gap-4 sm:grid-cols-[1fr_140px_140px]">
        <div class="space-y-2">
          <Label for="writer-table">目标表名 <span class="text-destructive">*</span></Label>
          <Input
            id="writer-table"
            v-model="modelValue.parameter.table"
            placeholder="请输入目标表名"
            class="font-mono text-xs"
          />
        </div>

        <div class="space-y-2">
          <Label>写入模式</Label>
          <Select :model-value="modelValue.parameter.writeMode" @update:model-value="setWriteMode">
            <SelectTrigger class="w-full font-mono text-xs">
              <SelectValue placeholder="写入模式" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="insert">insert</SelectItem>
              <SelectItem value="replace">replace</SelectItem>
              <SelectItem value="update">update</SelectItem>
            </SelectContent>
          </Select>
        </div>

        <div class="space-y-2">
          <Label for="writer-batch-size">批量大小</Label>
          <Input
            id="writer-batch-size"
            type="number"
            class="font-mono tabular-nums"
            :model-value="modelValue.parameter.batchSize"
            min="1"
            max="100000"
            step="1000"
            placeholder="10000"
            @update:model-value="(value) => (modelValue.parameter.batchSize = toNumber(value))"
          />
        </div>
      </div>

      <div class="space-y-2">
        <Label for="writer-columns">目标字段</Label>
        <Input
          id="writer-columns"
          :model-value="modelValue.parameter.columns?.join(',')"
          placeholder="多个字段用逗号分隔，例如：id,name,created_at"
          class="font-mono text-xs"
          @update:model-value="(value) => handleColumnChange(String(value))"
        />
      </div>

      <div class="space-y-2">
        <Label>前置 SQL</Label>
        <div class="space-y-2">
          <div
            v-for="(sql, index) in (modelValue.parameter.preSql || [])"
            :key="index"
            class="flex items-start gap-2"
          >
            <Textarea
              :model-value="sql"
              placeholder="例如：DELETE FROM target_table WHERE dt = '${bizdate}'"
              :rows="2"
              class="flex-1 font-mono text-xs"
              @update:model-value="(value) => handlePreSqlItemChange(index, String(value))"
            />
            <Button
              type="button"
              variant="ghost"
              size="icon-sm"
              class="mt-0.5 shrink-0 text-destructive hover:bg-destructive/10 hover:text-destructive"
              @click="removePreSql(index)"
            >
              <Trash2 class="size-3.5" />
            </Button>
          </div>
          <Button
            type="button"
            variant="outline"
            size="sm"
            class="w-full border-dashed"
            @click="addPreSql"
          >
            <Plus class="size-3.5" />
            添加前置 SQL
          </Button>
        </div>
      </div>

      <div class="space-y-2">
        <Label>后置 SQL</Label>
        <div class="space-y-2">
          <div
            v-for="(sql, index) in (modelValue.parameter.postSql || [])"
            :key="index"
            class="flex items-start gap-2"
          >
            <Textarea
              :model-value="sql"
              placeholder="例如：ANALYZE TABLE target_table"
              :rows="2"
              class="flex-1 font-mono text-xs"
              @update:model-value="(value) => handlePostSqlItemChange(index, String(value))"
            />
            <Button
              type="button"
              variant="ghost"
              size="icon-sm"
              class="mt-0.5 shrink-0 text-destructive hover:bg-destructive/10 hover:text-destructive"
              @click="removePostSql(index)"
            >
              <Trash2 class="size-3.5" />
            </Button>
          </div>
          <Button
            type="button"
            variant="outline"
            size="sm"
            class="w-full border-dashed"
            @click="addPostSql"
          >
            <Plus class="size-3.5" />
            添加后置 SQL
          </Button>
        </div>
      </div>
    </section>
  </div>
</template>

<script lang="ts" setup>
import { ref } from 'vue';
import { Eye, EyeOff, Plus, Trash2 } from '@lucide/vue';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Textarea } from '@/components/ui/textarea';
import { Label } from '@/components/ui/label';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';

interface WriterConfig {
  name: string;
  parameter: {
    username: string;
    password: string;
    host: string;
    port: number;
    database: string;
    schema?: string;
    table: string;
    columns: string[];
    writeMode: 'insert' | 'replace' | 'update';
    batchSize?: number;
    preSql?: string[];
    postSql?: string[];
  };
}

const props = defineProps<{
  modelValue: WriterConfig;
}>();

const emit = defineEmits<{
  (e: 'update:modelValue', value: WriterConfig): void;
}>();

const showPassword = ref(false);

const setName = (value: unknown) => {
  props.modelValue.name = String(value);
};

const setWriteMode = (value: unknown) => {
  props.modelValue.parameter.writeMode = value as WriterConfig['parameter']['writeMode'];
};

const toNumber = (value: string | number): number => {
  const num = typeof value === 'number' ? value : Number(value);
  return Number.isFinite(num) ? num : 0;
};

const handleColumnChange = (val: string) => {
  const newValue = { ...props.modelValue };
  newValue.parameter.columns = val.split(',').map(item => item.trim()).filter(Boolean);
  emit('update:modelValue', newValue);
};

// PreSQL handlers
const addPreSql = () => {
  const newValue = { ...props.modelValue };
  if (!newValue.parameter.preSql) {
    newValue.parameter.preSql = [];
  }
  newValue.parameter.preSql.push('');
  emit('update:modelValue', newValue);
};

const removePreSql = (index: number) => {
  const newValue = { ...props.modelValue };
  if (newValue.parameter.preSql) {
    newValue.parameter.preSql.splice(index, 1);
    emit('update:modelValue', newValue);
  }
};

const handlePreSqlItemChange = (index: number, val: string) => {
  const newValue = { ...props.modelValue };
  if (newValue.parameter.preSql) {
    newValue.parameter.preSql[index] = val;
    emit('update:modelValue', newValue);
  }
};

// PostSQL handlers
const addPostSql = () => {
  const newValue = { ...props.modelValue };
  if (!newValue.parameter.postSql) {
    newValue.parameter.postSql = [];
  }
  newValue.parameter.postSql.push('');
  emit('update:modelValue', newValue);
};

const removePostSql = (index: number) => {
  const newValue = { ...props.modelValue };
  if (newValue.parameter.postSql) {
    newValue.parameter.postSql.splice(index, 1);
    emit('update:modelValue', newValue);
  }
};

const handlePostSqlItemChange = (index: number, val: string) => {
  const newValue = { ...props.modelValue };
  if (newValue.parameter.postSql) {
    newValue.parameter.postSql[index] = val;
    emit('update:modelValue', newValue);
  }
};
</script>
