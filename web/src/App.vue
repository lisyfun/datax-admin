<template>
  <TooltipProvider :delay-duration="250">
    <router-view />
    <Toaster position="top-center" :duration="3500" />
  </TooltipProvider>
</template>

<script lang="ts" setup>
import { Toaster } from '@/components/ui/sonner'
import { TooltipProvider } from '@/components/ui/tooltip'
</script>
