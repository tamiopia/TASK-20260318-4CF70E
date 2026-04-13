<script setup lang="ts">
import { reactive, ref } from "vue";
import { useRouter } from "vue-router";
import { Lock } from "@element-plus/icons-vue";
import { ElMessage } from "element-plus";

import { useAuthStore } from "../../stores/auth";
import { useWorkspaceStore } from "../../stores/workspace";

const router = useRouter();
const authStore = useAuthStore();
const workspaceStore = useWorkspaceStore();

const loginForm = reactive({
  username: "admin",
  password: "admin1234"
});

const busy = ref(false);

async function login() {
  busy.value = true;
  try {
    await authStore.login(loginForm);
    await workspaceStore.refreshAll();
    ElMessage.success("Signed in successfully.");
    router.push({ name: "dashboard" });
  } catch (error) {
    ElMessage.error(error instanceof Error ? error.message : "Login failed");
  } finally {
    busy.value = false;
  }
}
</script>

<template>
  <el-card class="login-card" shadow="never">
    <template #header>
      <div class="card-head"><el-icon><Lock /></el-icon><span>Secure Sign In</span></div>
    </template>
    <el-form label-position="top" @submit.prevent="login">
      <el-form-item label="Username"><el-input v-model="loginForm.username" /></el-form-item>
      <el-form-item label="Password"><el-input v-model="loginForm.password" type="password" show-password /></el-form-item>
      <el-button type="primary" class="full-width" :loading="busy" @click="login">Sign in</el-button>
    </el-form>
    <div class="seed-box">
      <strong>Demo accounts</strong>
      <p><code>admin / admin1234</code></p>
      <p><code>recruiter.north / recruit1234</code></p>
      <p><code>compliance.lead / compliance1234</code></p>
    </div>
  </el-card>
</template>
