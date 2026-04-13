<template>
  <section class="login-shell">
    <div class="login-promo">
      <p class="eyebrow">Phase 3 Recruitment Core</p>
      <h1>Beautiful operations UI for compliance and talent teams</h1>
      <p>Element Plus now powers the shell, sidebar, cards, tables, dialogs, and dashboard views.</p>
      <div class="promo-grid">
        <div><el-icon><DataAnalysis /></el-icon><span>Live dashboard metrics</span></div>
        <div><el-icon><UserFilled /></el-icon><span>Candidate pipeline workspace</span></div>
        <div><el-icon><Management /></el-icon><span>Role and scope control</span></div>
      </div>
    </div>

    <router-view />
  </section>
</template>

<script setup lang="ts">
import { DataAnalysis, Management, UserFilled } from "@element-plus/icons-vue";
</script>
