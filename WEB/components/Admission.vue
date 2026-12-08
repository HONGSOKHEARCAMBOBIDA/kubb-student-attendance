<script setup>
import { reactive, ref, watch, onBeforeUnmount } from "vue";
import { getadmission, insertuserclass } from "../src/api/services";
import { useNotification } from "../composables/useNotification.js";
import AppButton from "./AppButton.vue";
import AppTable from "./AppTable.vue";
import AppInput from "./AppInput.vue";
import AppSelect from "./AppSelect.vue";

const props = defineProps({
  modelValue: Boolean,
  classRow: { type: Object, default: null },
  generation: { type: Array, default: () => [] },
  programme: { type: Array, default: () => [] },
  major: { type: Array, default: () => [] },
  shift: { type: Array, default: () => [] },
});
const emit = defineEmits(["update:modelValue", "saved"]);

const notify = useNotification();
const admissions = ref([]);
const selected = ref([]);
const loading = ref(false);
const saving = ref(false);

const filters = reactive({
  name: "",
  generation_id: "",
  programme_id: "",
  major_id: "",
  shift_id: "",
});

function resetFilters() {
  filters.name = "";
  filters.generation_id = "";
  filters.programme_id = "";
  filters.major_id = "";
  filters.shift_id = "";
}

async function fetchAdmissions() {
  loading.value = true;
  try {
    const res = await getadmission({
      name: filters.name || undefined,
      generation_id: filters.generation_id || undefined,
      programme_id: filters.programme_id || undefined,
      major_id: filters.major_id || undefined,
      shift_id: filters.shift_id || undefined,
    });
    admissions.value = res.data.data || [];
  } catch (e) {
    notify.error(e.response?.data?.error || "");
  } finally {
    loading.value = false;
  }
}

// debounce for the name input
let timer = null;
watch(
  () => filters.name,
  () => {
    if (!props.modelValue) return;
    clearTimeout(timer);
    timer = setTimeout(fetchAdmissions, 400);
  },
);
onBeforeUnmount(() => clearTimeout(timer));

// selects refetch immediately
watch(
  [
    () => filters.generation_id,
    () => filters.programme_id,
    () => filters.major_id,
    () => filters.shift_id,
  ],
  () => {
    if (props.modelValue) fetchAdmissions();
  },
);

watch(
  () => props.modelValue,
  (open) => {
    if (open) {
      selected.value = [];
      resetFilters(); // the watchers above may fire a fetch too
      fetchAdmissions();
    }
  },
);

function onSelectionChange(rows) {
  selected.value = rows;
}

async function submit() {
  if (!selected.value.length) {
    notify.error("សូមជ្រើសរើសសិស្សជាមុន");
    return;
  }
  saving.value = true;
  try {
    const studentIds = selected.value.map((r) => r.student_id);
    await insertuserclass(props.classRow.id, studentIds);
    notify.success("បន្ថែមសិស្សបានជោគជ័យ");
    emit("saved");
    emit("update:modelValue", false);
  } catch (e) {
    notify.error(e.response?.data?.error || "");
  } finally {
    saving.value = false;
  }
}
</script>

<template>
  <el-dialog
    :model-value="modelValue"
    @update:model-value="emit('update:modelValue', $event)"
    :title="`បន្ថែមសិស្សចូលថ្នាក់ ${classRow?.name || ''}`"
    width="80%"
    destroy-on-close
  >
    <AppTable
      selectable
      :data="admissions"
      :loading="loading"
      :show-pagination="false"
      :columns="[
        { prop: 'code', label: 'អត្តលេខ' },
        { prop: 'name_kh', label: 'ឈ្មោះខ្មែរ' },
        { prop: 'name_en', label: 'ឈ្មោះឡាតាំង' },
        { prop: 'generation_name', label: 'ជំនាន់' },
        { prop: 'major_name', label: 'ជំនាញ' },
        { prop: 'shift_name', label: 'វេន' },
        { prop: 'programme_name', label: 'កម្រិត' },
      ]"
      @selection-change="onSelectionChange"
    >
      <template #filter>
        <div
          style="
            display: grid;
            grid-template-columns: repeat(5, 1fr);
            gap: 8px;
            margin-bottom: 12px;
          "
        >
          <AppInput
            v-model.trim="filters.name"
            placeholder="ស្វែងរកតាមឈ្មោះ"
            clearable
            size="large"
          />
          <AppSelect
            v-model="filters.generation_id"
            :options="generation"
            placeholder="ជំនាន់"
            filterable
            clearable
            size="large"
          />
          <AppSelect
            v-model="filters.programme_id"
            :options="programme"
            placeholder="កម្មវិធីសិក្សា"
            filterable
            clearable
            size="large"
          />
          <AppSelect
            v-model="filters.major_id"
            :options="major"
            placeholder="ជំនាញ"
            filterable
            clearable
            size="large"
          />
          <AppSelect
            v-model="filters.shift_id"
            :options="shift"
            placeholder="វេន"
            filterable
            clearable
            size="large"
          />
        </div>
      </template>
    </AppTable>

    <template #footer>
      <AppButton :block="false" :loading="saving" @click="submit">
        បន្ថែម ({{ selected.length }})
      </AppButton>
    </template>
  </el-dialog>
</template>