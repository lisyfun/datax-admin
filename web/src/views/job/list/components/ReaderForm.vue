<template>
  <div class="space-y-5">
    <!-- 连接信息 -->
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
            <SelectItem value="mysqlreader">MySQL</SelectItem>
            <SelectItem value="postgresqlreader">PostgreSQL</SelectItem>
            <SelectItem value="sqlserverreader">SQLServer</SelectItem>
            <SelectItem value="oraclereader">Oracle</SelectItem>
          </SelectContent>
        </Select>
      </div>

      <div class="grid gap-4 sm:grid-cols-[1fr_140px]">
        <div class="space-y-2">
          <Label for="reader-host">主机地址 <span class="text-destructive">*</span></Label>
          <Input
            id="reader-host"
            v-model="modelValue.parameter.host"
            placeholder="例如：127.0.0.1"
            class="font-mono text-xs"
          />
        </div>

        <div class="space-y-2">
          <Label for="reader-port">端口 <span class="text-destructive">*</span></Label>
          <Input
            id="reader-port"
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
        :class="modelValue.name === 'postgresqlreader' ? 'sm:grid-cols-2' : ''"
      >
        <div class="space-y-2">
          <Label for="reader-database">数据库 <span class="text-destructive">*</span></Label>
          <Input
            id="reader-database"
            v-model="modelValue.parameter.database"
            placeholder="请输入数据库名"
            class="font-mono text-xs"
          />
        </div>

        <div v-if="modelValue.name === 'postgresqlreader'" class="space-y-2">
          <Label for="reader-schema">Schema</Label>
          <Input
            id="reader-schema"
            v-model="modelValue.parameter.schema"
            placeholder="默认为 public"
            class="font-mono text-xs"
          />
        </div>
      </div>

      <div class="grid gap-4 sm:grid-cols-2">
        <div class="space-y-2">
          <Label for="reader-username">用户名 <span class="text-destructive">*</span></Label>
          <Input
            id="reader-username"
            v-model="modelValue.parameter.username"
            placeholder="请输入用户名"
          />
        </div>

        <div class="space-y-2">
          <Label for="reader-password">密码 <span class="text-destructive">*</span></Label>
          <div class="relative">
            <Input
              id="reader-password"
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

    <!-- 抽取配置 -->
    <section class="space-y-4 border-t border-border/70 pt-4">
      <h4 class="text-xs font-semibold tracking-wider text-muted-foreground uppercase">
        抽取配置
      </h4>

      <div class="grid gap-4 sm:grid-cols-[1fr_160px]">
        <div class="space-y-2">
          <Label for="reader-table">表名 <span class="text-destructive">*</span></Label>
          <Input
            id="reader-table"
            v-model="modelValue.parameter.table"
            placeholder="请输入源表名"
            class="font-mono text-xs"
          />
        </div>

        <div class="space-y-2">
          <Label for="reader-batch-size">批量大小</Label>
          <Input
            id="reader-batch-size"
            type="number"
            class="font-mono tabular-nums"
            :model-value="modelValue.parameter.batchSize"
            min="1"
            max="100000"
            step="1000"
            placeholder="20000"
            @update:model-value="(value) => (modelValue.parameter.batchSize = toNumber(value))"
          />
        </div>
      </div>

      <div class="space-y-2">
        <Label for="reader-columns">字段列表</Label>
        <Input
          id="reader-columns"
          :model-value="modelValue.parameter.columns?.join(',')"
          placeholder="多个字段用逗号分隔，例如：id,name,created_at"
          class="font-mono text-xs"
          @update:model-value="(value) => handleColumnChange(String(value))"
        />
      </div>

      <div class="space-y-2">
        <Label for="reader-where">Where 条件</Label>
        <Input
          id="reader-where"
          v-model="modelValue.parameter.where"
          placeholder="例如：status = 1"
          class="font-mono text-xs"
        />
      </div>

      <div class="space-y-2">
        <Label for="reader-select-sql">自定义查询 SQL</Label>
        <Textarea
          id="reader-select-sql"
          v-model="modelValue.parameter.selectSql"
          placeholder="如不填写将根据字段列表与 Where 条件自动生成查询语句"
          :rows="4"
          class="font-mono text-xs leading-relaxed"
        />
      </div>
    </section>
  </div>
</template>

<script lang="ts" setup>
import { ref, watch } from 'vue';
import { Eye, EyeOff } from '@lucide/vue';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Textarea } from '@/components/ui/textarea';
import { Label } from '@/components/ui/label';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';

interface ReaderConfig {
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
    selectSql?: string;
    where?: string;
    batchSize?: number;
  };
}

const props = defineProps<{
  modelValue: ReaderConfig;
}>();

const emit = defineEmits<{
  (e: 'update:modelValue', value: ReaderConfig): void;
}>();

const showPassword = ref(false);

const setName = (value: unknown) => {
  props.modelValue.name = String(value);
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

    // 分割字段并处理每个字段
    return columnsStr.split(',')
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

// 监听 selectSql 变化
watch(
  () => props.modelValue.parameter.selectSql,
  (newSql) => {
    if (newSql) {
      const columns = extractColumnsFromSql(newSql);
      if (columns.length > 0) {
        const newValue = { ...props.modelValue };
        newValue.parameter.columns = columns;
        emit('update:modelValue', newValue);
      }
    }
  }
);
</script>
