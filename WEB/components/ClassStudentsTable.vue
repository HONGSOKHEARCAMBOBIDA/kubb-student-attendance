<template>
  <el-divider content-position="left">
    <el-row :gutter="10">
      <el-col :span="16">
        <AppInput
          v-model.trim="search"
          placeholder="ស្វែងរកសិស្ស (ឈ្មោះ ឬ កូដ)"
          clearable
        />
      </el-col>
      <el-col :span="8">
        <el-tooltip content="បោះពុម្ព" placement="top">
          <AppButton circle icon="Printer" @click="exportExcel" />
        </el-tooltip>
      </el-col>
    </el-row>
  </el-divider>

  <AppTable
    show-index
    :data="filteredStudents"
    :columns="studentcolumn"
    :show-pagination="false"
    actions-width="630px"
    :height="400"
  >
    <template #gender="{ row }">
      <el-text>{{ row.gender === 1 ? "ប្រុស" : "ស្រី" }}</el-text>
    </template>

    <template #status="{ row }">
      <el-tooltip content="ចុចដើម្បីផ្លាស់ប្តូរស្ថានភាព" placement="top">
        <el-tag
          :type="statusTagType(row.status)"
          size="small"
          style="cursor: pointer"
          @click="canEditClass && $emit('edit-status', row)"
        >
          {{ getUserClassStatusLabel(row.status) }} ({{ row.status_changed_at }})
        </el-tag>
      </el-tooltip>
    </template>

    <template #actions="{ row: student }">
        <AppButton
          v-if="canAddScore"
          @click="$emit('score-student', student)"
        >បញ្ចូលពិន្ទុ</AppButton>
        <AppButton
          v-if="canEditClass"
          @click="$emit('edit-student', student)"
        >កែប្រែសិស្ស</AppButton>
        <AppButton
          v-if="canEditClass"
          :loading="loadingTranscript"
          @click="viewTranscript(student)"
        >Transcript</AppButton>
        <AppButton
          v-if="canEditClass"
          :loading="loadingConfirmation"
          @click="viewConfirmation(student)"
        >លិខិតបញ្ជាក់ការសិក្សា</AppButton>
        <AppButton
          v-if="canEditClass"
          :loading="temporaryloading"
          @click="viewTemporary(student)"
        >វិញ្ញាបនបត្របណ្ដោះអាសន្ន</AppButton>
<AppButton
  v-if="canEditClass"
  type="danger"
  @click="handleDelete(student)"
>
  លុប
</AppButton>
    </template>
  </AppTable>
  <AppDialog
    append-to-body
    v-model="transcriptDialog"
    title="Transcript"
    width="80%"
  >
    <template v-if="transcript">
      <!-- Student info -->
      <el-descriptions :column="isMobile ? 1 : 6" border size="small">
        <!-- Row 1 -->
        <el-descriptions-item label="ឈ្មោះ" :span="s(3)">
          {{ transcript.Student.name_kh }} | {{ transcript.Student.name_en }}
        </el-descriptions-item>
        <el-descriptions-item label="ភេទ" :span="s(1)">
          {{ Number(transcript.Student.gender) === 1 ? "ប្រុស" : "ស្រី" }}
        </el-descriptions-item>
        <el-descriptions-item label="លេខចុះឈ្មោះ" :span="s(2)">
          {{ transcript.Student.registration_no }}
        </el-descriptions-item>

        <!-- Row 2 -->
        <el-descriptions-item label="សញ្ជាតិ" :span="s(4)">
          {{ transcript.Student.nationality }}
          <b v-if="transcript.Student.campus">{{
            transcript.Student.campus
          }}</b>
        </el-descriptions-item>
        <el-descriptions-item label="មហាវិទ្យាល័យ" :span="s(2)">
          {{ transcript.Header.faculty_name }}
        </el-descriptions-item>

        <!-- Row 3 -->
        <el-descriptions-item label="ថ្ងៃ-ខែ-ឆ្នាំ កំណើត" :span="s(4)">
          {{ transcript.Student.date_of_birth }}
        </el-descriptions-item>
        <el-descriptions-item label="កម្រិត" :span="s(2)">
          {{ transcript.Header.degree_title }}
        </el-descriptions-item>

        <!-- Row 4 -->
        <el-descriptions-item label="ទីកន្លែងកំណើត" :span="s(4)">
          {{ transcript.Student.place_of_birth }}
        </el-descriptions-item>
        <el-descriptions-item label="ជំនាញ" :span="s(2)">
          {{ transcript.Header.major_name }}
        </el-descriptions-item>

        <!-- Row 5 -->
        <el-descriptions-item label="ឆ្នាំសិក្សា" :span="s(6)">
          {{ transcript.Header.start_year }} - {{ transcript.Header.end_year }}
        </el-descriptions-item>
      </el-descriptions>

      <!-- Results grouped by year / semester -->
      <div
        v-for="group in groupedResults"
        :key="group.key"
        style="margin-top: 20px"
      >
        <el-divider content-position="left">
          ឆ្នាំទី {{ group.year }} - ឆមាសទី {{ group.semester }}
        </el-divider>

        <AppTable
          show-index
          :data="group.items"
          :columns="resultColumns"
          :show-pagination="false"
        />

        <el-text
          tag="b"
          size="large"
          style="display: block; text-align: right; margin-top: 8px"
        >
          ក្រេឌីតសរុប: {{ group.totalCredits }} | GPA:
          {{ group.gpa.toFixed(2) }}
        </el-text>
      </div>
      <el-divider />
      <el-descriptions :column="isMobile ? 1 : 2" border size="small">
        <el-descriptions-item label="ក្រេឌីតសរុបទាំងអស់">
          {{ gpax.totalCredits }}
        </el-descriptions-item>
        <el-descriptions-item label="GPAX/CGPA">
          <el-tag type="success" size="large">{{
            gpax.gpax.toFixed(2)
          }}</el-tag>
        </el-descriptions-item>
      </el-descriptions>
      <el-empty v-if="!groupedResults.length" description="គ្មានទិន្នន័យ" />
    </template>
  </AppDialog>

  <AppDialog
    append-to-body
    v-model="confirmationDialog"
    title="លិខិតបញ្ជាក់ការសិក្សា"
    width="900px"
  >
    <AcademicConfirmationv2
      ref="confirmRef"
      :data="confirmation"
      :issued-kh-lunar="issuedKhLunar"
      :issued-kh="issuedKh"
      :issued-en="issuedEn"
      signer-name=""
    />
  </AppDialog>

    <AppDialog
    append-to-body
    v-model="temporaryDialog"
    title="វិញ្ញាបនបត្របណ្ដោះអាសន្ន"
    width="900px"
  >
    <TemporaryCertificate
      ref="confirmRef"
      :data="temporarytion"
      :issued-kh-lunar="issuedKhLunar"
      :issued-kh="issuedKh"
      :issued-en="issuedEn"
      signer-name=""
    />
  </AppDialog>
</template>

<script setup>
import { ref, computed } from "vue";
import AppTable from "./AppTable.vue";
import AppButton from "./AppButton.vue";
import AppInput from "./AppInput.vue";
import { getTranscript, getAcademicConfirmation, getTemporaryCertificate, remveuserclass} from "../src/api/services.js";
import AppDialog from "./AppDialog.vue";
import * as XLSX from "xlsx";
import { ElMessage, ElMessageBox } from "element-plus";
import AcademicConfirmation from "./AcademicConfirmation.vue";
import TemporaryCertificate from "./TemporaryCertificate.vue";
import AcademicConfirmationv2 from "./AcademicConfirmationv2.vue";

const confirmRef = ref(null);
const issuedKhLunar = "ថ្ងៃអង្គារ ១រោច ខែអស្សុជ ឆ្នាំមមី អដ្ឋស័ក ព.ស.២៥៧០";
const issuedKh = "រាជធានីភ្នំពេញ ថ្ងៃទី២៧ ខែតុលា ឆ្នាំ២០២៦";
const issuedEn = "Phnom Penh, date: October 27, 2026";

const transcriptDialog = ref(false);
const transcript = ref(null);
const isMobile = computed(() => window.innerWidth <= 768);
const s = (n) => (isMobile.value ? 1 : n);
const loadingTranscript = ref(false);

const confirmationDialog = ref(false);
const confirmation = ref(null);
const loadingConfirmation = ref(false);

async function confirmDelete(message) {
  try {
    await ElMessageBox.confirm(message, "បញ្ជាក់", { type: "warning" });
    return true;
  } catch {
    return false; // the user clicked cancel
  }
}

function errorMessage(e, fallback) {
  return e?.response?.data?.error || fallback;
}

async function handleDelete(row) {
  const confirmed = await confirmDelete("តើអ្នកពិតជាចង់លុបសិស្សនេះមែនទេ?");
  if (!confirmed) return;

  try {
    console.log(row)
     await remveuserclass(row.UserClassID);
    ElMessage.success("លុបការសិស្សចេញពីថ្នាក់ជោគជ័យ");
     emit("saved");
  } catch (e) {
    ElMessage.error(errorMessage(e, "លុបការសិស្សចេញពីថ្នាក់មិនបានទេ"));
  }
}

async function viewConfirmation(student) {
  try {
    loadingConfirmation.value = true;
    // send the user_class_id, not the user's id
    const userClassId = student.UserClassID ?? student.id;
    const res = await getAcademicConfirmation(userClassId);
    confirmation.value = res.data.data;
    confirmationDialog.value = true;
  } catch (e) {
    ElMessage.error(e.response?.data?.error || "មិនអាចទាញយកទិន្នន័យបានទេ");
  } finally {
    loadingConfirmation.value = false;
  }
}

const temporaryRef = ref(null);
const temporaryDialog = ref(false)
const temporarytion = ref(null)
const temporaryloading = ref(false)
async function viewTemporary(student) {
  try {
    temporaryloading.value = true;
    // send the user_class_id, not the user's id
    const userClassId = student.UserClassID ?? student.id;
    const res = await getTemporaryCertificate(userClassId);
    temporarytion.value = res.data.data;
    temporaryDialog.value = true;
    console.log(temporarytion.value)
  } catch (e) {
    ElMessage.error(e.response?.data?.error || "មិនអាចទាញយកទិន្នន័យបានទេ");
  } finally {
    temporaryloading.value = false;
  }
}


const resultColumns = [
  { prop: "code", label: "កូដ", "min-width": 90 },
  { prop: "name_kh", label: "មុខវិជ្ជា (ខ្មែរ)", "min-width": 180 },
  { prop: "name_en", label: "Subject (EN)", "min-width": 180 },
  { prop: "credits", label: "ក្រេឌីត", width: 90, align: "center" },
  { prop: "point_sum", label: "ពិន្ទុ", width: 90, align: "center" },
  { prop: "percent_sum", label: "ភាគរយ", width: 100, align: "center" },
  { prop: "grade", label: "Grade", width: 100, align: "center" },
  { prop: "gp", label: "Grade Point", width: 120, align: "center" },
  { prop: "remark", label: "Remark", width: 100, align: "center" },
];

const exportColumns = [
  { key: "name", label: "គោត្តនាម-នាម", width: 30 },
  { key: "gender", label: "ភេទ", width: 10 },
  { key: "code", label: "អត្តលេខ", width: 15 },
  { key: "attendance", label: "វត្តមាននិស្សិត", width: 18 },
  { key: "research", label: "កិច្ចការស្រាវជ្រាវ", width: 20 },
  { key: "midterm", label: "ប្រឡងពាក់កណ្តាលឆមាស", width: 25 },
  { key: "final", label: "ប្រឡងបញ្ចប់ឆមាស", width: 22 },
];

function exportExcel() {
  const students = filteredStudents.value;

  if (!students.length) {
    ElMessage.warning("គ្មានទិន្នន័យសម្រាប់នាំចេញ");
    return;
  }
  const header = exportColumns.map((c) => c.label);
  const rows = students.map((s) => [
    s.name_kh || s.name_en || "",
    Number(s.gender) === 1 ? "ប្រុស" : "ស្រី",
    s.code || "",
    "", // attendance
    "", // research
    "", // midterm
    "", // final
  ]);

  const ws = XLSX.utils.aoa_to_sheet([header, ...rows]);
  ws["!cols"] = exportColumns.map((c) => ({ wch: c.width }));

  const wb = XLSX.utils.book_new();
  XLSX.utils.book_append_sheet(wb, ws, "Students");

  const fileName = `បញ្ជីពន្ទុនិស្សិត_${props.classRow?.name || "class"}_មុខវិជ្ជា.xlsx`;
  XLSX.writeFile(wb, fileName);
}
async function viewTranscript(student) {
  try {
    loadingTranscript.value = true;

    const res = await getTranscript(student.id);

    transcript.value = res.data.data;
    transcriptDialog.value = true;
    console.log(transcript.value);
  } catch (error) {
    console.error(error);
  } finally {
    loadingTranscript.value = false;
  }
}

const getGrade = (score) => {
  score = Number(score);

  if (score >= 85) return { grade: "A", gp: 4.0, remark: "Excellent" };
  if (score >= 80) return { grade: "B+", gp: 3.5, remark: "Very Good" };
  if (score >= 70) return { grade: "B", gp: 3.0, remark: "Good" };
  if (score >= 65) return { grade: "C+", gp: 2.5, remark: "Fairly Good" };
  if (score >= 50) return { grade: "C", gp: 2.0, remark: "Fair" };
  if (score >= 45) return { grade: "D", gp: 1.5, remark: "Poor" };
  if (score >= 40) return { grade: "E", gp: 1.0, remark: "Very Poor" };

  return { grade: "F", gp: 0.0, remark: "Failure" };
};

const groupedResults = computed(() => {
  const results = transcript.value?.Results || [];
  const map = {};

  results.forEach((r) => {
    const key = `${r.year}-${r.semester}`;
    if (!map[key]) {
      map[key] = {
        key,
        year: r.year,
        semester: r.semester,
        items: [],
        totalCredits: 0,
        totalPoints: 0, // Σ (gp × credit)
      };
    }

    const grade = getGrade(r.point_sum);
    const credits = Number(r.credits) || 0;

    map[key].items.push({
      ...r,
      grade: grade.grade,
      gp: grade.gp,
      remark: grade.remark,
    });
    map[key].totalCredits += credits;
    map[key].totalPoints += grade.gp * credits;
  });

  return Object.values(map)
    .map((g) => ({
      ...g,
      gpa: g.totalCredits ? g.totalPoints / g.totalCredits : 0,
    }))
    .sort((a, b) => a.year - b.year || a.semester - b.semester);
});

const gpax = computed(() => {
  const totalCredits = groupedResults.value.reduce(
    (sum, g) => sum + g.totalCredits,
    0,
  );
  const totalPoints = groupedResults.value.reduce(
    (sum, g) => sum + g.totalPoints,
    0,
  );
  // reduce() = យក Array មកបង្រួមជាតម្លៃមួយ
  return {
    totalCredits,
    gpax: totalCredits ? totalPoints / totalCredits : 0,
  };
});

// Object.values() គឺជា JavaScript Method សម្រាប់យក Values ទាំងអស់ចេញពី Object មកជា Array

const props = defineProps({
  classRow: { type: Object, required: true },
  canEditClass: { type: Boolean, default: false },
  canAddScore: { type: Boolean, default: false },
});
const emit = defineEmits(["edit-student", "edit-status", "score-student", "saved"]);

const search = ref("");

const filteredStudents = computed(() => {
  const keyword = search.value.trim().toLowerCase();
  const students = props.classRow.students || [];
  if (!keyword) return students;
  return students.filter(
    (s) =>
      s.name_kh?.toLowerCase().includes(keyword) ||
      s.name_en?.toLowerCase().includes(keyword) ||
      s.code?.toLowerCase().includes(keyword),
  );
});

const studentcolumn = [
  { prop: "code", label: "អត្តលេខ", width: 150,align:'center' },
  { prop: "name_kh", label: "ឈ្មោះខ្មែរ", minwidth: 100,align:'left' },
  { prop: "name_en", label: "ឈ្មោះអង់គ្លេស", minwidth: 100,align:'left' },
  { slot: "gender", label: "ភេទ", width: 50},
  { prop: "student_category", label: "ប្រភេទ", width: 100,align:'center'},
  { slot: "status", label: "ស្ថានភាព", width: 220,align:'center'},
  { prop: "exam_in_date", label: "ប្រឡងចូល", width: 100,align:'center'  },
  { prop: "exam_out_date", label: "ប្រឡងចេញ", width: 100,align:'center'  },
  {prop: "note",label:"សម្គាល់",minwidth: 100,align:'center'}
];

const userClassStatus = [
  { value: "STUDY", label: "កំពុងសិក្សា" },
  { value: "SUSPEND", label: "ព្យួរការសិក្សា" },
  { value: "TRANSFER", label: "ដូរ/ផ្ទេរជំនាញ" },
  { value: "DROPPED", label: "បោះបង់ការសិក្សា" },
  { value: "EXAM_BANNED", label: "ដកសិទ្ធប្រឡង" },
  { value: "WAITING_NEXT_TERM", label: "ចាំចូលរៀនវគ្គក្រោយ" },
];

function getUserClassStatusLabel(status) {
  return userClassStatus.find((item) => item.value === status)?.label || status;
}

function statusTagType(status) {
  switch (status) {
    case "STUDY":
      return "success";
    case "SUSPEND":
      return "warning";
    case "TRANSFER":
      return "info";
    case "DROPPED":
      return "danger";
    case "EXAM_BANNED":
      return "danger";
    default:
      return "info";
  }
}
</script>
