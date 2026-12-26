import { createRouter, createWebHistory } from "vue-router";
import { useUserDataStore } from "../stores/user_data";
import { useAuthStore } from "../stores/auth.js";
const routes = [
  {
    path: "/login",
    name: "Login",
    component: () => import("../views/Login.vue"),
    meta: { public: true },
  },
  {
    path: "/",
    component: () => import("../views/Layout.vue"),
    redirect: "/Dashboard",
    children: [
      {
        path: "dashboard",
        name: "Dashboard",
        component: () => import("../views/Dashboard.vue"),
        meta: {
          title: "សង្ខែបទិន្ន័យ",
          icon: "Odometer",
          short: "ទិន្ន័យ",
          showInNav: true,
        },
      },
      {
        path: "company",
        name: "Company",
        component: () => import("../views/Company.vue"),
        meta: {
          title: "ថ្នាក់រៀន",
          icon: "OfficeBuilding",
          short: "ថ្នាក់រៀន",
          showInNav: false,
        },
      },
      {
        path: "users",
        name: "Users",
        component: () => import("../views/Users.vue"),
        meta: {
          title: "បុគ្គលិក",
          icon: "User",
          short: "បុគ្គលិក",
          showInNav: false,
        },
      },
      {
        path: "leavetype",
        name: "LeaveType",
        component: () => import("../views/LeaveType.vue"),
        meta: {
          title: "ប្រភេទច្បាប់",
          icon: "List",
          short: "ប្រភេទច្បាប់",
          showInNav: false,
        },
      },
      {
        path: "leaverequest",
        name: "LeaveRequest",
        component: () => import("../views/LeaveRequest.vue"),
        meta: {
          title: "សិស្សសុំច្បាប់",
          icon: "Promotion",
          short: "សិស្សសុំច្បាប់",
          showInNav: false,
        },
      },
      {
        path: "Notpermissionleave",
        name: "Notpermissionleave",
        component: () => import("../views/Notpermissionleave.vue"),
        meta: {
          title: "សិស្សឈប់មិនសុំច្បាប់",
          icon: "Promotion",
          short: "សិស្សឈប់មិនសុំច្បាប់",
          showInNav: false,
        },
      },
      {
        path: "NotpermissionleaveCopy",
        name: "NotpermissionleaveCopy",
        component: () => import("../views/NotpermissionleaveCopy.vue"),
        meta: {
          title: "បញ្ចូលវត្តមានថ្នាក់ចន្ទ-សុក្រ",
          icon: "Promotion",
          short: "បញ្ចូលវត្តមានថ្នាក់ចន្ទ-សុក្រ",
          showInNav: false,
        },
      },
      {
        path: "role",
        name: "Role",
        component: () => import("../views/Role.vue"),
        meta: {
          title: "សិទ្ធ",
          icon: "User",
          short: "សិទ្ធ",
          showInNav: true,
          permission: "add.role.has.permission",
        },
      },
      {
        path: "attendance",
        name: "Attendance",
        component: () => import("../views/Attendance.vue"),
        meta: {
          title: "វត្តមាន",
          icon: "Clock",
          short: "វត្តមាន",
          showInNav: false,
        },
      },
      {
        path: "AttendanceReport",
        name: "AttendanceReport",
        component: () => import("../views/AttendanceReport.vue"),
        meta: {
          title: "របាយការណ៍វត្តមាន",
          icon: "Clock",
          short: "របាយការណ៍វត្តមាន",
          showInNav: false,
        },
      },
      {
        path: "payroll",
        name: "Payroll",
        component: () => import("../views/Payroll.vue"),
        meta: {
          title: "បេីកប្រាក់ខែ",
          icon: "Money",
          short: "បេីកប្រាក់ខែ",
          permission: "add.payroll",
          showInNav: false,
        },
      },
      {
        path: "payrolllist",
        name: "Payrolllist",
        component: () => import("../views/PayrollList.vue"),
        meta: {
          title: "របាយការណ៍បើកប្រាក់ខែ",
          icon: "Money",
          short: "របាយការណ៍បើកប្រាក់ខែ",
          showInNav: false,
        },
      },
      {
        path: "createattendance",
        name: "CreateAttendance",
        component: () => import("../views/CreateAttendance.vue"),
        meta: { title: "ចុះវត្តមាន", showInNav: false }, // no showInNav -> hidden from sidebar
      },
      {
        path: "profile",
        name: "Profile",
        component: () => import("../views/Profile.vue"),
        meta: {
          title: "ប្រវត្តរូប",
          icon: "Setting",
          short: "ប្រវត្ត",
          showInNav: false,
        },
      },
      {
        path: "backup",
        name: "Backup",
        component: () => import("../views/Backup.vue"),
        meta: {
          title: "Backup",
          icon: "Download",
          short: "Backup",
          permission: "view.backup",
          showInNav: false,
        },
      },
      {
        path: "/:pathMatch(.*)*",
        name: "NotFound",
        component: () => import("../views/NotFound.vue"),
      },
      {
        path: "subject",
        name: "subject",
        component: () => import("../views/subject.vue"),
        meta: { title: "មុខវិជ្ជា", showInNav: false }, // no showInNav -> hidden from sidebar
      },
      {
        path: "Major",
        name: "Major",
        component: () => import("../views/Major.vue"),
        meta: { title: "Major", showInNav: false }, // no showInNav -> hidden from sidebar
      },
      {
        path: "AttendanceForUpdate",
        name: "AttendanceForUpdate",
        component: () => import("../views/AttendanceForUpdate.vue"),
        meta: { title: "កែវត្តមាន", showInNav: false }, // no showInNav -> hidden from sidebar
      },
      {
        path: "Generation",
        name: "Generation",
        component: () => import("../views/Generation.vue"),
        meta: { title: "ជំនាន់", showInNav: false }, // no showInNav -> hidden from sidebar
      },
      {
        path: "Shift",
        name: "Shift",
        component: () => import("../views/Shift.vue"),
        meta: { title: "ម៉ោងសិក្សា", showInNav: false }, // no showInNav -> hidden from sidebar
      },
      {
        path: "Income",
        name: "Income",
        component: () => import("../views/IncomeView.vue"),
        meta: { title: "បញ្ជីចំណូល", showInNav: false }, // no showInNav -> hidden from sidebar
      },
      {
        path: "Schoolarship",
        name: "Schoolarship",
        component: () => import("../views/Schoolarship.vue"),
        meta: { title: "អាហារូបករណ៍", showInNav: false }, // no showInNav -> hidden from sidebar
      },
      {
        path: "Report",
        name: "Report",
        component: () => import("../views/Report.vue"),
        redirect: "/Report/TeacherSchedule",
        meta: { title: "របាយការណ៍ផ្សេងៗ", showInNav: false },
        children: [
          {
            path: "TeacherSchedule",
            name: "TeacherSchedule",
            component: () => import("../views/TeacherSchedule.vue"),
            meta: { title: "កាលវិភាគប្រចាំសាប្ដាហ៍", showInNav: false },
          },
          {
            path: "teaching-hours",
            name: "ReportTeachingHours",
            component: () => import("../views/TeachingHours.vue"),
            meta: { title: "របាយការណ៍ម៉ោងប្រៀន", showInNav: false },
          },
          {
            path: "teacher-attendandce",
            name: "ReportTeachingAttendance",
            component: () => import("../views/TeacherAttendance.vue"),
            meta: { title: "របាយការណ៍វត្តមានសាស្រ្តាចារ្យ", showInNav: false },
          },
        ],
      },
    ],
  },
];

const router = createRouter({
  linkActiveClass: "font-bold",
  linkExactActiveClass: "font-bold",
  history: createWebHistory(),
  routes,
});

router.beforeEach((to) => {
  const userDataStore = useUserDataStore();
  const auth = useAuthStore();
  if (!to.meta.public && !auth.isLoggedIn) {
    return { name: "Login" };
  }
  if (to.name === "Login" && auth.isLoggedIn) {
    return { name: "Dashboard" };
  }
  if (to.meta.permission) {
    const hasPermission = userDataStore.permissions?.some(
      (p) => p.name === to.meta.permission,
    );
    if (!hasPermission) {
      return { name: "Dashboard" };
    }
  }
  if (to.meta.title) {
    document.title = to.meta.title;
  }
});

export default router;
