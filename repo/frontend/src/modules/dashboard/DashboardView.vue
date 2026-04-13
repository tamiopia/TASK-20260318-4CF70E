<script setup lang="ts">
import { onMounted } from "vue";
import { DataAnalysis, UserFilled } from "@element-plus/icons-vue";

import { useWorkspaceStore } from "../../stores/workspace";

const workspaceStore = useWorkspaceStore();

onMounted(async () => {
  if (!workspaceStore.summary) {
    await workspaceStore.refreshAll();
  }
});
</script>

<template>
  <div class="stats-grid">
    <el-card v-for="card in workspaceStore.dashboardCards" :key="card.label" class="stat-card" shadow="hover">
      <p>{{ card.label }}</p>
      <strong>{{ card.value }}</strong>
    </el-card>
  </div>
  <div class="two-col">
    <el-card class="hero-card">
      <template #header><div class="card-head"><el-icon><DataAnalysis /></el-icon><span>Operations snapshot</span></div></template>
      <p>The dashboard now reflects scoped records, recruitment capacity, and open-position pressure across the user's data slice.</p>
      <el-steps :active="3" finish-status="success" align-center>
        <el-step title="Foundation" description="Sessions and seeded access" />
        <el-step title="RBAC" description="Role and scope enforcement" />
        <el-step title="Recruitment" description="Candidates, positions, merge log" />
      </el-steps>
    </el-card>
    <el-card>
      <template #header><div class="card-head"><el-icon><UserFilled /></el-icon><span>Visible users</span></div></template>
      <el-table :data="workspaceStore.visibleUsers" stripe>
        <el-table-column prop="displayName" label="Name" />
        <el-table-column prop="username" label="Username" />
        <el-table-column label="Roles">
          <template #default="{ row }">
            <el-tag v-for="role in row.roles" :key="role" size="small" class="inline-tag">{{ role }}</el-tag>
          </template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>
