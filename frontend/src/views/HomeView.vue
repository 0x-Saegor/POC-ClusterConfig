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
    title: "Modifier la configuration DHCP",
    description: "Modifiez les paramètres de votre serveur DHCP.",
    id: "DHCP",
    data: {
      dhcp_range_start: "192.168.1.100",
      dhcp_range_end: "192.168.1.200",
      dhcp_lease_time: "24h",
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
