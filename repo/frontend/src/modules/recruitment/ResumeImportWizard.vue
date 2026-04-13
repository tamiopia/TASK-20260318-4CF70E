<script setup lang="ts">
import { ref, computed } from "vue";
import { useRouter } from "vue-router";
import { UploadFilled, Check, Close, Right } from "@element-plus/icons-vue";
import { ElMessage } from "element-plus";
import type { UploadFile, UploadFiles } from "element-plus";

import { uploadFileChunked } from "../../api/files";
import { createImportJob, getImportJob, commitImportItem, type ImportJob, type ImportItem } from "../../api/import";

const router = useRouter();

const currentStep = ref(0);

const fileQueue = ref<{ file: File; progress: number; blobId?: number; status: string }[]>([]);
const isUploading = ref(false);

const activeJob = ref<ImportJob | null>(null);
const pollingInterval = ref<any>(null);

const commitDialogVisible = ref(false);
const activeItemRaw = ref<ImportItem | null>(null);
const itemForm = ref<any>({});

const uploadProgress = ref(0);

// --- Phase 1: Upload ---
function handleFileChange(uploadFile: UploadFile, uploadFiles: UploadFiles) {
  if (uploadFile.raw) {
    fileQueue.value.push({
      file: uploadFile.raw,
      progress: 0,
      status: "pending"
    });
  }
}

async function startUpload() {
  isUploading.value = true;
  let successCount = 0;
  for (const item of fileQueue.value) {
    if (item.status === 'success') continue;
    
    item.status = "uploading";
    try {
      const blobId = await uploadFileChunked(item.file, (p) => {
        item.progress = p;
      });
      item.blobId = blobId;
      item.progress = 100;
      item.status = "success";
      successCount++;
    } catch (e) {
      item.status = "failed";
    }
  }

  isUploading.value = false;
  if (successCount > 0) {
    const payload = fileQueue.value
      .filter(f => f.blobId)
      .map(f => ({ blobId: f.blobId!, fileName: f.file.name }));
      
    try {
      const { job } = await createImportJob(payload);
      activeJob.value = job;
      currentStep.value = 1;
      startPolling();
    } catch (e: any) {
      ElMessage.error(e.message || "Failed to start import job");
    }
  } else {
    ElMessage.warning("No files were successfully uploaded.");
  }
}

// --- Phase 2: Analysis ---
function startPolling() {
  if (!activeJob.value) return;
  pollingInterval.value = setInterval(async () => {
    try {
      const res = await getImportJob(activeJob.value!.id);
      activeJob.value = res.job;
      if (res.job.status === "completed" || res.job.status === "failed") {
        clearInterval(pollingInterval.value);
        currentStep.value = 2; // Move to staging review
      }
    } catch (e) {
      clearInterval(pollingInterval.value);
      ElMessage.error("Polling failed");
    }
  }, 2000);
}

// --- Phase 3: Staging / Conflict Resolution ---
const jobItems = computed(() => activeJob.value?.items ?? []);

function openReview(item: ImportItem) {
  activeItemRaw.value = item;
  try {
    const data = JSON.parse(item.parsedDataJson || "{}");
    itemForm.value = {
      fullName: [data.firstName, data.lastName].filter(Boolean).join(" "),
      email: data.email || "",
      phone: data.phone || "",
      idNumber: "",
      educationLevel: "Bachelor",
      yearsExperience: 3,
      skillsText: data.skills ? data.skills.join(", ") : "",
      institutionId: 1,
      departmentId: 1,
      teamId: 1
    };
    commitDialogVisible.value = true;
  } catch (e) {
    ElMessage.error("Invalid parsed payload");
  }
}

async function submitCommit() {
  if (!activeJob.value || !activeItemRaw.value) return;

  const payload = {
    fullName: itemForm.value.fullName,
    email: itemForm.value.email,
    phone: itemForm.value.phone,
    idNumber: itemForm.value.idNumber,
    educationLevel: itemForm.value.educationLevel,
    yearsExperience: itemForm.value.yearsExperience,
    skills: itemForm.value.skillsText.split(",").map((s: string) => s.trim()).filter(Boolean),
    tags: [],
    customFields: {},
    institutionId: itemForm.value.institutionId,
    departmentId: itemForm.value.departmentId,
    teamId: itemForm.value.teamId
  };

  try {
    await commitImportItem(activeJob.value.id, activeItemRaw.value.id, payload);
    ElMessage.success("Candidate saved to database.");
    commitDialogVisible.value = false;
    
    // Refresh item list
    const res = await getImportJob(activeJob.value.id);
    activeJob.value = res.job;
  } catch (e: any) {
    if (e.status === 409) {
      ElMessage.warning(`Duplicate Conflict: ${e.payload?.duplicate?.reason}`);
    } else {
      ElMessage.error(e.message || "Failed to commit item");
    }
  }
}

function cancelWizard() {
  router.push({ name: "recruitment" });
}
</script>

<template>
  <el-card class="import-wizard">
    <template #header>
      <div class="card-head"><span>Bulk Resume Import</span></div>
    </template>

    <el-steps :active="currentStep" finish-status="success" align-center style="margin-bottom: 40px;">
      <el-step title="Upload" description="Chunked disk transfer" />
      <el-step title="Analysis" description="Local regex extraction" />
      <el-step title="Review" description="Commit staging data" />
    </el-steps>

    <div v-if="currentStep === 0">
      <el-upload
        drag
        action=""
        :auto-upload="false"
        multiple
        :show-file-list="false"
        @change="handleFileChange"
      >
        <el-icon class="el-icon--upload"><UploadFilled /></el-icon>
        <div class="el-upload__text">Drop file here or <em>click to browse</em></div>
      </el-upload>
      
      <div v-if="fileQueue.length > 0" class="file-queue">
        <h4>Pending Files</h4>
        <div v-for="(fq, index) in fileQueue" :key="index" style="margin-bottom: 10px;">
          <p>{{ fq.file.name }} - {{ (fq.file.size / 1024 / 1024).toFixed(2) }} MB</p>
          <el-progress 
            :percentage="fq.progress" 
            :status="fq.status === 'success' ? 'success' : fq.status === 'failed' ? 'exception' : ''" 
          />
        </div>
        <el-button type="primary" :loading="isUploading" @click="startUpload">Begin Processing Hub</el-button>
      </div>
    </div>

    <div v-if="currentStep === 1">
      <h3 style="text-align: center;">Parsing resumes in background worker...</h3>
      <div style="text-align: center; margin-top: 30px;">
        <el-progress type="circle" :percentage="activeJob ? Math.floor(((activeJob.parsedCount + activeJob.failedCount) / activeJob.totalResumes) * 100) : 0" />
      </div>
    </div>

    <div v-if="currentStep === 2">
      <p style="margin-bottom: 15px;">Review semantic extractions before finalizing records in the database.</p>
      
      <el-table :data="jobItems" stripe>
        <el-table-column prop="fileName" label="Source File" />
        <el-table-column prop="status" label="Status">
          <template #default="{ row }">
            <el-tag :type="row.status === 'committed' ? 'success' : row.status === 'failed' ? 'danger' : 'warning'">
              {{ row.status }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="Actions">
          <template #default="{ row }">
            <el-button 
              v-if="row.status === 'success'" 
              type="primary" 
              size="small" 
              @click="openReview(row)"
            >
              Review & Commit
            </el-button>
            <span v-if="row.status === 'failed'" style="color:red; font-size: 12px;">{{ row.errorMessage }}</span>
          </template>
        </el-table-column>
      </el-table>

      <div style="margin-top: 20px;">
        <el-button @click="cancelWizard">Finish & Return</el-button>
      </div>
    </div>
  </el-card>

  <el-dialog v-model="commitDialogVisible" title="Review Parsed Candidate" width="600px">
    <el-form label-position="top">
      <el-form-item label="Full name"><el-input v-model="itemForm.fullName" /></el-form-item>
      <el-form-item label="Email"><el-input v-model="itemForm.email" /></el-form-item>
      <el-form-item label="Phone (Unique)"><el-input v-model="itemForm.phone" placeholder="+1..." /></el-form-item>
      <el-form-item label="ID Number (Unique)"><el-input v-model="itemForm.idNumber" /></el-form-item>
      <el-form-item label="Experience (Years)"><el-input-number v-model="itemForm.yearsExperience" :min="0" /></el-form-item>
      <el-form-item label="Detected Skills"><el-input v-model="itemForm.skillsText" /></el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="commitDialogVisible = false">Cancel</el-button>
      <el-button type="success" @click="submitCommit">Commit to Database</el-button>
    </template>
  </el-dialog>
</template>

<style scoped>
.import-wizard {
  max-width: 800px;
  margin: 0 auto;
}
.file-queue {
  margin-top: 20px;
  padding: 15px;
  border: 1px dashed var(--el-border-color);
  border-radius: 4px;
}
</style>
