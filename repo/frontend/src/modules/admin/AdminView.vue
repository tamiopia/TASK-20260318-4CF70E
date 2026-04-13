<script setup lang="ts">
import { computed, onMounted, reactive } from "vue";
import { ArrowRight, Management } from "@element-plus/icons-vue";
import { ElMessage, ElMessageBox } from "element-plus";

import { useWorkspaceStore } from "../../stores/workspace";

const workspaceStore = useWorkspaceStore();

const adminAssignment = reactive({
  userId: "",
  roleCode: "",
  scopeIndex: "0"
});

const selectedUser = computed(() => workspaceStore.visibleUsers.find((entry) => String(entry.id) === adminAssignment.userId) ?? null);

onMounted(async () => {
  await workspaceStore.loadAdmin();
  if (!workspaceStore.visibleUsers.length) {
    await workspaceStore.loadDashboard();
  }
  adminAssignment.userId = String(workspaceStore.visibleUsers[0]?.id ?? "");
  adminAssignment.roleCode = workspaceStore.roles[0]?.code ?? "";
});

async function applyAssignment() {
  if (!selectedUser.value) {
    return;
  }

  await ElMessageBox.confirm("Apply the selected role and scope to this user?", "Confirm assignment", { type: "warning" });
  await workspaceStore.assignRoleAndScope(adminAssignment.userId, adminAssignment.roleCode, adminAssignment.scopeIndex);
  ElMessage.success("Assignment updated.");
}
</script>

<template>
  <el-row :gutter="20">
    <el-col :lg="11" :span="24">
      <el-card>
        <template #header><div class="card-head"><el-icon><Management /></el-icon><span>Role and scope assignments</span></div></template>
        <el-form label-position="top">
          <el-form-item label="User">
            <el-select v-model="adminAssignment.userId" filterable>
              <el-option
                v-for="item in workspaceStore.visibleUsers"
                :key="item.id"
                :label="`${item.displayName} (${item.username})`"
                :value="String(item.id)"
              />
            </el-select>
          </el-form-item>
          <el-form-item label="Role">
            <el-select v-model="adminAssignment.roleCode">
              <el-option v-for="role in workspaceStore.roles" :key="role.code" :label="role.name" :value="role.code" />
            </el-select>
          </el-form-item>
          <el-form-item label="Scope">
            <el-select v-model="adminAssignment.scopeIndex">
              <el-option
                v-for="(option, index) in workspaceStore.scopeOptions"
                :key="option.label"
                :label="option.label"
                :value="String(index)"
              />
            </el-select>
          </el-form-item>
          <el-button type="primary" @click="applyAssignment">Apply assignment</el-button>
        </el-form>
      </el-card>
    </el-col>
    <el-col :lg="13" :span="24">
      <el-card>
        <template #header><div class="card-head"><el-icon><ArrowRight /></el-icon><span>Organization structure</span></div></template>
        <div v-for="institution in workspaceStore.institutions" :key="institution.id" class="org-card">
          <strong>{{ institution.name }}</strong>
          <p>{{ institution.code }}</p>
          <div v-for="department in institution.departments" :key="department.id" class="org-branch">
            <span>{{ department.name }}</span>
            <small>{{ department.teams.map((team) => team.name).join(", ") }}</small>
          </div>
        </div>
      </el-card>
    </el-col>
  </el-row>
</template>
