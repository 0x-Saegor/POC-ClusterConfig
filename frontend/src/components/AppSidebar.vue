<script setup lang="ts">
import { ips } from '../data/ip';
const isSidebarOpen = defineModel();
const currentIp = document.location.hostname;

</script>

<template>
  <div
    class="hidden fixed md:flex md:flex-col w-50 h-[100%] sidebar-studio text-white px-4 pt-4 shadow z-10 text-center items-center"
  >
    <h1 class="text-xl font-bold mb-10 drop-shadow-lg">My POC</h1>
    <h3 class="text-lg mb-10 drop-shadow-lg">Actuellement connecté sur : {{ currentIp }}</h3>
    <h4>Liste des IPs</h4>
      <ul>
        <li v-for="ip in ips" :key="ip">
          <a :href="`http://${ip}:8080`" rel="noopener noreferrer">{{ ip }}</a>
        </li>
      </ul>
  </div>

  <transition name="slide">
    <div
      v-if="isSidebarOpen"
      class="md:hidden fixed left-0 w-48 h-full bg-studio-500 text-white px-4 pt-4 shadow z-30"
    >    
      <h1 class="text-xl font-bold mb-10 drop-shadow-lg">My POC (IP actuelle : {{ currentIp }})</h1>
</div>
  </transition>
</template>

<style scoped>
.slide-enter-active,
.slide-leave-active {
  transition: transform 0.3s ease;
}

.slide-enter-from {
  transform: translateX(-100%);
}

.slide-leave-to {
  transform: translateX(-100%);
}
</style>
