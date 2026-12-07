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
    class="flex shrink-0 flex-col gap-3 sm:flex-row sm:items-end sm:justify-between"
    :class="bordered && 'border-b-2 border-border-strong pb-3.5'"
  >
    <div class="min-w-0 space-y-1">
      <div class="flex flex-wrap items-center gap-2.5">
        <span class="inline-block size-2.5 shrink-0 bg-industrial-signal" aria-hidden="true" />
        <h1 class="text-xl leading-none font-bold tracking-[-0.025em] uppercase text-foreground sm:text-[22px]">
          {{ title }}
        </h1>
        <slot name="badge" />
      </div>
      <p v-if="description" class="max-w-2xl font-mono text-[12px] leading-relaxed text-muted-foreground">
        {{ description }}
      </p>
    </div>
    <div v-if="$slots.actions" class="flex shrink-0 flex-wrap items-center gap-2">
      <slot name="actions" />
    </div>
  </div>
</template>
