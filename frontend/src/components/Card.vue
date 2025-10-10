<script setup lang="ts">
import { ref } from "vue";
import { postToAPI } from "../api/api";

const message = ref("");
const props = defineProps({
  title: { type: String, required: true },
  description: { type: String, required: true },
  id: { type: String, required: true },
  data: { type: Object as () => Record<string, any>, required: true },
});

const inputRefs = ref<Record<string, string>>({});

for (const [key] of Object.entries(props.data)) {
  inputRefs.value[key] = "";
}

function updateConfig() {
  const payload = { id: props.id, ...inputRefs.value };
  postToAPI("/changeConfig", payload).then(async (res) => {
    try {
      const data = await res.json();
      message.value = data.message ?? JSON.stringify(data);
    } catch (e) {
      message.value = `OK (${res.status})`;
    }
  });
}

</script>

<template>
    <div class="max-w-sm rounded-xl overflow-hidden shadow-2xl mx-4">
    <div class="px-6 py-4">
      <div class="font-bold text-xl mb-2">{{ title }}</div>
      <p class="text-gray-700 text-base">
        {{ description }}
      </p>
    </div>
    <div>
      <div v-for="entry in Object.entries(props.data)" class="px-6 py-4">
        <p class="font-semibold">{{ entry[1] }}</p>
        <input
          type="text"
          v-model="inputRefs[entry[0] as string]"
          class="border rounded w-full py-2 px-3 text-gray-700 leading-tight focus:outline-none focus:shadow-outline"
        />
      </div>
    </div>

    <button
      @click="updateConfig"
      class="bg-blue-500 hover:bg-blue-700 text-white font-bold py-2 px-4 rounded m-4"
    >
      Update
    </button>
    <div class="alert">{{ message }}</div>
  </div>
</template>
