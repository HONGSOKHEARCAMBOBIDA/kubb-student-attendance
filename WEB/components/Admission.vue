<script setup>
import { ref, watch } from "vue";
import { getadmission, insertuserclass } from "../src/api/services";
import { useNotification } from "../composables/useNotification.js";
import AppButton from "./AppButton.vue";
import AppTable from "./AppTable.vue";

const props = defineProps({
  modelValue: Boolean,
  classRow: { type: Object, default: null },
});
const emit = defineEmits(["update:modelValue", "saved"]);

const notify = useNotification();
const admissions = ref([]);
const selected = ref([]);
const loading = ref(false);
const saving = ref(false);

async function fetchAdmissions() {
  if (!props.classRow?.id) return;
  loading.value = true;
  try {
    const res = await getadmission(props.classRow.id);
    admissions.value = res.data.data || [];
    console.log(admissions.value)
  } catch (e) {
    notify.error(e.response?.data?.error || "");
  } finally {
    loading.value = false;
  }
}

watch(
  () => props.modelValue,
  (open) => {
    if (open) {
      selected.value = [];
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
    const studentIds = selected.value.map((r) => r.student_id); // [1,2,3]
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
        {prop: 'programme_name',label: 'កម្រិត'}
      ]"
      @selection-change="onSelectionChange"
    />

    <template #footer>
      <AppButton :block="false" :loading="saving" @click="submit">
        បន្ថែម ({{ selected.length }})
      </AppButton>
    </template>
  </el-dialog>
</template>