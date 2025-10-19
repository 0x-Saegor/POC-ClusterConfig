<template>
  <div class="card-container">
    <slot />
  </div>
</template>

<script setup lang="ts"></script>

<style scoped>
.card-container {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(20rem, 1fr));
  gap: 1rem;
  align-items: start;
  padding: 2rem;
}
</style>
