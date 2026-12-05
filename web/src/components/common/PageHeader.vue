<script setup lang="ts">
withDefaults(
  defineProps<{
    title: string
    description?: string
    bordered?: boolean
  }>(),
  {
    bordered: true,
  }
)
</script>

<template>
  <div
    class="flex shrink-0 flex-col gap-2.5 sm:flex-row sm:items-end sm:justify-between"
    :class="bordered && 'border-b border-border/70 pb-3.5'"
  >
    <div class="min-w-0 space-y-0.5">
      <div class="flex flex-wrap items-center gap-2.5">
        <h1 class="text-xl leading-tight font-semibold tracking-tight text-foreground sm:text-[21px]">
          {{ title }}
        </h1>
        <slot name="badge" />
      </div>
      <p v-if="description" class="max-w-2xl text-[13px] leading-relaxed text-muted-foreground">
        {{ description }}
      </p>
    </div>
    <div v-if="$slots.actions" class="flex shrink-0 flex-wrap items-center gap-2">
      <slot name="actions" />
    </div>
  </div>
</template>
