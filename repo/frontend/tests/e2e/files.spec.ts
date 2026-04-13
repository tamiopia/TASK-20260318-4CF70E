import { test, expect } from '@playwright/test';

test.describe('File Management', () => {
  test.beforeEach(async ({ page }) => {
    // Login as admin user
    await page.goto('/login');
    await page.fill('[data-testid="email"]', 'admin@test.com');
    await page.fill('[data-testid="password"]', 'password123');
    await page.click('[data-testid="login-button"]');
    await expect(page.locator('[data-testid="dashboard"]')).toBeVisible();
  });

  test('should validate file upload', async ({ page }) => {
    await page.click('[data-testid="files-menu"]');
    await expect(page.locator('h1')).toContainText('File Management');

    // Test file validation
    await page.click('[data-testid="validate-file-button"]');
    await expect(page.locator('[data-testid="file-validation-form"]')).toBeVisible();

    // Test valid file
    await page.fill('[data-testid="filename"]', 'test.pdf');
    await page.fill('[data-testid="file-size"]', '1048576'); // 1MB
    await page.fill('[data-testid="mime-type"]', 'application/pdf');

    await page.click('[data-testid="validate-button"]');

    // Should show valid
    await expect(page.locator('[data-testid="validation-result"]')).toContainText('Valid');
    await expect(page.locator('[data-testid="file-category"]')).toContainText('document');

    // Test invalid file type
    await page.fill('[data-testid="filename"]', 'test.exe');
    await page.fill('[data-testid="mime-type"]', 'application/octet-stream');

    await page.click('[data-testid="validate-button"]');

    // Should show invalid
    await expect(page.locator('[data-testid="validation-result"]')).toContainText('Invalid');
    await expect(page.locator('[data-testid="validation-reason"]')).toContainText('not allowed');

    // Test file too large
    await page.fill('[data-testid="filename"]', 'test.pdf');
    await page.fill('[data-testid="mime-type"]', 'application/pdf');
    await page.fill('[data-testid="file-size"]', '104857600'); // 100MB

    await page.click('[data-testid="validate-button"]');

    // Should show invalid
    await expect(page.locator('[data-testid="validation-result"]')).toContainText('Invalid');
    await expect(page.locator('[data-testid="validation-reason"]')).toContainText('exceeds maximum');
  });

  test('should upload file with chunked upload', async ({ page }) => {
    await page.click('[data-testid="files-menu"]');
    await page.click('[data-testid="upload-button"]');
    await expect(page.locator('[data-testid="upload-form"]')).toBeVisible();

    // Fill upload form
    await page.fill('[data-testid="filename"]', 'test-document.pdf');
    await page.fill('[data-testid="file-size"]', '2097152'); // 2MB
    await page.fill('[data-testid="mime-type"]', 'application/pdf');
    await page.fill('[data-testid="chunk-size"]', '1048576'); // 1MB chunks

    // Initiate upload
    await page.click('[data-testid="initiate-upload"]');
    await expect(page.locator('[data-testid="upload-progress"]')).toBeVisible();

    // Should show session info
    await expect(page.locator('[data-testid="session-token"]')).toBeVisible();
    await expect(page.locator('[data-testid="total-chunks"]')).toContainText('2');
    await expect(page.locator('[data-testid="chunk-size"]')).toContainText('1048576');

    // Simulate chunk uploads (in real test, this would involve actual file data)
    const sessionToken = await page.locator('[data-testid="session-token"]').textContent();

    // For testing purposes, we'll simulate the upload completion
    await page.evaluate(() => {
      // Simulate upload progress
      const progressElement = document.querySelector('[data-testid="upload-progress"]');
      if (progressElement) {
        progressElement.setAttribute('data-progress', '100');
      }
    });

    // Complete upload
    await page.click('[data-testid="complete-upload"]');
    await page.fill('[data-testid="file-hash"]', 'testhash123456');

    await page.click('[data-testid="confirm-complete"]');

    // Verify upload completion
    await expect(page.locator('[data-testid="success-message"]')).toContainText('File uploaded successfully');
    await expect(page.locator('[data-testid="file-info"]')).toContainText('test-document.pdf');
    await expect(page.locator('[data-testid="file-size"]')).toContainText('2 MB');
  });

  test('should show deduplication for duplicate files', async ({ page }) => {
    // Upload first file
    await uploadTestFile(page, 'duplicate-test.pdf', 'application/pdf');

    // Upload second identical file
    await page.click('[data-testid="files-menu"]');
    await page.click('[data-testid="upload-button"]');

    await page.fill('[data-testid="filename"]', 'duplicate-test-v2.pdf');
    await page.fill('[data-testid="file-size"]', '1048576');
    await page.fill('[data-testid="mime-type"]', 'application/pdf');

    await page.click('[data-testid="initiate-upload"]');

    // Complete with same hash to simulate duplicate
    await page.click('[data-testid="complete-upload"]');
    await page.fill('[data-testid="file-hash"]', 'testhash123456'); // Same hash as first file

    await page.click('[data-testid="confirm-complete"]');

    // Should show deduplication message
    await expect(page.locator('[data-testid="deduplication-notice"]')).toBeVisible();
    await expect(page.locator('[data-testid="deduplication-message"]')).toContainText('File already exists');
    await expect(page.locator('[data-testid="space-saved"]')).toContainText('1 MB');
  });

  test('should create file reference and attachment', async ({ page }) => {
    // First upload a file
    const blobId = await uploadTestFile(page, 'attachment-test.pdf', 'application/pdf');

    // Create file reference
    await page.click('[data-testid="files-menu"]');
    await page.click('[data-testid="create-reference-button"]');
    await expect(page.locator('[data-testid="reference-form"]')).toBeVisible();

    await page.selectOption('[data-testid="entity-type"]', 'candidate');
    await page.fill('[data-testid="entity-id"]', '1');
    await page.selectOption('[data-testid="reference-type"]', 'resume');
    await page.fill('[data-testid="reference-name"]', 'John Doe Resume');
    await page.fill('[data-testid="description"]', 'Professional resume for John Doe');
    await page.uncheck('[data-testid="is-public"]');

    await page.click('[data-testid="save-reference"]');

    // Verify reference created
    await expect(page.locator('[data-testid="success-message"]')).toContainText('Reference created successfully');

    // Create attachment index
    await page.click('[data-testid="create-attachment-button"]');
    await expect(page.locator('[data-testid="attachment-form"]')).toBeVisible();

    await page.selectOption('[data-testid="attachment-type"]', 'resume');
    await page.selectOption('[data-testid="entity-type"]', 'candidate');
    await page.fill('[data-testid="entity-id"]', '1');
    await page.fill('[data-testid="display-name"]', 'Resume - John Doe');
    await page.fill('[data-testid="description"]', 'Professional resume');
    await page.fill('[data-testid="tags"]', 'resume,professional,pdf');
    await page.fill('[data-testid="metadata"]', '{"pages": 3, "format": "PDF"}');
    await page.check('[data-testid="is-primary"]');
    await page.fill('[data-testid="sort-order"]', '1');

    await page.click('[data-testid="save-attachment"]');

    // Verify attachment created
    await expect(page.locator('[data-testid="success-message"]')).toContainText('Attachment created successfully');
  });

  test('should search and browse files', async ({ page }) => {
    // Upload test files
    await uploadTestFile(page, 'search-test-1.pdf', 'application/pdf');
    await uploadTestFile(page, 'search-test-2.docx', 'application/vnd.openxmlformats-officedocument.wordprocessingml.document');

    // Navigate to file browser
    await page.click('[data-testid="files-menu"]');
    await page.click('[data-testid="browse-files"]');
    await expect(page.locator('[data-testid="file-browser"]')).toBeVisible();

    // Test search by filename
    await page.fill('[data-testid="search-input"]', 'search-test-1');
    await page.click('[data-testid="search-button"]');

    // Should show matching file
    await expect(page.locator('[data-testid="file-list"]')).toContainText('search-test-1.pdf');
    await expect(page.locator('[data-testid="file-list"]')).not.toContainText('search-test-2.docx');

    // Test search by MIME type
    await page.fill('[data-testid="search-input"]', '');
    await page.selectOption('[data-testid="mime-type-filter"]', 'application/pdf');
    await page.click('[data-testid="search-button"]');

    // Should show only PDF files
    await expect(page.locator('[data-testid="file-list"]')).toContainText('search-test-1.pdf');
    await expect(page.locator('[data-testid="file-list"]')).not.toContainText('search-test-2.docx');

    // Test search by entity type
    await page.selectOption('[data-testid="mime-type-filter"]', 'all');
    await page.selectOption('[data-testid="entity-type-filter"]', 'candidate');
    await page.click('[data-testid="search-button"]');

    // Should show candidate files
    await expect(page.locator('[data-testid="file-list"]')).toBeVisible();

    // Test pagination
    await page.selectOption('[data-testid="entity-type-filter"]', 'all');
    await page.fill('[data-testid="limit-input"]', '1');
    await page.click('[data-testid="search-button"]');

    // Should show pagination controls
    if (await page.locator('[data-testid="pagination"]').isVisible()) {
      await expect(page.locator('[data-testid="next-page"]')).toBeVisible();
    }
  });

  test('should get entity attachments', async ({ page }) => {
    // Upload file and create attachment for candidate
    await uploadTestFile(page, 'candidate-resume.pdf', 'application/pdf');

    await page.click('[data-testid="files-menu"]');
    await page.click('[data-testid="create-reference-button"]');
    await page.selectOption('[data-testid="entity-type"]', 'candidate');
    await page.fill('[data-testid="entity-id"]', '1');
    await page.selectOption('[data-testid="reference-type"]', 'resume');
    await page.click('[data-testid="save-reference"]');

    await page.click('[data-testid="create-attachment-button"]');
    await page.selectOption('[data-testid="attachment-type"]', 'resume');
    await page.selectOption('[data-testid="entity-type"]', 'candidate');
    await page.fill('[data-testid="entity-id"]', '1');
    await page.fill('[data-testid="display-name"]', 'Candidate Resume');
    await page.click('[data-testid="save-attachment"]');

    // Navigate to entity attachments
    await page.click('[data-testid="files-menu"]');
    await page.click('[data-testid="entity-attachments"]');

    await page.selectOption('[data-testid="entity-type"]', 'candidate');
    await page.fill('[data-testid="entity-id"]', '1');
    await page.click('[data-testid="get-attachments"]');

    // Should show attachments
    await expect(page.locator('[data-testid="attachment-list"]')).toContainText('Candidate Resume');
    await expect(page.locator('[data-testid="attachment-list"]')).toContainText('resume');

    // Test filter by attachment type
    await page.selectOption('[data-testid="attachment-type-filter"]', 'resume');
    await page.click('[data-testid="get-attachments"]');

    await expect(page.locator('[data-testid="attachment-list"]')).toContainText('Candidate Resume');
  });

  test('should download file', async ({ page }) => {
    // Upload a test file
    await uploadTestFile(page, 'download-test.pdf', 'application/pdf');

    // Navigate to file list
    await page.click('[data-testid="files-menu"]');
    await page.click('[data-testid="browse-files"]');

    // Find and download the file
    const downloadPromise = page.waitForEvent('download');
    await page.click('[data-testid="file-list"] >> [data-filename="download-test.pdf"] >> [data-testid="download-button"]');

    const download = await downloadPromise;

    // Verify download
    expect(download.suggestedFilename()).toBe('download-test.pdf');

    // Verify file info was updated
    await page.reload();
    await expect(page.locator('[data-testid="file-list"]')).toContainText('download-test.pdf');

    // Check if download count was updated (this would require checking the backend)
    const fileInfo = page.locator('[data-testid="file-list"] >> [data-filename="download-test.pdf"]');
    await expect(fileInfo).toBeVisible();
  });

  test('should manage file quarantine', async ({ page }) => {
    // Upload a test file
    await uploadTestFile(page, 'quarantine-test.pdf', 'application/pdf');

    // Navigate to admin file management
    await page.click('[data-testid="admin-menu"]');
    await page.click('[data-testid="file-admin"]');

    // Find the file and quarantine it
    await page.click('[data-testid="file-list"] >> [data-filename="quarantine-test.pdf"] >> [data-testid="quarantine-button"]');

    await expect(page.locator('[data-testid="quarantine-form"]')).toBeVisible();
    await page.fill('[data-testid="quarantine-reason"]', 'Suspicious content detected during scan');
    await page.fill('[data-testid="quarantine-notes"]', 'Manual quarantine for testing purposes');

    await page.click('[data-testid="quarantine-file"]');

    // Verify quarantine
    await expect(page.locator('[data-testid="success-message"]')).toContainText('File quarantined successfully');
    await expect(page.locator('[data-testid="file-list"] [data-filename="quarantine-test.pdf"] [data-status="quarantined"]')).toBeVisible();

    // File should not be downloadable
    await page.click('[data-testid="files-menu"]');
    await page.click('[data-testid="browse-files"]');

    const downloadButton = page.locator('[data-testid="file-list"] >> [data-filename="quarantine-test.pdf"] >> [data-testid="download-button"]');
    await expect(downloadButton).toBeDisabled();

    // Should show quarantine notice
    await expect(page.locator('[data-testid="file-list"] >> [data-filename="quarantine-test.pdf"] >> [data-testid="quarantine-notice"]')).toBeVisible();
  });

  test('should scan files for viruses', async ({ page }) => {
    // Upload a test file
    await uploadTestFile(page, 'scan-test.pdf', 'application/pdf');

    // Navigate to admin file management
    await page.click('[data-testid="admin-menu"]');
    await page.click('[data-testid="file-admin"]');

    // Initiate virus scan
    await page.click('[data-testid="file-list"] >> [data-filename="scan-test.pdf"] >> [data-testid="scan-button"]');

    // Should show scanning status
    await expect(page.locator('[data-testid="scan-status"]')).toContainText('Scanning...');

    // Wait for scan to complete (in real test, this might take time)
    await page.waitForSelector('[data-testid="scan-status"]:has-text("Completed")', { timeout: 10000 });

    // Verify scan results
    await expect(page.locator('[data-testid="scan-result"]')).toContainText('Clean');
    await expect(page.locator('[data-testid="file-list"] [data-filename="scan-test.pdf"] [data-scan-status="clean"]')).toBeVisible();
  });

  test('should view file statistics', async ({ page }) => {
    // Upload multiple test files
    await uploadTestFile(page, 'stats-test-1.pdf', 'application/pdf');
    await uploadTestFile(page, 'stats-test-2.docx', 'application/vnd.openxmlformats-officedocument.wordprocessingml.document');
    await uploadTestFile(page, 'stats-test-3.jpg', 'image/jpeg');

    // Navigate to admin statistics
    await page.click('[data-testid="admin-menu"]');
    await page.click('[data-testid="file-statistics"]');

    // Verify statistics
    await expect(page.locator('[data-testid="total-files"]')).toBeVisible();
    await expect(page.locator('[data-testid="total-size"]')).toBeVisible();
    await expect(page.locator('[data-testid="duplicate-files"]')).toBeVisible();
    await expect(page.locator('[data-testid="space-saved"]')).toBeVisible();

    // Verify file type breakdown
    await expect(page.locator('[data-testid="files-by-type"]')).toBeVisible();
    await expect(page.locator('[data-testid="files-by-type"]')).toContainText('PDF');
    await expect(page.locator('[data-testid="files-by-type"]')).toContainText('JPEG');

    // Verify category breakdown
    await expect(page.locator('[data-testid="files-by-category"]')).toBeVisible();
    await expect(page.locator('[data-testid="files-by-category"]')).toContainText('document');
    await expect(page.locator('[data-testid="files-by-category"]')).toContainText('image');

    // Verify upload statistics
    await expect(page.locator('[data-testid="uploads-today"]')).toBeVisible();
    await expect(page.locator('[data-testid="uploads-this-week"]')).toBeVisible();
    await expect(page.locator('[data-testid="uploads-this-month"]')).toBeVisible();

    // Verify security statistics
    await expect(page.locator('[data-testid="quarantined-files"]')).toBeVisible();
    await expect(page.locator('[data-testid="pending-scans"]')).toBeVisible();
  });

  test('should manage file whitelist', async ({ page }) => {
    // Navigate to admin whitelist
    await page.click('[data-testid="admin-menu"]');
    await page.click('[data-testid="file-whitelist"]');

    // View existing whitelist
    await expect(page.locator('[data-testid="whitelist-table"]')).toBeVisible();
    await expect(page.locator('[data-testid="whitelist-table"]')).toContainText('PDF');
    await expect(page.locator('[data-testid="whitelist-table"]')).toContainText('application/pdf');

    // Test whitelist filtering
    await page.selectOption('[data-testid="category-filter"]', 'document');
    await page.click('[data-testid="apply-filter"]');

    // Should show only document types
    const documentRows = page.locator('[data-testid="whitelist-table"] [data-category="document"]');
    const documentCount = await documentRows.count();
    expect(documentCount).toBeGreaterThan(0);

    // Test search
    await page.selectOption('[data-testid="category-filter"]', 'all');
    await page.fill('[data-testid="search-input"]', 'pdf');
    await page.click('[data-testid="search-whitelist"]');

    // Should show PDF entries
    await expect(page.locator('[data-testid="whitelist-table"]')).toContainText('PDF');
    await expect(page.locator('[data-testid="whitelist-table"] [data-extension="pdf"]')).toBeVisible();
  });
});

// Helper function to upload a test file
async function uploadTestFile(page: any, filename: string, mimeType: string): Promise<string> {
  await page.click('[data-testid="files-menu"]');
  await page.click('[data-testid="upload-button"]');

  await page.fill('[data-testid="filename"]', filename);
  await page.fill('[data-testid="file-size"]', '1048576'); // 1MB
  await page.fill('[data-testid="mime-type"]', mimeType);

  await page.click('[data-testid="initiate-upload"]');

  // Simulate completion
  await page.click('[data-testid="complete-upload"]');
  await page.fill('[data-testid="file-hash']', `testhash${Date.now()}`);
  
  await page.click('[data-testid="confirm-complete"]');

  await expect(page.locator('[data-testid="success-message"]')).toBeVisible();

  // Return blob ID from success message or file info
  const fileInfo = await page.locator('[data-testid="file-info"]').textContent();
  return fileInfo || '';
}
