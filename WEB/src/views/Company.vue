<template>
  <div>
    <AppFilterBar
      :show-back="true"
      :fields="[
        { slot: 'name', span: 3 },
        { slot: 'programm', span: 3 },
        { slot: 'generation', span: 3 },
        { slot: 'major', span: 3 },
        { slot: 'shift', span: 3 },
        { slot: 'controll', span: 2 },
                { slot: 'year', span: 2 },
        { slot: 'semester', span: 2 },
      ]"
    >
      <template #name>
        <AppInput
          v-model.trim="filters.name"
          placeholder="ស្វែងរកតាមឈ្មោះថ្នាក់"
          clearable
          size="large"
        ></AppInput>
      </template>

      <template #major>
        <AppSelect
          filterable
          v-model="filters.major_id"
          placeholder="ជំនាញ"
          clearable
          size="large"
          :options="majors"
        ></AppSelect>
      </template>

      <template #shift>
        <AppSelect
          filterable
          v-model="filters.shift_id"
          placeholder="វេន"
          clearable
          size="large"
          :options="shifts"
        ></AppSelect>
      </template>

      <template #generation>
        <AppSelect
        filterable
          v-model="filters.generation_id"
          placeholder="ជំនាន់"
          clearable
          size="large"
          :options="generations"
        ></AppSelect>
      </template>

      <template #programm>
        <AppSelect
        filterable
          v-model="filters.programme_id"
          placeholder="កម្មវិធីសិក្សា"
          clearable
          size="large"
          :options="programmes"
        ></AppSelect>
      </template>

      <template #controll>
        <AppSelect
          filterable
          v-model="filters.controlled_by"
          placeholder="អ្នកកាន់ថ្នាក់"
          clearable
          size="large"
          :options="users"
        ></AppSelect>
      </template>
            <template #year>
        <AppSelect
          v-model="filters.year"
          :options="years"
          placeholder="ឆ្នាំសិក្សា"
          size="large"
          clearable
        />
      </template>
      <template #semester>
        <AppSelect
          v-model="filters.semester"
          :options="semesters"
          placeholder="ឆមាស"
          size="large"
          clearable
        />
      </template>

      <template #actions>
        <AppButton
          v-if="canAddClass"
          @click="openCreate"
          :block="false"
        >
          បន្ថែមថ្នាក់
        </AppButton>
      </template>
    </AppFilterBar>

    <ClassesMainTable
      :classes="classes"
      :loading="loading"
      v-model:page="page"
      v-model:page-size="pageSize"
      :total="total"
      :can-edit-class="canEditClass"
      :admin-level="adminLevel"
      :can-add-score="canAddScore"
      @page-change="fetchClasses"
      @edit="openEdit"
      @edit-telegram="openEditTelegram"
      @toggle-status="handleToggleStatus"
      @import="openImport"
      @insert-userclass="openInsertUserclass"
      @copy="openCopy"
      @schedule="openSchedule"
      @score-import="openScoreImport"
      @score-view="openScoreView"
      @edit-student="openEditStudent"
      @edit-status="openUserClassStatusEditor"
      @score-student="openScoreDialog"
      @toggle-exam-final="handleToggleExamFinal"
      @exam="openExamPlatform"
      @saved="fetchClasses"
    />

    <ClassFormDialog
      v-model="dialogVisible"
      :is-edit="isEdit"
      :edit-row="editRow"
      :majors="majors"
      :shifts="shifts"
      :generations="generations"
      :programmes="programmes"
      :users="users"
      @saved="fetchClasses"
    />

    <ClassTelegramDialog
      v-model="dialogTelegramVisible"
      :class-id="editRow?.id"
      :edit-row="editRow"
      @saved="fetchClasses"
    />

    <ImportStudentsDialog
      v-model="importDialog"
      :class-id="importClassId"
      :class-name="importClassName"
      :generation-name="importGenerationName"
      :programme-name="importProgrammeName"
      :year-name="importYearName"
      :semester-name="importSemesterName"
      :major-name="importMajorName"
      @saved="fetchClasses"
    />

    <CopyStudentsDialog
      v-model="copyDialog"
      :source-class="copySourceClass"
      :target-options="copyTargetOptions"
      @saved="fetchClasses"
    />

    <ClassScheduleDialog v-model="scheduleDialog" :class-row="scheduleClass" />
    <ExamPlatform v-model="examDialog" :class-row="examclassraw"></ExamPlatform>
    <StudentEditDialog
      v-model="studentDialogVisible"
      :student="editStudent"
      @saved="fetchClasses"
    />

    <UserClassStatusDialog
      v-model="userClassStatusDialogVisible"
      :student="editStatusStudent"
      @saved="fetchClasses"
    />

    <ScoreEntryDialog
      v-model="scoreDialogVisible"
      :class-row="scoreClassRow"
      :student="scoreStudent"
      :grade-components="gradeComponents"
      @saved="fetchClasses"
    />

    <ScoreImportDialog
      v-model="scoreImportDialog"
      :class-row="scoreImportClassRow"
      @saved="fetchClasses"
    />

    <ScoreViewDialog v-model="scoreViewDialog" :class-row="scoreViewClassRow" />
    <Admission
  v-model="insertuserclassDialog"
  :class-row="insertUserClassRow"
  :generation="generations"
  :programme="programmes"
  :major="majors"
  :shift="shifts"
  @saved="fetchClasses"
/>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, computed, watch } from "vue";
import { useUserDataStore } from "../stores/user_data";
import {
  getClass,
  changeStatusClass,
  getMajor,
  getShift,
  getGeneration,
  getProgramme,
  getGradecomponent,
  getclassnopagination,
  getStaft,
} from "../api/services";
import AppButton from "../../components/AppButton.vue";
import AppFilterBar from "../../components/AppFilterBar.vue";
import ClassScheduleDialog from "../../components/ClassScheduleDialog.vue";
import { useNotification } from "../../composables/useNotification.js";

import ClassesMainTable from "../../components/ClassesMainTable.vue";
import ClassFormDialog from "../../components/ClassFormDialog.vue";
import ClassTelegramDialog from "../../components/ClassTelegramDialog.vue";
import ImportStudentsDialog from "../../components/ImportStudentsDialog.vue";
import CopyStudentsDialog from "../../components/CopyStudentsDialog.vue";
import StudentEditDialog from "../../components/StudentEditDialog.vue";
import UserClassStatusDialog from "../../components/UserClassStatusDialog.vue";
import ScoreEntryDialog from "../../components/ScoreEntryDialog.vue";
import ScoreImportDialog from "../../components/ScoreImportDialog.vue";
import ScoreViewDialog from "../../components/ScoreViewDialog.vue";
import AppInput from "../../components/AppInput.vue";
import AppSelect from "../../components/AppSelect.vue";
import { updateexamfinal } from "../api/services";
import ExamPlatform from "../../components/ExamPlatform.vue";
import Admission from "../../components/Admission.vue";
const notify = useNotification();
const userDataStore = useUserDataStore();

/* ---------------- lookups & list ---------------- */

const classes = ref([]);
const classnopagination = ref([]);
const majors = ref([]);
const shifts = ref([]);
const generations = ref([]);
const programmes = ref([]);
const gradeComponents = ref([]);
const users = ref([]);

const loading = ref(false);
const page = ref(1);
const pageSize = ref(10);
const total = ref(0);

const filters = reactive({
  name: "",
  major_id: "",
  shift_id: "",
  generation_id: "",
  programme_id: "",
  controlled_by: "",
  year: null,
  semester: null,
});

const years = [
  { label: "ឆ្នាំទី 1", value: 1 },
  { label: "ឆ្នាំទី 2", value: 2 },
  { label: "ឆ្នាំទី 3", value: 3 },
  { label: "ឆ្នាំទី 4", value: 4 },
];

const semesters = [
  { label: "ឆមាសទី 1", value: 1 },
  { label: "ឆមាសទី 2", value: 2 },
];

const adminLevel = computed(() => userDataStore.level >= 2);
const canAddClass = computed(() =>
  userDataStore.permissions?.some((p) => p.name === "add.class"),
);
const canEditClass = computed(() =>
  userDataStore.permissions?.some((p) => p.name === "edit.class"),
);
const canAddScore = computed(() =>
  userDataStore.permissions?.some((p) => p.name === "add.score"),
);

async function handleToggleExamFinal(row) {
  try {
    await updateexamfinal(row.id);
    notify.success("ផ្លាស់ប្តូរស្ថានភាពបានជោគជ័យ");
    fetchClasses();
  } catch (e) {
    notify.error(e.response?.data?.error || "");
  }
};

async function fetchClasses() {
  loading.value = true;
  try {
    const res = await getClass({
      page: page.value,
      page_size: pageSize.value,
      name: filters.name || undefined,
      major_id: filters.major_id || undefined,
      shift_id: filters.shift_id || undefined,
      generation_id: filters.generation_id || undefined,
      programme_id: filters.programme_id || undefined,
      controlled_by: filters.controlled_by || undefined,
      year: filters.year || "",
      semester: filters.semester || ""
    });
    classes.value = res.data.data || [];
    total.value = res.data.pagination?.totalCount || 0;
    console.log(classes.value)
  } catch (e) {
    notify.error(e.response?.data?.error || "");
  } finally {
    loading.value = false;
  }
}

async function fetchLookups() {
  try {
    const [
      majorRes,
      shiftRes,
      generationRes,
      programmeRes,
      classnopaginationRef,
      userRef,
    ] = await Promise.all([
      getMajor(),
      getShift(),
      getGeneration(),
      getProgramme(),
      getclassnopagination(),
      getStaft(),
    ]);
    majors.value = (majorRes.data.data || []).map((s) => ({
      label: `${s.name_kh}`,
      value: s.id,
    }));
    shifts.value = (shiftRes.data.data || []).map((s) => ({
      label: `${s.name}`,
      value: s.id,
    }));
    generations.value = (generationRes.data.data || []).map((s) => ({
      label: `${s.name_kh}`,
      value: s.id,
    }));
    programmes.value = (programmeRes.data.data || []).map((s) => ({
      label: `${s.name}`,
      value: s.id,
    }));
    classnopagination.value = (classnopaginationRef.data.data || []).map(
      (s) => ({
        label: `${s.name} - ${s.type} - ឆ្នាំទី${s.year} - ឆមាសទី${s.semester}`,
        value: s.id,
      }),
    );
    users.value = (userRef.data.data || []).map((s) => ({
      label: `${s.name_kh} - ${s.name_en} | ${s.role_name}` ,
      value: s.id,
    }));
  } catch (e) {
    notify.error(e.response?.data?.error || "");
  }
}

async function fetchGradeComponents() {
  try {
    const res = await getGradecomponent();
    gradeComponents.value = res.data.data || [];
  } catch (e) {
    notify.error(
      e.response?.data?.error || "មិនអាចទាញយក Grade Component បានទេ",
    );
  }
}

watch(
  () => filters.name,
  () => {
    page.value = 1;
    debounce(() => fetchClasses());
  },
);

watch(
  [
    () => filters.major_id,
    () => filters.shift_id,
    () => filters.generation_id,
    () => filters.programme_id,
    () => filters.controlled_by,
    () => filters.year,
    () => filters.semester
  ],
  () => {
    page.value = 1;
    fetchClasses();
  },
);

let debounceTimer = null;
function debounce(fn, delay = 400) {
  clearTimeout(debounceTimer);
  debounceTimer = setTimeout(fn, delay);
}

/* ---------------- class create / edit ---------------- */

const dialogVisible = ref(false);
const isEdit = ref(false);
const editRow = ref(null);

function openCreate() {
  isEdit.value = false;
  editRow.value = null;
  dialogVisible.value = true;
}

function openEdit(row) {
  isEdit.value = true;
  editRow.value = row;
  dialogVisible.value = true;
}

/* ---------------- telegram ---------------- */

const dialogTelegramVisible = ref(false);

function openEditTelegram(row) {
  editRow.value = row;
  dialogTelegramVisible.value = true;
}

/* ---------------- toggle status ---------------- */

async function handleToggleStatus(row) {
  try {
    await changeStatusClass(row.id);
    notify.success("ផ្លាស់ប្តូរស្ថានភាពបានជោគជ័យ");
    fetchClasses();
  } catch (e) {
    notify.error(e.response?.data?.error || "");
  }
}

/* ---------------- excel import (students) ---------------- */

const importDialog = ref(false);
const importClassId = ref(null);
const importClassName = ref("");
const importGenerationName = ref("");
const importProgrammeName = ref("");
const importYearName = ref("");
const importSemesterName = ref("");
const importMajorName = ref("");
function openImport(row) {
  importClassId.value = row.id;
  importClassName.value = row.name;
  importGenerationName.value = row.generation_name;
  importProgrammeName.value = row.programme_name;
  importYearName.value = row.year;
  importSemesterName.value = row.semester;
  importMajorName.value = row.major_name;
  importDialog.value = true;
}

/* ---------------- copy students ---------------- */

const copyDialog = ref(false);
const copySourceClass = ref(null);
const copyTargetOptions = computed(() =>
  classnopagination.value.filter((c) => c.value !== copySourceClass.value?.id),
);

function openCopy(row) {
  copySourceClass.value = row;
  copyDialog.value = true;
}

/* ---------------- schedule ---------------- */

const scheduleDialog = ref(false);
const scheduleClass = ref(null);

function openSchedule(row) {
  scheduleClass.value = row;
  scheduleDialog.value = true;
}


// exam
const examDialog = ref(false)
const examclassraw = ref(null)

function openExamPlatform(row) {
  examDialog.value = true
  examclassraw.value = row
}

/* ---------------- student edit ---------------- */

const studentDialogVisible = ref(false);
const editStudent = ref(null);

function openEditStudent(row) {
  editStudent.value = row;
  studentDialogVisible.value = true;
}

/* ---------------- user-class status ---------------- */

const userClassStatusDialogVisible = ref(false);
const editStatusStudent = ref(null);

function openUserClassStatusEditor(row) {
  editStatusStudent.value = row;
  userClassStatusDialogVisible.value = true;
}

/* ---------------- score entry ---------------- */

const scoreDialogVisible = ref(false);
const scoreClassRow = ref(null);
const scoreStudent = ref(null);

function openScoreDialog(classRow, student) {
  scoreClassRow.value = classRow;
  scoreStudent.value = student;
  scoreDialogVisible.value = true;
}

/* ---------------- score import ---------------- */

const scoreImportDialog = ref(false);
const scoreImportClassRow = ref(null);

function openScoreImport(row) {
  scoreImportClassRow.value = row;
  scoreImportDialog.value = true;
}

/* ---------------- score view ---------------- */

const insertuserclassDialog = ref(false);
const insertUserClassRow = ref(null);

function openInsertUserclass(row) {
  insertUserClassRow.value = row;
  insertuserclassDialog.value = true;
}

const scoreViewDialog = ref(false);
const scoreViewClassRow = ref(null);

function openScoreView(row) {
  scoreViewClassRow.value = row;
  scoreViewDialog.value = true;
}

onMounted(() => {
  fetchClasses();
  fetchLookups();
  fetchGradeComponents();
});
</script>
