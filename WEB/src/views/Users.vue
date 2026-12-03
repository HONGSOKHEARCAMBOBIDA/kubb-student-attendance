<template>
  <div>
    <AppFilterBar
      show-back
      :fields="[
        { slot: 'name', span: 8 },
        { slot: 'role', span: 5 },
        //{ slot: 'quick', span: 8 },
        { slot: 'add', span: 5 },
      ]"
    >
      <template #name>
        <AppInput
          label="ស្វែងរក"
          v-model="filters.name"
          placeholder="ស្វែងរក"
          prefix-icon="Search"
          clearable
          @input="fetchUsers"
        />
      </template>

      <template #role>
        <el-select
          v-model="filters.role_id"
          placeholder="តួនាទី"
          clearable
          style="width: 100%"
          @change="fetchUsers"
          size="small"
          filterable
        >
          <el-option
            v-for="role in roles"
            :key="role.id"
            :label="role.display_name"
            :value="role.id"
          />
        </el-select>
      </template>
      <!-- <template #quick>
        <div class="custom-style">
          <el-segmented
            v-model="filters.role_id"
            :options="roleOptions"
            size="large"
            @change="onRoleChange"
          />
        </div>
      </template> -->

      <template #add>
        <AppButton v-if="candadd" @click="openCreate"> បន្ថែម </AppButton>
      </template>
    </AppFilterBar>

    <el-card>
      <AppTable
        :data="users"
        :loading="loading"
        show-index
        v-model:current-page="page"
        v-model:page-size="pageSize"
        :total="total"
        @page-change="fetchUsers"
        :columns="columns"
        actions-width="500"
      >
        <template #gender="{ row }">
          <el-text>{{ row.gender === 1 ? "ប្រុស" : "ស្រី" }}</el-text>
        </template>
        <template #student_profile="{ row }">
          <AppButton
            v-if="isStudent"
            size="small"
            @click="openProfileDialog(row)"
            >មើល</AppButton
          >
        </template>
        <template #student_family="{ row }">
          <AppButton size="small" @click="openFamilyDialog(row)">មើល</AppButton>
        </template>
        <template #student_education="{ row }">
          <AppButton size="small" @click="openEducationDialog(row)"
            >មើល</AppButton
          >
        </template>
        <template #student_document="{ row }">
          <AppButton size="small" @click="openDocumentDialog(row)"
            >មើល</AppButton
          >
        </template>
        <template #teacher_profile="{ row }">
          <AppButton
            v-if="isTeacher(row)"
            size="small"
            icon="user"
            type="primary"
            circle
            @click="openTeacherDialog(row)"
          />
        </template>
        <template #actions="{ row }">
          <AppButton v-if="canedit" @click="openEdit(row)">កែប្រែ</AppButton>
          <!-- <el-tooltip content="បិទ" placement="top">
            <AppButton
              size="small"
              :icon="row.is_active ? 'CircleClose' : 'CircleCheck'"
              :type="row.is_active ? 'danger' : 'success'"
              circle
              @click="toggleStatus(row)"
            />
          </el-tooltip> -->
          <template v-if="isStudent(row)">
            <AppButton v-if="candaddfee" @click="openFeeDialog(row)"
              >បង់ថ្លៃសិក្សា</AppButton
            >
            <AppButton v-if="candaddincome" @click="openIncomeDialog(row)"
              >បង់ថ្លៃសេវាផ្សេងៗ</AppButton
            >
            <AppButton @click="openHistoryDialog(row)"
              >មើលលំអិតពីការសិក្សា</AppButton
            >
            <AppButton @click="openScoreDialog(row)">មើលពិន្ទុ</AppButton>
          </template>
        </template>
      </AppTable>
    </el-card>

    <AppDialog
      v-model="createDialog"
      :title="isEdit ? 'កែប្រែសិស្ស' : 'បន្ថែមសិស្ស'"
      width="600px"
    >
      <el-form
        :model="createForm"
        :rules="createRules"
        ref="createFormRef"
        label-position="top"
      >
        <el-row :gutter="16">
          <el-col :xs="24" :sm="12">
            <AppInput
              label="ឈ្មោះខ្មែរ"
              prop="name_kh"
              clearable
              v-model="createForm.name_kh"
            />
          </el-col>
          <el-col :xs="24" :sm="12">
            <AppInput
              label="ឈ្មោះឡាតាំង"
              prop="name_en"
              clearable
              v-model="createForm.name_en"
              @input="createForm.code = generatecode(createForm.name_en)"
            />
          </el-col>
          <el-col :xs="24" :sm="12">
            <AppInput
              label="អត្តលេខ"
              prop="code"
              clearable
              v-model="createForm.code"
            />
          </el-col>
          <el-col :xs="24" :sm="12">
            <el-form-item label="ភេទ" prop="gender">
              <el-select
                v-model="createForm.gender"
                size="small"
                style="width: 100%"
              >
                <el-option label="ប្រុស" :value="1" />
                <el-option label="ស្រី" :value="2" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col>
            <el-form-item label="តួនាទី" prop="role_id">
              <el-select
                v-model="createForm.role_id"
                placeholder="ជ្រើសតួនាទី"
                clearable
                filterable
                size="small"
                style="width: 100%"
              >
                <el-option
                  v-for="role in roles"
                  :key="role.id"
                  :label="role.display_name"
                  :value="role.id"
                />
              </el-select>
            </el-form-item>
          </el-col>
        </el-row>
      </el-form>

      <template #footer>
        <AppButton @click="createDialog = false" :block="false" type="warning">
          បោះបង់
        </AppButton>
        <AppButton
          @click="handleSave"
          type="primary"
          :loading="saving"
          :block="false"
        >
          {{ isEdit ? "កែប្រែ" : "បង្កេីត" }}
        </AppButton>
      </template>
    </AppDialog>

    <Fee
      v-model="feedialogvisible"
      :student-raw="studentRaw"
      :programmes="lookupStore.programmes"
      :generations="lookupStore.generations"
      :majors="lookupStore.majors"
    >
    </Fee>
    <Income
      v-model="incomedialogvisible"
      :student-raw="studentRaw"
      @saved="fetchUsers"
    />

    <StudentProfile v-model="profiledialogvisible" :student-raw="studentRaw" />
    <StudentFamily v-model="familydialogvisible" :student-raw="studentRaw" />
    <StudentEducation
      v-model="educationdialogvisible"
      :student-raw="studentRaw"
    />
    <StudentDocument
      v-model="documentdialogvisible"
      :student-raw="studentRaw"
    />
    <TeacherProfile v-model="teacherdialogvisible" :teacher-raw="teacherRaw" />
  </div>
  <Studentstudyhistory
    v-model="historydialogvisible"
    :student-raw="studentRaw"
  />

  <AppDialog
    v-model="scoredialogvisible"
    :title="`ពិន្ទុ - ${studentRaw?.name_kh || ''}`"
    width="90%"
  >
    <AppTable
    expandable
      :data="scores"
      :show-pagination="false"
      :columns="[
        { prop: 'major_name', label: 'មុខជំនាញ' },
        { prop: 'generation_name', label: 'ជំនាន់' },
        { prop: 'programme_name', label: 'កម្មវិធី' },
        { prop: 'year', label: 'ឆ្នាំ', width: '70', align: 'center' },
        { prop: 'semester', label: 'ឆមាស', width: '70', align: 'center' },


      ]"
    >

      <template #expand="{row}">
        <AppTable
        show-index
        :show-pagination="false"
        :data="row.subjects"
        :columns="[
          { prop: 'subject_name', label: 'មុខវិជ្ជា' },
          { prop: 'total_score', label: 'ពិន្ទុសរុប' },
                  {
          slot: 'total_score',
          label: 'ស្ថានភាព',
          align: 'center',
        },
        ]"
        >
      <template #total_score="{ row }">
        <el-text
          size="small"
          :type="row.total_score < 40 ? 'danger' : 'primary'"
          >{{ row.total_score < 40 ? "ធ្លាក់" : "ជាប់" }}</el-text
        >
      </template>      
      </AppTable>
      </template>
    </AppTable>
  </AppDialog>
</template>

<script setup>
import { ref, reactive, onMounted, computed } from "vue";
import { ElMessage, ElMessageBox, ElNotification } from "element-plus";
import { debounce } from "lodash-es";
import {
  getUsers,
  updateUser,
  toggleUserStatus,
  getrole,
  registerUsersMain,
  addFee,
  getscorebystudent,
} from "../api/services";
import { watch } from "vue";
import { useUserDataStore } from "../stores/user_data";
import AppTable from "../../components/AppTable.vue";
import AppButton from "../../components/AppButton.vue";
import AppDialog from "../../components/AppDialog.vue";
import AppFilterBar from "../../components/AppFilterBar.vue";
import AppInput from "../../components/AppInput.vue";
import { useLookupStore } from "../stores/lookup.js";
import Fee from "../../components/Fee.vue";
import Income from "../../components/Income.vue";
import StudentProfile from "../../components/StudentProfile.vue";
import StudentFamily from "../../components/StudentFamily.vue";
import StudentEducation from "../../components/Studenteducation.vue";
import StudentDocument from "../../components/Studentdocument.vue";
import TeacherProfile from "../../components/TeacherProfie.vue";
import Studentstudyhistory from "../../components/Studentstudyhistory.vue";
const scoredialogvisible = ref(false);
const scoreLoading = ref(false);
const scores = ref([]);

async function openScoreDialog(row) {
  studentRaw.value = row;
  scores.value = [];
  scoredialogvisible.value = true;
  scoreLoading.value = true;
  try {
    const res = await getscorebystudent(row.id);
    scores.value = res.data.data || [];
    console.log(scores.value);
  } catch (e) {
    ElMessage.error(e.response?.data?.message || "Failed to load scores");
  } finally {
    scoreLoading.value = false;
  }
}

const historydialogvisible = ref(false);
function openHistoryDialog(row) {
  studentRaw.value = row;
  historydialogvisible.value = true;
}
const teacherdialogvisible = ref(false);
const teacherRaw = ref(null);
function openTeacherDialog(row) {
  teacherRaw.value = row;
  teacherdialogvisible.value = true;
}
const documentdialogvisible = ref(false);
function openDocumentDialog(row) {
  studentRaw.value = row;
  documentdialogvisible.value = true;
}
const educationdialogvisible = ref(false);
function openEducationDialog(row) {
  studentRaw.value = row;
  educationdialogvisible.value = true;
}
const profiledialogvisible = ref(false);
function openProfileDialog(row) {
  studentRaw.value = row;
  profiledialogvisible.value = true;
}
const familydialogvisible = ref(false);
function openFamilyDialog(row) {
  studentRaw.value = row;
  familydialogvisible.value = true;
}
const lookupStore = useLookupStore();
const users = ref([]);
const roles = ref([]);
const loading = ref(false);
const saving = ref(false);
const page = ref(1);
const pageSize = ref(10);
const total = ref(0);
const filters = reactive({ name: "", role_id: null });

const roleOptions = computed(() => [
  { label: "ទាំងអស់", value: 0 },
  ...roles.value.map((r) => ({ label: r.display_name, value: r.id })),
]);

function onRoleChange() {
  page.value = 1; // go back to page 1 when the filter changes
  fetchUsers();
}

const isStudent = (row) => row.role_for_check === "student";
const isTeacher = (row) => row.role_for_check === "Teacher";
const seelectedRole = computed(() =>
  roles.value.find((r) => r.id === filters.role_id),
);
const showStudentColumn = computed(
  () => seelectedRole.value?.name === "student",
);
const showTeacherColumn = computed(
  () => seelectedRole.value?.name === "Teacher",
);
const columns = computed(() => {
  const base = [
    { prop: "name_kh", label: "ឈ្មោះខ្មែរ", minWidth: 130 },
    { prop: "name_en", label: "ឈ្មោះឡាតាំង", width: 130 },
    ...(adminLevel.value ? [{ prop: "code", label: "កូដ", width: 140 }] : []),
    { slot: "gender", label: "ភេទ", width: 70 },
    { prop: "role_name", label: "តួនាទី", width: 100 },
  ];

  const studentCols = [
    {
      slot: "student_profile",
      label: "ព័ត៍មានលំអិតនិស្សិត",
      width: 140,
      align: "center",
    },
    {
      slot: "student_family",
      label: "ព័ត៍មានអំពីគ្រួសារ",
      width: 140,
      align: "center",
    },
    {
      slot: "student_education",
      label: "ព័ត៍មានអំពីប្រវត្តិសិក្សា",
      width: 160,
      align: "center",
    },
    {
      slot: "student_document",
      label: "ព័ត៍មានឯកសារនិស្សិតប្រគល់ជួន",
      width: 230,
      align: "center",
    },
  ];

  const teacherCols = [
    {
      slot: "teacher_profile",
      label: "ព័ត៍មានលំអិតសាស្រ្តាចារ្យ",
      width: 200,
      align: "center",
    },
  ];

  if (showStudentColumn.value) return [...base, ...studentCols];
  if (showTeacherColumn.value) return [...base, ...teacherCols];
  return base;
});

const createDialog = ref(false);
const isEdit = ref(false);
const editId = ref(null);
const createFormRef = ref();

function generatecode(name) {
  const namecode = name.replace(/[^a-zA-Z]/g, "").toUpperCase();
  const randomNumber = Math.floor(1000 + Math.random() * 9000);
  return `${namecode}${randomNumber}`;
}

const userDataStore = useUserDataStore();
const feedialogvisible = ref(false);
const studentRaw = ref(null);
function openFeeDialog(row) {
  studentRaw.value = row;
  feedialogvisible.value = true;
}

const incomedialogvisible = ref(false);
function openIncomeDialog(row) {
  studentRaw.value = row;
  incomedialogvisible.value = true;
}

const canedit = computed(() =>
  userDataStore.permissions?.some((p) => p.name === "edit.user"),
);
const candadd = computed(() =>
  userDataStore.permissions?.some((p) => p.name === "add.user"),
);
const candaddfee = computed(() =>
  userDataStore.permissions?.some((p) => p.name === "add.fee"),
);
const candaddincome = computed(() =>
  userDataStore.permissions?.some((p) => p.name === "add.income"),
);
const adminLevel = computed(() => userDataStore.level === 7);
const createForm = reactive({
  name_kh: "",
  name_en: "",
  code: "",
  gender: null,
  role_id: null,
});

const createRules = {
  name_kh: [
    { required: true, message: "សូមបញ្ចូលឈ្មោះខ្មែរ", trigger: "blur" },
  ],
  name_en: [
    { required: true, message: "សូមបញ្ចូលឈ្មោះឡាតាំង", trigger: "blur" },
  ],
  code: [{ required: true, message: "សូមបញ្ចូលកូដ", trigger: "blur" }],
  gender: [{ required: true, message: "សូមជ្រើសភេទ", trigger: "change" }],
};

const debouncedFetch = debounce(() => {
  page.value = 1;
  fetchUsers();
}, 500);
watch(() => filters.name, debouncedFetch);

async function fetchUsers() {
  loading.value = true;
  try {
    const params = { page: page.value, page_size: pageSize.value };
    if (filters.name) params.name = filters.name;
    if (filters.role_id) params.role_id = filters.role_id;
    const res = await getUsers(params);
    users.value = res.data.data || [];
    total.value = res.data.pagination?.totalCount || 0;
  } catch {
    ElMessage.error("Failed to load employees");
  } finally {
    loading.value = false;
  }
}

async function fetchRole() {
  try {
    const res = await getrole();
    roles.value = res.data.data || [];
  } catch {
    ElMessage.error("Failed to load roles");
  }
}

function openCreate() {
  isEdit.value = false;
  editId.value = null;
  Object.assign(createForm, {
    name_kh: "",
    name_en: "",
    code: "",
    gender: null,
    role_id: null,
  });
  createDialog.value = true;
}

function openEdit(row) {
  isEdit.value = true;
  editId.value = row.id;
  Object.assign(createForm, {
    name_kh: row.name_kh,
    name_en: row.name_en,
    code: row.code,
    gender: row.gender,
    role_id: row.role_id,
  });
  createDialog.value = true;
}

async function handleSave() {
  await createFormRef.value.validate();
  saving.value = true;
  try {
    if (isEdit.value) {
      // Editing an existing user keeps the dedicated update endpoint,
      // since role changes are allowed there.
      await updateUser(editId.value, {
        name_kh: createForm.name_kh,
        name_en: createForm.name_en,
        code: createForm.code,
        gender: createForm.gender,
        role_id: createForm.role_id,
      });
      ElMessage.success("កែប្រែសិស្សបានជោគជ័យ");
    } else {
      // Creating goes through the same Register endpoint the bulk-import
      // uses, just with a single-element array — this matches
      // RegisterRequest{ users: []UserInput } on the backend exactly.
      await registerUsersMain({
        name_kh: createForm.name_kh,
        name_en: createForm.name_en,
        code: createForm.code,
        gender: createForm.gender,
        role_id: createForm.role_id,
      });
      ElMessage.success("បង្កេីតសិស្សបានជោគជ័យ");
    }
    createDialog.value = false;
    fetchUsers();
  } catch (e) {
    ElMessage.error(
      e.response?.data?.message || e.response?.data?.error || "Failed to save",
    );
  } finally {
    saving.value = false;
  }
}

async function toggleStatus(row) {
  await ElMessageBox.confirm(
    `${row.is_active ? "បិទ" : "បេីក"} ${row.name_kh}?`,
    "សូមបញ្ជាក់",
    { type: "warning" },
  );
  try {
    await toggleUserStatus(row.id);
    ElMessage.success("កែប្រែស្ថានភាពបានជោគជ័យ");
    fetchUsers();
  } catch (e) {
    ElNotification.error({
      title: "Error",
      message: e.response?.data?.error,
      offset: 100,
    });
  }
}

onMounted(() => {
  lookupStore.fetchLookUp();
  // fetchUsers();
  fetchRole();
});
</script>

<style scoped>
.name-cell {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}
.custom-style .el-segmented {
  --el-segmented-item-selected-bg-color: #626aef;
}
</style>
