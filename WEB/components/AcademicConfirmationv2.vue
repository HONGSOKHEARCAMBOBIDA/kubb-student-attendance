<template>
  <div style="text-align: right; margin-bottom: 8px">
    <AppButton icon="Printer" type="primary" @click="print">បោះពុម្ព</AppButton>
  </div>

  <div class="paper" ref="paperEl" v-if="d">
    <div class="photo">Photo</div>

    <div class="title">
      <h2 class="moul">លិខិតបញ្ជាក់ការសិក្សា</h2>
      <h2 class="en-bold">ACADEMIC CONFIRMATION</h2>
      <img :src="taktieng" class="logo" alt="" />
    </div>

    <!-- Authority -->
    <div class="row center">
      <div class="half moul col">
        <div>សាកលវិទ្យាធិការ</div>
        <div>នៃសាកលវិទ្យាល័យខេមរៈ</div>
        <div>បញ្ជាក់ថា</div>
      </div>
      <div class="half en col">
        <div>Under Authority of the rector</div>
        <div>of Khemarak University</div>
        <div>Certifies that</div>
      </div>
    </div>

    <!-- Name -->
    <div class="row">
      <div class="half kh">
        <span>ឈ្មោះ :</span><span class="v g moul-s">{{ d.name_kh }}</span>
        <span>ភេទ:</span><span class="v">{{ d.gender_kh }}</span>
        <span>សញ្ជាតិ</span><span class="v">{{ d.national_kh }}</span>
      </div>
      <div class="half en">
        <span>Name</span><span class="v g">{{ d.name_en }}</span>
        <span>Sex:</span><span class="v">{{ d.gender_en }}</span>
        <span>Nationality:</span><span class="v">{{ d.national_en }}</span>
      </div>
    </div>

    <!-- ID -->
    <div class="row">
      <div class="half kh">
        <span>អត្តលេខ:</span><span class="v g">{{ d.code_kh }}</span>
        <span>{{ d.campus_kh }} សាខាខេត្តបាត់ដំបង</span>
      </div>
      <div class="half en">
        <span>ID:</span><span class="v g">{{ d.code_en }}</span>
        <span>{{ d.campus_en }} Battambang Branch</span>
      </div>
    </div>

    <!-- DOB -->
    <div class="row">
      <div class="half kh">
        <span>ថ្ងៃ-ខែ-ឆ្នាំកំណើត :</span><span class="v g">{{ d.dob_kh }}</span>
      </div>
      <div class="half en">
        <span>Date of Birth :</span><span class="v g">{{ d.dob_en }}</span>
      </div>
    </div>

    <!-- Place of birth -->
    <div class="row">
      <div class="half kh">
        <span>ទីកន្លែងកំណើត :</span>
        <EditableText class="v g" v-model="birthKh" />
      </div>
      <div class="half en">
        <span>Place of Birth :</span>
        <EditableText class="v g" v-model="birthEn" />
      </div>
    </div>

    <!-- Address 1 -->
    <div class="row">
      <div class="half kh">
        <span>អាសយដ្ឋានបច្ចុប្បន្ន : ភូមិ</span><span class="v g">{{ d.village_kh }}</span>
        <span>{{ d.is_capital ? "សង្កាត់" : "ឃុំ" }}</span><span class="v g">{{ d.communce_kh }}</span>
      </div>
      <div class="half en">
        <span>Current Address : Village</span><span class="v g">{{ d.village_en }}</span>
        <span>{{ d.is_capital ? "Sangkat" : "Commune" }}</span><span class="v g">{{ d.communce_en }}</span>
      </div>
    </div>

    <!-- Address 2 -->
    <div class="row">
      <div class="half kh">
        <span>{{ d.is_capital ? "ខណ្ឌ" : "ស្រុក" }}</span><span class="v g">{{ d.district_kh }}</span>
        <span>{{ d.is_capital ? "រាជធានី" : "ខេត្ត" }}</span><span class="v g">{{ d.province_kh }}</span>
      </div>
      <div class="half en">
        <span>{{ d.is_capital ? "Khan" : "District" }}</span><span class="v g">{{ d.district_en }}</span>
        <span>{{ d.is_capital ? "Capital" : "Province" }}</span><span class="v g">{{ d.province_en }}</span>
      </div>
    </div>

    <!-- Level -->
    <div class="row">
      <div class="half kh">
        <span>ពិតជានិស្សិតថ្នាក់</span><span class="v moul-s">{{ d.programme_kh }}</span>
        <span>ឆ្នាំទី</span><span class="v">{{ d.year_kh }}</span>
        <span>ឆមាសទី</span><span class="v">{{ d.semester_kh }}</span>
      </div>
      <div class="half en wrap">
        <span>Is The</span><span class="v">{{ d.semester_en }}<sup>{{ ordinal(d.semester_en) }}</sup></span>
        <span>Semester,</span><span class="v">{{ d.year_en }}<sup>{{ ordinal(d.year_en) }}</sup></span>
        <span>Year of</span><span class="v">{{ d.programme_en }}</span>
        <span>'s Student</span>
      </div>
    </div>

    <!-- Faculty -->
    <div class="row">
      <div class="half kh">
        <span>មហាវិទ្យាល័យ</span><span class="v g">{{ d.faculty_kh }}</span>
      </div>
      <div class="half en">
        <span>Faculty of</span><span class="v g">{{ d.faculty_en }}</span>
      </div>
    </div>

    <!-- Major -->
    <div class="row">
      <div class="half kh">
        <span>ឯកទេស</span><span class="v g">{{ d.major_kh }}</span>
      </div>
      <div class="half en">
        <span>Speciality in</span><span class="v g">{{ d.major_en }}</span>
      </div>
    </div>

    <!-- Academic year -->
    <div class="row">
      <div class="half kh">
        <span>ក្នុងឆ្នាំសិក្សា</span>
        <span class="v g">{{ d.start_kh }}-{{ d.end_kh }}</span>
        <span>ប្រាកដមែន ។</span>
      </div>
      <div class="half en">
        <span>In the academic year</span>
        <span class="v g">{{ d.start_en }}-{{ d.end_en }}</span>
      </div>
    </div>

    <!-- Purpose -->
    <div class="purpose">
      <p class="kh">លិខិតនេះ ចេញឱ្យសាមីខ្លួនប្រើប្រាស់តាមការដែលអាចប្រើបាន ។</p>
      <p class="en">This confirmation is issued for any official purposes it may serve</p>
    </div>

    <!-- Signature -->
    <div class="sign">
      <EditableText v-model="lunar" />
      <EditableText v-model="issuedKhText" />
      <EditableText class="en" v-model="issuedEnText" />
      <EditableText class="moul" v-model="titleText" />
      <EditableText class="moul" v-model="signerTitleText" />
      <div style="height: 60px"></div>
      <EditableText class="moul" v-model="signerNameText" />
    </div>
  </div>
</template>

<script setup>
import { computed, ref, watch } from "vue";
import AppButton from "./AppButton.vue";
import EditableText from "./EditableText.vue";

const taktieng = "/image.png";
const paperEl = ref(null);

const props = defineProps({
  data: { type: Object, default: null },
  issuedKhLunar: { type: String, default: "" },
  issuedKh: { type: String, default: "" },
  issuedEn: { type: String, default: "" },
  signerTitle: { type: String, default: "សាកលវិទ្យាធិការរង" },
  signerName: { type: String, default: "" },
});

const d = computed(() => props.data);

const lunar = ref(props.issuedKhLunar);
const issuedKhText = ref(props.issuedKh);
const issuedEnText = ref(props.issuedEn);
const titleText = ref("ជ.សាកលវិទ្យាធិការ");
const signerTitleText = ref(props.signerTitle);
const signerNameText = ref(props.signerName);
const birthKh = ref("");
const birthEn = ref("");

watch(() => props.issuedKhLunar, (v) => (lunar.value = v));
watch(() => props.issuedKh, (v) => (issuedKhText.value = v));
watch(() => props.issuedEn, (v) => (issuedEnText.value = v));
watch(() => props.signerTitle, (v) => (signerTitleText.value = v));
watch(() => props.signerName, (v) => (signerNameText.value = v));

// 1st, 2nd, 3rd, 4th ...
function ordinal(n) {
  const v = Number(n);
  if (!v) return "";
  if (v % 100 >= 11 && v % 100 <= 13) return "th";
  return { 1: "st", 2: "nd", 3: "rd" }[v % 10] || "th";
}

// Wait until images in an element are loaded
function waitForImages(element) {
  const images = element.querySelectorAll("img");
  return Promise.all(
    [...images].map((img) => {
      if (img.complete) return Promise.resolve();
      return new Promise((resolve) => {
        img.addEventListener("load", resolve, { once: true });
        img.addEventListener("error", resolve, { once: true });
      });
    })
  );
}

// Print: copy the paper to <body>, hide the app, print, then clean up
async function print() {
  const src = paperEl.value;
  if (!src) return;

  await document.fonts.ready;

  document.getElementById("print-root")?.remove();

  const root = document.createElement("div");
  root.id = "print-root";
  root.appendChild(src.cloneNode(true));
  document.body.appendChild(root);
  document.body.classList.add("printing");

  await waitForImages(root);
  await document.fonts.ready;
  // wait for the browser to lay out the copy
  await new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r)));

  const cleanup = () => {
    document.body.classList.remove("printing");
    root.remove();
    window.removeEventListener("afterprint", cleanup);
  };
  window.addEventListener("afterprint", cleanup);

  window.print();
}

defineExpose({ print });
</script>

<style scoped>
@import url("https://fonts.googleapis.com/css2?family=Moul&family=Battambang:wght@400;700&display=swap");

.paper {
  position: relative;
  width: 210mm;
  box-sizing: border-box;
  padding: 0 10mm;
  background: #fff;
  color: #000;
  font-family: "Battambang", Arial, sans-serif;
  font-size: 14px;
  line-height: 1.6;
}

.moul { font-family: "Moul", serif; font-weight: 400; }
.moul-s { font-family: "Moul", serif; font-size: 13px; }
.en, .en-bold { font-family: Arial, sans-serif; }
.en-bold { font-weight: 700; }

.photo {
  position: absolute;
  top: 0;
  right: 10mm;
  width: 120px;
  height: 128px;
  border: 2px solid #000;
  border-radius: 6px;
  display: flex;
  align-items: flex-end;
  justify-content: center;
  padding-bottom: 6px;
  font: 700 12px Arial;
}

.title { text-align: center; padding-top: 60px; }
.title h2 { margin: 0; font-size: 20px; }
.logo { width: 110px; height: 25px; margin: 6px auto; display: block; }

/* One row = two halves (Khmer left, English right) */
.row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  column-gap: 12px;
  margin-top: 5px;
}

/* Each half: label, value, label, value ... in one line */
.half {
  display: flex;
  align-items: flex-end;
  gap: 4px;
  min-width: 0;
  white-space: nowrap;
}
.half.kh { font-size: 15px; }
.half.en { font-size: 13px; font-family: Arial, sans-serif; }
.half.wrap { flex-wrap: wrap; }

.v {
  border-bottom: 1px dotted #000;
  padding: 0 4px;
  text-align: center;
}

/* "g" = grow: only this value stretches */
.v.g {
  flex: 1;
  min-width: 0;
  overflow: hidden;
}

.center { text-align: center; }
.col {
  flex-direction: column;
  align-items: center;
  font-size: 16px;
  line-height: 1.9;
}

.purpose { text-align: center; margin-top: 18px; font-size: 17px; }
.purpose p { margin: 4px 0; }

.sign { width: 50%; margin: 18px 0 0 auto; text-align: center; font-size: 16px; }
</style>

<!-- Global print styles -->
<style>
#print-root { display: none; }

@media print {
  @page { size: A4 portrait; margin: 0; }

  html,
  body {
    width: 100% !important;
    height: auto !important;
    margin: 0 !important;
    padding: 0 !important;
    overflow: visible !important;
    background: #fff !important;
  }

  /* remove the app, dialog and overlay from layout */
  body.printing > *:not(#print-root) { display: none !important; }

  body.printing > #print-root {
    display: block !important;
    width: 210mm !important;
    margin: 0 !important;
    padding: 0 !important;
  }

  #print-root .paper {
    position: relative !important;
    width: 210mm !important;
    margin: 0 !important;
    box-sizing: border-box !important;
     padding-top: 100px !important;
  }
  #print-root .photo {
  top: 100px !important;
}

  * {
    -webkit-print-color-adjust: exact !important;
    print-color-adjust: exact !important;
  }
}
</style>