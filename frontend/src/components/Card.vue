<script setup lang="ts">
import { ref, computed } from "vue";
import { postToAPI } from "../api/api";
import fr from "../utils/lang/fr.json";

type FrType = typeof fr;
type FrId = keyof FrType;
let loading = ref(false);

const message = ref("");
const props = defineProps({
  title: { type: String, required: true },
  description: { type: String, required: true },
  id: { type: String, required: true },
  data: { type: Object as () => Record<string, any>, required: true },
  size: { type: String, required: false },
});


function getLabel(id: string, key: string): string {
  if (id in fr) {
    const section = (fr as FrType)[id as FrId];
    if (section && key in section) {
      return section[key as keyof typeof section];
    }
  }
  return key;
}

const inputRefs = ref<Record<string, string>>({});

for (const [key] of Object.entries(props.data)) {
  inputRefs.value[key] = "";
}
function updateConfig() {
  const payload: Record<string, any> = { id: props.id };
  for (const [key, value] of Object.entries(inputRefs.value)) {
    if (value && value.trim() !== "") {
      payload[key] = value;
    }
  }
  postToAPI("/changeConfig", payload).then(async (res) => {
    try {
      const data = await res.json();
      message.value = data.message ?? JSON.stringify(data);
    } catch (e) {
      message.value = `OK (${res.status})`;
    }
    loading.value = false;
  });
}

const gridSpanStyle = computed(() => {
  if (props.size === 'double') return { gridColumn: 'span 2 / span 2' } as const;
  if (props.size === 'triple') return { gridColumn: 'span 3 / span 3' } as const;
  return {} as const;
});

const fieldsGridClass = computed(() => (props.size === 'double' ? 'grid md:grid-cols-2' : ''))
</script>
<template>
  <div :style="gridSpanStyle" class="w-full rounded-xl overflow-hidden shadow-2xl h-full justify-between flex flex-col">
    <div>
    <div class="px-6 py-4">
      <div class="font-bold text-xl mb-2">{{ title }}</div>
      <p class="text-gray-700 text-base">
        {{ description }}
      </p>
    </div>


      <div :class="fieldsGridClass">
        <div v-for="entry in Object.entries(props.data)" class="px-6 py-4">
          <p class="font-semibold">{{ getLabel(props.id, entry[0]) }}</p>
          <input
            type="text"
            v-model="inputRefs[entry[0] as string]"
            class="border border-gray-300 rounded w-full py-2 px-3 text-gray-700 bg-gray-100 leading-tight focus:outline-none focus:shadow-outline"
            :placeholder="entry[1] as string"
          />
        </div>
      </div>
      </div>
      <div class="px-6 pb-6">
        <button
          @click="() => { updateConfig(); loading = true; }"
          class="bg-blue-500 hover:bg-blue-700 text-white font-bold py-2 px-4 rounded cursor-pointer"
        >
          Update
        </button>
        <div class="mt-2">
          <span v-if="loading" class="inline-flex items-center space-x-2 text-sm text-gray-700">
            <svg class="animate-spin h-5 w-5 text-blue-500" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" aria-hidden="true">
              <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
              <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8v4a4 4 0 00-4 4H4z"></path>
            </svg>
            <span>Loading...</span>
          </span>
          <span v-else class="text-sm text-gray-600">{{ message }}</span>
        </div>
    </div>
    </div>
</template>
