<script setup lang="ts">
import Card from "../components/Card.vue";
import CardContainer from "../components/CardContainer.vue";

const cards = [
  {
    title: "Edit DNS Configuration",
    description: "Modify your DNS server settings.",
    id: "DNS",
    data: {
      dns_server: "8.8.8.8",
      dns_secondary: "8.8.4.4",
      dns_domain: "example.com",
    },
  },
  {
    title: "Edit NTP Configuration",
    description: "Modify your NTP server settings.",
    id: "NTP",
    data: {
      ntp_server: "pool.ntp.org",
      ntp_timezone: "UTC",
      ntp_sync: true,
    },
  },
  {
    title: "Edit DHCP Configuration",
    description: "Modify your DHCP server settings.",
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
    />
  </CardContainer>
</template>
