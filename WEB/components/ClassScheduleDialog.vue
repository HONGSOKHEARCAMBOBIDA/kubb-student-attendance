<script setup>
import { ref, reactive, watch, computed } from "vue";
import { useNotification } from "../composables/useNotification.js";
import AppTable from "./AppTable.vue";
import AppButton from "./AppButton.vue";
import AppDialog from "./AppDialog.vue";
import AppSelect from "./AppSelect.vue";
import AppDatePicker from "./AppDatePicker.vue";
import {
  getClassSchedule,
  getClassAvailableSubjects,
  createClassSchedule,
  toggleClassSchedule,
  getUsers,
  updateTeacherRate,
  addClassDetail,
  viewClassDetail,
  updateClassDetail,
} from "../src/api/services.js";
import AppInput from "./AppInput.vue";
import { ElMessage, ElMessageBox, ElNotification } from "element-plus";
import { CopyDocument } from "@element-plus/icons-vue";
const props = defineProps({
  modelValue: { type: Boolean, default: false },
  classRow: { type: Object, default: null },
});
const emit = defineEmits(["update:modelValue"]);

const notify = useNotification();

const visible = computed({
  get: () => props.modelValue,
  set: (v) => emit("update:modelValue", v),
});

const DAYS = [
  { value: 1, label: "ច័ន្ទ" },
  { value: 2, label: "អង្គារ" },
  { value: 3, label: "ពុធ" },
  { value: 4, label: "ព្រហស្បតិ៍" },
  { value: 5, label: "សុក្រ" },
  { value: 6, label: "សៅរ៍" },
  { value: 7, label: "អាទិត្យ" },
];

function dayLabel(v) {
  return DAYS.find((d) => d.value === v)?.label || v;
}

const MeetingType = [
  { value: "GOOGLE_MEET", label: "GOOGLE_MEET" },
  { value: "ZOOM", label: "ZOOM" },
  { value: "MICROSOFT_TEAMS", label: "MICROSOFT_TEAMS" },
  { value: "OTHER", label: "OTHER" },
];

const DurationType = [
  { value: "SESSION", label: "SESSION" },
  { value: "HOUR", label: "HOUR" },
];

const copyMeetingLink = async (link) => {
  if (!link) return;
  try {
    await navigator.clipboard.writeText(link);
    ElMessage.success("បាន Copy Meeting Link ជោគជ័យ");
  } catch (error) {
    ElMessage.error("មិនអាច Copy Link បានទេ");
  }
};

const schedules = ref([]);
const loading = ref(false);
const togglingId = ref(null);

const subjectOptions = ref([]);
const subjectsLoading = ref(false);

const Teachers = ref([]);
const selectedDetail = ref(null);
const formRef = ref();
const defaultForm = () => ({
  subject_id: null,
  day_of_week: null,
  schedule_date: "",
  total_session: 0,
  duration_type:"",
  duration_value:0,
  teacher_id: null,
  hourly_rate: 0,
  effective_date: "",
  end_date: "",
  class_detail_id: null,
  total_student: 0,
  room: "",
  is_mission: false,
  start_time: "",
  end_time:""
});

const examstatus = [
  { label: "មិនទាន់ប្រឡង", value: false },
  { label: "បានប្រឡង", value: true },
];

async function openScheduleForm(detail) {
  selectedDetail.value = detail;
  Object.assign(form, defaultForm(), {
    class_detail_id: detail.id,
    teacher_id: detail.teacher_id ?? null, // prefill, still editable
    subject_id: detail.subject_id ?? null,
  });
  await nextTick(); // formRef exists only after v-if renders
  formRef.value?.clearValidate();
}
function closeScheduleForm() {
  selectedDetail.value = null;
  Object.assign(form, defaultForm());
}

// class detail
const detailFormRef = ref();
const detailSubmitting = ref(false);
const newDetailRow = () => ({
  subject_id: null,
  credit: 0,
  total_session: 0,
  teacher_id: null,
  meeting_type: null,
  meeting_link: "",
});
const detailForm = reactive({ rows: [newDetailRow()] });
function addDetailRow() {
  detailForm.rows.push(newDetailRow());
}
function removeDetailRow(index) {
  if (detailForm.rows.length === 1) return;
  detailForm.rows.splice(index, 1);
}

function subjectOptionsFor(index) {
  const picked = detailForm.rows
    .filter((_, i) => i !== index)
    .map((r) => r.subject_id)
    .filter(Boolean);
  return subjectOptions.value.filter((o) => !picked.includes(o.value));
}

const detailRules = {
  subject_id: [
    { required: true, message: "សូមជ្រើសរើសមុខវិជ្ជា", trigger: "change" },
  ],
  credit: [
    {
      required: true,
      type: "number",
      min: 0,
      message: "សូមបញ្ចូលក្រេឌីត",
      trigger: "change",
    },
  ],
  total_session: [
    {
      required: true,
      type: "number",
      min: 0,
      message: "សូមបញ្ចូលSession",
      trigger: "change",
    },
  ],
  teacher_id: [
    { required: true, message: "សូមជ្រើសរើសគ្រូបង្រៀន", trigger: "change" },
  ],
};

async function handleAddClassDetail() {
  if (!detailFormRef.value || !props.classRow) return;
  const valid = await detailFormRef.value.validate().catch(() => false);
  if (!valid) return;

  const payload = detailForm.rows.map((r) => ({
    class_id: props.classRow.id,
    subject_id: r.subject_id,
    credit: Number(r.credit),
    total_session: Number(r.total_session),
    teacher_id: r.teacher_id,
    meeting_type: r.meeting_type,
    meeting_link: r.meeting_link,
  }));

  detailSubmitting.value = true;
  try {
    await addClassDetail(payload);
    notify.success("បន្ថែមមុខវិជ្ជាក្នុងថ្នាក់ជោគជ័យ");
    detailForm.rows = [newDetailRow()];
    detailFormRef.value.clearValidate();
    await fetchSubjectOptions(); // added subjects are no longer "available"
    fetchClassDetail();
  } catch (e) {
    notify.error(e.response?.data?.error || "មិនអាចបន្ថែមបានទេ");
  } finally {
    detailSubmitting.value = false;
  }
}

const classDetails = ref([]);

async function fetchClassDetail() {
  if (!props.classRow) return;
  loading.value = true;
  try {
    const res = await viewClassDetail(props.classRow.id);
    classDetails.value = res.data.data || [];
    console.log(classDetails.value);
  } catch (e) {
    notify.error(e.response?.data?.error || "Failed to load schedule");
  } finally {
    loading.value = false;
  }
}

const editDetailVisible = ref(false);
const editSubjects = ref([]);
const editDetail = reactive({
  id: null,
  subject_id: null,
  credit: 0,
  total_session: 0,
  teacher_id: null,
  midterm: null,
  final: null,
  meeting_type: null,
  meeting_link: "",
});

function openEditDetail(row) {
  Object.assign(editDetail, {
    id: row.id,
    subject_id: row.subject_id,
    credit: row.credit,
    total_session: row.total_sessions,
    teacher_id: row.teacher_id,
    midterm: row.midterm,
    final: row.final,
    meeting_type: row.meeting_type,
    meeting_link: row.meeting_link,
  });
  // available list excludes the current subject, so add it back
  editSubjects.value = [
    { label: row.subject_name, value: row.subject_id },
    ...subjectOptions.value,
  ];
  editDetailVisible.value = true;
}

async function handleUpdateClassDetail() {
  const { id, ...body } = editDetail;
  try {
    await updateClassDetail(id, {
      ...body,
      class_id: props.classRow.id,
      credit: Number(body.credit),
    });
    notify.success("កែប្រែជោគជ័យ");
    editDetailVisible.value = false;
    await Promise.all([fetchClassDetail(), fetchSubjectOptions()]);
  } catch (e) {
    notify.error(e.response?.data?.error || "មិនអាចកែប្រែបានទេ");
  }
}

// class detail

const form = reactive(defaultForm());
const rules = {
  subject_id: [
    { required: true, message: "សូមជ្រើសរើសមុខវិជ្ជា", trigger: "change" },
  ],
  day_of_week: [
    { required: true, message: "សូមជ្រើសរើសថ្ងៃ", trigger: "change" },
  ],
  schedule_date: [
    { required: true, message: "សូមជ្រើសរើសថ្ងៃទី", trigger: "change" },
  ],
  total_session: [
    {
      required: true,
      message: "សូម Session សរុបដែលសិស្សត្រូវរៀន",
      trigger: "change",
    },
  ],
  teacher_id: [
    { required: true, message: "សូមជ្រើសរើសគ្រូបង្រៀន", trigger: "change" },
  ],
  hourly_rate: [
    { required: true, message: "សូមបញ្ចូលតម្លៃម៉ោងគ្រូ", trigger: "change" },
  ],
  effective_date: [
    { required: true, message: "សូមរើសថ្ងៃមានប្រសិទ្ធភាព", trigger: "change" },
  ],
  end_date: [
    { required: true, message: "សូមរើសថ្ងៃអស់ប្រសិទ្ធភាព", trigger: "change" },
  ],
};
const submitting = ref(false);

const classshedulefilter = reactive({
  schedule_date: null,
  teacher_id: null,
});

async function fetchSchedules() {
  if (!props.classRow) return;
  loading.value = true;
  try {
    const res = await getClassSchedule(props.classRow.id, {
      schedule_date: classshedulefilter.schedule_date,
      teacher_id: classshedulefilter.teacher_id,
    });
    schedules.value = res.data.data || [];
  } catch (e) {
    notify.error(e.response?.data?.error || "Failed to load schedule");
  } finally {
    loading.value = false;
  }
}

async function fetchTeacher() {
  loading.value = true;
  try {
    const params = { page: 1, page_size: 100 };
    params.role_id = 3;
    const res = await getUsers(params);
    Teachers.value = (res.data.data || []).map((s) => ({
      label: `${s.name_kh} — ${s.name_en}`,
      value: s.id,
    }));
    console.log(Teachers.value);
  } catch (e) {
    ElMessage.error("Failed to load employees");
  } finally {
    loading.value = false;
  }
}

async function fetchSubjectOptions() {
  if (!props.classRow) return;
  subjectsLoading.value = true;
  try {
    const res = await getClassAvailableSubjects(props.classRow.id);
    subjectOptions.value = (res.data.data || []).map((s) => ({
      label: `${s.code} — ${s.name_kh}`,
      value: s.id,
    }));
  } catch (e) {
    notify.error(e.response?.data?.error || "Failed to load subjects");
  } finally {
    subjectsLoading.value = false;
  }
}

async function handleAdd() {
  if (!formRef.value || !props.classRow) return;
  const valid = await formRef.value.validate().catch(() => false);
  if (!valid) return;

  submitting.value = true;
  try {
    await createClassSchedule(props.classRow.id, { ...form });
    notify.success("បន្ថែមកាលវិភាគជោគជ័យ");
    Object.assign(form, defaultForm());
    formRef.value.clearValidate();
    await fetchSchedules();
    fetchClassDetail();
    closeScheduleForm();
  } catch (e) {
    notify.error(e.response?.data?.error || "មិនអាចបន្ថែមកាលវិភាគបានទេ");
  } finally {
    submitting.value = false;
  }
}

async function handleToggle(row) {
  togglingId.value = row.id;
  try {
    await toggleClassSchedule(row.id);
    notify.success("ប្តូរស្ថានភាពជោគជ័យ");
    await fetchSchedules();
  } catch (e) {
    notify.error(e.response?.data?.error || "មិនអាចប្តូរស្ថានភាពបានទេ");
  } finally {
    togglingId.value = null;
  }
}

// ---- Edit teacher rate ----
const editVisible = ref(false);
const editRow = ref(null);
const editFormRef = ref();
const editSubmitting = ref(false);
const editForm = reactive({
  user_id: null,
  hourly_rate: 0,
  subject_id: null,
  day_of_week: null,
  start_time: "",
  end_time: "",
  schedule_date: "",
  total_session: 0,
  duration_type:"",
  duration_value:0,
  total_student: 0,
  room: "",
  is_mission: false,
});
const editRules = {
  user_id: [
    { required: true, message: "សូមជ្រើសរើសគ្រូបង្រៀន", trigger: "change" },
  ],
  hourly_rate: [
    { required: true, message: "សូមបញ្ចូលតម្លៃម៉ោងគ្រូ", trigger: "change" },
  ],
};

function openEdit(row) {
  editRow.value = row;
  // make sure your GET schedule API returns the teacher's user id (teacher_id / user_id)
  editForm.user_id = row.teacher_id ?? row.user_id ?? null;
  editForm.hourly_rate = Number(row.hourly_rate) || 0;
  editForm.subject_id = row.subject_id ?? null;
  editForm.day_of_week = row.day_of_week ?? null;
  editForm.schedule_date = row.schedule_date ?? null;
  editForm.start_time = row.start_time ?? null;
  editForm.end_time = row.end_time ?? null; 
  editForm.total_session = row.total_session ?? null;
  editForm.duration_type = row.duration_type ?? null;
  editForm.duration_value = row.duration_value ?? null;
  editForm.total_student = row.total_student ?? null;
  editForm.is_mission = row.is_mission ?? false;
  editForm.room = row.room ?? "";
  editVisible.value = true;
  editFormRef.value?.clearValidate();
}

async function handleUpdateRate() {
  const valid = await editFormRef.value.validate().catch(() => false);
  if (!valid || !editRow.value) return;

  editSubmitting.value = true;
  try {
    await updateTeacherRate(editRow.value.id, {
      user_id: editForm.user_id,
      hourly_rate: editForm.hourly_rate,
      subject_id: editForm.subject_id,
      day_of_week: editForm.day_of_week,
      schedule_date: editForm.schedule_date,
      start_time: editForm.start_time,
      end_time: editForm.end_time,
      total_session: editForm.total_session,
      total_student: editForm.total_student,
      duration_type: editForm.duration_type,
      duration_value: editForm.duration_value,
      room: editForm.room,
      is_mission: editForm.is_mission,
    });
    notify.success("កែប្រែតម្លៃម៉ោងគ្រូជោគជ័យ");
    editVisible.value = false;
    await fetchSchedules();
  } catch (e) {
    notify.error(e.response?.data?.error || "មិនអាចកែប្រែបានទេ");
  } finally {
    editSubmitting.value = false;
  }
}

// Load fresh data every time the dialog is opened for a (possibly new) class
watch(
  () => [props.modelValue, props.classRow?.id],
  ([open]) => {
    if (open && props.classRow) {
      Object.assign(form, defaultForm());
      detailForm.rows = [newDetailRow()];
      fetchClassDetail();
      fetchSchedules();
      fetchSubjectOptions();
      fetchTeacher();
    }
  },
);
</script>

<template>
  <AppDialog
    v-model="visible"
    :title="classRow ? `កាលវិភាគសម្រាប់ ${classRow.name}` : 'កាលវិភាគ'"
    width="95%"
  >
    <el-form
      ref="detailFormRef"
      :model="detailForm"
      label-position="top"
      class="add-schedule-form"
    >
      <el-card shadow="always">
        <template #header>
          <div
            style="
              display: flex;
              justify-content: space-between;
              align-items: center;
            "
          >
            <span>បន្ថែមមុខវិជ្ជាក្នុងថ្នាក់</span>
            <AppButton size="small" @click="addDetailRow">
              បន្ថែមជួរ
            </AppButton>
          </div>
        </template>

        <div
          v-for="(row, i) in detailForm.rows"
          :key="i"
          class="form-row detail-row"
        >
          <el-form-item
            label="មុខវិជ្ជា"
            :prop="`rows.${i}.subject_id`"
            class="grow"
          >
            <AppSelect
              v-model="row.subject_id"
              :options="subjectOptionsFor(i)"
              :loading="subjectsLoading"
              placeholder="ជ្រើសរើសមុខវិជ្ជា"
              size="large"
              filterable
              clearable
            />
          </el-form-item>

          <el-form-item
            label="ក្រេឌីត"
            :prop="`rows.${i}.credit`"
            :rules="detailRules.credit"
          >
            <AppInput
              type="number"
              v-model.number="row.credit"
              placeholder="ក្រេឌីត"
              size="large"
            />
          </el-form-item>
          <el-form-item
            label="Total Session"
            :prop="`rows.${i}.total_session`"
            :rules="detailRules.total_session"
          >
            <AppInput
              type="number"
              v-model.number="row.total_session"
              placeholder="Total Session  "
              size="large"
            />
          </el-form-item>
          <el-form-item
            label="គ្រូបង្រៀន"
            :prop="`rows.${i}.teacher_id`"
            :rules="detailRules.teacher_id"
          >
            <AppSelect
              v-model="row.teacher_id"
              :options="Teachers"
              placeholder="ជ្រើសរើសគ្រូបង្រៀន"
              size="large"
              filterable
              clearable
            />
          </el-form-item>
          <el-form-item label="ប្រភេទ Link">
            <AppSelect
              v-model="row.meeting_type"
              :options="MeetingType"
              placeholder="ជ្រើសរើសប្រភេទ Link"
              size="large"
              filterable
              clearable
            />
          </el-form-item>

          <el-form-item label="Link">
            <AppInput
              v-model="row.meeting_link"
              placeholder="Link"
              size="large"
            />
          </el-form-item>

          <el-form-item label=" " class="remove-col">
            <AppButton
              circle
              type="danger"
              icon="Delete"
              :disabled="detailForm.rows.length === 1"
              @click="removeDetailRow(i)"
            />
          </el-form-item>
        </div>

        <AppButton :loading="detailSubmitting" @click="handleAddClassDetail">
          រក្សាទុក
        </AppButton>

        <AppTable
          class="schedule-table"
          show-index
          :data="classDetails"
          :loading="loading"
          :show-pagination="false"
          actions-width="250px"
          :columns="[
            { label: 'មុខវិជ្ជា', prop: 'subject_name', minWidth: 100 },
            { label: 'សាស្រ្តាចារ្យ', prop: 'teacher_name', minWidth: 100 },
            {
              label: 'ប្រភេទ Link បង្រៀន',
              prop: 'meeting_type',
              width: 150,
              align: 'center',
            },
            {
              label: 'Link បង្រៀន',
              slot: 'meeting_link',
              minWidth: 150,
              align: 'center',
            },
            {
              label: 'ក្រេឌីតត្រូវបង្រៀន',
              prop: 'credit',
              width: 110,
              align: 'center',
            },
            {
              label: 'Session/Credit',
              prop: 'total_sessions',
              width: 110,
              align: 'center',
            },
            {
              label: 'ម៉ោងនៅសល់',
              slot: 'remaining_hours',
              width: 100,
              align: 'center',
            },
            { label: 'Midterm', slot: 'midterm', width: 100, align: 'center' },
            { label: 'Final', slot: 'final', width: 100, align: 'center' },
          ]"
        >
          <template #meeting_link="{ row }">
            <el-tooltip
              :content="
                row.meeting_link ? 'ចុចដើម្បី Copy Link' : 'មិនទាន់មាន Link'
              "
              placement="top"
            >
              <AppButton
                type="primary"
                link
                block
                :disabled="!row.meeting_link"
                @click="copyMeetingLink(row.meeting_link)"
                >{{ row.meeting_link }}</AppButton
              >
            </el-tooltip>
          </template>

          <template #remaining_hours="{ row }">
            <div
              style="color: black"
              :tag="row.remaining_hours === 0 ? 'mark' : 'b'"
            >
              {{ row.remaining_hours }} ម៉ោង
            </div>
          </template>
          <template #midterm="{ row }">
            <div>{{ row.midterm === false ? "មិនទាន់ប្រឡង" : "បានប្រឡង" }}</div>
          </template>
          <template #final="{ row }">
            <div>{{ row.final === false ? "មិនទាន់ប្រឡង" : "បានប្រឡង" }}</div>
          </template>
          <template #actions="{ row }">
            <AppButton @click="openScheduleForm(row)">បញ្ចូលកាលវិភាគ</AppButton>
            <AppButton @click="openEditDetail(row)">កែប្រែ</AppButton>
            <AppButton @click="openEditDetail(row)" type="danger" plain
              >លុប</AppButton
            >
          </template>
        </AppTable>
      </el-card>
    </el-form>

    <el-card v-if="selectedDetail" shadow="always" class="add-schedule-form">
      <template #header>
        <div
          style="
            display: flex;
            justify-content: space-between;
            align-items: center;
          "
        >
          <span>
            បញ្ចូលកាលវិភាគ: {{ selectedDetail.subject_name }} —
            {{ selectedDetail.teacher_name }}
          </span>
          <AppButton
            size="small"
            icon="Close"
            circle
            @click="closeScheduleForm"
          />
        </div>
      </template>
      <el-form
        ref="formRef"
        :model="form"
        :rules="rules"
        label-position="top"
        class="add-schedule-form"
      >
        <div class="form-row">
          <!-- <el-form-item label="មុខវិជ្ជា" prop="subject_id" class="grow">
          <AppSelect
            v-model="form.subject_id"
            :options="subjectOptions"
            :loading="subjectsLoading"
            placeholder="ជ្រើសរើសមុខវិជ្ជា"
            size="large"
            filterable
            clearable
          />
        </el-form-item> -->

          <el-form-item label="ថ្ងៃ" prop="day_of_week">
            <el-select
              v-model="form.day_of_week"
              placeholder="ជ្រើសរើសថ្ងៃ"
              size="small"
            >
              <el-option
                v-for="d in DAYS"
                :key="d.value"
                :label="d.label"
                :value="d.value"
              />
            </el-select>
          </el-form-item>

          <el-form-item label="ថ្ងៃទី" prop="schedule_date">
            <AppDatePicker
              v-model="form.schedule_date"
              placeholder="ជ្រើសរើសថ្ងៃទី"
              size="large"
              clearable
            />
          </el-form-item>
               <AppInput
            label="ត្រូវចុះវត្តមាន" 
              type="number"
              v-model.number="form.total_session"
              placeholder="ត្រូវចុះវត្តមានSession ឬ ម៉ោង សរុប"
              size="large"
              clearable
            />
          <el-form-item label="ប្រភេទ" >
            <el-select
              v-model="form.duration_type"
              placeholder="ប្រភេទ"
              size="small"
            >
              <el-option
                v-for="d in DurationType"
                :key="d.value"
                :label="d.label"
                :value="d.value"
              />
            </el-select>
          </el-form-item>
          <el-form-item label="Session ឬ ម៉ោង សរុប" >
            <AppInput
              type="number"
              v-model.number="form.duration_value"
              placeholder="Session ឬ ម៉ោង សរុប"
              size="large"
              clearable
            />
          </el-form-item>
          <el-form-item label="និស្សិតសរុប">
            <AppInput
              type="number"
              v-model.number="form.total_student"
              placeholder="និស្សិតសរុប"
              size="large"
              clearable
            />
          </el-form-item>
        </div>

        <div class="form-row">
          <!-- <el-form-item label="គ្រូបង្រៀន" prop="teacher_id">
          <AppSelect
            v-model="form.teacher_id"
            :options="Teachers"
            :loading="loading"
            placeholder="ជ្រើសរើសគ្រូបង្រៀន"
            size="large"
            filterable
            clearable
          />
        </el-form-item> -->

          <el-form-item label="តម្លៃម៉ោងគ្រូ" prop="hourly_rate">
            <AppInput
              suffix="$"
              type="number"
              v-model.number="form.hourly_rate"
              placeholder="តម្លៃម៉ោងគ្រូ"
              size="large"
            >
            </AppInput>
          </el-form-item>

          <el-form-item label="ថ្ងៃមានប្រសិទ្ធភាព" prop="effective_date">
            <AppDatePicker
              v-model="form.effective_date"
              placeholder="ថ្ងៃមានប្រសិទ្ធភាព"
              size="small"
              widht="100%"
              clearable
            />
          </el-form-item>

          <el-form-item label="ថ្ងៃអស់ប្រសិទ្ធភាព" prop="end_date">
            <AppDatePicker
              v-model="form.end_date"
              placeholder="ថ្ងៃអស់ប្រសិទ្ធភាព"
              size="small"
              clearable
            />
          </el-form-item>
        <el-form-item
          label="ម៉ោងចាប់ផ្តើម"
        >
          <el-time-picker
            v-model="form.start_time"
            value-format="HH:mm:ss"
            format="HH:mm"
            size="small"
            placeholder="ចាប់ផ្តើម"
          />
        </el-form-item>
        <el-form-item
          label="ម៉ោងបញ្ចប់"
        >
          <el-time-picker
            v-model="form.end_time"
            value-format="HH:mm:ss"
            format="HH:mm"
            size="small"
            placeholder="បញ្ចប់"
          />
        </el-form-item>
          <el-form-item label="បន្ទប់">
            <AppInput v-model="form.room" placeholder="បន្ទប់" size="large">
            </AppInput>
          </el-form-item>
          <el-form-item label="បេសកកម្ម" prop="is_mission">
            <el-switch
              v-model="form.is_mission"
              size="large"
              active-text="បេសកកម្ម"
              inactive-text="ធម្មតា"
            />
          </el-form-item>
        </div>

        <AppButton type="primary" :loading="submitting" @click="handleAdd">
          បន្ថែមកាលវិភាគ
        </AppButton>
      </el-form>
    </el-card>

    <AppTable
      class="schedule-table"
      :data="schedules"
      :loading="loading"
      :show-pagination="false"
      actions-width="90px"
      :columns="[
        {
          label: 'លេខកូដ',
          prop: 'subject_code',
          minWidth: 70,
          align: 'center',
        },
        {
          label: 'មុខវិជ្ជា',
          prop: 'subject_name_kh',
          minWidth: 160,
          align: 'left',
        },
        { label: 'ថ្ងៃ', slot: 'day', minWidth: 60, align: 'center' },
        {
          label: 'កាលបរិច្ឆេទ',
          prop: 'schedule_date',
          width: 120,
          align: 'center',
        },
        {
          label: 'ម៉ោងStart',
          prop: 'start_time',
          width: 120,
          align: 'center',
        },
        {
          label: 'ម៉ោងEnd',
          prop: 'end_time',
          width: 120,
          align: 'center',
        },
        {
          label: 'ប្រភេទ',
          prop: 'duration_type',
          width: 120,
          align: 'center',
        },
        {
          label: 'សរុប',
          prop: 'duration_value',
          width: 120,
          align: 'center',
        },
        {
          label: 'ត្រូវចុះវត្តមាន',
          prop: 'total_session',
          width: 120,
          align: 'center',
        },
        {
          label: 'និស្សិតសរុប',
          slot: 'total_student',
          width: 120,
          align: 'center',
        },
        { label: 'បន្ទប់', prop: 'room', width: 70, align: 'center' },
        {
          label: 'សាស្រ្តាចារ្យ',
          slot: 'name_kh',
          minWidth: 120,
          align: 'center',
        },
        {
          label: 'តម្លៃម៉ោង/Session',
          slot: 'hourly_rate',
          width: 120,
          align: 'center',
        },
        // {
        //   label: 'ប្រាក់ម៉ោងគ្រូសរុប',
        //   slot: 'total_rate',
        //   width: 150,
        //   align: 'center',
        // },
        {
          label: 'បង្កើតដោយ',
          prop: 'created_by',
          minWidth: 120,
          align: 'center',
        },
        { label: 'ស្ថានភាព', slot: 'status', width: 80, align: 'center' },
        { label: 'ផ្សេងៗ', slot: 'is_mission', width: 110, align: 'center' },
      ]"
    >
      <template #filter>
        <el-row :gutter="20">
          <el-col :span="12">
            <AppDatePicker
              v-model="classshedulefilter.schedule_date"
              @change="fetchSchedules"
            ></AppDatePicker>
          </el-col>
          <el-col :span="12">
            <AppSelect
              v-model="classshedulefilter.teacher_id"
              :options="Teachers"
              placeholder="ជ្រើសរើសគ្រូបង្រៀន"
              size="large"
              filterable
              clearable
              @change="fetchSchedules"
            />
          </el-col>
        </el-row>
      </template>
      <template #is_mission="{ row }">
        <el-tag v-if="row.is_mission" type="warning">បេសកកម្ម</el-tag>
      </template>
      <template #total_student="{ row }">
        <div>{{ row.total_student }} នាក់</div>
      </template>
      <template #name_kh="{ row }">
        <div>{{ row.name_kh }}</div>
      </template>
      <template #day="{ row }">
        <div>{{ dayLabel(row.day_of_week) }}</div>
      </template>
      <template #hourly_rate="{ row }">
        <el-statistic
          :value="row.hourly_rate"
          :formatter="(val) => `${Number(val).toFixed(2)}$`"
          :value-style="{ fontSize: '15px', color: '#FF0000' }"
        />
      </template>
      <template #total_rate="{ row }">
        <el-statistic
          :value="row.total_session * row.hourly_rate"
          :formatter="(val) => `${Number(val).toFixed(2)}$`"
          :value-style="{ fontSize: '15px', color: '#FF0000' }"
        />
      </template>
      <template #status="{ row }">
        <el-switch
          size="small"
          :model-value="row.is_active"
          :loading="togglingId === row.id"
          @change="handleToggle(row)"
        />
      </template>
      <template #actions="{ row }">
        <AppButton :disabled="!row.is_active" @click="openEdit(row)"
          >កែប្រែ</AppButton
        >
      </template>
    </AppTable>
  </AppDialog>

  <AppDialog
    v-model="editVisible"
    title="កែប្រែម៉ោងបង្រៀន និងតម្លៃម៉ោងគ្រូ"
    width="420px"
    append-to-body
  >
    <el-form
      ref="editFormRef"
      :model="editForm"
      :rules="editRules"
      label-position="top"
    >
      <AppSelect
        label="គ្រូបង្រៀន"
        v-model="editForm.user_id"
        :options="Teachers"
        placeholder="ជ្រើសរើសគ្រូបង្រៀន"
        size="large"
        filterable
      />

      <AppSelect
        label="មុខវិជ្ជា"
        v-model="editForm.subject_id"
        :options="subjectOptions"
        placeholder="ជ្រើសរើសមុខវិជ្ជា"
        size="large"
        filterable
      />

      <AppSelect
        label="ថ្ងៃ"
        v-model="editForm.day_of_week"
        :options="DAYS"
        placeholder="ជ្រើសរើសថ្ងៃ"
        size="large"
        filterable
      />

        <el-form-item
          label="ម៉ោងចាប់ផ្តើម"
        >
          <el-time-picker
            v-model="editForm.start_time"
            value-format="HH:mm:ss"
            format="HH:mm"
            size="small"
            placeholder="ចាប់ផ្តើម"
          />
        </el-form-item>
        <el-form-item
          label="ម៉ោងបញ្ចប់"
        >
          <el-time-picker
            v-model="editForm.end_time"
            value-format="HH:mm:ss"
            format="HH:mm"
            size="small"
            placeholder="បញ្ចប់"
          />
        </el-form-item>

      <AppDatePicker
        label="ថ្ងៃបង្រៀន"
        v-model="editForm.schedule_date"
        placeholder="ជ្រើសរើសថ្ងៃបង្រៀន"
        size="large"
        filterable
      >
      </AppDatePicker>
                  <AppInput
            label="ត្រូវចុះវត្តមាន" 
              type="number"
              v-model.number="editForm.total_session"
              placeholder="ត្រូវចុះវត្តមានSession ឬ ម៉ោង សរុប"
              size="large"
              clearable
            />
          <el-form-item label="ប្រភេទ" >
            <el-select
              v-model="editForm.duration_type"
              placeholder="ប្រភេទ"
              size="small"
            >
              <el-option
                v-for="d in DurationType"
                :key="d.value"
                :label="d.label"
                :value="d.value"
              />
            </el-select>
          </el-form-item>
            <AppInput
            label="Session ឬ ម៉ោង សរុប" 
              type="number"
              v-model.number="editForm.duration_value"
              placeholder="Session ឬ ម៉ោង សរុប"
              size="large"
              clearable
            />
      <AppInput
        label="និស្សិតសរុប"
        suffix="$"
        type="number"
        v-model.number="editForm.total_student"
        placeholder="Session សរុប  "
        size="large"
      />
      <AppInput
        label="តម្លៃម៉ោងគ្រូ"
        suffix="$"
        type="number"
        v-model.number="editForm.hourly_rate"
        placeholder="តម្លៃម៉ោងគ្រូ"
        size="large"
      />

      <AppInput
        label="បន្ទប់"
        v-model="editForm.room"
        placeholder="បន្ទប់"
        size="large"
      />
      <el-form-item label="បេសកកម្ម">
        <el-switch
          v-model="editForm.is_mission"
          size="large"
          active-text="បេសកកម្ម"
          inactive-text="ធម្មតា"
        />
      </el-form-item>

      <div style="display: flex; justify-content: flex-end; gap: 8px">
        <AppButton @click="editVisible = false">បោះបង់</AppButton>
        <AppButton
          type="primary"
          :loading="editSubmitting"
          @click="handleUpdateRate"
        >
          រក្សាទុក
        </AppButton>
      </div>
    </el-form>
  </AppDialog>
  <AppDialog
    v-model="editDetailVisible"
    title="កែប្រែមុខវិជ្ជាក្នុងថ្នាក់"
    width="460px"
    append-to-body
  >
    <AppSelect
      label="មុខវិជ្ជា"
      v-model="editDetail.subject_id"
      :options="editSubjects"
      size="large"
      filterable
    />
    <AppInput
      label="ក្រេឌីត"
      type="number"
      v-model.number="editDetail.credit"
      size="large"
    />
   <AppInput
      label="Total Session"
      type="number"
      v-model.number="editDetail.total_session"
      size="large"
    />
    <AppSelect
      label="គ្រូបង្រៀន"
      v-model="editDetail.teacher_id"
      :options="Teachers"
      size="large"
      filterable
    />
    <AppSelect
      label="Midterm"
      v-model="editDetail.midterm"
      :options="examstatus"
      size="large"
      filterable
    />
    <AppSelect
      label="Final"
      v-model="editDetail.final"
      :options="examstatus"
      size="large"
      filterable
    />
    <AppSelect
      label="ប្រភេទ Link"
      v-model="editDetail.meeting_type"
      :options="MeetingType"
      size="large"
      filterable
    />
    <AppInput label="Link" v-model="editDetail.meeting_link" size="large" />
    <div style="display: flex; justify-content: flex-end; gap: 8px">
      <AppButton @click="editDetailVisible = false">បោះបង់</AppButton>
      <AppButton type="primary" @click="handleUpdateClassDetail"
        >រក្សាទុក</AppButton
      >
    </div>
  </AppDialog>
</template>

<style scoped>
.form-row + .form-row {
  margin-top: 4px;
}
.add-schedule-form {
  margin-bottom: 6px;
}
.form-row {
  display: flex;
  gap: 6px;
}
.form-row .el-form-item {
  flex: 1;
  min-width: 0;
}
.schedule-table {
  margin-top: 8px;
}
.detail-row .remove-col {
  flex: 0 0 48px;
}
</style>
