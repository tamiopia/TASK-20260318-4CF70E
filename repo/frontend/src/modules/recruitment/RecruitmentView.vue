<script setup lang="ts">
import { onMounted, reactive, ref } from "vue";
import { Briefcase, DocumentCopy, Plus, UserFilled, Upload } from "@element-plus/icons-vue";
import { ElMessage, ElMessageBox } from "element-plus";

import type { Candidate, CandidateInput, Position, PositionInput } from "../../stores/workspace";
import { useWorkspaceStore } from "../../stores/workspace";

const workspaceStore = useWorkspaceStore();

const candidateDialogOpen = ref(false);
const positionDialogOpen = ref(false);
const mergeDialogOpen = ref(false);
const editingCandidateId = ref<number | null>(null);
const editingPositionId = ref<number | null>(null);
const selectedCandidateId = ref<number | null>(null);

const candidateForm = reactive({
  fullName: "",
  email: "",
  phone: "",
  idNumber: "",
  educationLevel: "Bachelor",
  yearsExperience: 3,
  skillsText: "",
  tagsText: "",
  customFieldsText: "",
  institutionId: 1,
  departmentId: 1,
  teamId: 1
});

const positionForm = reactive({
  title: "",
  educationLevel: "Bachelor",
  minYearsExperience: 3,
  requiredSkillsText: "",
  tagsText: "",
  customFieldsText: "",
  institutionId: 1,
  departmentId: 1,
  teamId: 1
});

const mergeForm = reactive({
  targetCandidateId: 0,
  reason: "Same phone or ID detected during review"
});

function parseList(value: string) {
  return value.split(",").map((entry) => entry.trim()).filter(Boolean);
}

function parseMap(value: string) {
  return value
    .split(",")
    .map((entry) => entry.trim())
    .filter(Boolean)
    .reduce<Record<string, string>>((acc, entry) => {
      const [key, rawValue] = entry.split(":");
      if (key && rawValue) {
        acc[key.trim()] = rawValue.trim();
      }
      return acc;
    }, {});
}

function openCandidateDialog(candidate?: Candidate) {
  editingCandidateId.value = candidate?.id ?? null;
  selectedCandidateId.value = candidate?.id ?? null;
  candidateForm.fullName = candidate?.fullName ?? "";
  candidateForm.email = candidate?.email ?? "";
  candidateForm.phone = "";
  candidateForm.idNumber = "";
  candidateForm.educationLevel = candidate?.educationLevel ?? "Bachelor";
  candidateForm.yearsExperience = candidate?.yearsExperience ?? 3;
  candidateForm.skillsText = candidate?.skills.join(", ") ?? "";
  candidateForm.tagsText = candidate?.tags.join(", ") ?? "";
  candidateForm.customFieldsText = Object.entries(candidate?.customFields ?? {}).map(([key, value]) => `${key}:${value}`).join(", ");
  candidateForm.institutionId = candidate?.institution.id ?? 1;
  candidateForm.departmentId = candidate?.department.id ?? 1;
  candidateForm.teamId = candidate?.team.id ?? 1;
  candidateDialogOpen.value = true;
}

function openPositionDialog(position?: Position) {
  editingPositionId.value = position?.id ?? null;
  positionForm.title = position?.title ?? "";
  positionForm.educationLevel = position?.educationLevel ?? "Bachelor";
  positionForm.minYearsExperience = position?.minYearsExperience ?? 3;
  positionForm.requiredSkillsText = position?.requiredSkills.join(", ") ?? "";
  positionForm.tagsText = position?.tags.join(", ") ?? "";
  positionForm.customFieldsText = Object.entries(position?.customFields ?? {}).map(([key, value]) => `${key}:${value}`).join(", ");
  positionForm.institutionId = position?.institution.id ?? 1;
  positionForm.departmentId = position?.department.id ?? 1;
  positionForm.teamId = position?.team.id ?? 1;
  positionDialogOpen.value = true;
}

function openMergeDialog(candidate: Candidate) {
  selectedCandidateId.value = candidate.id;
  mergeForm.targetCandidateId = workspaceStore.candidates.find((entry) => entry.id !== candidate.id)?.id ?? 0;
  mergeDialogOpen.value = true;
}

async function saveCandidate() {
  const payload: CandidateInput = {
    fullName: candidateForm.fullName,
    email: candidateForm.email,
    phone: candidateForm.phone,
    idNumber: candidateForm.idNumber,
    educationLevel: candidateForm.educationLevel,
    yearsExperience: candidateForm.yearsExperience,
    skills: parseList(candidateForm.skillsText),
    tags: parseList(candidateForm.tagsText),
    customFields: parseMap(candidateForm.customFieldsText),
    institutionId: candidateForm.institutionId,
    departmentId: candidateForm.departmentId,
    teamId: candidateForm.teamId
  };

  try {
    await workspaceStore.saveCandidateRecord(editingCandidateId.value, payload);
    candidateDialogOpen.value = false;
    ElMessage.success("Candidate saved.");
  } catch (error) {
    const duplicate = (error as Error & { payload?: { duplicate?: { fullName?: string; reason?: string } } }).payload?.duplicate;
    if (duplicate) {
      await ElMessageBox.alert(`${duplicate.fullName}: ${duplicate.reason}`, "Duplicate candidate", { type: "warning" });
      return;
    }
    ElMessage.error(error instanceof Error ? error.message : "Failed to save candidate");
  }
}

async function savePosition() {
  const payload: PositionInput = {
    title: positionForm.title,
    educationLevel: positionForm.educationLevel,
    minYearsExperience: positionForm.minYearsExperience,
    requiredSkills: parseList(positionForm.requiredSkillsText),
    tags: parseList(positionForm.tagsText),
    customFields: parseMap(positionForm.customFieldsText),
    institutionId: positionForm.institutionId,
    departmentId: positionForm.departmentId,
    teamId: positionForm.teamId
  };

  try {
    await workspaceStore.savePositionRecord(editingPositionId.value, payload);
    positionDialogOpen.value = false;
    ElMessage.success("Position saved.");
  } catch (error) {
    ElMessage.error(error instanceof Error ? error.message : "Failed to save position");
  }
}

async function submitMerge() {
  if (!selectedCandidateId.value) {
    return;
  }

  await workspaceStore.recordMerge(selectedCandidateId.value, {
    targetCandidateId: mergeForm.targetCandidateId,
    reason: mergeForm.reason
  });

  mergeDialogOpen.value = false;
  ElMessage.success("Merge event recorded.");
}

onMounted(async () => {
  if (!workspaceStore.candidates.length) {
    await workspaceStore.loadRecruitment();
  }
});
</script>

<template>
  <div class="toolbar">
    <div>
      <h3>Candidate and position operations</h3>
      <p>Duplicate checks are enforced by phone and ID hashes inside the current institution.</p>
    </div>
    <el-space>
      <el-button type="success" plain :icon="Upload" @click="$router.push({ name: 'recruitment-import' })">Import Resumes</el-button>
      <el-button type="warning" plain @click="$router.push({ name: 'recruitment-matches' })">Match Center</el-button>
      <el-button type="primary" :icon="Plus" @click="openCandidateDialog()">New candidate</el-button>
      <el-button type="primary" plain :icon="Briefcase" @click="openPositionDialog()">New position</el-button>
    </el-space>
  </div>
  <el-row :gutter="20">
    <el-col :lg="14" :span="24">
      <el-card>
        <template #header><div class="card-head"><el-icon><UserFilled /></el-icon><span>Candidates</span></div></template>
        <el-table :data="workspaceStore.candidates" stripe>
          <el-table-column prop="fullName" label="Candidate" min-width="180" />
          <el-table-column prop="educationLevel" label="Education" width="120" />
          <el-table-column prop="yearsExperience" label="Years" width="80" />
          <el-table-column label="Skills" min-width="180">
            <template #default="{ row }">
              <el-tag v-for="skill in row.skills" :key="skill" class="inline-tag">{{ skill }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column label="Actions" width="170">
            <template #default="{ row }">
              <el-button link type="primary" @click="openCandidateDialog(row)">Edit</el-button>
              <el-button link type="warning" @click="openMergeDialog(row)">Merge</el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-card>
    </el-col>
    <el-col :lg="10" :span="24">
      <el-card class="stack-card">
        <template #header><div class="card-head"><el-icon><Briefcase /></el-icon><span>Positions</span></div></template>
        <div v-for="position in workspaceStore.positions" :key="position.id" class="position-tile">
          <div>
            <strong>{{ position.title }}</strong>
            <p>{{ position.department.name }} / {{ position.team.name }}</p>
          </div>
          <div class="tile-actions">
            <el-tag :type="position.status === 'open' ? 'success' : 'info'">{{ position.status }}</el-tag>
            <el-button link type="primary" @click="openPositionDialog(position)">Edit</el-button>
          </div>
        </div>
      </el-card>
      <el-card class="stack-card">
        <template #header><div class="card-head"><el-icon><DocumentCopy /></el-icon><span>Merge events</span></div></template>
        <el-timeline>
          <el-timeline-item v-for="event in workspaceStore.mergeEvents" :key="event.id" :timestamp="event.createdAt">
            {{ event.sourceName }} merged into {{ event.targetName }} by {{ event.mergedBy }}
          </el-timeline-item>
        </el-timeline>
      </el-card>
    </el-col>
  </el-row>

  <el-dialog v-model="candidateDialogOpen" :title="editingCandidateId ? 'Edit candidate' : 'Create candidate'" width="720px">
    <el-form label-position="top" class="dialog-grid">
      <el-form-item label="Full name"><el-input v-model="candidateForm.fullName" /></el-form-item>
      <el-form-item label="Email"><el-input v-model="candidateForm.email" /></el-form-item>
      <el-form-item label="Phone"><el-input v-model="candidateForm.phone" placeholder="Required for duplicate checks on save" /></el-form-item>
      <el-form-item label="ID number"><el-input v-model="candidateForm.idNumber" placeholder="Required for duplicate checks on save" /></el-form-item>
      <el-form-item label="Education"><el-input v-model="candidateForm.educationLevel" /></el-form-item>
      <el-form-item label="Years experience"><el-input-number v-model="candidateForm.yearsExperience" :min="0" /></el-form-item>
      <el-form-item label="Skills"><el-input v-model="candidateForm.skillsText" placeholder="Comma separated" /></el-form-item>
      <el-form-item label="Tags"><el-input v-model="candidateForm.tagsText" placeholder="Comma separated" /></el-form-item>
      <el-form-item class="wide" label="Custom fields"><el-input v-model="candidateForm.customFieldsText" placeholder="key:value, key:value" /></el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="candidateDialogOpen = false">Cancel</el-button>
      <el-button type="primary" @click="saveCandidate">Save candidate</el-button>
    </template>
  </el-dialog>

  <el-dialog v-model="positionDialogOpen" :title="editingPositionId ? 'Edit position' : 'Create position'" width="720px">
    <el-form label-position="top" class="dialog-grid">
      <el-form-item label="Title"><el-input v-model="positionForm.title" /></el-form-item>
      <el-form-item label="Education"><el-input v-model="positionForm.educationLevel" /></el-form-item>
      <el-form-item label="Minimum years"><el-input-number v-model="positionForm.minYearsExperience" :min="0" /></el-form-item>
      <el-form-item label="Required skills"><el-input v-model="positionForm.requiredSkillsText" placeholder="Comma separated" /></el-form-item>
      <el-form-item label="Tags"><el-input v-model="positionForm.tagsText" placeholder="Comma separated" /></el-form-item>
      <el-form-item class="wide" label="Custom fields"><el-input v-model="positionForm.customFieldsText" placeholder="key:value, key:value" /></el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="positionDialogOpen = false">Cancel</el-button>
      <el-button type="primary" @click="savePosition">Save position</el-button>
    </template>
  </el-dialog>

  <el-dialog v-model="mergeDialogOpen" title="Record merge event" width="520px">
    <el-form label-position="top">
      <el-form-item label="Target candidate">
        <el-select v-model="mergeForm.targetCandidateId">
          <el-option
            v-for="candidate in workspaceStore.candidates.filter((entry) => entry.id !== selectedCandidateId)"
            :key="candidate.id"
            :label="candidate.fullName"
            :value="candidate.id"
          />
        </el-select>
      </el-form-item>
      <el-form-item label="Reason"><el-input v-model="mergeForm.reason" type="textarea" :rows="3" /></el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="mergeDialogOpen = false">Cancel</el-button>
      <el-button type="warning" @click="submitMerge">Record merge</el-button>
    </template>
  </el-dialog>
</template>
