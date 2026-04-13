<script setup lang="ts">
import { computed, onMounted } from "vue";
import { useRoute, useRouter } from "vue-router";
import {
  Briefcase,
  DataAnalysis,
  DocumentCopy,
  FolderChecked,
  Management,
  Refresh,
  User,
  UserFilled
} from "@element-plus/icons-vue";

import { useAuthStore } from "../stores/auth";
import { useWorkspaceStore } from "../stores/workspace";

const route = useRoute();
const router = useRouter();
const authStore = useAuthStore();
const workspaceStore = useWorkspaceStore();

const menuDefs = computed(() => {
  const items = [
    { key: "dashboard", label: "Dashboard", icon: DataAnalysis, allowed: true },
    { key: "recruitment", label: "Recruitment", icon: UserFilled, allowed: authStore.canViewRecruitment },
    { key: "compliance", label: "Compliance", icon: FolderChecked, allowed: authStore.user?.permissions.includes("compliance.view") ?? false },
    { key: "cases", label: "Case Ledger", icon: Briefcase, allowed: authStore.user?.permissions.includes("cases.view") ?? false },
    { key: "audit", label: "Audit", icon: DocumentCopy, allowed: authStore.user?.permissions.includes("audit.view") ?? false },
    { key: "admin", label: "Administration", icon: Management, allowed: authStore.canManageAdmin }
  ];

  return items.filter((item) => item.allowed);
});

const currentRouteKey = computed(() => {
  if (route.path.startsWith("/recruitment")) {
    return "recruitment";
  }
  return String(route.name ?? "dashboard");
});
const headerTitle = computed(() => {
  const explicitTitle = route.meta.title;
  if (explicitTitle) {
    return String(explicitTitle);
  }
  return menuDefs.value.find((item) => item.key === currentRouteKey.value)?.label ?? "Dashboard";
});

function handleMenuSelect(key: string) {
  router.push({ name: key });
}

async function logout() {
  await authStore.logout();
  router.push({ name: "login" });
}

onMounted(async () => {
  if (!workspaceStore.summary) {
    await workspaceStore.refreshAll();
  }
});
</script>

<template>
  <el-container class="workspace-shell">
    <el-aside width="280px" class="sidebar">
      <div class="brand">
        <div class="brand-mark">EP</div>
        <div>
          <strong>Eagle Point</strong>
          <p>Pharma operations platform</p>
        </div>
      </div>
      <div class="identity-card">
        <el-avatar :icon="User" size="large" />
        <div>
          <strong>{{ authStore.user?.displayName }}</strong>
          <p>{{ authStore.user?.username }}</p>
        </div>
      </div>
      <el-menu :default-active="currentRouteKey" class="nav-menu" @select="handleMenuSelect">
        <el-menu-item v-for="item in menuDefs" :key="item.key" :index="item.key">
          <el-icon><component :is="item.icon" /></el-icon>
          <span>{{ item.label }}</span>
        </el-menu-item>
      </el-menu>
      <div class="scope-card">
        <p class="eyebrow">Active scope</p>
        <strong>{{ authStore.user?.institution.name }}</strong>
        <p>{{ authStore.user?.department.name }} / {{ authStore.user?.team.name }}</p>
        <el-tag v-for="(scope, index) in authStore.user?.scopes" :key="index" round class="scope-tag">
          {{ workspaceStore.scopeLabel(scope) }}
        </el-tag>
      </div>
      <el-button class="logout-btn" plain @click="logout">Logout</el-button>
    </el-aside>

    <el-container>
      <el-header class="topbar">
        <div>
          <p class="eyebrow">Phase 3</p>
          <h2>{{ headerTitle }}</h2>
        </div>
        <el-space>
          <el-tag type="success" effect="dark">{{ authStore.user?.roles.join(", ") }}</el-tag>
          <el-button :icon="Refresh" @click="workspaceStore.refreshAll">Refresh data</el-button>
        </el-space>
      </el-header>

      <el-main class="content-shell">
        <router-view />
      </el-main>
    </el-container>
  </el-container>
</template>
