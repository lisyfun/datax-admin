<template>
  <div class="w-full">
    <template v-if="!value || typeof value !== 'object'">
      <Input
        :model-value="String(value ?? '')"
        placeholder="请输入值"
        class="font-mono text-xs"
        @update:model-value="(val) => $emit('update', { path: [], value: val })"
      />
    </template>

    <template v-else-if="Array.isArray(value)">
      <div class="flex flex-col gap-2 py-1.5">
        <div
          v-for="(item, index) in value"
          :key="index"
          class="flex items-center gap-2 rounded-none transition-colors"
        >
          <span class="w-5 shrink-0 text-right font-mono text-[11px] text-muted-foreground tabular-nums">
            {{ index }}
          </span>
          <div class="min-w-0 flex-1">
            <JsonForm
              :value="item"
              :path="[...currentPath, String(index)]"
              @update="({ value: val }) => handleArrayUpdate(index, val)"
            />
          </div>
          <Button
            type="button"
            variant="ghost"
            size="icon-sm"
            class="shrink-0 text-destructive hover:bg-destructive/10 hover:text-destructive"
            @click="handleArrayDelete(index)"
          >
            <Trash2 class="size-3.5" />
          </Button>
        </div>
        <Button
          type="button"
          variant="outline"
          size="sm"
          class="w-full border-dashed"
          @click="handleArrayAdd"
        >
          <Plus class="size-3.5" />
          添加项
        </Button>
      </div>
    </template>

    <template v-else>
      <div class="py-1.5">
        <div
          v-for="(val, key) in value"
          :key="key"
          class="mb-3 border-l border-border-strong/60 pl-3.5 last:mb-0"
        >
          <div class="mb-1 font-mono text-xs font-medium text-muted-foreground">{{ key }}</div>
          <div class="flex flex-col gap-2">
            <JsonForm
              :value="val"
              :path="[...currentPath, String(key)]"
              @update="({ value: newVal }) => handleObjectUpdate(String(key), newVal)"
            />
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<script lang="ts" setup>
import { Plus, Trash2 } from '@lucide/vue';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';

interface JsonFormProps {
  value: any;
  path?: string[];
}

const props = defineProps<JsonFormProps>();

const emit = defineEmits<{
  (e: 'update', payload: { path: string[], value: any }): void;
}>();

const currentPath = props.path || [];

const handleArrayUpdate = (index: number, value: any) => {
  const newArray = [...(props.value as any[])];
  newArray[index] = value;
  emit('update', { path: currentPath, value: newArray });
};

const handleArrayDelete = (index: number) => {
  const newArray = [...(props.value as any[])];
  newArray.splice(index, 1);
  emit('update', { path: currentPath, value: newArray });
};

const handleArrayAdd = () => {
  const array = props.value as any[];
  const newArray = [...array];
  newArray.push(typeof array[0] === 'object' ? {} : '');
  emit('update', { path: currentPath, value: newArray });
};

const handleObjectUpdate = (key: string, value: any) => {
  const newObject = { ...props.value };
  newObject[key] = value;
  emit('update', { path: currentPath, value: newObject });
};
</script>
