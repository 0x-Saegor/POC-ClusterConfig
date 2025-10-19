<script setup lang="ts">
import Card from "../components/Card.vue";
import CardContainer from "../components/CardContainer.vue";

const cards = [
  {
    title: "Modifier la configuration DNS",
    description: "Modifiez les serveurs DNS, le serveur de secours et les domaines de recherche.",
    id: "DNS",
    size: "simple",
    data: {
      DNS: "8.8.8.8",
      FallbackDNS: "8.8.4.4",
      Domains: ["exemple.com", "local"],
    },
  },
  {
    title: "Modifier la configuration NTP",
    description: "Modifiez les paramètres de votre serveur NTP.",
    id: "NTP",
    size: "double",
    data: {
      NTP: "test.com",
      FallbackNTP: "0.debian.ntp.org",
      RootDistanceMaxSec: 5,
      PollIntervalMinSec: 32,
      PollIntervalMaxSec: 2048,
      ConnectionRetrySec: 30,
      SaveIntervalSec: 30
    },
  },
  {
    title: "Configurer le pare-feu (UFW)",
    description: "Définissez les politiques par défaut et les ports autorisés/refusés.",
    id: "UFW",
    size: "double",
    data: {
      ufw_enable: "true",
      ufw_default_incoming: "deny",
      ufw_default_outgoing: "allow",
      ufw_allow_ports: "22,8080",
      ufw_deny_ports: ""
    },
  },
];

</script>

<template>
  <CardContainer>
    <Card
      v-for="(card, index) in cards"
      :key="index"
      :title="card.title"
      :description="card.description"
      :id="card.id"
      :data="card.data"
      :size="card.size"
    />
  </CardContainer>
</template>
