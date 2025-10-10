<script setup lang="ts">
import AppHeader from './components/AppHeader.vue'
import AppSidebar from './components/AppSidebar.vue'
import { ref } from 'vue'

const isSidebarOpen = ref(false)
</script>

<template>
  <AppHeader v-model="isSidebarOpen" />
  <AppSidebar v-model="isSidebarOpen" />

  <main class=" md:pl-48 bg-studio-50 min-h-[calc(100vh-4rem)]">
    <router-view />
  </main>
</template>
