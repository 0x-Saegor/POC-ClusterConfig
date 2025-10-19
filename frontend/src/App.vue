<script setup lang="ts">
import { checkAPI } from './api/api'
import AppHeader from './components/AppHeader.vue'
import AppSidebar from './components/AppSidebar.vue'
import { ref, onMounted } from 'vue'

const isSidebarOpen = ref(false)
const apiOnline = ref(true)

async function checkApiNow() {
  try {
    apiOnline.value = await checkAPI()
  } catch (e) {
    apiOnline.value = false
  }
}

onMounted(() => {
  checkApiNow()
})
</script>

<template>
  <AppHeader v-model="isSidebarOpen" />
  <AppSidebar v-model="isSidebarOpen" />

  <main class=" md:pl-48 bg-studio-50 min-h-[calc(100vh-4rem)]">
    <div v-if="!apiOnline" class="bg-red-50 border border-red-400 text-red-800 px-4 py-3 rounded-md mb-4" role="alert" aria-live="assertive">
      <strong class="block font-semibold">API non joignable</strong>
      <span class="block text-sm">Impossible d'atteindre l'API. Veuillez vérifier votre connexion ou réessayer plus tard.</span>
      <button @click="checkApiNow" class="mt-2 text-sm underline cursor-pointer">Réessayer</button>
    </div>
    <router-view />
  </main>
</template>
