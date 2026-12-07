<script setup>
import { ref, reactive, watch, computed, markRaw } from "vue";
import {
  getMajorPrice,
  addFee,
  getFeeschedule,
  getUserClasss,
  getSchoolarship,
  deletefeetransaction,
  deletefee,
  printInvoice,
  getShift,
} from "../src/api/services";
import AppButton from "./AppButton.vue";
import AppDialog from "./AppDialog.vue";
import AppSelect from "./AppSelect.vue";
import AppFilterBar from "./AppFilterBar.vue";
import { useNotification } from "../composables/useNotification.js";
import AppTable from "./AppTable.vue";
import FeeTransactionDialog from "./FeeTransactionDialog.vue";
import InvoicePrint from "./InvoicePrint.vue";
import { ElMessage, ElMessageBox, ElNotification } from "element-plus";
import { Delete } from "@element-plus/icons-vue";

const props = defineProps({
  studentRaw: { type: Object, default: () => ({}) },
  modelValue: { type: Boolean, default: false },
  generations: { type: Array, default: () => [] },
  programmes: { type: Array, default: () => [] },
  majors: { type: Array, default: () => [] },
});

const shifts = ref([]);

const emit = defineEmits(["update:modelValue", "saved"]);
const notify = useNotification();

function errMsg(e, fallback = "មានបញ្ហាក្នុងការទាញទិន្នន័យ") {
  return e?.response?.data?.error || fallback;
}

/* ---------------- delete ---------------- */
async function deleteFeeTransaction(row) {
  try {
    await ElMessageBox.confirm(
      `លុបការបង់ប្រាក់ ${row.fee_transaction_total}$?`,
      "សូមបញ្ជាក់",
      { type: "warning" },
    );
    await deletefeetransaction(row.fee_transacntion_id);
    ElMessage.success("លុបការបង់ប្រាក់បានជោគជ័យ");
    fetchUserClass();
  } catch (e) {
    if (e === "cancel" || e === "close") return;
    ElNotification.error({
      title: "Error",
      message: errMsg(e, "មិនអាចលុបការបង់ប្រាក់បានទេ"),
      offset: 100,
    });
  }
}

async function handleDeleteFee(row) {
  try {
    await ElMessageBox.confirm(
      `តើអ្នកពិតជាចង់លុបថ្លៃសិក្សា ${row.total}$ មែនទេ?`,
      "បញ្ជាក់ការលុប",
      {
        confirmButtonText: "លុប",
        cancelButtonText: "បោះបង់",
        type: "error",
        icon: markRaw(Delete),
        confirmButtonClass: "el-button--danger",
        distinguishCancelAndClose: true,
      },
    );
    await deletefee(row.fee_id);
    ElMessage.success("លុបថ្លៃសិក្សាបានជោគជ័យ");
    fetchUserClass();
  } catch (e) {
    if (e === "cancel" || e === "close") return;
    ElNotification.error({
      title: "កំហុស",
      message: errMsg(e, "មិនអាចលុបថ្លៃសិក្សាបានទេ"),
      offset: 100,
    });
  }
}

/* ---------------- print ---------------- */
const invoiceRef = ref(null);
const invoice = ref({});

async function onPrint(installment) {
  try {
    const res = await printInvoice(installment.fee_transacntion_id);
    invoice.value = res.data.data;
    await invoiceRef.value.print();
  } catch (e) {
    notify.error(errMsg(e, "មិនអាចព្រីនវិក័យបត្របានទេ"));
  }
}

/* ---------------- table config ---------------- */
const title = computed(() =>
  props.studentRaw?.name_kh
    ? `និស្សិតឈ្មោះ ${props.studentRaw.name_kh} | ភេទ ${
        props.studentRaw.gender === 1 ? "ប្រុស" : "ស្រី"
      } | អត្តលេខ ${props.studentRaw.code}`
    : "បង់លុយនិស្សិត",
);

const installmentColumns = [
  { prop: "sequence_no", label: "លើកទី", minWidth: 120, align: "center" },
  { prop: "due_date", label: "ថ្ងៃ-ខែ ត្រូវបង់", minWidth: 120, align: "center" },
  { slot: "amount", label: "ចំនួនត្រូវបង់", minWidth: 120, align: "center" },
  { slot: "fee_transaction_total", label: "ចំនួនបានបង់", minWidth: 120, align: "center" },
  { prop: "status", label: "ស្ថានភាព", minWidth: 120, align: "center" },
];

/* ---------------- state ---------------- */
const saving = ref(false);
const majorprices = ref([]);
const feeschedules = ref([]);
const userClasses = ref([]);
const scholarships = ref([]);
const loadingUserClass = ref(false);

const payDialog = ref(false);
const selectedInstallment = ref(null);

function openPay(installment) {
  selectedInstallment.value = installment;
  payDialog.value = true;
}

async function onPaid() {
  await fetchUserClass();
  emit("saved");
}

const filters = reactive({
  major_id: null,
  generation_id: null,
  programme_id: null,
  year: null,
});

const form = reactive({
  major_price_id: null,
  fee_schedule_id: null,
  scholarship_id: null,
  term: null,
  date: new Date().toISOString().slice(0, 10),
  shift_id: null
});

const yearOptions = [1, 2, 3, 4].map((y) => ({
  label: `ឆ្នាំទី ${y}`,
  value: y,
}));

const termOptions = [1, 2].map((t) => ({
  label: `វគ្គទី ${t}`,
  value: t,
}));

const majorPriceOptions = computed(() =>
  majorprices.value.map((p) => ({
    label: `${p.year_fee}/១ឆ្នាំ | ${p.semester_fee}/១ឆមាស | ${p.quarter_fee}/៣ខែ | ${p.monthly_fee}/១ខែ`,
    value: p.id,
  })),
);

// all filters must be chosen before we can look up a price
const filtersComplete = computed(
  () =>
    !!filters.major_id &&
    !!filters.generation_id &&
    !!filters.programme_id &&
    !!filters.year,
);

/* ---------------- fetchers ---------------- */
async function fetchUserClass() {
  userClasses.value = [];
  if (!props.studentRaw?.id) return;
  loadingUserClass.value = true;
  try {
    const res = await getUserClasss(props.studentRaw.id);
    userClasses.value = res.data.data || [];
  } catch (e) {
    notify.error(errMsg(e));
  } finally {
    loadingUserClass.value = false;
  }
}

async function fetchShifts() {
  shifts.value = [];
  try {
    const res = await getShift();
    shifts.value = (res.data.data || []).map((s) => ({
      label: s.name,
      value: s.id,
    }));
  } catch (e) {
    notify.error(errMsg(e));
  }
}

async function fetchFeeSchedule() {
  try {
    const res = await getFeeschedule();
    feeschedules.value = (res.data.data || []).map((f) => ({
      label: f.description,
      value: f.id,
    }));
  } catch (e) {
    notify.error(errMsg(e));
  }
}

async function fetchSchoolarship() {
  try {
    const res = await getSchoolarship();
    scholarships.value = (res.data.data || []).map((f) => ({
      label: f.description,
      value: f.id,
    }));
  } catch (e) {
    notify.error(errMsg(e));
  }
}

// Prices are driven directly by the filters (no class needed)
async function fetchMajorPrice() {
  majorprices.value = [];
  form.major_price_id = null;
  if (!filtersComplete.value) return;
  try {
    const res = await getMajorPrice({
      major_id: filters.major_id,
      generation_id: filters.generation_id,
      programme_id: filters.programme_id,
      year: filters.year,
    });
    majorprices.value = res.data.data || [];
    if (majorprices.value.length === 1) {
      form.major_price_id = majorprices.value[0].id; // auto-select the only option
    }
  } catch (e) {
    notify.error(errMsg(e));
  }
}

/* ---------------- form ---------------- */
function resetForm() {
  Object.assign(form, {
    major_price_id: null,
    fee_schedule_id: null,
    scholarship_id: null,
    term: null,
    shift_id: null,
    date: new Date().toISOString().slice(0, 10),
  });
  majorprices.value = [];
}

// Dialog opened -> reset and load base data
watch(
  () => props.modelValue,
  (open) => {
    if (!open) return;
    Object.assign(filters, {
      year: null,
      generation_id: null,
      programme_id: null,
      major_id: null,
    });
    resetForm();
    fetchFeeSchedule();
    fetchUserClass();
    fetchSchoolarship();
    fetchShifts(); 
  },
);

// Filters changed -> reload prices
watch(
  filters,
  () => {
    if (!props.modelValue) return;
    fetchMajorPrice();
  },
  { deep: true },
);

function validate() {
  if (!props.studentRaw?.id) return "មិនមាននិស្សិត";
  if (!filters.major_id) return "សូមជ្រើសរើសជំនាញ";
  if (!filters.generation_id) return "សូមជ្រើសរើសជំនាន់";
  if (!filters.programme_id) return "សូមជ្រើសរើសកម្មវិធីសិក្សា";
  if (!filters.year) return "សូមជ្រើសរើសឆ្នាំ";
  if (!form.major_price_id) return "សូមជ្រើសរើសតម្លៃមុខជំនាញ";
  if (!form.fee_schedule_id) return "សូមជ្រើសរើសរបៀបបង់ប្រាក់";
  if (!form.date) return "សូមជ្រើសរើសកាលបរិច្ឆេទ";
  return null;
}

async function submit() {
  const msg = validate();
  if (msg) return notify.error(msg);

  saving.value = true;
  try {
    await addFee({
      student_id: props.studentRaw.id,
      major_id: filters.major_id,
      generation_id: filters.generation_id,
      programme_id: filters.programme_id,
      year: filters.year,
      term: form.term || undefined,
      major_price_id: form.major_price_id,
      fee_schedule_id: form.fee_schedule_id,
      scholarship_id: form.scholarship_id || 0, // 0 = no scholarship
      date: form.date,
      shift_id: form.shift_id
    });
    ElMessage.success("រក្សាទុកបានជោគជ័យ");
    emit("saved");
    emit("update:modelValue", false);
  } catch (e) {
    notify.error(errMsg(e, "មានបញ្ហាក្នុងការរក្សាទុក"));
  } finally {
    saving.value = false;
  }
}
</script>

<template>
  <AppDialog
    :model-value="modelValue"
    @update:model-value="$emit('update:modelValue', $event)"
    :title="title"
    width="95%"
  >
    <AppTable
      expandable
      :show-pagination="false"
      :data="userClasses"
      :loading="loadingUserClass"
      actions-width="90px"
      :columns="[
        { prop: 'major_name', label: 'ជំនាញ', minWidth: 120, align: 'center' },
        {
          slot: 'generation_name',
          label: 'ជំនាន់',
          minWidth: 120,
          align: 'center',
        },
        { slot: 'year', label: 'ឆ្នាំ', minWidth: 40, align: 'center' },
        { prop: 'term', label: 'វគ្គ', minWidth: 40, align: 'center' },
        {
          prop: 'schoolarship',
          label: 'អាហារូបករណ៍',
          minWidth: 120,
          align: 'center',
        },
        {
          prop: 'fee_schedule',
          label: 'របៀបបង់ប្រាក់',
          minWidth: 120,
          align: 'center',
        },
        { slot: 'amount', label: 'សរុប', minWidth: 120, align: 'center' },
        {
          slot: 'discount',
          label: 'បញ្ចុះតម្លៃ',
          minWidth: 120,
          align: 'center',
        },
        {
          slot: 'total',
          label: 'ប្រាក់ត្រូវបង់',
          minWidth: 120,
          align: 'center',
        },
        {
          slot: 'paid_amount',
          label: 'ប្រាក់បានបង់',
          minWidth: 120,
          align: 'center',
        },
      ]"
    >
      <template #class_name="{ row }">
        <el-text size="small"
          >{{ row.class_name }} |
          {{ row.type === "onclass" ? "ផ្ទាល់" : "អនឡាញ" }} |
          <el-text type="danger">{{ row.programme_name }}</el-text></el-text
        >
      </template>
      <template #generation_name="{ row }">
        {{ row.generation_name }}
        <span v-if="row.generation_start || row.generation_end">
          ({{ row.generation_start }} - {{ row.generation_end }})
        </span>
      </template>
      <template #active="{ row }">
        <el-tag :type="row.active ? 'success' : 'info'" size="small">
          {{ row.active ? "កំពុងសិក្សា" : "បានបញ្ចប់" }}
        </el-tag>
      </template>
      <template #year="{ row }">
        <el-statistic
          :value="row.year"
          :value-style="{ fontSize: '15px', color: '#000000' }"
        />
      </template>
      <template #group_name="{ row }">
        <el-statistic
          :value="row.group_name"
          :value-style="{ fontSize: '15px', color: '#000000' }"
        />
      </template>
      <template #term="{ row }">
        <el-statistic
          :value="row.term"
          :value-style="{ fontSize: '15px', color: '#000000' }"
        />
      </template>
      <template #amount="{ row }">
        <el-statistic
          :value="row.amount"
          :formatter="(val) => `${Number(val).toFixed(2)}$`"
          :value-style="{ fontSize: '14px', color: '#000000' }"
        />
      </template>
      <template #discount="{ row }">
        <el-statistic
          :value="row.discount"
          :formatter="(val) => `${Number(val).toFixed(2)}$`"
          :value-style="{ fontSize: '14px', color: '#000000' }"
        />
      </template>
      <template #total="{ row }">
        <el-statistic
          :value="row.total"
          :formatter="(val) => `${Number(val).toFixed(2)}$`"
          :value-style="{ fontSize: '16px', color: '#FF0000' }"
        />
      </template>
      <template #paid_amount="{ row }">
        <el-statistic
          :value="row.paid_amount"
          :formatter="(val) => `${Number(val).toFixed(2)}$`"
          :value-style="{ fontSize: '16px', color: '#06d128' }"
        />
      </template>
      <template #actions="{row}">
              <AppButton
                type="danger"
                plain
                @click="handleDeleteFee(row)"
                block
              >លុបថ្លៃសិក្សា</AppButton>
      </template>
      <template #expand="{ row: userClass }">
        <AppTable
          :show-pagination="false"
          :data="userClass.installments ?? []"
          :columns="installmentColumns"
          actions-width="300"
        >
          <template #amount="{ row: installment }">
            <el-statistic
              :value="installment.amount"
              :formatter="(val) => `${Number(val).toFixed(2)}$`"
              :value-style="{ fontSize: '15px', color: '#FF0000' }"
            />
          </template>
          <template #fee_transaction_total="{row: installment}">
            <el-statistic
              :value="installment.fee_transaction_total"
              :formatter="(val) => `${Number(val).toFixed(2)}$`"
              :value-style="{ fontSize: '15px', color: '#06d128' }"
            />
          </template>
          <template #actions="{ row: installment }">
              <AppButton
                :disabled="installment.status === 'paid'"
                type="success"
                plain
                @click="openPay(installment)"
              >បង់ប្រាក់</AppButton>
              <AppButton
                :disabled="installment.status !== 'paid'"
                @click="onPrint(installment)"
              >ព្រីនវិក័យបត្រ</AppButton>
              <AppButton
                :disabled="installment.status !== 'paid'"
                type="danger"
                plain
                @click="deleteFeeTransaction(installment)"
              >លុបការបង់ប្រាក់</AppButton>
          </template>
        </AppTable>
      </template>
    </AppTable>
    <el-form label-position="top">
      <AppFilterBar
        :fields="[
          { slot: 'major', span: 5 },
          { slot: 'generation', span: 5 },
          { slot: 'programme', span: 5 },
          { slot: 'year', span: 5 },
          {slot: 'shift',span: 4}
        ]"
      >
        <template #major>
          <AppSelect
            v-model="filters.major_id"
            label="សុំចូលរៀនជំនាញ"
            placeholder="ជំនាញ"
            clearable
            size="small"
            :options="majors"
            filterable
          />
        </template>
        <template #generation>
          <AppSelect
            v-model="filters.generation_id"
            label="ជំនាន់"
            placeholder="ជំនាន់"
            clearable
            size="small"
            :options="generations"
          />
        </template>
        <template #programme>
          <AppSelect
            v-model="filters.programme_id"
            label="កម្មវិធីសិក្សា"
            placeholder="កម្មវិធីសិក្សា"
            clearable
            size="small"
            :options="programmes"
          />
        </template>
        <template #year>
          <AppSelect
            v-model="filters.year"
            label="ឆ្នាំ"
            placeholder="ឆ្នាំ"
            clearable
            size="small"
            :options="yearOptions"
          />
        </template>
                <template #shift>
          <AppSelect
            v-model="form.shift_id"
            label="វេនសិក្សា"
            placeholder="វេនសិក្សា"
            clearable
            size="small"
            :options="shifts"
          />
        </template>
      </AppFilterBar>
    </el-form>

<div class="form-grid">
  <AppSelect
    v-model="form.major_price_id"
    placeholder="តម្លៃមុខជំនាញ"
    size="small"
    :options="majorPriceOptions"
    :disabled="!filtersComplete"
  />
  <AppSelect
    v-model="form.term"
    placeholder="វគ្គ"
    clearable
    size="small"
    :options="termOptions"
  />
  <AppSelect
    v-model="form.fee_schedule_id"
    placeholder="របៀបបង់ប្រាក់"
    size="small"
    :options="feeschedules"
  />
  <AppSelect
    v-model="form.scholarship_id"
    placeholder="អាហារូបករណ៍ (បើមាន)"
    clearable
    size="small"
    :options="scholarships"
  />
  <el-date-picker
    v-model="form.date"
    type="date"
    value-format="YYYY-MM-DD"
    placeholder="កាលបរិច្ឆេទ"
    size="small"
    style="width: 100%"
  />
</div>

    <template #footer>
      <AppButton @click="$emit('update:modelValue', false)">បោះបង់</AppButton>
      <AppButton type="primary" :loading="saving" @click="submit"
        >រក្សាទុក</AppButton
      >
    </template>
  </AppDialog>

  <FeeTransactionDialog
    v-model="payDialog"
    :installment="selectedInstallment"
    @saved="onPaid"
  />
  <InvoicePrint ref="invoiceRef" :data="invoice" />
</template>

<style scoped>
.form-grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 16px;
  margin-top: 16px;
}
</style>
