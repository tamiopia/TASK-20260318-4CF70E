<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { ElMessage } from "element-plus";
import { Connection, DataAnalysis } from "@element-plus/icons-vue";

import { getCandidateMatches, getPositionMatches } from "../../api/matching";
import { useWorkspaceStore } from "../../stores/workspace";
import type { MatchResult } from "./types";

const workspaceStore = useWorkspaceStore();

const mode = ref<"candidate" | "position">("candidate");
const selectedCandidateId = ref<number | null>(null);
const selectedPositionId = ref<number | null>(null);
const loading = ref(false);
const matches = ref<MatchResult[]>([]);

const topMatches = computed(() => matches.value.slice(0, 5));

async function loadMatches() {
  loading.value = true;
  try {
    if (mode.value === "candidate" && selectedCandidateId.value) {
      const response = await getCandidateMatches(selectedCandidateId.value);
      matches.value = response.matches;
      return
    }

    if (mode.value === "position" && selectedPositionId.value) {
      const response = await getPositionMatches(selectedPositionId.value);
      matches.value = response.matches;
      return
    }

    matches.value = [];
  } catch (error) {
    ElMessage.error(error instanceof Error ? error.message : "Failed to load match results");
  } finally {
    loading.value = false;
  }
}

onMounted(async () => {
  if (!workspaceStore.candidates.length || !workspaceStore.positions.length) {
    await workspaceStore.loadRecruitment();
  }

  selectedCandidateId.value = workspaceStore.candidates[0]?.id ?? null;
  selectedPositionId.value = workspaceStore.positions[0]?.id ?? null;
  await loadMatches();
});
</script>

<template>
  <div class="toolbar">
    <div>
      <h3>Deterministic match center</h3>
      <p>Scores combine skills at 50%, experience at 30%, and education at 20%, with explainable reasons.</p>
    </div>
  </div>

  <div class="two-col">
    <el-card class="hero-card">
      <template #header><div class="card-head"><el-icon><Connection /></el-icon><span>Match query</span></div></template>
      <el-form label-position="top">
        <el-form-item label="Compare by">
          <el-segmented
            v-model="mode"
            :options="[
              { label: 'Candidate to positions', value: 'candidate' },
              { label: 'Position to candidates', value: 'position' }
            ]"
          />
        </el-form-item>
        <el-form-item v-if="mode === 'candidate'" label="Candidate">
          <el-select v-model="selectedCandidateId" filterable @change="loadMatches">
            <el-option
              v-for="candidate in workspaceStore.candidates"
              :key="candidate.id"
              :label="candidate.fullName"
              :value="candidate.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item v-else label="Position">
          <el-select v-model="selectedPositionId" filterable @change="loadMatches">
            <el-option
              v-for="position in workspaceStore.positions"
              :key="position.id"
              :label="position.title"
              :value="position.id"
            />
          </el-select>
        </el-form-item>
        <el-button type="primary" :loading="loading" @click="loadMatches">Refresh scoring</el-button>
      </el-form>
    </el-card>

    <el-card>
      <template #header><div class="card-head"><el-icon><DataAnalysis /></el-icon><span>Top results</span></div></template>
      <el-empty v-if="!topMatches.length" description="Select a candidate or position to calculate matches." />
      <div v-else class="match-stack">
        <div v-for="match in topMatches" :key="`${match.candidate.id}-${match.position.id}`" class="match-tile">
          <div class="match-head">
            <div>
              <strong>{{ mode === 'candidate' ? match.position.title : match.candidate.fullName }}</strong>
              <p>{{ match.position.department.name }} / {{ match.position.team.name }}</p>
            </div>
            <el-progress type="dashboard" :percentage="match.score" :stroke-width="10" />
          </div>
          <p class="match-summary">{{ match.reasons.join(" | ") }}</p>
          <div class="pill-row">
            <span v-for="skill in match.matchedSkills" :key="skill" class="pill">{{ skill }}</span>
          </div>
          <div v-if="match.missingSkills.length" class="pill-row">
            <span v-for="skill in match.missingSkills" :key="skill" class="pill muted">Missing: {{ skill }}</span>
          </div>
          <div class="match-grid">
            <div>
              <h4>Similar candidates</h4>
              <el-tag v-for="candidate in match.similarCandidates" :key="candidate.id" class="inline-tag">{{ candidate.fullName }}</el-tag>
            </div>
            <div>
              <h4>Similar positions</h4>
              <el-tag v-for="position in match.similarPositions" :key="position.id" class="inline-tag">{{ position.title }}</el-tag>
            </div>
          </div>
        </div>
      </div>
    </el-card>
  </div>
</template>
