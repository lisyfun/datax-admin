<template>
  <div class="flex h-full min-h-0 flex-1 flex-col gap-4 lg:overflow-hidden">
    <PageHeader title="Redis 管理" description="可视化浏览与编辑 Redis 键值，支持类型筛选、TTL 管理、导出及交互式命令行" class="shrink-0" />
    <Browser />
  </div>
</template>

<script setup lang="ts">
import PageHeader from '@/components/common/PageHeader.vue'
import Browser from './Browser.vue'
</script>
