<script setup lang="ts">
import Card from "../components/Card.vue";
</script>

<template>
    <Card
      title="Sample Card"
      description="This is a sample card description."
      id="card1"
      :data="{
        ntp_name: 'Nom du NTP',
        ntp_value: 'Valeur du NTP',
        ntp_size: 'Taille du NTP',
      }"
    />
</template>
